// Package service provides business logic implementation for the application.
package service

import (
	"bytes"
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"text/template"
	"time"

	"github.com/Jacke/downsum/internal/config"
	"github.com/Jacke/downsum/internal/model"
	"github.com/Jacke/downsum/internal/repository"
	"github.com/Jacke/downsum/internal/storage"
	"go.uber.org/zap"
)

// SummaryService handles the generation and management of text summaries.
// It provides functionality to create summaries from text content using AI models,
// store and retrieve summaries, and manage their lifecycle.
type SummaryService struct {
	repo             repository.SummaryRepository
	subtitleRepo     repository.SubtitleRepository
	promptRepo       repository.PromptTemplateRepository
	storage          storage.Storage
	providerFactory  *ProviderFactory
	tokenCounter     *TokenCounter
	chunkingStrategy *ChunkingStrategy
	apiUsageLogger   *APIUsageLogger
	modelSelector    *ModelSelector
	logger           *zap.Logger
	aiConfig         config.AIConfig
	statusSvc        *StatusService
}

// NewSummaryService creates a new instance of SummaryService.
// It requires a logger for logging operations, a storage service for persistence,
// a status service for tracking progress, and configuration for the AI API.
//
// Parameters:
//   - repo: Summary repository for data persistence
//   - subtitleRepo: Subtitle repository for accessing subtitle data
//   - promptRepo: Prompt template repository
//   - storage: Storage service for file persistence
//   - providerFactory: Factory for creating AI providers
//   - tokenCounter: Token counting service
//   - chunkingStrategy: Chunking strategy for long content
//   - apiUsageLogger: API usage logging service
//   - logger: The logger instance for logging operations
//   - aiConfig: AI configuration including provider settings
//   - statusSvc: Status service for tracking progress
//
// Returns:
//   - *SummaryService: A new SummaryService instance
func NewSummaryService(
	repo repository.SummaryRepository,
	subtitleRepo repository.SubtitleRepository,
	promptRepo repository.PromptTemplateRepository,
	storage storage.Storage,
	providerFactory *ProviderFactory,
	tokenCounter *TokenCounter,
	chunkingStrategy *ChunkingStrategy,
	apiUsageLogger *APIUsageLogger,
	logger *zap.Logger,
	aiConfig config.AIConfig,
	statusSvc *StatusService,
) *SummaryService {
	return &SummaryService{
		repo:             repo,
		subtitleRepo:     subtitleRepo,
		promptRepo:       promptRepo,
		storage:          storage,
		providerFactory:  providerFactory,
		tokenCounter:     tokenCounter,
		chunkingStrategy: chunkingStrategy,
		apiUsageLogger:   apiUsageLogger,
		modelSelector:    NewModelSelector(&aiConfig, logger),
		logger:           logger,
		aiConfig:         aiConfig,
		statusSvc:        statusSvc,
	}
}

// GetSummary retrieves a summary by its ID.
//
// Parameters:
//   - ctx: The context for the operation
//   - summaryID: The ID of the summary to retrieve
//
// Returns:
//   - *model.Summary: The retrieved summary
//   - error: Any error that occurred during retrieval
func (s *SummaryService) GetSummary(ctx context.Context, summaryID string) (*model.Summary, error) {
	return s.repo.Get(ctx, summaryID)
}

// GetSummariesBySubtitleID retrieves all summaries for a specific subtitle.
//
// Parameters:
//   - ctx: The context for the operation
//   - subtitleID: The ID of the subtitle
//
// Returns:
//   - []*model.Summary: The list of summaries for the subtitle
//   - error: Any error that occurred during retrieval
func (s *SummaryService) GetSummariesBySubtitleID(ctx context.Context, subtitleID int64) ([]*model.Summary, error) {
	return s.repo.ListBySubtitle(ctx, subtitleID)
}

// DeleteSummary removes a summary from the system.
//
// Parameters:
//   - ctx: The context for the operation
//   - summaryID: The ID of the summary to delete
//
// Returns:
//   - error: Any error that occurred during deletion
func (s *SummaryService) DeleteSummary(ctx context.Context, summaryID string) error {
	return s.repo.Delete(ctx, summaryID)
}

// GenerateSummaryByVideoID generates a summary for a video by its ID
func (s *SummaryService) GenerateSummaryByVideoID(ctx context.Context, videoID string) (*model.Summary, error) {
	subtitle, err := s.subtitleRepo.GetByVideoID(ctx, videoID)
	if err != nil {
		return nil, fmt.Errorf("failed to get subtitle: %w", err)
	}

	summary := &model.Summary{
		SubtitleID:       subtitle.ID,
		Language:         "en", // Default language
		PromptTemplateID: 1,    // Default template
		RevisionNumber:   1,
		Status:           "pending",
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}

	if err := s.repo.Create(ctx, summary); err != nil {
		return nil, fmt.Errorf("failed to create summary: %w", err)
	}

	// TODO: Implement OpenAI summary generation
	// This is a placeholder for the actual implementation
	summary.Status = "completed"
	summary.StoragePath = filepath.Join(subtitle.VideoID, "summary.txt")

	if err := s.repo.Update(ctx, summary); err != nil {
		return nil, fmt.Errorf("failed to update summary: %w", err)
	}

	subtitleID := subtitle.ID
	templateID := summary.PromptTemplateID
	if err := s.repo.MarkStaleSummariesFailed(ctx, subtitleID, templateID, summary.ID, "superseded by completed summary"); err != nil {
		s.logger.Warn("failed to mark stale summaries as failed",
			zap.Int64("subtitle_id", subtitleID),
			zap.Int64("template_id", templateID),
			zap.String("summary_id", summary.ID),
			zap.Error(err),
		)
	}

	return summary, nil
}

