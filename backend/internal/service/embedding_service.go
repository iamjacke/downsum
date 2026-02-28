package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/Jacke/downsum/internal/config"
	"github.com/sashabaranov/go-openai"
	"go.uber.org/zap"
	"google.golang.org/genai"
)

// EmbeddingProvider defines the interface for embedding generation
type EmbeddingProvider interface {
	GenerateEmbedding(ctx context.Context, text string) ([]float32, error)
	GenerateEmbeddings(ctx context.Context, texts []string) ([][]float32, error)
	GetDimensions() int
	GetModel() string
	GetProviderName() string
}

// EmbeddingService handles generating embeddings for text with multi-provider support
type EmbeddingService struct {
	provider     EmbeddingProvider
	config       config.EmbeddingConfig
	cache        *EmbeddingCache
	cacheEnabled bool
	logger       *zap.Logger
	mu           sync.RWMutex
}

// EmbeddingResult contains the embedding and metadata
type EmbeddingResult struct {
	ID         string    `json:"id"`
	Embedding  []float32 `json:"embedding"`
	TokenCount int       `json:"token_count"`
}

// NewEmbeddingService creates a new embedding service with the configured provider.
//
//nolint:gocritic // cfg is a value type by design; ptr would break callers
func NewEmbeddingService(cfg config.EmbeddingConfig, logger *zap.Logger) (*EmbeddingService, error) {
	if cfg.APIKey == "" {
		return nil, fmt.Errorf("embedding API key is required")
	}

	// Set defaults
	if cfg.Provider == "" {
		cfg.Provider = "openai"
	}

	if cfg.BatchSize <= 0 {
		cfg.BatchSize = 100
	}

	var provider EmbeddingProvider

	var err error

	switch strings.ToLower(cfg.Provider) {
	case "openai":
		provider, err = NewOpenAIEmbeddingProvider(cfg, logger)
	case "gemini", "google":
		provider, err = NewGeminiEmbeddingProvider(cfg, logger)
	case "voyage":
		provider, err = NewVoyageEmbeddingProvider(cfg, logger)
	default:
		return nil, fmt.Errorf("unsupported embedding provider: %s (supported: openai, gemini, voyage)", cfg.Provider)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to create %s embedding provider: %w", cfg.Provider, err)
	}

	// Initialize cache if enabled (default: enabled)
	cacheEnabled := cfg.Cache.Enabled || cfg.Cache.MaxSize > 0 || cfg.Cache.TTL > 0
	// If no cache config provided, use defaults
	if cfg.Cache.MaxSize == 0 && cfg.Cache.TTL == 0 {
		cacheEnabled = true
	}

	var cache *EmbeddingCache

	if cacheEnabled {
		cacheSize := cfg.Cache.MaxSize
		if cacheSize <= 0 {
			cacheSize = 10000 // Default: 10k embeddings
		}

		cacheTTL := cfg.Cache.TTL
		if cacheTTL <= 0 {
			cacheTTL = 24 * time.Hour // Default: 24 hours
		}

		cache = NewEmbeddingCache(cacheSize, cacheTTL, logger)
		logger.Info("embedding cache enabled",
			zap.Int("max_size", cacheSize),
			zap.Duration("ttl", cacheTTL),
		)
	}

	logger.Info("embedding service initialized",
		zap.String("provider", cfg.Provider),
		zap.String("model", provider.GetModel()),
		zap.Int("dimensions", provider.GetDimensions()),
		zap.Bool("cache_enabled", cacheEnabled),
	)

	return &EmbeddingService{
		provider:     provider,
		config:       cfg,
		cache:        cache,
		cacheEnabled: cacheEnabled,
		logger:       logger,
	}, nil
}

// GenerateEmbedding generates an embedding for a single text
func (s *EmbeddingService) GenerateEmbedding(ctx context.Context, text string) ([]float32, error) {
	if text == "" {
		return nil, fmt.Errorf("text cannot be empty")
	}

	// Check cache first
	if s.cacheEnabled && s.cache != nil {
		if cached, ok := s.cache.Get(text); ok {
			s.logger.Debug("embedding cache hit", zap.Int("text_len", len(text)))
			return cached, nil
		}
	}

	// Generate embedding
	embedding, err := s.provider.GenerateEmbedding(ctx, text)
	if err != nil {
		return nil, err
	}

	// Cache the result
	if s.cacheEnabled && s.cache != nil {
		s.cache.Set(text, embedding)
	}

	return embedding, nil
}

