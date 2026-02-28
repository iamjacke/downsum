package service

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"go.uber.org/zap"
)

// RerankingMethod defines the reranking approach
type RerankingMethod string

const (
	// RerankingMethodCohere uses Cohere Rerank API
	RerankingMethodCohere RerankingMethod = "cohere"
	// RerankingMethodLLM uses an LLM for scoring
	RerankingMethodLLM RerankingMethod = "llm"
	// RerankingMethodCrossEncoder uses local cross-encoder model
	RerankingMethodCrossEncoder RerankingMethod = "cross_encoder"
	// RerankingMethodNone disables reranking
	RerankingMethodNone RerankingMethod = "none"
)

// RerankingConfig holds configuration for reranking
type RerankingConfig struct {
	Enabled      bool
	Method       RerankingMethod
	Model        string  // Model name (e.g., "rerank-english-v3.0" for Cohere)
	TopK         int     // Number of results to return after reranking
	MinScore     float64 // Minimum relevance score to include
	BatchSize    int     // Batch size for processing
	APIKey       string  // API key for external services (Cohere)
	MaxRetries   int
	RetryDelay   time.Duration
}

// DefaultRerankingConfig returns sensible defaults
func DefaultRerankingConfig() RerankingConfig {
	return RerankingConfig{
		Enabled:    true,
		Method:     RerankingMethodLLM,
		Model:      "gpt-4-turbo",
		TopK:       10,
		MinScore:   0.0,
		BatchSize:  20,
		MaxRetries: 3,
		RetryDelay: time.Second,
	}
}

// RerankCandidate represents a candidate for reranking
type RerankCandidate struct {
	ID         string
	Content    string
	Context    string // Contextual enrichment (if available)
	Metadata   map[string]interface{}
	OrigScore  float64 // Original score from retrieval
	RerankScore float64 // Score from reranking
}

// RerankResult represents the result of reranking
type RerankResult struct {
	Candidates     []*RerankCandidate
	ProcessingTime time.Duration
	Method         RerankingMethod
	Model          string
}

// RerankingService provides reranking functionality for search results
type RerankingService struct {
	providerFactory *ProviderFactory
	logger          *zap.Logger
	config          RerankingConfig
}

// NewRerankingService creates a new reranking service
func NewRerankingService(
	providerFactory *ProviderFactory,
	logger *zap.Logger,
	config RerankingConfig,
) *RerankingService {
	return &RerankingService{
		providerFactory: providerFactory,
		logger:          logger,
		config:          config,
	}
}

// Rerank reranks candidates based on query relevance
func (s *RerankingService) Rerank(
	ctx context.Context,
	query string,
	candidates []*RerankCandidate,
) (*RerankResult, error) {
	startTime := time.Now()

	if !s.config.Enabled || s.config.Method == RerankingMethodNone {
		// Return original order with normalized scores
		return &RerankResult{
			Candidates:     candidates,
			ProcessingTime: time.Since(startTime),
			Method:         RerankingMethodNone,
		}, nil
	}

	if len(candidates) == 0 {
		return &RerankResult{
			Candidates:     candidates,
			ProcessingTime: time.Since(startTime),
			Method:         s.config.Method,
			Model:          s.config.Model,
		}, nil
	}

	s.logger.Info("starting reranking",
		zap.String("method", string(s.config.Method)),
		zap.Int("candidates", len(candidates)),
	)

	var rerankedCandidates []*RerankCandidate

	var err error

	switch s.config.Method {
	case RerankingMethodCohere:
		rerankedCandidates, err = s.rerankWithCohere(ctx, query, candidates)
	case RerankingMethodLLM:
		rerankedCandidates, err = s.rerankWithLLM(ctx, query, candidates)
	case RerankingMethodCrossEncoder:
		rerankedCandidates, err = s.rerankWithCrossEncoder(ctx, query, candidates)
	default:
		rerankedCandidates = candidates
	}

	if err != nil {
		s.logger.Warn("reranking failed, returning original order", zap.Error(err))

		return &RerankResult{
			Candidates:     candidates,
			ProcessingTime: time.Since(startTime),
			Method:         s.config.Method,
			Model:          s.config.Model,
		}, nil
	}

	// Filter by minimum score
	if s.config.MinScore > 0 {
		filtered := make([]*RerankCandidate, 0)

		for _, c := range rerankedCandidates {
			if c.RerankScore >= s.config.MinScore {
				filtered = append(filtered, c)
			}
		}

		rerankedCandidates = filtered
	}

	// Limit to top K
	if s.config.TopK > 0 && len(rerankedCandidates) > s.config.TopK {
		rerankedCandidates = rerankedCandidates[:s.config.TopK]
	}

	return &RerankResult{
		Candidates:     rerankedCandidates,
		ProcessingTime: time.Since(startTime),
		Method:         s.config.Method,
		Model:          s.config.Model,
	}, nil
}

