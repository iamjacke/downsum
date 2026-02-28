// Package activities provides workflow activities that wrap existing services.
// Activities are the actual units of work executed by workflows.
package activities

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/Jacke/downsum/internal/model"
	"github.com/Jacke/downsum/internal/service"
	"github.com/Jacke/downsum/internal/workflow/source"
	"github.com/Jacke/downsum/pkg/chunker"
	"go.uber.org/zap"
)

// Global singleton for activity instance (set during registration)
var (
	globalActivities *Activities
	globalMu         sync.RWMutex
)

// Activities holds all activity implementations and their dependencies.
type Activities struct {
	logger          *zap.Logger
	sourceRegistry  *source.Registry
	embeddingSvc    *service.EmbeddingService
	ragSummarySvc   *service.RAGSummaryService
	chunkingSvc     *service.RAGChunkingService
	providerFactory *service.ProviderFactory
	notebookSvc     *service.NotebookService
}

// NewActivities creates a new Activities instance and sets it as global.
func NewActivities(
	logger *zap.Logger,
	sourceRegistry *source.Registry,
	embeddingSvc *service.EmbeddingService,
	ragSummarySvc *service.RAGSummaryService,
	chunkingSvc *service.RAGChunkingService,
	providerFactory *service.ProviderFactory,
	notebookSvc *service.NotebookService,
) *Activities {
	a := &Activities{
		logger:          logger.Named("activities"),
		sourceRegistry:  sourceRegistry,
		embeddingSvc:    embeddingSvc,
		ragSummarySvc:   ragSummarySvc,
		chunkingSvc:     chunkingSvc,
		providerFactory: providerFactory,
		notebookSvc:     notebookSvc,
	}
	// Set as global for workflow access
	globalMu.Lock()
	globalActivities = a
	globalMu.Unlock()

	return a
}

// getGlobalActivities returns the global Activities instance.
func getGlobalActivities() *Activities {
	globalMu.RLock()
	defer globalMu.RUnlock()

	return globalActivities
}

// ============================================================================
// Package-level activity functions for workflow registration
// These are the functions that should be registered and called from workflows
// ============================================================================

// FetchContent is the package-level activity for fetching content.
func FetchContent(ctx context.Context, input FetchInput) (*FetchOutput, error) {
	a := getGlobalActivities()

	if a == nil {
		return nil, fmt.Errorf("activities not initialized")
	}

	return a.fetchContent(ctx, input)
}

// ExtractContent is the package-level activity for extracting content.
func ExtractContent(ctx context.Context, input ExtractInput) (*ExtractOutput, error) {
	a := getGlobalActivities()

	if a == nil {
		return nil, fmt.Errorf("activities not initialized")
	}

	return a.extractContent(ctx, input)
}

// ChunkContent is the package-level activity for chunking content.
func ChunkContent(ctx context.Context, input ChunkInput) (*ChunkOutput, error) {
	a := getGlobalActivities()

	if a == nil {
		return nil, fmt.Errorf("activities not initialized")
	}

	return a.chunkContent(ctx, input)
}

// EmbedChunks is the package-level activity for embedding chunks.
func EmbedChunks(ctx context.Context, input EmbedInput) (*EmbedOutput, error) {
	a := getGlobalActivities()

	if a == nil {
		return nil, fmt.Errorf("activities not initialized")
	}

	return a.embedChunks(ctx, input)
}

// Summarize is the package-level activity for summarization.
func Summarize(ctx context.Context, input SummarizeInput) (*SummarizeOutput, error) {
	a := getGlobalActivities()

	if a == nil {
		return nil, fmt.Errorf("activities not initialized")
	}

	return a.summarize(ctx, input)
}

// CheckSourceAvailability is the package-level activity for checking source availability.
func CheckSourceAvailability(ctx context.Context, input CheckSourceInput) (*CheckSourceOutput, error) {
	a := getGlobalActivities()

	if a == nil {
		return nil, fmt.Errorf("activities not initialized")
	}

	return a.checkSourceAvailability(ctx, input)
}

// ============================================================================
// Input/Output types for activities
// ============================================================================

// FetchInput is the input for FetchContent activity.
type FetchInput struct {
	SourceType source.SourceType `json:"source_type"`
	Input      string            `json:"input"`
	Language   string            `json:"language,omitempty"`
	Options    map[string]any    `json:"options,omitempty"`
}