// GenerateEmbeddings generates embeddings for multiple texts in batch
func (s *EmbeddingService) GenerateEmbeddings(ctx context.Context, texts []string) ([][]float32, error) {
	if len(texts) == 0 {
		return [][]float32{}, nil
	}

	// Check cache if enabled
	if s.cacheEnabled && s.cache != nil {
		embeddings, missingIndices := s.cache.GetMulti(texts)

		if len(missingIndices) == 0 {
			s.logger.Debug("all embeddings from cache", zap.Int("count", len(texts)))
			return embeddings, nil
		}

		s.logger.Debug("partial cache hit",
			zap.Int("total", len(texts)),
			zap.Int("cached", len(texts)-len(missingIndices)),
			zap.Int("missing", len(missingIndices)),
		)

		// Extract missing texts
		missingTexts := make([]string, len(missingIndices))
		for i, idx := range missingIndices {
			missingTexts[i] = texts[idx]
		}

		// Generate missing embeddings
		newEmbeddings, err := s.provider.GenerateEmbeddings(ctx, missingTexts)
		if err != nil {
			return nil, err
		}

		// Fill in missing embeddings
		for i, idx := range missingIndices {
			embeddings[idx] = newEmbeddings[i]
		}

		// Cache new embeddings
		s.cache.SetMulti(missingTexts, newEmbeddings)

		return embeddings, nil
	}

	return s.provider.GenerateEmbeddings(ctx, texts)
}

// CacheStats returns cache statistics (hits, misses, size, hitRate)
func (s *EmbeddingService) CacheStats() (hits, misses int64, size int, hitRate float64) {
	if s.cache == nil {
		return 0, 0, 0, 0
	}

	return s.cache.Stats()
}

// ClearCache clears the embedding cache
func (s *EmbeddingService) ClearCache() {
	if s.cache != nil {
		s.cache.Clear()
	}
}

// SetProvider replaces the underlying embedding provider at runtime.
// This is used to swap in a cached provider (e.g. Redis-backed) after initial
// construction without reconstructing the full service.
func (s *EmbeddingService) SetProvider(p EmbeddingProvider) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.provider = p
}

// Close closes the embedding service and its cache
func (s *EmbeddingService) Close() {
	if s.cache != nil {
		s.cache.Close()
	}
}

// GetDimensions returns the embedding dimensions for the current model
func (s *EmbeddingService) GetDimensions() int {
	return s.provider.GetDimensions()
}

// GetModel returns the current embedding model name
func (s *EmbeddingService) GetModel() string {
	return s.provider.GetModel()
}

// GetProviderName returns the name of the current provider
func (s *EmbeddingService) GetProviderName() string {
	return s.provider.GetProviderName()
}

// ============================================================================
// OpenAI Embedding Provider
// ============================================================================

// OpenAIEmbeddingProvider implements EmbeddingProvider for OpenAI
type OpenAIEmbeddingProvider struct {
	client     *openai.Client
	model      string
	dimensions int
	batchSize  int
	logger     *zap.Logger
}

// NewOpenAIEmbeddingProvider creates a new OpenAI embedding provider.
//
//nolint:gocritic // cfg is a value type by design
func NewOpenAIEmbeddingProvider(cfg config.EmbeddingConfig, logger *zap.Logger) (*OpenAIEmbeddingProvider, error) {
	// Set defaults for OpenAI
	if cfg.Model == "" {
		cfg.Model = "text-embedding-3-small"
	}

	if cfg.Dimensions <= 0 {
		cfg.Dimensions = 1536
	}

	clientConfig := openai.DefaultConfig(cfg.APIKey)
	if cfg.BaseURL != "" {
		clientConfig.BaseURL = cfg.BaseURL
	}

	return &OpenAIEmbeddingProvider{
		client:     openai.NewClientWithConfig(clientConfig),
		model:      cfg.Model,
		dimensions: cfg.Dimensions,
		batchSize:  cfg.BatchSize,
		logger:     logger,
	}, nil
}