// ListSummariesBySubtitle retrieves all summaries for a specific subtitle.
//
// Parameters:
//   - ctx: The context for the operation
//   - subtitleID: The ID of the subtitle
//
// Returns:
//   - []*model.Summary: The list of summaries for the subtitle
//   - error: Any error that occurred during retrieval
func (s *SummaryService) ListSummariesBySubtitle(ctx context.Context, subtitleID int64) ([]*model.Summary, error) {
	return s.repo.ListBySubtitle(ctx, subtitleID)
}

// RegenerateSummary regenerates a summary using the same parameters as the original.
// It creates a new revision of the summary with updated content.
//
// Parameters:
//   - ctx: The context for the operation
//   - summaryID: The ID of the summary to regenerate
//
// Returns:
//   - *model.Summary: The newly generated summary
//   - error: Any error that occurred during regeneration
func (s *SummaryService) RegenerateSummary(ctx context.Context, summaryID string) (*model.Summary, error) {
	// Get the original summary
	originalSummary, err := s.repo.Get(ctx, summaryID)
	if err != nil {
		return nil, fmt.Errorf("failed to get original summary: %w", err)
	}

	// Get the latest revision number
	latestRevision, err := s.repo.GetLatestRevision(ctx, originalSummary.SubtitleID, originalSummary.PromptTemplateID)
	if err != nil {
		return nil, fmt.Errorf("failed to get latest revision: %w", err)
	}

	// Create a new summary with incremented revision number
	newSummary := &model.Summary{
		SubtitleID:       originalSummary.SubtitleID,
		Language:         originalSummary.Language,
		PromptTemplateID: originalSummary.PromptTemplateID,
		RevisionNumber:   latestRevision + 1,
		Status:           "pending",
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}

	// Save the new summary
	if err := s.repo.Create(ctx, newSummary); err != nil {
		return nil, fmt.Errorf("failed to create new summary: %w", err)
	}

	// Update status to processing
	s.statusSvc.UpdateSummaryStatus(newSummary.SubtitleID, model.StatusTypeProcessing, 0, "")

	// Generate new summary using template with proper parameters from original
	summary, err := s.GenerateSummaryWithTemplate(
		ctx,
		newSummary.SubtitleID,
		originalSummary.PromptTemplateID,
		originalSummary.Language,
		originalSummary.Provider,
		originalSummary.Model,
	)
	if err != nil {
		s.statusSvc.UpdateSummaryStatus(newSummary.SubtitleID, model.StatusTypeError, 0, err.Error())
		return nil, fmt.Errorf("failed to generate new summary: %w", err)
	}

	return summary, nil
}

// CreateSummary creates a new summary record.
//
// Parameters:
//   - ctx: The context for the operation
//   - summary: The summary to create
//
// Returns:
//   - error: Any error that occurred during creation
func (s *SummaryService) CreateSummary(ctx context.Context, summary *model.Summary) error {
	return s.repo.Create(ctx, summary)
}

// UpdateSummary updates an existing summary record.
//
// Parameters:
//   - ctx: The context for the operation
//   - summary: The summary to update
//
// Returns:
//   - error: Any error that occurred during update
func (s *SummaryService) UpdateSummary(ctx context.Context, summary *model.Summary) error {
	return s.repo.Update(ctx, summary)
}

// RetrySummary resets a failed summary back to pending status for retry.
// This is used when a summary generation failed and the user wants to retry.
//
// Parameters:
//   - ctx: The context for the operation
//   - summaryID: The ID of the failed summary to retry
//
// Returns:
//   - *model.Summary: The summary with updated status (pending)
//   - error: Any error that occurred during the retry setup
func (s *SummaryService) RetrySummary(ctx context.Context, summaryID string) (*model.Summary, error) {
	// Get the existing summary
	summary, err := s.repo.Get(ctx, summaryID)
	if err != nil {
		return nil, fmt.Errorf("failed to get summary: %w", err)
	}

	// Only allow retry for failed summaries
	if summary.Status != "failed" {
		return nil, fmt.Errorf("cannot retry summary with status '%s': only failed summaries can be retried", summary.Status)
	}

	// Reset status to pending and clear error
	summary.Status = "pending"
	summary.Error = ""
	summary.UpdatedAt = time.Now()

	// Update the summary in database
	if err := s.repo.Update(ctx, summary); err != nil {
		return nil, fmt.Errorf("failed to update summary status: %w", err)
	}

	s.logger.Info("summary reset to pending for retry",
		zap.String("summary_id", summaryID),
		zap.Int64("subtitle_id", summary.SubtitleID),
	)

	return summary, nil
}

