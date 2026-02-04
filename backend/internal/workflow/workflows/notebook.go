package workflows

import (
	"time"

	"github.com/Jacke/downsum/internal/workflow/source"
	"github.com/cschleiden/go-workflows/workflow"
)

// NotebookSource represents a content source within a notebook.
type NotebookSource struct {
	ID          string            `json:"id"`
	SourceType  source.SourceType `json:"source_type"`
	Input       string            `json:"input"` // URL, file path, etc.
	Title       string            `json:"title"`
	Status      string            `json:"status"` // pending, processing, completed, failed
	ContentID   string            `json:"content_id,omitempty"`
	AddedAt     time.Time         `json:"added_at"`
	ProcessedAt *time.Time        `json:"processed_at,omitempty"`
	Error       string            `json:"error,omitempty"`
}

// Notebook represents a collection of content sources.
type Notebook struct {
	ID          string           `json:"id"`
	Name        string           `json:"name"`
	Description string           `json:"description,omitempty"`
	OwnerID     int64            `json:"owner_id"`
	Sources     []NotebookSource `json:"sources"`
	VectorNS    string           `json:"vector_ns"` // Vector DB namespace
	CreatedAt   time.Time        `json:"created_at"`
	UpdatedAt   time.Time        `json:"updated_at"`
}

// AddSourceToNotebookInput is input for adding a source to a notebook.
type AddSourceToNotebookInput struct {
	NotebookID string            `json:"notebook_id"`
	SourceID   string            `json:"source_id,omitempty"` // If provided, updates source status
	SourceType source.SourceType `json:"source_type"`
	Input      string            `json:"input"`
	Language   string            `json:"language,omitempty"`

	// Processing options
	SummaryProviders []string `json:"summary_providers,omitempty"`
	SummaryModel     string   `json:"summary_model,omitempty"`
}

// AddSourceToNotebookOutput is output after adding a source.
type AddSourceToNotebookOutput struct {
	SourceID   string `json:"source_id"`
	ContentID  string `json:"content_id"`
	NotebookID string `json:"notebook_id"`
	Status     string `json:"status"`
	Title      string `json:"title"`
	Summary    string `json:"summary,omitempty"`
	ChunkCount int    `json:"chunk_count"`
	Error      string `json:"error,omitempty"`
}

// AddSourceToNotebook workflow adds and processes a new source in a notebook.
func AddSourceToNotebook(ctx workflow.Context, input AddSourceToNotebookInput) (*AddSourceToNotebookOutput, error) {
	logger := workflow.Logger(ctx)
	logger.Info("adding source to notebook",
		"notebook_id", input.NotebookID,
		"source_type", input.SourceType,
		"input", input.Input,
		"source_id", input.SourceID,
	)

	// Process the content
	result, err := ProcessContent(ctx, ProcessContentInput{
		SourceType:       input.SourceType,
		Input:            input.Input,
		NotebookID:       input.NotebookID,
		SourceID:         input.SourceID,
		Language:         input.Language,
		SummaryProviders: input.SummaryProviders,
		SummaryModel:     input.SummaryModel,
	})

	if err != nil {
		return &AddSourceToNotebookOutput{
			NotebookID: input.NotebookID,
			Status:     "failed",
			Error:      err.Error(),
		}, err
	}

	return &AddSourceToNotebookOutput{
		SourceID:   result.ContentID,
		ContentID:  result.ContentID,
		NotebookID: input.NotebookID,
		Status:     result.Status,
		Title:      result.Title,
		Summary:    result.Summary,
		ChunkCount: result.ChunkCount,
		Error:      result.ErrorMessage,
	}, nil
}

// BatchAddSourcesInput is input for adding multiple sources.
type BatchAddSourcesInput struct {
	NotebookID string `json:"notebook_id"`
	Sources    []struct {
		SourceType source.SourceType `json:"source_type"`
		Input      string            `json:"input"`
		Language   string            `json:"language,omitempty"`
	} `json:"sources"`

	// Processing options
	SummaryProviders []string `json:"summary_providers,omitempty"`
	Parallel         bool     `json:"parallel,omitempty"` // Process sources in parallel
	MaxParallel      int      `json:"max_parallel,omitempty"`
}

// BatchAddSourcesOutput is output after batch adding sources.
type BatchAddSourcesOutput struct {
	NotebookID string                      `json:"notebook_id"`
	Results    []AddSourceToNotebookOutput `json:"results"`
	Succeeded  int                         `json:"succeeded"`
	Failed     int                         `json:"failed"`
}