// GenerateEmbedding generates a single embedding for the given text.
func (p *OpenAIEmbeddingProvider) GenerateEmbedding(ctx context.Context, text string) ([]float32, error) {
	embeddings, err := p.GenerateEmbeddings(ctx, []string{text})
	if err != nil {
		return nil, err
	}

	if len(embeddings) == 0 {
		return nil, fmt.Errorf("no embeddings returned")
	}

	return embeddings[0], nil
}

// GenerateEmbeddings generates embeddings for a batch of texts.
func (p *OpenAIEmbeddingProvider) GenerateEmbeddings(ctx context.Context, texts []string) ([][]float32, error) {
	if len(texts) == 0 {
		return [][]float32{}, nil
	}

	p.logger.Debug("generating OpenAI embeddings",
		zap.Int("text_count", len(texts)),
		zap.String("model", p.model),
	)

	// Process in batches
	var allEmbeddings [][]float32

	for i := 0; i < len(texts); i += p.batchSize {
		end := i + p.batchSize
		if end > len(texts) {
			end = len(texts)
		}

		batch := texts[i:end]

		embeddings, err := p.processBatch(ctx, batch)
		if err != nil {
			return nil, fmt.Errorf("failed to process batch %d-%d: %w", i, end, err)
		}

		allEmbeddings = append(allEmbeddings, embeddings...)
	}

	return allEmbeddings, nil
}

func (p *OpenAIEmbeddingProvider) processBatch(ctx context.Context, texts []string) ([][]float32, error) {
	req := openai.EmbeddingRequest{
		Model: openai.EmbeddingModel(p.model),
		Input: texts,
	}

	// Add dimensions for models that support it
	if p.dimensions > 0 && isVariableDimensionModel(p.model) {
		req.Dimensions = p.dimensions
	}

	resp, err := p.client.CreateEmbeddings(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("openai embedding API error: %w", err)
	}

	// Extract embeddings in order
	embeddings := make([][]float32, len(texts))
	for _, embedding := range resp.Data {
		if embedding.Index < len(embeddings) {
			embeddings[embedding.Index] = embedding.Embedding
		}
	}

	// Verify all embeddings were received
	for i, emb := range embeddings {
		if len(emb) == 0 {
			return nil, fmt.Errorf("missing embedding for index %d", i)
		}
	}

	return embeddings, nil
}

// GetDimensions returns the embedding vector dimensionality.
func (p *OpenAIEmbeddingProvider) GetDimensions() int {
	return p.dimensions
}

// GetModel returns the model name used by this provider.
func (p *OpenAIEmbeddingProvider) GetModel() string {
	return p.model
}

// GetProviderName returns the provider identifier "openai".
func (p *OpenAIEmbeddingProvider) GetProviderName() string {
	return "openai"
}

// ============================================================================
// Gemini Embedding Provider
// ============================================================================

// GeminiEmbeddingProvider implements EmbeddingProvider for Google Gemini
type GeminiEmbeddingProvider struct {
	client     *genai.Client
	model      string
	dimensions int
	batchSize  int
	logger     *zap.Logger
}

// NewGeminiEmbeddingProvider creates a new Gemini embedding provider.
//
//nolint:gocritic // cfg is a value type by design
func NewGeminiEmbeddingProvider(cfg config.EmbeddingConfig, logger *zap.Logger) (*GeminiEmbeddingProvider, error) {
	// Set defaults for Gemini
	if cfg.Model == "" {
		cfg.Model = "text-embedding-004"
	}

	if cfg.Dimensions <= 0 {
		// Gemini text-embedding-004 outputs 768 dimensions by default
		cfg.Dimensions = 768
	}

	ctx := context.Background()

	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:  cfg.APIKey,
		Backend: genai.BackendGeminiAPI,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create Gemini client: %w", err)
	}

	return &GeminiEmbeddingProvider{
		client:     client,
		model:      cfg.Model,
		dimensions: cfg.Dimensions,
		batchSize:  cfg.BatchSize,
		logger:     logger,
	}, nil
}