// GenerateSummaryWithTemplate generates a summary using the new provider abstraction.
// This method supports chunking, multiple providers, token tracking, and cost calculation.
//
// Parameters:
//   - ctx: The context for the operation
//   - subtitleID: The ID of the subtitle to summarize
//   - templateID: The ID of the prompt template to use
//   - language: The language for the summary (default: "en")
//   - providerName: Optional provider name (empty = use default)
//   - modelName: Optional model name (empty = use default)
//
// Returns:
//   - *model.Summary: The generated summary with metadata
//   - error: Any error that occurred during generation
func (s *SummaryService) GenerateSummaryWithTemplate(
	ctx context.Context,
	subtitleID int64,
	templateID int64,
	language string,
	providerName string,
	modelName string,
) (*model.Summary, error) {
	startTime := time.Now()

	// Get subtitle to get videoID and userID
	subtitle, err := s.subtitleRepo.GetByID(ctx, subtitleID)
	if err != nil {
		return nil, fmt.Errorf("failed to get subtitle: %w", err)
	}

	// Set defaults
	if language == "" {
		language = "en"
	}

	// Get AI provider
	var provider AIProvider
	if providerName != "" {
		provider, err = s.providerFactory.GetProvider(providerName)
	} else {
		provider, err = s.providerFactory.GetDefaultProvider()
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get AI provider: %w", err)
	}

	// Load subtitle content from storage
	subtitlePath := filepath.Join(subtitle.VideoID, "subtitle.txt")
	contentBytes, err := s.storage.Get(ctx, subtitlePath)
	if err != nil {
		return nil, fmt.Errorf("failed to load subtitle content: %w", err)
	}
	content := string(contentBytes)

	// Load prompt template
	promptTemplate, err := s.promptRepo.Get(ctx, templateID)
	if err != nil {
		return nil, fmt.Errorf("failed to load prompt template: %w", err)
	}

	// Prepare template once for reuse
	parsedTemplate, err := s.parseTemplate(promptTemplate.Content, language)
	if err != nil {
		return nil, fmt.Errorf("failed to parse template: %w", err)
	}

	// Render template with full content
	prompt, err := s.executeTemplate(parsedTemplate, content)
	if err != nil {
		return nil, fmt.Errorf("failed to render template: %w", err)
	}

	promptWithoutContent, err := s.executeTemplate(parsedTemplate, "")
	if err != nil {
		return nil, fmt.Errorf("failed to render base template: %w", err)
	}

	promptOverheadTokens, err := s.tokenCounter.CountTokens(promptWithoutContent)
	if err != nil {
		return nil, fmt.Errorf("failed to count prompt tokens: %w", err)
	}

	// Count content tokens for model auto-selection
	contentTokenCount, err := s.tokenCounter.CountTokens(content)
	if err != nil {
		return nil, fmt.Errorf("failed to count content tokens: %w", err)
	}

	// Auto-select model if not explicitly specified
	modelName, provider = s.autoSelectModel(modelName, provider, contentTokenCount, promptOverheadTokens)

	chunkSize, chunkThreshold := s.effectiveChunkingLimits(provider.GetProviderName(), modelName, promptOverheadTokens)

	// Check if chunking is needed
	needsChunking, tokenCount, err := s.chunkingStrategy.NeedsChunkingWithThreshold(content, chunkThreshold)
	if err != nil {
		return nil, fmt.Errorf("failed to check chunking: %w", err)
	}

	// Get user ID for logging
	var userID *int64

	if subtitle.UserID > 0 {
		uid := subtitle.UserID
		userID = &uid
	}

	// Create summary record with pending status
	summary := &model.Summary{
		SubtitleID:       subtitleID,
		Language:         language,
		PromptTemplateID: templateID,
		Status:           "pending",
		Provider:         provider.GetProviderName(),
		Model:            modelName,
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}

	// Get latest revision number
	latestRevision, err := s.repo.GetLatestRevision(ctx, subtitleID, templateID)
	if err == nil {
		summary.RevisionNumber = latestRevision + 1
	} else {
		summary.RevisionNumber = 1
	}

	// Create summary record
	if err := s.repo.Create(ctx, summary); err != nil {
		return nil, fmt.Errorf("failed to create summary record: %w", err)
	}

	return s.runSummaryGeneration(
		ctx,
		summary,
		subtitle,
		content,
		prompt,
		parsedTemplate,
		provider,
		modelName,
		language,
		needsChunking,
		tokenCount,
		chunkSize,
		s.aiConfig.Summarization.Chunking.ChunkOverlap,
		userID,
		startTime,
	)
}

// GenerateSummaryWithTemplateForSummaryID runs generation for an existing summary record.
func (s *SummaryService) GenerateSummaryWithTemplateForSummaryID(
	ctx context.Context,
	summaryID string,
	subtitleID int64,
	templateID int64,
	language string,
	providerName string,
	modelName string,
) (*model.Summary, error) {
	startTime := time.Now()

	if summaryID == "" {
		return nil, fmt.Errorf("summary id is required")
	}

	// Get subtitle to get videoID and userID
	subtitle, err := s.subtitleRepo.GetByID(ctx, subtitleID)
	if err != nil {
		return nil, fmt.Errorf("failed to get subtitle: %w", err)
	}

	// Set defaults
	if language == "" {
		language = "en"
	}

	// Get AI provider
	var provider AIProvider
	if providerName != "" {
		provider, err = s.providerFactory.GetProvider(providerName)
	} else {
		provider, err = s.providerFactory.GetDefaultProvider()
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get AI provider: %w", err)
	}

	// Load subtitle content from storage
	subtitlePath := filepath.Join(subtitle.VideoID, "subtitle.txt")
	contentBytes, err := s.storage.Get(ctx, subtitlePath)
	if err != nil {
		return nil, fmt.Errorf("failed to load subtitle content: %w", err)
	}
	content := string(contentBytes)

	// Load prompt template
	promptTemplate, err := s.promptRepo.Get(ctx, templateID)
	if err != nil {
		return nil, fmt.Errorf("failed to load prompt template: %w", err)
	}

	// Prepare template once for reuse
	parsedTemplate, err := s.parseTemplate(promptTemplate.Content, language)
	if err != nil {
		return nil, fmt.Errorf("failed to parse template: %w", err)
	}

	// Render template with full content
	prompt, err := s.executeTemplate(parsedTemplate, content)
	if err != nil {
		return nil, fmt.Errorf("failed to render template: %w", err)
	}

	promptWithoutContent, err := s.executeTemplate(parsedTemplate, "")
	if err != nil {
		return nil, fmt.Errorf("failed to render base template: %w", err)
	}

	promptOverheadTokens, err := s.tokenCounter.CountTokens(promptWithoutContent)
	if err != nil {
		return nil, fmt.Errorf("failed to count prompt tokens: %w", err)
	}

	// Count content tokens for model auto-selection
	contentTokenCount, err := s.tokenCounter.CountTokens(content)
	if err != nil {
		return nil, fmt.Errorf("failed to count content tokens: %w", err)
	}

	// Auto-select model if not explicitly specified
	modelName, provider = s.autoSelectModel(modelName, provider, contentTokenCount, promptOverheadTokens)

	chunkSize, chunkThreshold := s.effectiveChunkingLimits(provider.GetProviderName(), modelName, promptOverheadTokens)

	// Check if chunking is needed
	needsChunking, tokenCount, err := s.chunkingStrategy.NeedsChunkingWithThreshold(content, chunkThreshold)
	if err != nil {
		return nil, fmt.Errorf("failed to check chunking: %w", err)
	}

	// Get user ID for logging
	var userID *int64

	if subtitle.UserID > 0 {
		uid := subtitle.UserID
		userID = &uid
	}

	existing, err := s.repo.Get(ctx, summaryID)
	if err != nil {
		return nil, fmt.Errorf("failed to load summary: %w", err)
	}

	if existing.SubtitleID != subtitleID || existing.PromptTemplateID != templateID {
		return nil, fmt.Errorf("summary params mismatch for id %s", summaryID)
	}

	existing.Language = language
	existing.Provider = provider.GetProviderName()
	existing.Model = modelName
	existing.Status = "processing"
	existing.UpdatedAt = time.Now()
	if err := s.repo.Update(ctx, existing); err != nil {
		s.logger.Warn("failed to set summary to processing",
			zap.String("summary_id", existing.ID),
			zap.Error(err),
		)
	}

	return s.runSummaryGeneration(
		ctx,
		existing,
		subtitle,
		content,
		prompt,
		parsedTemplate,
		provider,
		modelName,
		language,
		needsChunking,
		tokenCount,
		chunkSize,
		s.aiConfig.Summarization.Chunking.ChunkOverlap,
		userID,
		startTime,
	)
}