// FetchOutput is the output for FetchContent activity.
type FetchOutput struct {
	ContentID   string             `json:"content_id"`
	Title       string             `json:"title"`
	Content     string             `json:"content"` // The actual text content
	SourceType  source.SourceType  `json:"source_type"`
	ContentType source.ContentType `json:"content_type"`
	CharCount   int                `json:"char_count"`
	WordCount   int                `json:"word_count"`
	Language    string             `json:"language"`
	FetchedAt   time.Time          `json:"fetched_at"`
}

// ExtractInput is the input for ExtractContent activity.
type ExtractInput struct {
	ContentID  string             `json:"content_id"`
	SourceType source.SourceType  `json:"source_type"`
	RawContent *source.RawContent `json:"raw_content"`
}

// ExtractOutput is the output for ExtractContent activity.
type ExtractOutput struct {
	ContentID   string    `json:"content_id"`
	Text        string    `json:"text"`
	ChunkCount  int       `json:"chunk_count"`
	WordCount   int       `json:"word_count"`
	CharCount   int       `json:"char_count"`
	Language    string    `json:"language"`
	ExtractedAt time.Time `json:"extracted_at"`
}

// ChunkInput is the input for ChunkContent activity.
type ChunkInput struct {
	ContentID string `json:"content_id"`
	Text      string `json:"text"`
	Strategy  string `json:"strategy,omitempty"` // semantic, sliding_window, sentence
	ChunkSize int    `json:"chunk_size,omitempty"`
	Overlap   int    `json:"overlap,omitempty"`
}

// ChunkOutput is the output for ChunkContent activity.
type ChunkOutput struct {
	ContentID  string         `json:"content_id"`
	ChunkCount int            `json:"chunk_count"`
	Chunks     []source.Chunk `json:"chunks"`
}

// EmbedInput is the input for EmbedChunks activity.
type EmbedInput struct {
	ContentID  string   `json:"content_id"`
	NotebookID string   `json:"notebook_id"`
	Texts      []string `json:"texts"`
	ChunkIDs   []string `json:"chunk_ids"`
}

// EmbedOutput is the output for EmbedChunks activity.
type EmbedOutput struct {
	ContentID      string `json:"content_id"`
	EmbeddingCount int    `json:"embedding_count"`
	VectorStored   bool   `json:"vector_stored"`
}

// SummarizeInput is the input for Summarize activity.
type SummarizeInput struct {
	ContentID  string   `json:"content_id"`
	NotebookID string   `json:"notebook_id"`
	Text       string   `json:"text"`
	Language   string   `json:"language"`
	Style      string   `json:"style,omitempty"`     // brief, detailed, technical
	Providers  []string `json:"providers,omitempty"` // fallback chain
	Model      string   `json:"model,omitempty"`
}

// SummarizeOutput is the output for Summarize activity.
type SummarizeOutput struct {
	ContentID   string    `json:"content_id"`
	SummaryID   string    `json:"summary_id"`
	Summary     string    `json:"summary"`
	Provider    string    `json:"provider_used"`
	Model       string    `json:"model_used"`
	TokenCount  int       `json:"token_count"`
	Cost        float64   `json:"cost"`
	GeneratedAt time.Time `json:"generated_at"`
}

// CheckSourceInput is the input for CheckSourceAvailability activity.
type CheckSourceInput struct {
	SourceType source.SourceType `json:"source_type"`
	Input      string            `json:"input"`
}

// CheckSourceOutput is the output for CheckSourceAvailability activity.
type CheckSourceOutput struct {
	Available bool   `json:"available"`
	Error     string `json:"error,omitempty"`
}

// ============================================================================
// Activity implementations (private methods)
// ============================================================================