// BatchAddSourcesToNotebook workflow adds multiple sources to a notebook.
func BatchAddSourcesToNotebook(ctx workflow.Context, input BatchAddSourcesInput) (*BatchAddSourcesOutput, error) {
	logger := workflow.Logger(ctx)
	logger.Info("batch adding sources to notebook",
		"notebook_id", input.NotebookID,
		"source_count", len(input.Sources),
		"parallel", input.Parallel,
	)

	output := &BatchAddSourcesOutput{
		NotebookID: input.NotebookID,
		Results:    make([]AddSourceToNotebookOutput, len(input.Sources)),
	}

	if input.Parallel {
		// Process in parallel using child workflows
		// Each child workflow runs the full pipeline: fetch → chunk → embed → summarize

		// Start all child workflows
		futures := make([]workflow.Future[*ProcessContentOutput], len(input.Sources))
		for i, src := range input.Sources {
			futures[i] = workflow.CreateSubWorkflowInstance[*ProcessContentOutput](ctx,
				workflow.SubWorkflowOptions{},
				ProcessContent,
				ProcessContentInput{
					SourceType:       src.SourceType,
					Input:            src.Input,
					NotebookID:       input.NotebookID,
					Language:         src.Language,
					SummaryProviders: input.SummaryProviders,
				},
			)
		}

		// Wait for all child workflows to complete
		for i, future := range futures {
			result, err := future.Get(ctx)
			if err != nil {
				output.Results[i] = AddSourceToNotebookOutput{
					NotebookID: input.NotebookID,
					Status:     "failed",
					Error:      err.Error(),
				}
				output.Failed++
			} else {
				output.Results[i] = AddSourceToNotebookOutput{
					SourceID:   result.ContentID,
					ContentID:  result.ContentID,
					NotebookID: input.NotebookID,
					Status:     result.Status,
					Title:      result.Title,
					Summary:    result.Summary,
					ChunkCount: result.ChunkCount,
					Error:      result.ErrorMessage,
				}
				if result.Status == "completed" {
					output.Succeeded++
				} else {
					output.Failed++
				}
			}
		}
	} else {
		// Process sequentially
		for i, src := range input.Sources {
			result, err := AddSourceToNotebook(ctx, AddSourceToNotebookInput{
				NotebookID:       input.NotebookID,
				SourceType:       src.SourceType,
				Input:            src.Input,
				Language:         src.Language,
				SummaryProviders: input.SummaryProviders,
			})

			if err != nil {
				output.Results[i] = AddSourceToNotebookOutput{
					NotebookID: input.NotebookID,
					Status:     "failed",
					Error:      err.Error(),
				}
				output.Failed++
			} else {
				output.Results[i] = *result
				if result.Status == "completed" {
					output.Succeeded++
				} else {
					output.Failed++
				}
			}
		}
	}

	logger.Info("batch add completed",
		"succeeded", output.Succeeded,
		"failed", output.Failed,
	)

	return output, nil
}

// QueryNotebookInput is input for querying a notebook.
type QueryNotebookInput struct {
	NotebookID string `json:"notebook_id"`
	Query      string `json:"query"`
	TopK       int    `json:"top_k,omitempty"`
	Language   string `json:"language,omitempty"`

	// RAG options
	IncludeSources bool     `json:"include_sources,omitempty"` // Include source citations
	Providers      []string `json:"providers,omitempty"`
	Model          string   `json:"model,omitempty"`
}

// QueryNotebookOutput is output from querying a notebook.
type QueryNotebookOutput struct {
	NotebookID string `json:"notebook_id"`
	Query      string `json:"query"`
	Answer     string `json:"answer"`

	// Sources used
	Sources []struct {
		ContentID string  `json:"content_id"`
		Title     string  `json:"title"`
		Excerpt   string  `json:"excerpt"`
		Score     float32 `json:"score"`
	} `json:"sources,omitempty"`

	// Metadata
	Provider   string    `json:"provider"`
	Model      string    `json:"model"`
	TokenCount int       `json:"token_count"`
	AnsweredAt time.Time `json:"answered_at"`
}

// QueryNotebook workflow queries a notebook using RAG.
func QueryNotebook(ctx workflow.Context, input QueryNotebookInput) (*QueryNotebookOutput, error) {
	logger := workflow.Logger(ctx)
	logger.Info("querying notebook",
		"notebook_id", input.NotebookID,
		"query", input.Query,
	)

	// TODO: Implement RAG query
	// 1. Generate embedding for query
	// 2. Search vector DB with notebook namespace
	// 3. Build context from retrieved chunks
	// 4. Generate answer using LLM

	return &QueryNotebookOutput{
		NotebookID: input.NotebookID,
		Query:      input.Query,
		Answer:     "TODO: Implement RAG query",
		AnsweredAt: workflow.Now(ctx),
	}, nil
}
