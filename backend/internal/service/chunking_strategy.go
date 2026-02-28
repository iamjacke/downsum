package service

import (
	"context"
	"fmt"
	"strings"
	"sync"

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
	return cs.NeedsChunkingWithThreshold(content, 0)
}

// NeedsChunkingWithThreshold determines if content requires chunking using a custom threshold.
// If threshold <= 0, the configured threshold is used.
func (cs *ChunkingStrategy) NeedsChunkingWithThreshold(content string, threshold int) (bool, int, error) {
	tokenCount, err := cs.tokenCounter.CountTokens(content)
	if err != nil {
		return false, 0, fmt.Errorf("failed to count tokens: %w", err)
	}

	if threshold <= 0 {
		threshold = cs.config.Threshold
	}

	needsChunking := cs.config.Enabled && tokenCount > threshold
	cs.logger.Debug("chunking decision",
		zap.Int("token_count", tokenCount),
		zap.Int("threshold", threshold),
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
	chunkSize int,
	chunkOverlap int,
	chunkSummarizeFn func(context.Context, string) (string, int, int, error),
	reduceSummarizeFn func(context.Context, string) (string, int, int, error),
) (*ChunkResult, error) {
	if chunkSize <= 0 {
		chunkSize = cs.config.ChunkSize
	}

	if chunkOverlap < 0 { //nolint:wsl_v5
		chunkOverlap = cs.config.ChunkOverlap
	}

	if chunkOverlap >= chunkSize && chunkSize > 0 { //nolint:wsl_v5
		chunkOverlap = chunkSize / 2
	}

	// Split content into chunks
	chunks, err := cs.tokenCounter.SplitIntoChunks(content, chunkSize, chunkOverlap)
	if err != nil {
		return nil, fmt.Errorf("failed to split into chunks: %w", err)
	}

	cs.logger.Info("processing chunks",
		zap.Int("chunk_count", len(chunks)),
		zap.Int("chunk_size", chunkSize),
		zap.Int("overlap", chunkOverlap),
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

	concurrency := cs.config.MaxConcurrency
	if concurrency <= 0 {
		concurrency = 1
	}

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	var (
		wg    sync.WaitGroup
		mu    sync.Mutex
		errCh = make(chan error, 1)
		sem   = make(chan struct{}, concurrency)
	)

	for i, chunk := range chunks {
		i := i
		chunk := chunk

		wg.Add(1)

		sem <- struct{}{}

		go func() {
			defer wg.Done()
			defer func() { <-sem }()

			if ctx.Err() != nil {
				return
			}

			cs.logger.Debug("processing chunk",
				zap.Int("chunk_index", i+1),
				zap.Int("total_chunks", len(chunks)),
			)

			summary, inputTokens, outputTokens, err := chunkSummarizeFn(ctx, chunk)
			if err != nil {
				select {
				case errCh <- fmt.Errorf("failed to summarize chunk %d: %w", i+1, err):
				default:
				}

				cancel()

				return
			}

			chunkSummaries[i] = summary

			mu.Lock()
			totalInputTokens += inputTokens
			totalOutputTokens += outputTokens
			mu.Unlock()

			cs.logger.Debug("chunk processed",
				zap.Int("chunk_index", i+1),
				zap.Int("input_tokens", inputTokens),
				zap.Int("output_tokens", outputTokens),
			)
		}()
	}

	wg.Wait()

	select {
	case err := <-errCh:
		return nil, err
	default:
	}

	result.ChunkSummaries = chunkSummaries

	// Reduce phase: combine chunk summaries (with multi-pass reduce if needed)
	cs.logger.Info("reducing chunk summaries",
		zap.Int("chunk_summaries_count", len(chunkSummaries)),
	)

	finalSummary, inputTokens, outputTokens, err := cs.reduceSummaries(ctx, chunkSummaries, chunkSize, reduceSummarizeFn)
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

// ProcessChunksRefine processes content using a refine chain pattern.
// Unlike map-reduce (ProcessChunks), this processes chunks sequentially:
// each chunk's summary is passed as context to the next, preserving narrative flow.
// The final output is the summary from the last chunk — no separate reduce step.
//
// refineFn receives the current chunk and the previous summary (empty for first chunk)
// and returns the refined summary incorporating both.
func (cs *ChunkingStrategy) ProcessChunksRefine(
	ctx context.Context,
	content string,
	chunkSize int,
	chunkOverlap int,
	refineFn func(ctx context.Context, chunk string, previousSummary string) (string, int, int, error),
) (*ChunkResult, error) {
	if chunkSize <= 0 {
		chunkSize = cs.config.ChunkSize
	}

	if chunkOverlap < 0 {
		chunkOverlap = cs.config.ChunkOverlap
	}

	if chunkOverlap >= chunkSize && chunkSize > 0 {
		chunkOverlap = chunkSize / 2
	}

	chunks, err := cs.tokenCounter.SplitIntoChunks(content, chunkSize, chunkOverlap)
	if err != nil {
		return nil, fmt.Errorf("failed to split into chunks: %w", err)
	}

	cs.logger.Info("processing chunks with refine chain",
		zap.Int("chunk_count", len(chunks)),
		zap.Int("chunk_size", chunkSize),
		zap.Int("overlap", chunkOverlap),
	)

	result := &ChunkResult{
		Chunks:         chunks,
		ChunkCount:     len(chunks),
		ChunkSummaries: make([]string, len(chunks)),
	}

	var previousSummary string

	for i, chunk := range chunks {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}

		cs.logger.Debug("refine chain: processing chunk",
			zap.Int("chunk_index", i+1),
			zap.Int("total_chunks", len(chunks)),
			zap.Int("previous_summary_len", len(previousSummary)),
		)

		summary, inputTokens, outputTokens, err := refineFn(ctx, chunk, previousSummary)
		if err != nil {
			return nil, fmt.Errorf("failed to refine chunk %d: %w", i+1, err)
		}

		result.ChunkSummaries[i] = summary
		result.TotalInputTokens += inputTokens
		result.TotalOutputTokens += outputTokens
		previousSummary = summary
	}

	result.FinalSummary = previousSummary

	cs.logger.Info("refine chain completed",
		zap.Int("total_chunks", len(chunks)),
		zap.Int("total_input_tokens", result.TotalInputTokens),
		zap.Int("total_output_tokens", result.TotalOutputTokens),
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
		TotalTokens:       tokenCount,
		ChunkCount:        len(chunks),
		ChunkTokens:       chunkTokens,
		NeedsChunking:     tokenCount > cs.config.Threshold,
		ChunkSize:         cs.config.ChunkSize,
		ChunkOverlap:      cs.config.ChunkOverlap,
		Threshold:         cs.config.Threshold,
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

	return chunkCount + 1 //nolint:wsl_v5 // N chunk calls + 1 reduce call
}

func (cs *ChunkingStrategy) reduceSummaries(
	ctx context.Context,
	summaries []string,
	maxTokens int,
	reduceSummarizeFn func(context.Context, string) (string, int, int, error),
) (string, int, int, error) {
	if len(summaries) == 0 {
		return "", 0, 0, fmt.Errorf("no summaries to reduce")
	}

	if maxTokens <= 0 { //nolint:wsl_v5
		maxTokens = cs.config.ChunkSize
	}

	if maxTokens <= 0 { //nolint:wsl_v5
		maxTokens = cs.config.Threshold
	}

	if maxTokens <= 0 {
		maxTokens = 1000
	}

	totalInputTokens := 0
	totalOutputTokens := 0
	current := summaries

	for len(current) > 1 {
		groups, err := cs.groupSummariesByTokens(current, maxTokens)
		if err != nil {
			return "", totalInputTokens, totalOutputTokens, err
		}

		next := make([]string, len(groups))
		for i, group := range groups {
			combinedSummaries := strings.Join(group, "\n\n")

			summary, inputTokens, outputTokens, err := reduceSummarizeFn(ctx, combinedSummaries)
			if err != nil {
				return "", totalInputTokens, totalOutputTokens, err
			}

			next[i] = summary
			totalInputTokens += inputTokens
			totalOutputTokens += outputTokens
		}

		current = next
	}

	return current[0], totalInputTokens, totalOutputTokens, nil
}

func (cs *ChunkingStrategy) groupSummariesByTokens(summaries []string, maxTokens int) ([][]string, error) {
	groups := make([][]string, 0)
	current := make([]string, 0)
	currentTokens := 0

	for _, summary := range summaries {
		summaryTokens, err := cs.tokenCounter.CountTokens(summary)
		if err != nil {
			return nil, fmt.Errorf("failed to count tokens for summary: %w", err)
		}

		if len(current) == 0 {
			current = append(current, summary)
			currentTokens = summaryTokens

			continue
		}

		if currentTokens+summaryTokens > maxTokens {
			groups = append(groups, current)
			current = []string{summary}
			currentTokens = summaryTokens

			continue
		}

		current = append(current, summary)
		currentTokens += summaryTokens
	}

	if len(current) > 0 {
		groups = append(groups, current)
	}

	return groups, nil
}