func (s *SummaryService) runSummaryGeneration(
	ctx context.Context,
	summary *model.Summary,
	subtitle *model.Subtitle,
	content string,
	prompt string,
	promptTemplate *template.Template,
	provider AIProvider,
	modelName string,
	language string,
	needsChunking bool,
	tokenCount int,
	chunkSize int,
	chunkOverlap int,
	userID *int64,
	startTime time.Time,
) (*model.Summary, error) {
	var (
		chunkResult    *ChunkResult
		summaryContent string
		totalCost      float64
		costMu         sync.Mutex
		err            error
	)

	summaryID := &summary.ID

	s.logger.Info("starting summary generation",
		zap.String("summary_id", summary.ID),
		zap.Int64("subtitle_id", summary.SubtitleID),
		zap.String("provider", provider.GetProviderName()),
		zap.String("model", modelName),
		zap.Bool("needs_chunking", needsChunking),
		zap.Int("token_count", tokenCount),
		zap.Int("chunk_size", chunkSize),
		zap.Int("estimated_chunks", (tokenCount/chunkSize)+1),
	)

	summary.Status = "processing"
	summary.UpdatedAt = time.Now()
	if err := s.repo.Update(ctx, summary); err != nil {
		s.logger.Warn("failed to set summary to processing",
			zap.String("summary_id", summary.ID),
			zap.Error(err),
		)
	}

	// Determine the largest model context to decide chunking strategy
	largestContext := s.modelSelector.LargestContextLength()
	useRefineChain := needsChunking && largestContext > 0 && tokenCount > largestContext

	switch {
	case needsChunking && useRefineChain:
		// XL content: use refine chain (sequential, context-preserving)
		s.logger.Info("using refine chain for XL content",
			zap.Int("token_count", tokenCount),
			zap.Int("largest_context", largestContext),
		)

		chunkResult, err = s.chunkingStrategy.ProcessChunksRefine(
			ctx,
			content,
			chunkSize,
			chunkOverlap,
			func(ctx context.Context, chunk string, previousSummary string) (string, int, int, error) {
				chunkPrompt, tmplErr := s.executeTemplate(promptTemplate, chunk)
				if tmplErr != nil {
					return "", 0, 0, tmplErr
				}

				// For subsequent chunks, include previous summary as context
				if previousSummary != "" {
					chunkPrompt = fmt.Sprintf(`Previous summary context:

%s

---

Now continue summarizing the next section. Integrate new information with the context above:

%s`, previousSummary, chunkPrompt)
				}

				req := &CompletionRequest{
					Model: modelName,
					Messages: []Message{
						{Role: "user", Content: chunkPrompt},
					},
					Temperature: s.aiConfig.Summarization.Temperature,
					MaxTokens:   s.aiConfig.Summarization.MaxTokens,
				}

				callStartTime := time.Now()
				resp, apiErr := provider.GenerateCompletion(ctx, req)
				duration := int(time.Since(callStartTime).Milliseconds())

				if apiErr != nil {
					_ = s.apiUsageLogger.LogCompletionRequest(
						ctx, userID, summaryID,
						provider.GetProviderName(), modelName, "refine",
						req, &CompletionResponse{}, 0, duration, apiErr,
					)

					return "", 0, 0, apiErr
				}

				cost := s.calculateCost(resp.InputTokens, resp.OutputTokens, modelName, provider.GetProviderName())

				costMu.Lock()
				totalCost += cost
				costMu.Unlock()

				_ = s.apiUsageLogger.LogCompletionRequest(
					ctx, userID, summaryID,
					provider.GetProviderName(), modelName, "refine",
					req, resp, cost, duration, nil,
				)

				return resp.Content, resp.InputTokens, resp.OutputTokens, nil
			},
		)

		if err != nil {
			s.markSummaryFailed(ctx, summary, err, totalCost, startTime)
			return nil, fmt.Errorf("failed to process chunks with refine chain: %w", err)
		}

		summaryContent = chunkResult.FinalSummary
		tokenCount = chunkResult.TotalInputTokens + chunkResult.TotalOutputTokens

	case needsChunking:
		// Process with chunking (map-reduce pattern)
		chunkResult, err = s.chunkingStrategy.ProcessChunks(
			ctx,
			content,
			chunkSize,
			chunkOverlap,
			// Chunk summarize function
			func(ctx context.Context, chunk string) (string, int, int, error) {
				chunkPrompt, tmplErr := s.executeTemplate(promptTemplate, chunk)
				if tmplErr != nil {
					return "", 0, 0, tmplErr
				}

				req := &CompletionRequest{
					Model: modelName,
					Messages: []Message{
						{Role: "user", Content: chunkPrompt},
					},
					Temperature: s.aiConfig.Summarization.Temperature,
					MaxTokens:   s.aiConfig.Summarization.MaxTokens,
				}

				callStartTime := time.Now()
				resp, apiErr := provider.GenerateCompletion(ctx, req)
				duration := int(time.Since(callStartTime).Milliseconds())

				if apiErr != nil {
					_ = s.apiUsageLogger.LogCompletionRequest(
						ctx, userID, summaryID,
						provider.GetProviderName(), modelName, "chunk",
						req, &CompletionResponse{}, 0, duration, apiErr,
					)

					return "", 0, 0, apiErr
				}

				cost := s.calculateCost(resp.InputTokens, resp.OutputTokens, modelName, provider.GetProviderName())

				costMu.Lock()
				totalCost += cost
				costMu.Unlock()

				_ = s.apiUsageLogger.LogCompletionRequest(
					ctx, userID, summaryID,
					provider.GetProviderName(), modelName, "chunk",
					req, resp, cost, duration, nil,
				)

				return resp.Content, resp.InputTokens, resp.OutputTokens, nil
			},
			// Reduce function
			func(ctx context.Context, combinedSummaries string) (string, int, int, error) {
				reducePrompt := fmt.Sprintf(`You are combining partial summaries of a long video transcript into one final summary.

Instructions:
- Merge all key points into a single structured summary
- Use numbered list format
- Preserve all important facts, names, numbers, and conclusions
- Remove duplicates but keep unique details from each section
- Maintain chronological order where applicable
- Respond in the same language as the input summaries

Partial summaries to combine:

%s`, combinedSummaries)

				req := &CompletionRequest{
					Model: modelName,
					Messages: []Message{
						{Role: "user", Content: reducePrompt},
					},
					Temperature: s.aiConfig.Summarization.Temperature,
					MaxTokens:   s.aiConfig.Summarization.MaxTokens,
				}

				callStartTime := time.Now()
				resp, apiErr := provider.GenerateCompletion(ctx, req)
				duration := int(time.Since(callStartTime).Milliseconds())

				if apiErr != nil {
					_ = s.apiUsageLogger.LogCompletionRequest(
						ctx, userID, summaryID,
						provider.GetProviderName(), modelName, "reduce",
						req, &CompletionResponse{}, 0, duration, apiErr,
					)

					return "", 0, 0, apiErr
				}

				cost := s.calculateCost(resp.InputTokens, resp.OutputTokens, modelName, provider.GetProviderName())
				totalCost += cost

				_ = s.apiUsageLogger.LogCompletionRequest(
					ctx, userID, summaryID,
					provider.GetProviderName(), modelName, "reduce",
					req, resp, cost, duration, nil,
				)

				return resp.Content, resp.InputTokens, resp.OutputTokens, nil
			},
		)

		if err != nil {
			s.markSummaryFailed(ctx, summary, err, totalCost, startTime)
			return nil, fmt.Errorf("failed to process chunks: %w", err)
		}

		summaryContent = chunkResult.FinalSummary
		tokenCount = chunkResult.TotalInputTokens + chunkResult.TotalOutputTokens

	default:
		// Process without chunking (single API call)
		chunkResult, err = s.chunkingStrategy.ProcessDirect(
			ctx,
			content,
			func(ctx context.Context, text string) (string, int, int, error) {
				req := &CompletionRequest{
					Model: modelName,
					Messages: []Message{
						{Role: "user", Content: prompt},
					},
					Temperature: s.aiConfig.Summarization.Temperature,
					MaxTokens:   s.aiConfig.Summarization.MaxTokens,
				}

				callStartTime := time.Now()
				resp, err := provider.GenerateCompletion(ctx, req)
				duration := int(time.Since(callStartTime).Milliseconds())

				if err != nil {
					_ = s.apiUsageLogger.LogCompletionRequest(
						ctx, userID, summaryID,
						provider.GetProviderName(), modelName, "summarize",
						req, &CompletionResponse{}, 0, duration, err,
					)
					return "", 0, 0, err
				}

				cost := s.calculateCost(resp.InputTokens, resp.OutputTokens, modelName, provider.GetProviderName())
				totalCost = cost

				_ = s.apiUsageLogger.LogCompletionRequest(
					ctx, userID, summaryID,
					provider.GetProviderName(), modelName, "summarize",
					req, resp, cost, duration, nil,
				)

				return resp.Content, resp.InputTokens, resp.OutputTokens, nil
			},
		)

		if err != nil {
			s.markSummaryFailed(ctx, summary, err, totalCost, startTime)
			return nil, fmt.Errorf("failed to generate summary: %w", err)
		}

		summaryContent = chunkResult.FinalSummary
		tokenCount = chunkResult.TotalInputTokens + chunkResult.TotalOutputTokens
	}

	// Save summary to storage
	storagePath := filepath.Join(subtitle.VideoID, "summaries", fmt.Sprintf("%s.txt", summary.ID))
	if err := s.storage.Put(ctx, storagePath, []byte(summaryContent)); err != nil {
		s.markSummaryFailed(ctx, summary, fmt.Errorf("failed to save summary: %w", err), totalCost, startTime)
		return nil, fmt.Errorf("failed to save summary to storage: %w", err)
	}

	// Update summary with results
	processingTime := int32(time.Since(startTime).Milliseconds())
	summary.StoragePath = storagePath
	summary.TokenCount = int32(tokenCount)
	summary.Cost = totalCost
	summary.ProcessingTime = processingTime
	summary.Status = "completed"
	summary.UpdatedAt = time.Now()

	if err := s.repo.Update(ctx, summary); err != nil {
		return nil, fmt.Errorf("failed to update summary: %w", err)
	}

	s.logger.Info("summary generation completed",
		zap.String("summary_id", summary.ID),
		zap.Int("token_count", tokenCount),
		zap.Float64("cost", totalCost),
		zap.Int32("processing_time_ms", processingTime),
		zap.Int("chunks", chunkResult.ChunkCount),
	)

	return summary, nil
}