// GenerateEmbedding generates a single embedding for the given text.
func (p *GeminiEmbeddingProvider) GenerateEmbedding(ctx context.Context, text string) ([]float32, error) {
	embeddings, err := p.GenerateEmbeddings(ctx, []string{text})
	if err != nil {
		return nil, err
	}

	if len(embeddings) == 0 {
		return nil, fmt.Errorf("no embeddings returned")
	}

	return embeddings[0], nil
}

// GenerateEmbeddings generates embeddings for a batch of texts.
func (p *GeminiEmbeddingProvider) GenerateEmbeddings(ctx context.Context, texts []string) ([][]float32, error) {
	if len(texts) == 0 {
		return [][]float32{}, nil
	}

	p.logger.Debug("generating Gemini embeddings",
		zap.Int("text_count", len(texts)),
		zap.String("model", p.model),
	)

	// Process in batches
	var allEmbeddings [][]float32

	for i := 0; i < len(texts); i += p.batchSize {
		end := i + p.batchSize
		if end > len(texts) {
			end = len(texts)
		}

		batch := texts[i:end]

		embeddings, err := p.processBatch(ctx, batch)
		if err != nil {
			return nil, fmt.Errorf("failed to process batch %d-%d: %w", i, end, err)
		}

		allEmbeddings = append(allEmbeddings, embeddings...)
	}

	return allEmbeddings, nil
}

func (p *GeminiEmbeddingProvider) processBatch(ctx context.Context, texts []string) ([][]float32, error) {
	embeddings := make([][]float32, len(texts))

	// Gemini API processes one text at a time (no batch endpoint)
	// We process sequentially but could parallelize with goroutines
	for i, text := range texts {
		result, err := p.client.Models.EmbedContent(
			ctx,
			p.model,
			genai.Text(text),
			nil,
		)
		if err != nil {
			return nil, fmt.Errorf("gemini embedding API error for text %d: %w", i, err)
		}

		if len(result.Embeddings) == 0 || result.Embeddings[0] == nil || len(result.Embeddings[0].Values) == 0 {
			return nil, fmt.Errorf("empty embedding returned for text %d", i)
		}

		embeddings[i] = result.Embeddings[0].Values
	}

	return embeddings, nil
}

// GetDimensions returns the embedding vector dimensionality.
func (p *GeminiEmbeddingProvider) GetDimensions() int {
	return p.dimensions
}

// GetModel returns the model name used by this provider.
func (p *GeminiEmbeddingProvider) GetModel() string {
	return p.model
}

// GetProviderName returns the provider identifier "gemini".
func (p *GeminiEmbeddingProvider) GetProviderName() string {
	return "gemini"
}

// ============================================================================
// Voyage AI Embedding Provider
// ============================================================================

const voyageEmbeddingURL = "https://api.voyageai.com/v1/embeddings"

// VoyageEmbeddingProvider implements EmbeddingProvider for Voyage AI.
// It uses the Voyage AI HTTP API directly (no external SDK required).
type VoyageEmbeddingProvider struct {
	apiKey     string
	model      string
	dimensions int
	batchSize  int
	httpClient *http.Client
	logger     *zap.Logger
}

// NewVoyageEmbeddingProvider creates a new Voyage AI embedding provider.
func NewVoyageEmbeddingProvider(cfg config.EmbeddingConfig, logger *zap.Logger) (*VoyageEmbeddingProvider, error) { //nolint:gocritic
	if cfg.APIKey == "" {
		return nil, fmt.Errorf("voyage API key is required")
	}

	if cfg.Model == "" {
		cfg.Model = "voyage-3"
	}
	// Voyage-3 outputs 1024 dimensions by default.
	dimensions := cfg.Dimensions
	if dimensions <= 0 {
		dimensions = 1024
	}

	batchSize := cfg.BatchSize
	if batchSize <= 0 {
		batchSize = 128
	}

	return &VoyageEmbeddingProvider{
		apiKey:     cfg.APIKey,
		model:      cfg.Model,
		dimensions: dimensions,
		batchSize:  batchSize,
		httpClient: &http.Client{Timeout: 60 * time.Second},
		logger:     logger,
	}, nil
}

// voyageRequest is the JSON body for the Voyage AI embeddings API.
type voyageRequest struct {
	Input     []string `json:"input"`
	Model     string   `json:"model"`
	InputType string   `json:"input_type,omitempty"`
}

