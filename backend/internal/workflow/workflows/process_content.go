// Package workflows contains workflow definitions using go-workflows.
// Workflows orchestrate activities to process content from various sources.
package workflows

import (
	"fmt"
	"time"

	"github.com/Jacke/downsum/internal/workflow/activities"
	"github.com/Jacke/downsum/internal/workflow/source"
	"github.com/cschleiden/go-workflows/workflow"
)

// ProcessContentInput is the input for the ProcessContent workflow.
type ProcessContentInput struct {
	// Source configuration
	SourceType source.SourceType `json:"source_type"`
	Input      string            `json:"input"`
	Language   string            `json:"language,omitempty"`

	// Notebook to add this content to
	NotebookID string `json:"notebook_id"`

	// Processing options
	SkipEmbedding bool `json:"skip_embedding,omitempty"`
	SkipSummary   bool `json:"skip_summary,omitempty"`
	ForceRefresh  bool `json:"force_refresh,omitempty"`

	// Chunking options
	ChunkStrategy string `json:"chunk_strategy,omitempty"` // semantic, sliding_window, sentence
	ChunkSize     int    `json:"chunk_size,omitempty"`
	ChunkOverlap  int    `json:"chunk_overlap,omitempty"`

	// Summary options
	SummaryStyle     string   `json:"summary_style,omitempty"`     // brief, detailed, technical
	SummaryProviders []string `json:"summary_providers,omitempty"` // fallback chain
	SummaryModel     string   `json:"summary_model,omitempty"`
}

// ProcessContentOutput is the output of the ProcessContent workflow.
type ProcessContentOutput struct {
	// Content identification
	ContentID  string            `json:"content_id"`
	NotebookID string            `json:"notebook_id"`
	SourceType source.SourceType `json:"source_type"`
	Title      string            `json:"title"`

	// Processing results
	Status       string `json:"status"` // completed, failed, partial
	ErrorMessage string `json:"error_message,omitempty"`

	// Metrics
	CharCount      int       `json:"char_count"`
	WordCount      int       `json:"word_count"`
	ChunkCount     int       `json:"chunk_count"`
	EmbeddingCount int       `json:"embedding_count"`
	TokensUsed     int       `json:"tokens_used"`
	Cost           float64   `json:"cost"`
	ProcessedAt    time.Time `json:"processed_at"`

	// Summary (if generated)
	SummaryID string `json:"summary_id,omitempty"`
	Summary   string `json:"summary,omitempty"`
}

// ProcessContent is the main workflow for processing any content source.
// It handles: fetch → extract → chunk → embed → summarize
func ProcessContent(ctx workflow.Context, input ProcessContentInput) (*ProcessContentOutput, error) {
	logger := workflow.Logger(ctx)
	logger.Info("starting content processing workflow",
		"source_type", input.SourceType,
		"input", input.Input,
		"notebook_id", input.NotebookID,
	)

	output := &ProcessContentOutput{
		NotebookID: input.NotebookID,
		SourceType: input.SourceType,
		Status:     "processing",
	}

	// Activity options with retry policy
	activityOpts := workflow.ActivityOptions{
		RetryOptions: workflow.RetryOptions{
			MaxAttempts:        3,
			FirstRetryInterval: time.Second,
			MaxRetryInterval:   time.Minute,
			BackoffCoefficient: 2.0,
		},
	}

	// ============================================================================
	// Step 1: Fetch raw content
	// ============================================================================
	fetchFuture := workflow.ExecuteActivity[*activities.FetchOutput](ctx, activityOpts, activities.FetchContent, activities.FetchInput{
		SourceType: input.SourceType,
		Input:      input.Input,
		Language:   input.Language,
	})
	fetchResult, fetchErr := fetchFuture.Get(ctx)

	if fetchErr != nil {
		// Check if source is available for retry decision
		available, _ := checkSourceAvailability(ctx, input.SourceType, input.Input)
		if !available {
			// Source unavailable - mark as non-retryable
			output.Status = "failed_non_retryable"
			output.ErrorMessage = fmt.Sprintf("source unavailable: %v", fetchErr)
			logger.Error("fetch failed - source unavailable", "error", fetchErr)
			return output, nil // Return output, not error - workflow completed
		}
		// Source available but fetch failed - retryable error
		output.Status = "failed"
		output.ErrorMessage = fmt.Sprintf("fetch failed: %v", fetchErr)
		return output, fetchErr
	}

	output.ContentID = fetchResult.ContentID
	output.Title = fetchResult.Title
	output.CharCount = fetchResult.CharCount

	logger.Info("content fetched",
		"content_id", fetchResult.ContentID,
		"title", fetchResult.Title,
	)

	// ============================================================================
	// Step 2: Chunk content
	// ============================================================================
	chunkFuture := workflow.ExecuteActivity[*activities.ChunkOutput](ctx, activityOpts, activities.ChunkContent, activities.ChunkInput{
		ContentID: fetchResult.ContentID,
		Text:      "", // Will be populated from raw content in activity
		Strategy:  input.ChunkStrategy,
		ChunkSize: input.ChunkSize,
		Overlap:   input.ChunkOverlap,
	})
	chunkResult, chunkErr := chunkFuture.Get(ctx)

	if chunkErr != nil {
		output.Status = "failed"
		output.ErrorMessage = fmt.Sprintf("chunking failed: %v", chunkErr)
		return output, chunkErr
	}

	output.ChunkCount = chunkResult.ChunkCount
	logger.Info("content chunked", "chunk_count", chunkResult.ChunkCount)

	// ============================================================================
	// Step 3: Embed chunks (parallel with summary if not skipped)
	// ============================================================================
	var embedFuture workflow.Future[*activities.EmbedOutput]
	var summaryFuture workflow.Future[*activities.SummarizeOutput]
	var doEmbed, doSummary bool

	if !input.SkipEmbedding {
		doEmbed = true
		// Extract texts from chunks
		texts := make([]string, len(chunkResult.Chunks))
		chunkIDs := make([]string, len(chunkResult.Chunks))
		for i, chunk := range chunkResult.Chunks {
			texts[i] = chunk.Content
			chunkIDs[i] = chunk.ID
		}

		embedFuture = workflow.ExecuteActivity[*activities.EmbedOutput](ctx, activityOpts, activities.EmbedChunks, activities.EmbedInput{
			ContentID:  fetchResult.ContentID,
			NotebookID: input.NotebookID,
			Texts:      texts,
			ChunkIDs:   chunkIDs,
		})
	}

	if !input.SkipSummary {
		doSummary = true
		// Combine chunk texts for summary
		var fullText string
		for _, chunk := range chunkResult.Chunks {
			fullText += chunk.Content + "\n\n"
		}

		summaryFuture = workflow.ExecuteActivity[*activities.SummarizeOutput](ctx, activityOpts, activities.Summarize, activities.SummarizeInput{
			ContentID:  fetchResult.ContentID,
			NotebookID: input.NotebookID,
			Text:       fullText,
			Language:   input.Language,
			Style:      input.SummaryStyle,
			Providers:  input.SummaryProviders,
			Model:      input.SummaryModel,
		})
	}

	// Wait for embedding
	if doEmbed {
		embedResult, embedErr := embedFuture.Get(ctx)
		if embedErr != nil {
			logger.Warn("embedding failed", "error", embedErr)
			// Continue - embedding is not critical
		} else {
			output.EmbeddingCount = embedResult.EmbeddingCount
			logger.Info("content embedded", "embedding_count", embedResult.EmbeddingCount)
		}
	}

	// Wait for summary
	if doSummary {
		summaryResult, summaryErr := summaryFuture.Get(ctx)
		if summaryErr != nil {
			logger.Warn("summary failed", "error", summaryErr)
			// Continue - summary can be retried later
		} else {
			output.SummaryID = summaryResult.SummaryID
			output.Summary = summaryResult.Summary
			output.TokensUsed = summaryResult.TokenCount
			output.Cost = summaryResult.Cost
			logger.Info("summary generated",
				"summary_id", summaryResult.SummaryID,
				"provider", summaryResult.Provider,
			)
		}
	}

	output.Status = "completed"
	output.ProcessedAt = workflow.Now(ctx)

	logger.Info("content processing completed",
		"content_id", output.ContentID,
		"chunk_count", output.ChunkCount,
		"embedding_count", output.EmbeddingCount,
	)

	return output, nil
}

