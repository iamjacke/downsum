package service

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/Jacke/downsum/internal/model"
	"github.com/Jacke/downsum/internal/repository"
	"go.uber.org/zap"
)

// ContextualEnrichmentConfig holds configuration for contextual enrichment
type ContextualEnrichmentConfig struct {
	Enabled          bool
	Model            string // LLM model to use for context generation
	Provider         string // "openai" or "openrouter"
	MaxContextTokens int    // Max tokens for generated context (50-100 recommended)
	BatchSize        int    // Number of chunks to process in parallel
	MaxRetries       int
	RetryDelay       time.Duration
}

// DefaultContextualEnrichmentConfig returns sensible defaults
func DefaultContextualEnrichmentConfig() ContextualEnrichmentConfig {
	return ContextualEnrichmentConfig{
		Enabled:          true,
		Model:            "gpt-4-turbo",
		Provider:         "openai",
		MaxContextTokens: 100,
		BatchSize:        10,
		MaxRetries:       3,
		RetryDelay:       time.Second,
	}
}

// ContextualEnrichmentService adds context to chunks using LLM
// Based on Anthropic's Contextual Retrieval approach
// Reference: https://www.anthropic.com/news/contextual-retrieval
type ContextualEnrichmentService struct {
	providerFactory *ProviderFactory
	chunkRepo       repository.ChunkRepository
	logger          *zap.Logger
	config          ContextualEnrichmentConfig
}

// NewContextualEnrichmentService creates a new contextual enrichment service
func NewContextualEnrichmentService(
	providerFactory *ProviderFactory,
	chunkRepo repository.ChunkRepository,
	logger *zap.Logger,
	config ContextualEnrichmentConfig,
) *ContextualEnrichmentService {
	return &ContextualEnrichmentService{
		providerFactory: providerFactory,
		chunkRepo:       chunkRepo,
		logger:          logger,
		config:          config,
	}
}

// ContextualEnrichmentPrompt is the prompt template for generating chunk context
// Based on Anthropic's recommended prompt
const ContextualEnrichmentPrompt = `<document>
%s
</document>

Here is the chunk we want to situate within the whole document:
<chunk>
%s
</chunk>

Please give a short succinct context to situate this chunk within the overall document for the purposes of improving search retrieval of the chunk. The context should:
1. Identify what topic/subject this chunk discusses
2. Mention any key entities (people, companies, technologies) referenced
3. Explain how this chunk relates to the document's main theme
4. Include any temporal context (if timestamps are present)

Answer only with the succinct context (50-100 words) and nothing else.`

// EnrichedChunk represents a chunk with added contextual information
type EnrichedChunk struct {
	*model.SubtitleChunk
	Context         string // Generated context
	EnrichedContent string // Context + Original content
}

// EnrichChunks adds contextual information to each chunk
func (s *ContextualEnrichmentService) EnrichChunks(
	ctx context.Context,
	chunks []*model.SubtitleChunk,
	fullDocument string,
) ([]*EnrichedChunk, error) {
	if !s.config.Enabled {
		s.logger.Info("contextual enrichment disabled, returning original chunks")
		return s.wrapChunksWithoutContext(chunks), nil
	}

	if len(chunks) == 0 {
		return []*EnrichedChunk{}, nil
	}

	s.logger.Info("starting contextual enrichment",
		zap.Int("chunk_count", len(chunks)),
		zap.String("model", s.config.Model),
	)

	startTime := time.Now()

	// Get AI provider
	provider, err := s.providerFactory.GetProvider(s.config.Provider)
	if err != nil {
		s.logger.Warn("failed to get AI provider, skipping enrichment", zap.Error(err))
		return s.wrapChunksWithoutContext(chunks), nil
	}

	// Process chunks in batches
	enrichedChunks := make([]*EnrichedChunk, len(chunks))

	var wg sync.WaitGroup

	var mu sync.Mutex

	semaphore := make(chan struct{}, s.config.BatchSize)
	errors := make([]error, len(chunks))

	for i, chunk := range chunks {
		wg.Add(1)

		go func(idx int, c *model.SubtitleChunk) {
			defer wg.Done()

			semaphore <- struct{}{}

			defer func() { <-semaphore }()

			enriched, err := s.enrichSingleChunk(ctx, provider, c, fullDocument)

			mu.Lock()
			if err != nil {
				errors[idx] = err
				// On error, use original chunk without context
				enrichedChunks[idx] = &EnrichedChunk{
					SubtitleChunk:   c,
					Context:         "",
					EnrichedContent: c.Content,
				}
			} else {
				enrichedChunks[idx] = enriched
			}
			mu.Unlock()
		}(i, chunk)
	}

	wg.Wait()

	// Log any errors
	errorCount := 0

	for _, err := range errors {
		if err != nil {
			errorCount++
		}
	}

	s.logger.Info("contextual enrichment completed",
		zap.Int("total_chunks", len(chunks)),
		zap.Int("errors", errorCount),
		zap.Duration("duration", time.Since(startTime)),
	)

	return enrichedChunks, nil
}