// voyageResponse is the JSON response from the Voyage AI embeddings API.
type voyageResponse struct {
	Object string `json:"object"`
	Data   []struct {
		Object    string    `json:"object"`
		Embedding []float32 `json:"embedding"`
		Index     int       `json:"index"`
	} `json:"data"`
	Model string `json:"model"`
	Usage struct {
		TotalTokens int `json:"total_tokens"`
	} `json:"usage"`
}

// GenerateEmbedding generates a single embedding for the given text.
func (p *VoyageEmbeddingProvider) GenerateEmbedding(ctx context.Context, text string) ([]float32, error) {
	results, err := p.GenerateEmbeddings(ctx, []string{text})
	if err != nil {
		return nil, err
	}

	if len(results) == 0 {
		return nil, fmt.Errorf("voyage returned no embeddings")
	}

	return results[0], nil
}

// GenerateEmbeddings generates embeddings for a batch of texts.
func (p *VoyageEmbeddingProvider) GenerateEmbeddings(ctx context.Context, texts []string) ([][]float32, error) {
	if len(texts) == 0 {
		return [][]float32{}, nil
	}

	p.logger.Debug("generating Voyage AI embeddings",
		zap.Int("text_count", len(texts)),
		zap.String("model", p.model),
	)

	allEmbeddings := make([][]float32, 0, len(texts))

	for i := 0; i < len(texts); i += p.batchSize {
		end := i + p.batchSize
		if end > len(texts) {
			end = len(texts)
		}

		batch := texts[i:end]

		embeddings, err := p.processBatch(ctx, batch)
		if err != nil {
			return nil, fmt.Errorf("voyage batch %d-%d failed: %w", i, end, err)
		}

		allEmbeddings = append(allEmbeddings, embeddings...)
	}

	return allEmbeddings, nil
}

func (p *VoyageEmbeddingProvider) processBatch(ctx context.Context, texts []string) ([][]float32, error) {
	reqBody := voyageRequest{
		Input:     texts,
		Model:     p.model,
		InputType: "document",
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal voyage request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, voyageEmbeddingURL, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create voyage HTTP request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+p.apiKey)

	resp, err := p.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("voyage HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		errBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("voyage API error %d: %s", resp.StatusCode, string(errBody))
	}

	var voyageResp voyageResponse
	if err := json.NewDecoder(resp.Body).Decode(&voyageResp); err != nil {
		return nil, fmt.Errorf("failed to decode voyage response: %w", err)
	}

	embeddings := make([][]float32, len(texts))
	for _, item := range voyageResp.Data {
		if item.Index < len(embeddings) {
			embeddings[item.Index] = item.Embedding
		}
	}

	for i, emb := range embeddings {
		if len(emb) == 0 {
			return nil, fmt.Errorf("missing voyage embedding for index %d", i)
		}
	}

	return embeddings, nil
}

// GetDimensions returns the embedding vector dimensionality.
func (p *VoyageEmbeddingProvider) GetDimensions() int { return p.dimensions }

// GetModel returns the model name used by this provider.
func (p *VoyageEmbeddingProvider) GetModel() string { return p.model }

// GetProviderName returns the provider identifier "voyage".
func (p *VoyageEmbeddingProvider) GetProviderName() string { return "voyage" }

// ============================================================================
// Utility Functions
// ============================================================================

// isVariableDimensionModel checks if the model supports variable dimensions
func isVariableDimensionModel(model string) bool {
	// OpenAI text-embedding-3-* models support variable dimensions
	return model == "text-embedding-3-small" || model == "text-embedding-3-large"
}

// CosineSimilarity calculates cosine similarity between two embeddings
func CosineSimilarity(a, b []float32) float32 {
	if len(a) != len(b) {
		return 0
	}

	var dotProduct, normA, normB float32
	for i := range a {
		dotProduct += a[i] * b[i]
		normA += a[i] * a[i]
		normB += b[i] * b[i]
	}

	if normA == 0 || normB == 0 {
		return 0
	}

	return dotProduct / (sqrt32(normA) * sqrt32(normB))
}

// sqrt32 calculates square root for float32
func sqrt32(x float32) float32 {
	return float32(math.Sqrt(float64(x)))
}