// GetOrCreateSummary checks cache for existing summary or creates new one.
// Returns existing completed summary if found, otherwise creates pending summary.
//
// Parameters:
//   - ctx: The context for the operation
//   - subtitleID: The ID of the subtitle
//   - templateID: The ID of the prompt template
//   - language: The language for the summary
//
// Returns:
//   - *model.Summary: Cached or new summary record
//   - bool: Whether summary was found in cache
//   - error: Any error that occurred
func (s *SummaryService) GetOrCreateSummary(
	ctx context.Context,
	subtitleID int64,
	templateID int64,
	language string,
) (*model.Summary, bool, error) {
	// Check for existing summary (completed or in-flight) for the same params.
	existing, err := s.repo.GetLatestBySubtitleTemplateLanguage(ctx, subtitleID, templateID, language)
	if err == nil && existing != nil {
		if existing.Status == "completed" {
			s.logger.Info("found cached summary",
				zap.String("summary_id", existing.ID),
				zap.Int64("subtitle_id", subtitleID),
			)
			return existing, true, nil
		}
		if existing.Status == "pending" || existing.Status == "processing" {
			s.logger.Info("found in-flight summary",
				zap.String("summary_id", existing.ID),
				zap.Int64("subtitle_id", subtitleID),
				zap.String("status", existing.Status),
			)
			return existing, false, nil
		}
	}

	// Create new pending summary
	summary := &model.Summary{
		SubtitleID:       subtitleID,
		Language:         language,
		PromptTemplateID: templateID,
		Status:           "pending",
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}

	latestRevision, err := s.repo.GetLatestRevision(ctx, subtitleID, templateID)
	if err == nil {
		summary.RevisionNumber = latestRevision + 1
	} else {
		summary.RevisionNumber = 1
	}

	if s.providerFactory != nil {
		if provider, err := s.providerFactory.GetDefaultProvider(); err == nil {
			summary.Provider = provider.GetProviderName()
		}
	}
	if summary.Provider == "" {
		summary.Provider = s.aiConfig.DefaultProvider
	}
	summary.Model = s.aiConfig.Summarization.DefaultModel

	if err := s.repo.Create(ctx, summary); err != nil {
		// Handle race with unique in-flight constraint.
		if strings.Contains(err.Error(), "UNIQUE") || strings.Contains(err.Error(), "unique") {
			existing, fetchErr := s.repo.GetLatestBySubtitleTemplateLanguage(ctx, subtitleID, templateID, language)
			if fetchErr == nil && existing != nil {
				if existing.Status == "completed" {
					return existing, true, nil
				}
				if existing.Status == "pending" || existing.Status == "processing" {
					return existing, false, nil
				}
			}
		}
		return nil, false, fmt.Errorf("failed to create summary: %w", err)
	}

	s.logger.Info("created new summary record",
		zap.String("summary_id", summary.ID),
		zap.Int64("subtitle_id", subtitleID),
	)

	return summary, false, nil
}