// enrichSingleChunk generates context for a single chunk
func (s *ContextualEnrichmentService) enrichSingleChunk(
	ctx context.Context,
	provider AIProvider,
	chunk *model.SubtitleChunk,
	fullDocument string,
) (*EnrichedChunk, error) {
	// Truncate document if too long (keep first and last parts for context)
	truncatedDoc := s.truncateDocument(fullDocument, 8000)

	prompt := fmt.Sprintf(ContextualEnrichmentPrompt, truncatedDoc, chunk.Content)

	var generatedContext string

	var lastErr error

	// Retry logic
	for attempt := 0; attempt <= s.config.MaxRetries; attempt++ {
		if attempt > 0 {
			time.Sleep(s.config.RetryDelay * time.Duration(attempt))
		}

		resp, err := provider.GenerateCompletion(ctx, &CompletionRequest{ //nolint:wsl_v5
			Messages: []Message{
				{Role: "user", Content: prompt},
			},
			MaxTokens:   s.config.MaxContextTokens,
			Temperature: 0.3, // Low temperature for consistent, factual output
		})
		if err == nil {
			generatedContext = resp.Content
			break
		}

		lastErr = err
		s.logger.Warn("context generation attempt failed",
			zap.Int("attempt", attempt+1),
			zap.String("chunk_id", chunk.ID),
			zap.Error(err),
		)
	}

	if generatedContext == "" && lastErr != nil {
		return nil, fmt.Errorf("failed to generate context after %d attempts: %w", s.config.MaxRetries+1, lastErr)
	}

	// Clean up generated context
	generatedContext = strings.TrimSpace(generatedContext)

	// Create enriched content: context + separator + original
	enrichedContent := fmt.Sprintf("%s\n\n---\n\n%s", generatedContext, chunk.Content)

	return &EnrichedChunk{
		SubtitleChunk:   chunk,
		Context:         generatedContext,
		EnrichedContent: enrichedContent,
	}, nil
}

// EnrichAndStoreChunks enriches chunks and updates them in the database
func (s *ContextualEnrichmentService) EnrichAndStoreChunks(
	ctx context.Context,
	subtitleID int64,
	fullDocument string,
) error {
	// Get existing chunks
	chunks, err := s.chunkRepo.GetBySubtitle(ctx, subtitleID)
	if err != nil {
		return fmt.Errorf("failed to get chunks: %w", err)
	}

	if len(chunks) == 0 {
		s.logger.Warn("no chunks found for subtitle", zap.Int64("subtitle_id", subtitleID))
		return nil
	}

	// Enrich chunks
	enrichedChunks, err := s.EnrichChunks(ctx, chunks, fullDocument)
	if err != nil {
		return fmt.Errorf("failed to enrich chunks: %w", err)
	}

	// Update chunks in database with context
	for _, enriched := range enrichedChunks {
		if enriched.Context != "" {
			// Store context in ChunkSummary field (repurposed for context)
			if err := s.chunkRepo.UpdateChunkSummary(ctx, enriched.ID, enriched.Context); err != nil {
				s.logger.Warn("failed to update chunk context",
					zap.String("chunk_id", enriched.ID),
					zap.Error(err),
				)
			}
		}
	}

	return nil
}