// fetchContent fetches raw content from a source.
func (a *Activities) fetchContent(ctx context.Context, input FetchInput) (*FetchOutput, error) {
	a.logger.Info("fetching content",
		zap.String("source_type", string(input.SourceType)),
		zap.String("input", input.Input),
	)

	opts := source.FetchOptions{
		Language: input.Language,
	}

	raw, err := a.sourceRegistry.Fetch(ctx, input.SourceType, input.Input, opts)
	if err != nil {
		return nil, fmt.Errorf("fetch failed: %w", err)
	}

	// Convert raw bytes to string content
	content := string(raw.Data)

	return &FetchOutput{
		ContentID:   raw.ID,
		Title:       raw.Title,
		Content:     content,
		SourceType:  raw.SourceType,
		ContentType: raw.ContentType,
		CharCount:   len(content),
		WordCount:   countWords(content),
		Language:    raw.Language,
		FetchedAt:   raw.FetchedAt,
	}, nil
}

// countWords counts the number of words in a text.
func countWords(text string) int {
	if text == "" {
		return 0
	}

	words := strings.Fields(text)

	return len(words)
}

// extractContent extracts text from raw content.
func (a *Activities) extractContent(ctx context.Context, input ExtractInput) (*ExtractOutput, error) {
	a.logger.Info("extracting content",
		zap.String("content_id", input.ContentID),
		zap.String("source_type", string(input.SourceType)),
	)

	extracted, err := a.sourceRegistry.Extract(ctx, input.RawContent)
	if err != nil {
		return nil, fmt.Errorf("extraction failed: %w", err)
	}

	return &ExtractOutput{
		ContentID:   input.ContentID,
		Text:        extracted.Text,
		ChunkCount:  len(extracted.Chunks),
		WordCount:   extracted.WordCount,
		CharCount:   extracted.CharCount,
		Language:    extracted.Language,
		ExtractedAt: extracted.ExtractedAt,
	}, nil
}

// chunkContent splits content into chunks.
func (a *Activities) chunkContent(ctx context.Context, input ChunkInput) (*ChunkOutput, error) {
	a.logger.Info("chunking content",
		zap.String("content_id", input.ContentID),
		zap.Int("text_length", len(input.Text)),
	)

	strategy := input.Strategy
	if strategy == "" {
		strategy = "sliding_window"
	}

	chunkSize := input.ChunkSize
	if chunkSize == 0 {
		chunkSize = 512
	}

	overlap := input.Overlap
	if overlap == 0 {
		overlap = 50
	}

	// Use existing chunking service if available
	if a.chunkingSvc != nil {
		opts := model.ChunkOptions{
			Strategy:     strategy,
			ChunkSize:    chunkSize,
			ChunkOverlap: overlap,
		}

		// Use ChunkSubtitle for text chunking (treats text as plain subtitle content)
		chunks, err := a.chunkingSvc.ChunkSubtitle(ctx, 0, input.Text, opts)
		if err != nil {
			return nil, fmt.Errorf("chunking failed: %w", err)
		}

		// Convert to source.Chunk
		resultChunks := make([]source.Chunk, len(chunks))
		for i, c := range chunks {
			resultChunks[i] = source.Chunk{
				ID:        c.ID,
				Content:   c.Content,
				Index:     c.ChunkIndex,
				StartTime: c.StartTime,
				EndTime:   c.EndTime,
			}
		}

		return &ChunkOutput{
			ContentID:  input.ContentID,
			ChunkCount: len(resultChunks),
			Chunks:     resultChunks,
		}, nil
	}

	// Fallback to simple chunking
	chunks := source.SplitTextIntoChunks(input.Text, chunkSize, overlap)

	return &ChunkOutput{
		ContentID:  input.ContentID,
		ChunkCount: len(chunks),
		Chunks:     chunks,
	}, nil
}

// embedChunks generates embeddings for chunks and stores in vector DB.
func (a *Activities) embedChunks(ctx context.Context, input EmbedInput) (*EmbedOutput, error) {
	a.logger.Info("embedding chunks",
		zap.String("content_id", input.ContentID),
		zap.Int("chunk_count", len(input.Texts)),
	)

	// Use NotebookService if available (handles vector storage)
	if a.notebookSvc != nil {
		count, err := a.notebookSvc.EmbedChunks(ctx, service.EmbedChunksInput{
			NotebookID: input.NotebookID,
			ContentID:  input.ContentID,
			ChunkIDs:   input.ChunkIDs,
			Texts:      input.Texts,
		})
		if err != nil {
			return nil, fmt.Errorf("embedding failed: %w", err)
		}

		return &EmbedOutput{
			ContentID:      input.ContentID,
			EmbeddingCount: count,
			VectorStored:   true,
		}, nil
	}

	// Fallback: direct embedding without storage
	if a.embeddingSvc == nil {
		return nil, fmt.Errorf("embedding service not available")
	}

	embeddings, err := a.embeddingSvc.GenerateEmbeddings(ctx, input.Texts)
	if err != nil {
		return nil, fmt.Errorf("embedding generation failed: %w", err)
	}

	return &EmbedOutput{
		ContentID:      input.ContentID,
		EmbeddingCount: len(embeddings),
		VectorStored:   false, // Not stored in vector DB
	}, nil
}