// rerankWithLLM uses an LLM to score query-document relevance
func (s *RerankingService) rerankWithLLM(
	ctx context.Context,
	query string,
	candidates []*RerankCandidate,
) ([]*RerankCandidate, error) {
	provider, err := s.providerFactory.GetDefaultProvider()
	if err != nil {
		return nil, fmt.Errorf("failed to get AI provider: %w", err)
	}

	// Process in batches
	var wg sync.WaitGroup

	var mu sync.Mutex

	semaphore := make(chan struct{}, s.config.BatchSize)

	for _, candidate := range candidates {
		wg.Add(1)

		go func(c *RerankCandidate) {
			defer wg.Done()

			semaphore <- struct{}{}

			defer func() { <-semaphore }()

			score, err := s.scoreCandidateWithLLM(ctx, provider, query, c)
			if err != nil {
				s.logger.Warn("failed to score candidate", zap.String("id", c.ID), zap.Error(err))
				score = c.OrigScore // Fallback to original score
			}

			mu.Lock()
			c.RerankScore = score
			mu.Unlock()
		}(candidate)
	}

	wg.Wait()

	// Sort by rerank score
	sort.Slice(candidates, func(i, j int) bool {
		return candidates[i].RerankScore > candidates[j].RerankScore
	})

	return candidates, nil
}

// scoreCandidateWithLLM scores a single candidate using LLM
func (s *RerankingService) scoreCandidateWithLLM(
	ctx context.Context,
	provider AIProvider,
	query string,
	candidate *RerankCandidate,
) (float64, error) {
	content := candidate.Content
	if candidate.Context != "" {
		content = candidate.Context + "\n\n" + candidate.Content
	}

	prompt := fmt.Sprintf(`You are a relevance scoring system. Rate how relevant the following document is to the query.

Query: %s

Document:
%s

Rate the relevance on a scale of 0.0 to 1.0, where:
- 0.0 = Completely irrelevant
- 0.5 = Somewhat relevant but missing key information
- 1.0 = Highly relevant, directly answers the query

Return ONLY a JSON object with the score and a brief reason:
{"score": 0.X, "reason": "brief explanation"}`, query, truncateForPrompt(content, 1000))

	resp, err := provider.GenerateCompletion(ctx, &CompletionRequest{
		Messages: []Message{
			{Role: "user", Content: prompt},
		},
		MaxTokens:   100,
		Temperature: 0.1, // Low temperature for consistent scoring
	})
	if err != nil {
		return 0, err
	}

	// Parse JSON response
	var result struct {
		Score  float64 `json:"score"`
		Reason string  `json:"reason"`
	}

	// Try to extract JSON from response
	response := strings.TrimSpace(resp.Content)
	if err := json.Unmarshal([]byte(response), &result); err != nil {
		// Try to find JSON in response
		start := strings.Index(response, "{")
		end := strings.LastIndex(response, "}")

		if start >= 0 && end > start {
			jsonStr := response[start : end+1]
			if err := json.Unmarshal([]byte(jsonStr), &result); err != nil {
				return 0.5, nil // Default middle score on parse failure
			}
		} else {
			return 0.5, nil
		}
	}

	// Clamp score to valid range
	if result.Score < 0 {
		result.Score = 0
	}

	if result.Score > 1 {
		result.Score = 1
	}

	return result.Score, nil
}