// GetEnrichedContent returns the enriched content for a chunk
// If context exists in ChunkSummary, prepends it to content
func (s *ContextualEnrichmentService) GetEnrichedContent(chunk *model.SubtitleChunk) string {
	if chunk.ChunkSummary != "" {
		return fmt.Sprintf("%s\n\n---\n\n%s", chunk.ChunkSummary, chunk.Content)
	}

	return chunk.Content //nolint:wsl_v5
}

// Helper methods

func (s *ContextualEnrichmentService) wrapChunksWithoutContext(chunks []*model.SubtitleChunk) []*EnrichedChunk {
	enriched := make([]*EnrichedChunk, len(chunks))
	for i, chunk := range chunks {
		enriched[i] = &EnrichedChunk{
			SubtitleChunk:   chunk,
			Context:         "",
			EnrichedContent: chunk.Content,
		}
	}

	return enriched
}

func (s *ContextualEnrichmentService) truncateDocument(doc string, maxTokens int) string {
	// Simple truncation strategy: keep beginning and end
	words := strings.Fields(doc)

	// Estimate ~0.75 tokens per word
	maxWords := int(float64(maxTokens) * 1.33)

	if len(words) <= maxWords {
		return doc
	}

	// Keep first 2/3 and last 1/3
	firstPart := maxWords * 2 / 3
	lastPart := maxWords - firstPart

	beginning := strings.Join(words[:firstPart], " ")
	ending := strings.Join(words[len(words)-lastPart:], " ")

	return beginning + "\n\n[... content truncated for context generation ...]\n\n" + ending
}

// BatchEnrichmentResult holds the result of batch enrichment
type BatchEnrichmentResult struct {
	SubtitleID      int64
	TotalChunks     int
	EnrichedCount   int
	FailedCount     int
	ProcessingTime  time.Duration
	AverageTokens   int
	Errors          []string
}

// EnrichSubtitleChunks is a convenience method that processes all chunks for a subtitle
func (s *ContextualEnrichmentService) EnrichSubtitleChunks(
	ctx context.Context,
	subtitleID int64,
	fullDocument string,
) (*BatchEnrichmentResult, error) {
	startTime := time.Now()
	result := &BatchEnrichmentResult{
		SubtitleID: subtitleID,
	}

	// Get chunks
	chunks, err := s.chunkRepo.GetBySubtitle(ctx, subtitleID)
	if err != nil {
		return nil, fmt.Errorf("failed to get chunks: %w", err)
	}

	result.TotalChunks = len(chunks)

	if len(chunks) == 0 {
		result.ProcessingTime = time.Since(startTime)
		return result, nil
	}

	// Enrich
	enrichedChunks, err := s.EnrichChunks(ctx, chunks, fullDocument)
	if err != nil {
		return nil, err
	}

	// Update database and collect stats
	var totalContextTokens int

	for _, enriched := range enrichedChunks {
		if enriched.Context != "" {
			result.EnrichedCount++
			totalContextTokens += len(strings.Fields(enriched.Context))

			if err := s.chunkRepo.UpdateChunkSummary(ctx, enriched.ID, enriched.Context); err != nil {
				result.FailedCount++
				result.Errors = append(result.Errors, fmt.Sprintf("chunk %s: %v", enriched.ID, err))
			}
		} else {
			result.FailedCount++
		}
	}

	if result.EnrichedCount > 0 {
		result.AverageTokens = totalContextTokens / result.EnrichedCount
	}

	result.ProcessingTime = time.Since(startTime)

	return result, nil
}