// summarize generates a summary with provider fallback.
func (a *Activities) summarize(ctx context.Context, input SummarizeInput) (*SummarizeOutput, error) {
	a.logger.Info("generating summary",
		zap.String("content_id", input.ContentID),
		zap.Strings("providers", input.Providers),
	)

	if a.providerFactory == nil {
		return nil, fmt.Errorf("provider factory not available")
	}

	providers := input.Providers
	if len(providers) == 0 {
		providers = []string{"openai", "openrouter"} // default fallback chain
	}

	var lastErr error

	for _, providerName := range providers {
		provider, err := a.providerFactory.GetProvider(providerName)
		if err != nil {
			a.logger.Warn("provider not available, trying next",
				zap.String("provider", providerName),
				zap.Error(err),
			)
			lastErr = err

			continue
		}

		// Build request
		modelName := input.Model
		if modelName == "" {
			// Use default model based on provider
			switch providerName {
			case "openai":
				modelName = "gpt-4o-mini"
			case "anthropic":
				modelName = "claude-3-haiku-20240307"
			case "openrouter":
				modelName = "openai/gpt-4o-mini"
			default:
				modelName = "gpt-4o-mini"
			}
		}

		prompt := buildSummaryPrompt(input.Text, input.Language, input.Style)

		req := &service.CompletionRequest{
			Model: modelName,
			Messages: []service.Message{
				{Role: "system", Content: "You are a helpful assistant that creates clear, concise summaries."},
				{Role: "user", Content: prompt},
			},
			Temperature: 0.3,
			MaxTokens:   2000,
		}

		resp, err := provider.GenerateCompletion(ctx, req)
		if err != nil {
			a.logger.Warn("provider failed, trying next",
				zap.String("provider", providerName),
				zap.Error(err),
			)
			lastErr = err

			continue
		}

		// Success!
		return &SummarizeOutput{
			ContentID:   input.ContentID,
			SummaryID:   fmt.Sprintf("sum_%s_%d", input.ContentID, time.Now().Unix()),
			Summary:     resp.Content,
			Provider:    providerName,
			Model:       modelName,
			TokenCount:  resp.InputTokens + resp.OutputTokens,
			Cost:        0, // TODO: calculate cost
			GeneratedAt: time.Now(),
		}, nil
	}

	return nil, fmt.Errorf("all providers failed: %w", lastErr)
}

// checkSourceAvailability checks if a source is available for retry logic.
func (a *Activities) checkSourceAvailability(ctx context.Context, input CheckSourceInput) (*CheckSourceOutput, error) {
	available, err := a.sourceRegistry.IsAvailable(ctx, input.SourceType, input.Input)
	if err != nil {
		return &CheckSourceOutput{
			Available: available,
			Error:     err.Error(),
		}, nil
	}

	return &CheckSourceOutput{
		Available: available,
	}, nil
}

// ============================================================================
// Notebook persistence activities
// ============================================================================

// SaveContentInput is the input for SaveContentToNotebook activity.
type SaveContentInput struct {
	NotebookID     string `json:"notebook_id"`
	SourceID       string `json:"source_id"`
	SourceType     string `json:"source_type"`
	Title          string `json:"title"`
	CharCount      int    `json:"char_count"`
	WordCount      int    `json:"word_count"`
	Language       string `json:"language,omitempty"`
	RawContentPath string `json:"raw_content_path,omitempty"`
	FullText       string `json:"full_text,omitempty"`
}

// SaveContentOutput is the output for SaveContentToNotebook activity.
type SaveContentOutput struct {
	ContentID string `json:"content_id"`
}