func (s *SummaryService) parseTemplate(templateStr string, language string) (*template.Template, error) {
	normalized := s.normalizeTemplate(templateStr, language)
	tmpl, err := template.New("prompt").Parse(normalized)
	if err != nil {
		return nil, fmt.Errorf("failed to parse template: %w", err)
	}
	return tmpl, nil
}

func (s *SummaryService) executeTemplate(tmpl *template.Template, content string) (string, error) {
	var buf bytes.Buffer
	data := map[string]string{
		"Content": content,
	}

	if err := tmpl.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("failed to execute template: %w", err)
	}

	return buf.String(), nil
}

func (s *SummaryService) normalizeTemplate(templateStr string, language string) string {
	if !strings.Contains(templateStr, "{{.Content}}") {
		templateStr = templateStr + "\n\n{{.Content}}"
	}
	if strings.TrimSpace(language) != "" {
		templateStr = templateStr + "\n\nRespond in language: " + language
	}
	return templateStr
}


// autoSelectModel picks the optimal model for the content size if modelName is empty.
// Returns the (potentially updated) modelName and provider.
func (s *SummaryService) autoSelectModel(modelName string, provider AIProvider, contentTokenCount int, promptOverheadTokens int) (string, AIProvider) {
	if modelName != "" {
		return modelName, provider
	}

	selected := s.modelSelector.SelectModel(contentTokenCount, promptOverheadTokens, s.aiConfig.Summarization.MaxTokens)
	if selected == nil {
		return s.aiConfig.Summarization.DefaultModel, provider
	}

	modelName = selected.Name

	if selected.Provider != provider.GetProviderName() {
		newProvider, err := s.providerFactory.GetProvider(selected.Provider)
		if err == nil {
			provider = newProvider
		}
	}

	s.logger.Info("auto-selected model for summarization",
		zap.String("model", modelName),
		zap.String("provider", selected.Provider),
		zap.Int("content_tokens", contentTokenCount),
		zap.Int("context_length", selected.ContextLength),
		zap.Bool("free", selected.IsFree),
	)

	return modelName, provider
}

