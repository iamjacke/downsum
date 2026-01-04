package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/Jacke/downsum/internal/config"
	"go.uber.org/zap"
)

// ChunkingStrategy handles splitting and processing of long content
type ChunkingStrategy struct {
	tokenCounter *TokenCounter
	config       config.ChunkingConfig
	logger       *zap.Logger
}

// ChunkResult contains the results of chunking and summarization
type ChunkResult struct {
	Chunks            []string
	ChunkSummaries    []string
	FinalSummary      string
	TotalInputTokens  int
	TotalOutputTokens int
	ChunkCount        int
}

// NewChunkingStrategy creates a new chunking strategy instance
func NewChunkingStrategy(tokenCounter *TokenCounter, cfg config.ChunkingConfig, logger *zap.Logger) *ChunkingStrategy {
	return &ChunkingStrategy{
		tokenCounter: tokenCounter,
		config:       cfg,
		logger:       logger,
	}
}

// NeedsChunking determines if content requires chunking based on token count
func (cs *ChunkingStrategy) NeedsChunking(content string) (bool, int, error) {
	tokenCount, err := cs.tokenCounter.CountTokens(content)
	if err != nil {
		return false, 0, fmt.Errorf("failed to count tokens: %w", err)
	}

	needsChunking := cs.config.Enabled && tokenCount > cs.config.Threshold
	cs.logger.Debug("chunking decision",
		zap.Int("token_count", tokenCount),
		zap.Int("threshold", cs.config.Threshold),
		zap.Bool("needs_chunking", needsChunking),
	)

	return needsChunking, tokenCount, nil
}

// ProcessChunks splits content into chunks and processes them using map-reduce pattern
// chunkSummarizeFn: summarizes individual chunks
// reduceSummarizeFn: combines chunk summaries into final summary
func (cs *ChunkingStrategy) ProcessChunks(
	ctx context.Context,
	content string,
	chunkSummarizeFn func(context.Context, string) (string, int, int, error),
	reduceSummarizeFn func(context.Context, string) (string, int, int, error),
) (*ChunkResult, error) {
	// Split content into chunks
	chunks, err := cs.tokenCounter.SplitIntoChunks(content, cs.config.ChunkSize, cs.config.ChunkOverlap)
	if err != nil {
		return nil, fmt.Errorf("failed to split into chunks: %w", err)
	}

	cs.logger.Info("processing chunks",
		zap.Int("chunk_count", len(chunks)),
		zap.Int("chunk_size", cs.config.ChunkSize),
		zap.Int("overlap", cs.config.ChunkOverlap),
	)

	result := &ChunkResult{
		Chunks:     chunks,
		ChunkCount: len(chunks),
	}

	// If only one chunk, process it directly without reduce step
	if len(chunks) == 1 {
		summary, inputTokens, outputTokens, err := chunkSummarizeFn(ctx, chunks[0])
		if err != nil {
			return nil, fmt.Errorf("failed to summarize single chunk: %w", err)
		}

		result.ChunkSummaries = []string{summary}
		result.FinalSummary = summary
		result.TotalInputTokens = inputTokens
		result.TotalOutputTokens = outputTokens

		cs.logger.Info("processed single chunk",
			zap.Int("input_tokens", inputTokens),
			zap.Int("output_tokens", outputTokens),
		)

		return result, nil
	}

	// Map phase: summarize each chunk
	chunkSummaries := make([]string, len(chunks))
	var totalInputTokens, totalOutputTokens int

	for i, chunk := range chunks {
		cs.logger.Debug("processing chunk",
			zap.Int("chunk_index", i+1),
			zap.Int("total_chunks", len(chunks)),
		)

		summary, inputTokens, outputTokens, err := chunkSummarizeFn(ctx, chunk)
		if err != nil {
			return nil, fmt.Errorf("failed to summarize chunk %d: %w", i+1, err)
		}

		chunkSummaries[i] = summary
		totalInputTokens += inputTokens
		totalOutputTokens += outputTokens

		cs.logger.Debug("chunk processed",
			zap.Int("chunk_index", i+1),
			zap.Int("input_tokens", inputTokens),
			zap.Int("output_tokens", outputTokens),
		)
	}

	result.ChunkSummaries = chunkSummaries

	// Reduce phase: combine chunk summaries
	combinedSummaries := strings.Join(chunkSummaries, "\n\n")

	cs.logger.Info("reducing chunk summaries",
		zap.Int("chunk_summaries_count", len(chunkSummaries)),
	)

	finalSummary, inputTokens, outputTokens, err := reduceSummarizeFn(ctx, combinedSummaries)
	if err != nil {
		return nil, fmt.Errorf("failed to reduce summaries: %w", err)
	}

	result.FinalSummary = finalSummary
	result.TotalInputTokens = totalInputTokens + inputTokens
	result.TotalOutputTokens = totalOutputTokens + outputTokens

	cs.logger.Info("chunking completed",
		zap.Int("total_chunks", len(chunks)),
		zap.Int("total_input_tokens", result.TotalInputTokens),
		zap.Int("total_output_tokens", result.TotalOutputTokens),
	)

	return result, nil
}