// SaveContentToNotebook is the package-level activity for saving content.
func SaveContentToNotebook(ctx context.Context, input SaveContentInput) (*SaveContentOutput, error) {
	a := getGlobalActivities()

	if a == nil {
		return nil, fmt.Errorf("activities not initialized")
	}

	return a.saveContentToNotebook(ctx, input)
}

// saveContentToNotebook persists content to notebook tables.
func (a *Activities) saveContentToNotebook(ctx context.Context, input SaveContentInput) (*SaveContentOutput, error) {
	if a.notebookSvc == nil {
		a.logger.Warn("notebook service not available, skipping persistence")
		return &SaveContentOutput{ContentID: ""}, nil
	}

	content, err := a.notebookSvc.CreateContent(ctx, service.CreateContentInput{
		NotebookID:     input.NotebookID,
		SourceID:       input.SourceID,
		SourceType:     input.SourceType,
		Title:          input.Title,
		CharCount:      input.CharCount,
		WordCount:      input.WordCount,
		Language:       input.Language,
		RawContentPath: input.RawContentPath,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to save content: %w", err)
	}

	// Persist full text for BudgetManager context building
	if input.FullText != "" {
		if err := a.notebookSvc.UpdateContentFullText(ctx, content.ID, input.FullText); err != nil {
			a.logger.Warn("failed to save content full text",
				zap.String("content_id", content.ID),
				zap.Error(err),
			)
		}
	}

	a.logger.Info("content saved to notebook",
		zap.String("content_id", content.ID),
		zap.String("notebook_id", input.NotebookID),
	)

	return &SaveContentOutput{ContentID: content.ID}, nil
}

// SaveChunksInput is the input for SaveChunksToNotebook activity.
type SaveChunksInput struct {
	NotebookID string         `json:"notebook_id"`
	ContentID  string         `json:"content_id"`
	Chunks     []source.Chunk `json:"chunks"`
}

// SaveChunksOutput is the output for SaveChunksToNotebook activity.
type SaveChunksOutput struct {
	ChunkCount int      `json:"chunk_count"`
	ChunkIDs   []string `json:"chunk_ids"`
}

// SaveChunksToNotebook is the package-level activity for saving chunks.
func SaveChunksToNotebook(ctx context.Context, input SaveChunksInput) (*SaveChunksOutput, error) {
	a := getGlobalActivities()

	if a == nil {
		return nil, fmt.Errorf("activities not initialized")
	}

	return a.saveChunksToNotebook(ctx, input)
}

// saveChunksToNotebook persists chunks to notebook tables.
func (a *Activities) saveChunksToNotebook(ctx context.Context, input SaveChunksInput) (*SaveChunksOutput, error) {
	if a.notebookSvc == nil {
		a.logger.Warn("notebook service not available, skipping chunk persistence")
		return &SaveChunksOutput{ChunkCount: 0, ChunkIDs: nil}, nil
	}

	chunkData := make([]service.ChunkData, len(input.Chunks))
	for i, c := range input.Chunks {
		chunkData[i] = service.ChunkData{
			Content:   c.Content,
			StartTime: c.StartTime,
			EndTime:   c.EndTime,
		}
	}

	chunks, err := a.notebookSvc.CreateChunks(ctx, service.CreateChunksInput{
		NotebookID: input.NotebookID,
		ContentID:  input.ContentID,
		Chunks:     chunkData,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to save chunks: %w", err)
	}

	chunkIDs := make([]string, len(chunks))
	for i, c := range chunks {
		chunkIDs[i] = c.ID
	}

	a.logger.Info("chunks saved to notebook",
		zap.String("content_id", input.ContentID),
		zap.Int("chunk_count", len(chunks)),
	)

	return &SaveChunksOutput{ChunkCount: len(chunks), ChunkIDs: chunkIDs}, nil
}

// SaveSummaryInput is the input for SaveSummaryToNotebook activity.
type SaveSummaryInput struct {
	NotebookID  string  `json:"notebook_id"`
	ContentID   string  `json:"content_id,omitempty"`
	SummaryType string  `json:"summary_type"`
	Summary     string  `json:"summary"`
	Provider    string  `json:"provider"`
	Model       string  `json:"model"`
	Language    string  `json:"language,omitempty"`
	TokenCount  int     `json:"token_count"`
	Cost        float64 `json:"cost"`
}

// SaveSummaryOutput is the output for SaveSummaryToNotebook activity.
type SaveSummaryOutput struct {
	SummaryID string `json:"summary_id"`
}

// SaveSummaryToNotebook is the package-level activity for saving summaries.
func SaveSummaryToNotebook(ctx context.Context, input SaveSummaryInput) (*SaveSummaryOutput, error) {
	a := getGlobalActivities()

	if a == nil {
		return nil, fmt.Errorf("activities not initialized")
	}

	return a.saveSummaryToNotebook(ctx, input)
}

// saveSummaryToNotebook persists summary to notebook tables.
func (a *Activities) saveSummaryToNotebook(ctx context.Context, input SaveSummaryInput) (*SaveSummaryOutput, error) {
	if a.notebookSvc == nil {
		a.logger.Warn("notebook service not available, skipping summary persistence")
		return &SaveSummaryOutput{SummaryID: ""}, nil
	}

	summary, err := a.notebookSvc.CreateSummary(ctx, service.CreateSummaryInput{
		NotebookID:  input.NotebookID,
		ContentID:   input.ContentID,
		SummaryType: input.SummaryType,
		Summary:     input.Summary,
		Provider:    input.Provider,
		Model:       input.Model,
		Language:    input.Language,
		TokenCount:  input.TokenCount,
		Cost:        input.Cost,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to save summary: %w", err)
	}

	// Persist summary text to content for BudgetManager
	if input.ContentID != "" && input.Summary != "" {
		if err := a.notebookSvc.UpdateContentSummaryText(ctx, input.ContentID, input.Summary); err != nil {
			a.logger.Warn("failed to save content summary text",
				zap.String("content_id", input.ContentID),
				zap.Error(err),
			)
		}
	}

	a.logger.Info("summary saved to notebook",
		zap.String("summary_id", summary.ID),
		zap.String("notebook_id", input.NotebookID),
	)

	return &SaveSummaryOutput{SummaryID: summary.ID}, nil
}

// UpdateSourceStatusInput is the input for UpdateSourceStatus activity.
type UpdateSourceStatusInput struct {
	SourceID     string `json:"source_id"`
	Status       string `json:"status"` // pending, processing, completed, failed, non_retryable
	ErrorMessage string `json:"error_message,omitempty"`
}

// UpdateSourceStatusOutput is the output for UpdateSourceStatus activity.
type UpdateSourceStatusOutput struct {
	Success bool `json:"success"`
}

// UpdateSourceStatus is the package-level activity for updating source status.
func UpdateSourceStatus(ctx context.Context, input UpdateSourceStatusInput) (*UpdateSourceStatusOutput, error) {
	a := getGlobalActivities()

	if a == nil {
		return nil, fmt.Errorf("activities not initialized")
	}

	return a.updateSourceStatus(ctx, input)
}

// updateSourceStatus updates the source status in notebook tables.
func (a *Activities) updateSourceStatus(ctx context.Context, input UpdateSourceStatusInput) (*UpdateSourceStatusOutput, error) {
	if a.notebookSvc == nil {
		a.logger.Warn("notebook service not available, skipping status update")
		return &UpdateSourceStatusOutput{Success: false}, nil
	}

	status := model.NotebookSourceStatus(input.Status)
	if err := a.notebookSvc.UpdateSourceStatus(ctx, input.SourceID, status, input.ErrorMessage); err != nil {
		return nil, fmt.Errorf("failed to update source status: %w", err)
	}

	a.logger.Info("source status updated",
		zap.String("source_id", input.SourceID),
		zap.String("status", input.Status),
	)

	return &UpdateSourceStatusOutput{Success: true}, nil
}

// ============================================================================
// Helper functions
// ============================================================================

// ============================================================================
// Hierarchical chunking + embedding activity
// ============================================================================

// HierarchicalIngestInput is the input for HierarchicalChunkAndEmbed activity.
type HierarchicalIngestInput struct {
	NotebookID string `json:"notebook_id"`
	ContentID  string `json:"content_id"`
	Text       string `json:"text"`
	Title      string `json:"title"`
}

// HierarchicalIngestOutput is the output for HierarchicalChunkAndEmbed activity.
type HierarchicalIngestOutput struct {
	ContentID   string `json:"content_id"`
	L1Count     int    `json:"l1_count"`
	L2Count     int    `json:"l2_count"`
	L3Count     int    `json:"l3_count"`
	TotalChunks int    `json:"total_chunks"`
	Embedded    int    `json:"embedded"`
}

// HierarchicalChunkAndEmbed is the package-level activity for hierarchical chunking and embedding.
func HierarchicalChunkAndEmbed(ctx context.Context, input HierarchicalIngestInput) (*HierarchicalIngestOutput, error) {
	a := getGlobalActivities()

	if a == nil {
		return nil, fmt.Errorf("activities not initialized")
	}

	return a.hierarchicalChunkAndEmbed(ctx, input)
}

// hierarchicalChunkAndEmbed uses pkg/chunker to produce L1/L2/L3 chunks,
// persists them via NotebookService, and embeds them with level metadata.
func (a *Activities) hierarchicalChunkAndEmbed(ctx context.Context, input HierarchicalIngestInput) (*HierarchicalIngestOutput, error) {
	a.logger.Info("hierarchical chunk+embed",
		zap.String("content_id", input.ContentID),
		zap.Int("text_length", len(input.Text)),
	)

	if a.notebookSvc == nil {
		return nil, fmt.Errorf("notebook service not available")
	}

	// 1. Hierarchical chunking
	c := chunker.New(chunker.Config{})
	hierChunks := c.Chunk(input.Text)

	if len(hierChunks) == 0 {
		return &HierarchicalIngestOutput{ContentID: input.ContentID}, nil
	}

	// 2. Convert to ChunkData for NotebookService
	chunkData := make([]service.ChunkData, len(hierChunks))

	var l1, l2, l3 int

	for i, hc := range hierChunks {
		chunkData[i] = service.ChunkData{
			Content:   hc.Text,
			Level:     int(hc.Level),
			ParentID:  hc.ParentID,
			CharStart: hc.CharStart,
			CharEnd:   hc.CharEnd,
		}
		switch hc.Level {
		case chunker.L1:
			l1++
		case chunker.L2:
			l2++
		case chunker.L3:
			l3++
		}
	}

	// 3. Persist chunks to SQLite
	chunks, err := a.notebookSvc.CreateChunks(ctx, service.CreateChunksInput{
		NotebookID: input.NotebookID,
		ContentID:  input.ContentID,
		Chunks:     chunkData,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create hierarchical chunks: %w", err)
	}

	// 4. Embed all chunks with level metadata
	texts := make([]string, len(chunks))
	chunkIDs := make([]string, len(chunks))

	levels := make([]int, len(chunks))

	for i, ch := range chunks {
		texts[i] = ch.Content
		chunkIDs[i] = ch.ID
		levels[i] = ch.Level
	}

	embedded, err := a.notebookSvc.EmbedChunks(ctx, service.EmbedChunksInput{
		NotebookID: input.NotebookID,
		ContentID:  input.ContentID,
		ChunkIDs:   chunkIDs,
		Texts:      texts,
		Levels:     levels,
	})
	if err != nil {
		a.logger.Warn("embedding failed for hierarchical chunks", zap.Error(err))
		// Continue — chunks are persisted even if embedding fails
	}

	a.logger.Info("hierarchical chunk+embed completed",
		zap.String("content_id", input.ContentID),
		zap.Int("l1", l1), zap.Int("l2", l2), zap.Int("l3", l3),
		zap.Int("embedded", embedded),
	)

	return &HierarchicalIngestOutput{
		ContentID:   input.ContentID,
		L1Count:     l1,
		L2Count:     l2,
		L3Count:     l3,
		TotalChunks: len(chunks),
		Embedded:    embedded,
	}, nil
}

func buildSummaryPrompt(text, language, style string) string {
	if language == "" {
		language = "en"
	}

	styleInstruction := "Provide a clear and concise summary."

	switch style {
	case "brief":
		styleInstruction = "Provide a very brief summary in 2-3 sentences."
	case "detailed":
		styleInstruction = "Provide a detailed, comprehensive summary covering all key points."
	case "technical":
		styleInstruction = "Provide a technical summary focusing on specifics and details."
	}

	return fmt.Sprintf(`%s

Language: %s

Content to summarize:
%s`, styleInstruction, language, text)
}