func (s *SummaryService) effectiveChunkingLimits(providerName string, modelName string, promptOverheadTokens int) (int, int) {
	chunkSize := s.aiConfig.Summarization.Chunking.ChunkSize
	threshold := s.aiConfig.Summarization.Chunking.Threshold
	contextLength := s.getModelContextLength(providerName, modelName)
	if contextLength <= 0 {
		return chunkSize, threshold
	}

	maxInputTokens := contextLength - s.aiConfig.Summarization.MaxTokens - promptOverheadTokens
	if maxInputTokens <= 0 {
		s.logger.Warn("prompt overhead exceeds model context length",
			zap.String("provider", providerName),
			zap.String("model", modelName),
			zap.Int("context_length", contextLength),
			zap.Int("prompt_overhead_tokens", promptOverheadTokens),
			zap.Int("max_tokens", s.aiConfig.Summarization.MaxTokens),
		)
		return chunkSize, threshold
	}

	if chunkSize <= 0 || maxInputTokens < chunkSize {
		chunkSize = maxInputTokens
	}
	if threshold <= 0 || maxInputTokens < threshold {
		threshold = maxInputTokens
	}

	return chunkSize, threshold
}

func (s *SummaryService) getModelContextLength(providerName string, modelName string) int {
	var providerConfig config.ProviderConfig

	switch providerName {
	case "openai":
		providerConfig = s.aiConfig.OpenAI
	case "openrouter":
		providerConfig = s.aiConfig.OpenRouter
	default:
		return 0
	}

	for _, modelConfig := range providerConfig.Models {
		if modelConfig.Name == modelName {
			return modelConfig.ContextLength
		}
	}

	return 0
}

func (s *SummaryService) markSummaryFailed(ctx context.Context, summary *model.Summary, err error, totalCost float64, startTime time.Time) {
	summary.Status = "failed"
	summary.Error = model.SanitizeSummaryError(err)
	summary.Cost = totalCost
	summary.ProcessingTime = int32(time.Since(startTime).Milliseconds())
	summary.UpdatedAt = time.Now()
	_ = s.repo.Update(ctx, summary)
}

// calculateCost calculates the cost of an API call based on token usage.
// Looks up pricing from config based on provider and model.
func (s *SummaryService) calculateCost(inputTokens, outputTokens int, modelName, providerName string) float64 {
	var providerConfig config.ProviderConfig

	switch providerName {
	case "openai":
		providerConfig = s.aiConfig.OpenAI
	case "openrouter":
		providerConfig = s.aiConfig.OpenRouter
	default:
		s.logger.Warn("unknown provider for cost calculation",
			zap.String("provider", providerName),
		)
		return 0.0
	}

	// Find model pricing
	for _, modelConfig := range providerConfig.Models {
		if modelConfig.Name == modelName {
			inputCost := float64(inputTokens) * modelConfig.InputPrice
			outputCost := float64(outputTokens) * modelConfig.OutputPrice
			totalCost := inputCost + outputCost

			s.logger.Debug("calculated cost",
				zap.String("model", modelName),
				zap.Int("input_tokens", inputTokens),
				zap.Int("output_tokens", outputTokens),
				zap.Float64("input_cost", inputCost),
				zap.Float64("output_cost", outputCost),
				zap.Float64("total_cost", totalCost),
			)

			return totalCost
		}
	}

	s.logger.Warn("model pricing not found",
		zap.String("provider", providerName),
		zap.String("model", modelName),
	)
	return 0.0
}

// RunSummaryGenerationStream generates a summary with real-time streaming via onChunk callback.
// It performs model auto-selection, then streams the AI response token-by-token.
// For chunked content, it falls back to non-streaming generation.
// The full response is accumulated and saved to storage on completion.
func (s *SummaryService) RunSummaryGenerationStream(
	ctx context.Context,
	summaryID string,
	subtitleID int64,
	templateID int64,
	language string,
	onChunk func(content string),
) error {
	startTime := time.Now()

	// Get subtitle
	subtitle, err := s.subtitleRepo.GetByID(ctx, subtitleID)
	if err != nil {
		return fmt.Errorf("failed to get subtitle: %w", err)
	}

	if language == "" {
		language = "en"
	}

	// Get provider
	provider, err := s.providerFactory.GetDefaultProvider()
	if err != nil {
		return fmt.Errorf("failed to get AI provider: %w", err)
	}

	// Load content
	subtitlePath := filepath.Join(subtitle.VideoID, "subtitle.txt")

	contentBytes, err := s.storage.Get(ctx, subtitlePath)
	if err != nil {
		return fmt.Errorf("failed to load subtitle content: %w", err)
	}

	content := string(contentBytes)

	// Load and prepare template
	promptTemplate, err := s.promptRepo.Get(ctx, templateID)
	if err != nil {
		return fmt.Errorf("failed to load prompt template: %w", err)
	}

	parsedTemplate, err := s.parseTemplate(promptTemplate.Content, language)
	if err != nil {
		return fmt.Errorf("failed to parse template: %w", err)
	}

	prompt, err := s.executeTemplate(parsedTemplate, content)
	if err != nil {
		return fmt.Errorf("failed to render template: %w", err)
	}

	promptWithoutContent, err := s.executeTemplate(parsedTemplate, "")
	if err != nil {
		return fmt.Errorf("failed to render base template: %w", err)
	}

	promptOverheadTokens, err := s.tokenCounter.CountTokens(promptWithoutContent)
	if err != nil {
		return fmt.Errorf("failed to count prompt tokens: %w", err)
	}

	contentTokenCount, err := s.tokenCounter.CountTokens(content)
	if err != nil {
		return fmt.Errorf("failed to count content tokens: %w", err)
	}

	// Auto-select model
	var modelName string

	modelName, provider = s.autoSelectModel(modelName, provider, contentTokenCount, promptOverheadTokens)

	// Get summary record
	summary, err := s.repo.Get(ctx, summaryID)
	if err != nil {
		return fmt.Errorf("failed to get summary: %w", err)
	}

	summary.Status = "processing"
	summary.Provider = provider.GetProviderName()
	summary.Model = modelName
	summary.UpdatedAt = time.Now()
	_ = s.repo.Update(ctx, summary)

	// Check if content needs chunking
	_, chunkThreshold := s.effectiveChunkingLimits(provider.GetProviderName(), modelName, promptOverheadTokens)
	needsChunking := s.aiConfig.Summarization.Chunking.Enabled && contentTokenCount > chunkThreshold

	if needsChunking {
		// For chunked content, fall back to non-streaming generation
		// and send the result as one chunk
		s.logger.Info("streaming fallback to non-streaming for chunked content",
			zap.String("summary_id", summaryID),
			zap.Int("content_tokens", contentTokenCount),
		)

		result, genErr := s.GenerateSummaryWithTemplateForSummaryID(
			ctx, summaryID, subtitleID, templateID, language, "", "",
		)
		if genErr != nil {
			return genErr
		}

		// Load generated content and stream it
		if result.StoragePath != "" {
			generatedBytes, loadErr := s.storage.Get(ctx, result.StoragePath)
			if loadErr == nil {
				onChunk(string(generatedBytes))
			}
		}

		return nil
	}

	// Stream with single API call
	streamingProvider, isStreaming := provider.(StreamingAIProvider)
	if !isStreaming || !streamingProvider.SupportsStreaming() {
		return s.streamFallbackNonStreaming(ctx, summaryID, subtitleID, templateID, language, modelName, onChunk)
	}

	return s.streamWithProvider(ctx, streamingProvider, summary, subtitle, prompt, modelName, provider, startTime, onChunk)
}