// ProcessDirect processes content without chunking (single API call)
func (cs *ChunkingStrategy) ProcessDirect(
	ctx context.Context,
	content string,
	summarizeFn func(context.Context, string) (string, int, int, error),
) (*ChunkResult, error) {
	cs.logger.Info("processing without chunking")

	summary, inputTokens, outputTokens, err := summarizeFn(ctx, content)
	if err != nil {
		return nil, fmt.Errorf("failed to summarize: %w", err)
	}

	result := &ChunkResult{
		Chunks:            []string{content},
		ChunkSummaries:    []string{summary},
		FinalSummary:      summary,
		TotalInputTokens:  inputTokens,
		TotalOutputTokens: outputTokens,
		ChunkCount:        1,
	}

	cs.logger.Info("direct processing completed",
		zap.Int("input_tokens", inputTokens),
		zap.Int("output_tokens", outputTokens),
	)

	return result, nil
}

// GetChunkInfo returns information about how content would be chunked
func (cs *ChunkingStrategy) GetChunkInfo(content string) (*ChunkInfo, error) {
	tokenCount, err := cs.tokenCounter.CountTokens(content)
	if err != nil {
		return nil, fmt.Errorf("failed to count tokens: %w", err)
	}

	chunks, err := cs.tokenCounter.SplitIntoChunks(content, cs.config.ChunkSize, cs.config.ChunkOverlap)
	if err != nil {
		return nil, fmt.Errorf("failed to split into chunks: %w", err)
	}

	chunkTokens := make([]int, len(chunks))
	for i, chunk := range chunks {
		count, err := cs.tokenCounter.CountTokens(chunk)
		if err != nil {
			return nil, fmt.Errorf("failed to count tokens for chunk %d: %w", i, err)
		}
		chunkTokens[i] = count
	}

	return &ChunkInfo{
		TotalTokens:     tokenCount,
		ChunkCount:      len(chunks),
		ChunkTokens:     chunkTokens,
		NeedsChunking:   tokenCount > cs.config.Threshold,
		ChunkSize:       cs.config.ChunkSize,
		ChunkOverlap:    cs.config.ChunkOverlap,
		Threshold:       cs.config.Threshold,
		EstimatedAPICalls: cs.estimateAPICalls(len(chunks)),
	}, nil
}

// ChunkInfo provides information about chunking without processing
type ChunkInfo struct {
	TotalTokens       int   `json:"total_tokens"`
	ChunkCount        int   `json:"chunk_count"`
	ChunkTokens       []int `json:"chunk_tokens"`
	NeedsChunking     bool  `json:"needs_chunking"`
	ChunkSize         int   `json:"chunk_size"`
	ChunkOverlap      int   `json:"chunk_overlap"`
	Threshold         int   `json:"threshold"`
	EstimatedAPICalls int   `json:"estimated_api_calls"`
}

// estimateAPICalls calculates expected number of API calls
// For no chunking: 1 call
// For chunking: N chunks + 1 reduce call
func (cs *ChunkingStrategy) estimateAPICalls(chunkCount int) int {
	if chunkCount <= 1 {
		return 1
	}
	return chunkCount + 1 // N chunk calls + 1 reduce call
}