// rerankWithCohere uses Cohere Rerank API
func (s *RerankingService) rerankWithCohere(
	ctx context.Context,
	query string,
	candidates []*RerankCandidate,
) ([]*RerankCandidate, error) {
	if s.config.APIKey == "" {
		return nil, fmt.Errorf("cohere API key not configured")
	}

	// Note: This is a placeholder for Cohere API integration
	// In production, you would use the Cohere SDK or HTTP client
	s.logger.Warn("Cohere reranking not fully implemented, falling back to LLM")

	return s.rerankWithLLM(ctx, query, candidates)
}

// rerankWithCrossEncoder uses a local cross-encoder model
// This is a simplified simulation - in production, use ONNX or similar
func (s *RerankingService) rerankWithCrossEncoder(
	_ context.Context,
	query string,
	candidates []*RerankCandidate,
) ([]*RerankCandidate, error) { //nolint:unparam
	// Simplified cross-encoder simulation using keyword matching
	// In production, replace with actual cross-encoder model (ONNX runtime)
	queryTerms := tokenizeForReranking(query)

	for _, candidate := range candidates {
		content := candidate.Content
		if candidate.Context != "" {
			content = candidate.Context + " " + candidate.Content
		}

		docTerms := tokenizeForReranking(content)

		// Calculate overlap score
		overlap := calculateTermOverlap(queryTerms, docTerms)

		// Combine with original score
		candidate.RerankScore = 0.3*candidate.OrigScore + 0.7*overlap
	}

	// Sort by rerank score
	sort.Slice(candidates, func(i, j int) bool {
		return candidates[i].RerankScore > candidates[j].RerankScore
	})

	return candidates, nil
}

// Helper functions

func truncateForPrompt(text string, maxLen int) string {
	if len(text) <= maxLen {
		return text
	}

	return text[:maxLen] + "..."
}

func tokenizeForReranking(text string) map[string]int {
	text = strings.ToLower(text)
	words := strings.Fields(text)

	freq := make(map[string]int)

	for _, word := range words {
		// Simple cleanup
		word = strings.Trim(word, ".,!?;:\"'()[]{}")
		if len(word) > 2 {
			freq[word]++
		}
	}

	return freq
}

func calculateTermOverlap(query, doc map[string]int) float64 {
	if len(query) == 0 {
		return 0
	}

	matches := 0
	totalWeight := 0

	for term, qFreq := range query {
		if dFreq, ok := doc[term]; ok {
			// Weight by frequency
			matches += minInt(qFreq, dFreq)
		}

		totalWeight += qFreq
	}

	if totalWeight == 0 {
		return 0
	}

	return float64(matches) / float64(totalWeight)
}

func minInt(a, b int) int {
	if a < b {
		return a
	}

	return b
}

// ConvertHybridResultsToCandidates converts hybrid search results to rerank candidates
func ConvertHybridResultsToCandidates(results []*HybridSearchResult) []*RerankCandidate {
	candidates := make([]*RerankCandidate, len(results))
	for i, r := range results {
		candidates[i] = &RerankCandidate{
			ID:        r.ChunkID,
			Content:   r.Content,
			Context:   r.Context,
			Metadata:  r.Metadata,
			OrigScore: r.Score,
		}
	}

	return candidates
}

// ConvertCandidatesToHybridResults converts rerank candidates back to hybrid results
func ConvertCandidatesToHybridResults(candidates []*RerankCandidate) []*HybridSearchResult {
	results := make([]*HybridSearchResult, len(candidates))
	for i, c := range candidates {
		results[i] = &HybridSearchResult{
			ChunkID:  c.ID,
			Content:  c.Content,
			Context:  c.Context,
			Score:    c.RerankScore,
			Metadata: c.Metadata,
		}
	}

	return results
}