// checkSourceAvailability checks if source is available (for retry decisions).
func checkSourceAvailability(ctx workflow.Context, sourceType source.SourceType, input string) (bool, error) {
	activityOpts := workflow.ActivityOptions{
		RetryOptions: workflow.RetryOptions{
			MaxAttempts: 1, // No retry for availability check
		},
	}

	checkFuture := workflow.ExecuteActivity[*activities.CheckSourceOutput](ctx, activityOpts, activities.CheckSourceAvailability, activities.CheckSourceInput{
		SourceType: sourceType,
		Input:      input,
	})
	result, err := checkFuture.Get(ctx)

	if err != nil {
		return false, err
	}

	return result.Available, nil
}

// ============================================================================
// Convenience workflows for specific source types
// ============================================================================

// ProcessYouTubeVideo is a convenience workflow for YouTube videos.
func ProcessYouTubeVideo(ctx workflow.Context, videoURL, notebookID, language string) (*ProcessContentOutput, error) {
	return ProcessContent(ctx, ProcessContentInput{
		SourceType:       source.SourceTypeYouTube,
		Input:            videoURL,
		NotebookID:       notebookID,
		Language:         language,
		SummaryProviders: []string{"claude", "openai", "openrouter"},
	})
}

// ProcessPDF is a convenience workflow for PDF documents.
func ProcessPDF(ctx workflow.Context, filePath, notebookID string) (*ProcessContentOutput, error) {
	return ProcessContent(ctx, ProcessContentInput{
		SourceType:       source.SourceTypePDF,
		Input:            filePath,
		NotebookID:       notebookID,
		ChunkStrategy:    "semantic",
		SummaryProviders: []string{"claude", "openai"},
	})
}

// ProcessURL is a convenience workflow for web URLs.
func ProcessURL(ctx workflow.Context, url, notebookID string) (*ProcessContentOutput, error) {
	return ProcessContent(ctx, ProcessContentInput{
		SourceType:       source.SourceTypeURL,
		Input:            url,
		NotebookID:       notebookID,
		SummaryStyle:     "brief",
		SummaryProviders: []string{"openai", "openrouter"},
	})
}

// ProcessText is a convenience workflow for plain text.
func ProcessText(ctx workflow.Context, filePath, notebookID string) (*ProcessContentOutput, error) {
	return ProcessContent(ctx, ProcessContentInput{
		SourceType:    source.SourceTypeTXT,
		Input:         filePath,
		NotebookID:    notebookID,
		ChunkStrategy: "sliding_window",
		ChunkSize:     1000,
		ChunkOverlap:  100,
	})
}