func (s *SummaryService) streamFallbackNonStreaming(
	ctx context.Context,
	summaryID string,
	subtitleID int64,
	templateID int64,
	language string,
	modelName string,
	onChunk func(content string),
) error {
	s.logger.Info("provider doesn't support streaming, using non-streaming fallback",
		zap.String("summary_id", summaryID),
	)

	result, genErr := s.GenerateSummaryWithTemplateForSummaryID(
		ctx, summaryID, subtitleID, templateID, language, "", modelName,
	)
	if genErr != nil {
		return genErr
	}

	if result.StoragePath != "" {
		generatedBytes, loadErr := s.storage.Get(ctx, result.StoragePath)
		if loadErr == nil {
			onChunk(string(generatedBytes))
		}
	}

	return nil
}

func (s *SummaryService) streamWithProvider(
	ctx context.Context,
	streamingProvider StreamingAIProvider,
	summary *model.Summary,
	subtitle *model.Subtitle,
	prompt string,
	modelName string,
	provider AIProvider,
	startTime time.Time,
	onChunk func(content string),
) error {
	req := &CompletionRequest{
		Model: modelName,
		Messages: []Message{
			{Role: "user", Content: prompt},
		},
		Temperature: s.aiConfig.Summarization.Temperature,
		MaxTokens:   s.aiConfig.Summarization.MaxTokens,
	}

	chunks := make(chan StreamChunk, 64)

	var (
		streamErr                          error
		accumulated                        strings.Builder
		totalInputTokens, totalOutputTokens int
	)

	// Start streaming in goroutine
	go func() {
		streamErr = streamingProvider.GenerateCompletionStream(ctx, req, chunks)
	}()

	// Read chunks and forward to callback
	for chunk := range chunks {
		if chunk.Error != nil {
			s.markSummaryFailed(ctx, summary, chunk.Error, 0, startTime)
			return chunk.Error
		}

		if chunk.Content != "" {
			accumulated.WriteString(chunk.Content)
			onChunk(chunk.Content)
		}

		if chunk.InputTokens > 0 {
			totalInputTokens = chunk.InputTokens
		}

		if chunk.OutputTokens > 0 {
			totalOutputTokens = chunk.OutputTokens
		}
	}

	if streamErr != nil {
		s.markSummaryFailed(ctx, summary, streamErr, 0, startTime)
		return streamErr
	}

	summaryContent := accumulated.String()
	if summaryContent == "" {
		emptyErr := fmt.Errorf("streaming produced empty response")
		s.markSummaryFailed(ctx, summary, emptyErr, 0, startTime)

		return emptyErr
	}

	// Save to storage
	storagePath := filepath.Join(subtitle.VideoID, "summaries", fmt.Sprintf("%s.txt", summary.ID))
	if err := s.storage.Put(ctx, storagePath, []byte(summaryContent)); err != nil {
		s.markSummaryFailed(ctx, summary, fmt.Errorf("failed to save summary: %w", err), 0, startTime)
		return fmt.Errorf("failed to save summary: %w", err)
	}

	// Calculate cost
	totalCost := s.calculateCost(totalInputTokens, totalOutputTokens, modelName, provider.GetProviderName())

	// Update summary record
	processingTime := int32(time.Since(startTime).Milliseconds())
	summary.StoragePath = storagePath
	summary.TokenCount = int32(totalInputTokens + totalOutputTokens)
	summary.Cost = totalCost
	summary.ProcessingTime = processingTime
	summary.Status = "completed"
	summary.UpdatedAt = time.Now()

	if err := s.repo.Update(ctx, summary); err != nil {
		return fmt.Errorf("failed to update summary: %w", err)
	}

	// Log API usage
	var userID *int64

	if subtitle.UserID > 0 {
		uid := subtitle.UserID
		userID = &uid
	}

	summaryID := summary.ID

	_ = s.apiUsageLogger.LogCompletionRequest(
		ctx, userID, &summaryID,
		provider.GetProviderName(), modelName, "stream",
		req, &CompletionResponse{
			Content:      summaryContent,
			InputTokens:  totalInputTokens,
			OutputTokens: totalOutputTokens,
		}, totalCost, int(processingTime), nil,
	)

	s.logger.Info("streaming summary generation completed",
		zap.String("summary_id", summaryID),
		zap.Int("total_tokens", totalInputTokens+totalOutputTokens),
		zap.Float64("cost", totalCost),
		zap.Int32("processing_time_ms", processingTime),
	)

	return nil
}
