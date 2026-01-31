// Package service provides business logic implementation for the application.
package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"sync"
	"text/template"
	"time"

	"github.com/Jacke/downsum/internal/config"
	"github.com/Jacke/downsum/internal/model"
	"github.com/Jacke/downsum/internal/repository"
	"github.com/Jacke/downsum/internal/storage"
	"github.com/sashabaranov/go-openai"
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
	logger           *zap.Logger
	aiConfig         config.AIConfig
	statusSvc        *StatusService

	// Deprecated: Use providerFactory instead
	openaiClient *openai.Client
	apiURL       string
	httpClient   *http.Client
	apiKey       string
	model        string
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
		logger:           logger,
		aiConfig:         aiConfig,
		statusSvc:        statusSvc,
	}
}

// NewSummaryServiceLegacy creates a SummaryService using the old constructor signature.
// Deprecated: Use NewSummaryService with provider abstraction instead.
func NewSummaryServiceLegacy(
	repo repository.SummaryRepository,
	subtitleRepo repository.SubtitleRepository,
	promptRepo repository.PromptTemplateRepository,
	storage storage.Storage,
	openaiClient *openai.Client,
	logger *zap.Logger,
	apiURL string,
	statusSvc *StatusService,
	httpClient *http.Client,
	apiKey string,
	model string,
) *SummaryService {
	return &SummaryService{
		repo:         repo,
		subtitleRepo: subtitleRepo,
		promptRepo:   promptRepo,
		storage:      storage,
		openaiClient: openaiClient,
		logger:       logger,
		apiURL:       apiURL,
		statusSvc:    statusSvc,
		httpClient:   httpClient,
		apiKey:       apiKey,
		model:        model,
	}
}

// GenerateSummary creates a new summary from the provided text content.
// It uses an AI model to generate a concise summary and stores it in the database.
//
// Parameters:
//   - ctx: The context for the operation
//   - subtitleID: The ID of the subtitle to summarize
//   - text: The text content to summarize
//
// Returns:
//   - *model.Summary: The generated summary
//   - error: Any error that occurred during generation
func (s *SummaryService) GenerateSummary(ctx context.Context, subtitleID int64, text string) (*model.Summary, error) {
	// Create initial status
	s.statusSvc.UpdateSummaryStatus(subtitleID, model.StatusTypeProcessing, 0, "")

	// Prepare request to AI API
	reqBody := map[string]interface{}{
		"text":       text,
		"max_length": 200,
	}
	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		s.statusSvc.UpdateSummaryStatus(subtitleID, model.StatusTypeError, 0, fmt.Sprintf("Failed to prepare request: %v", err))
		return nil, fmt.Errorf("failed to prepare request: %w", err)
	}

	// Create HTTP request
	req, err := http.NewRequestWithContext(ctx, "POST", s.apiURL, strings.NewReader(string(jsonBody)))
	if err != nil {
		s.statusSvc.UpdateSummaryStatus(subtitleID, model.StatusTypeError, 0, fmt.Sprintf("Failed to create request: %v", err))
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Set headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", s.apiKey))

	// Update progress
	s.statusSvc.UpdateSummaryStatus(subtitleID, model.StatusTypeProcessing, 30, "")

	// Send request
	resp, err := s.httpClient.Do(req)
	if err != nil {
		s.statusSvc.UpdateSummaryStatus(subtitleID, model.StatusTypeError, 0, fmt.Sprintf("Failed to send request: %v", err))
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// Update progress
	s.statusSvc.UpdateSummaryStatus(subtitleID, model.StatusTypeProcessing, 60, "")

	// Read response
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		s.statusSvc.UpdateSummaryStatus(subtitleID, model.StatusTypeError, 0, fmt.Sprintf("Failed to read response: %v", err))
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	// Parse response
	var result struct {
		Summary string `json:"summary"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		s.statusSvc.UpdateSummaryStatus(subtitleID, model.StatusTypeError, 0, fmt.Sprintf("Failed to parse response: %v", err))
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	// Update progress
	s.statusSvc.UpdateSummaryStatus(subtitleID, model.StatusTypeProcessing, 90, "")

	// Create summary
	summary := &model.Summary{
		SubtitleID:       subtitleID,
		Language:         "en", // TODO: Get from parameters
		PromptTemplateID: 1,    // TODO: Get from parameters
		RevisionNumber:   1,    // TODO: Get from repository
		StoragePath:      "",   // TODO: Save to storage and get path
		TokenCount:       0,    // TODO: Calculate from result
		ProcessingTime:   0,    // TODO: Calculate from start time
		Status:           string(model.StatusTypeCompleted),
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}

	// Save to repository
	if err := s.repo.Create(ctx, summary); err != nil {
		s.statusSvc.UpdateSummaryStatus(subtitleID, model.StatusTypeError, 0, fmt.Sprintf("Failed to save summary: %v", err))
		return nil, fmt.Errorf("failed to save summary: %w", err)
	}

	// Update final status
	s.statusSvc.UpdateSummaryStatus(subtitleID, model.StatusTypeCompleted, 100, "")

	return summary, nil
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

	// Get the subtitle content
	subtitle, err := s.subtitleRepo.GetByID(ctx, originalSummary.SubtitleID)
	if err != nil {
		return nil, fmt.Errorf("failed to get subtitle: %w", err)
	}

	// Generate new summary content
	content, err := s.storage.Get(ctx, filepath.Join(subtitle.VideoID, "subtitle.txt"))
	if err != nil {
		return nil, fmt.Errorf("failed to get subtitle content: %w", err)
	}

	// Update status to processing
	s.statusSvc.UpdateSummaryStatus(newSummary.SubtitleID, model.StatusTypeProcessing, 0, "")

	// Generate new summary
	summary, err := s.GenerateSummary(ctx, newSummary.SubtitleID, string(content))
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

	// Use default model if not specified
	if modelName == "" {
		modelName = s.aiConfig.Summarization.DefaultModel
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

	// Use default model if not specified
	if modelName == "" {
		modelName = s.aiConfig.Summarization.DefaultModel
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
	)

	summary.Status = "processing"
	summary.UpdatedAt = time.Now()
	if err := s.repo.Update(ctx, summary); err != nil {
		s.logger.Warn("failed to set summary to processing",
			zap.String("summary_id", summary.ID),
			zap.Error(err),
		)
	}

	if needsChunking {
		// Process with chunking (map-reduce pattern)
		chunkResult, err = s.chunkingStrategy.ProcessChunks(
			ctx,
			content,
			chunkSize,
			chunkOverlap,
			// Chunk summarize function
			func(ctx context.Context, chunk string) (string, int, int, error) {
				// Render chunk template
				chunkPrompt, err := s.executeTemplate(promptTemplate, chunk)
				if err != nil {
					return "", 0, 0, err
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
				resp, err := provider.GenerateCompletion(ctx, req)
				duration := int(time.Since(callStartTime).Milliseconds())

				if err != nil {
					// Log failed API call
					_ = s.apiUsageLogger.LogCompletionRequest(
						ctx, userID, summaryID,
						provider.GetProviderName(), modelName, "chunk",
						req, &CompletionResponse{}, 0, duration, err,
					)
					return "", 0, 0, err
				}

				// Calculate cost for this chunk
				cost := s.calculateCost(resp.InputTokens, resp.OutputTokens, modelName, provider.GetProviderName())
				costMu.Lock()
				totalCost += cost
				costMu.Unlock()

				// Log successful API call
				_ = s.apiUsageLogger.LogCompletionRequest(
					ctx, userID, summaryID,
					provider.GetProviderName(), modelName, "chunk",
					req, resp, cost, duration, nil,
				)

				return resp.Content, resp.InputTokens, resp.OutputTokens, nil
			},
			// Reduce function
			func(ctx context.Context, combinedSummaries string) (string, int, int, error) {
				// TODO: Find reduce template by name once GetByName is implemented
				// For now, use fallback prompt
				var reducePrompt string
				// Fallback: use generic reduction prompt
				reducePrompt = fmt.Sprintf("Combine the following summaries into a single coherent summary:\n\n%s", combinedSummaries)

				req := &CompletionRequest{
					Model: modelName,
					Messages: []Message{
						{Role: "user", Content: reducePrompt},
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
						provider.GetProviderName(), modelName, "reduce",
						req, &CompletionResponse{}, 0, duration, err,
					)
					return "", 0, 0, err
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

	} else {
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

// renderTemplate renders a prompt template with content.
// Replaces {{.Content}} placeholder with actual content.
func (s *SummaryService) renderTemplate(templateStr string, content string, language string) (string, error) {
	tmpl, err := s.parseTemplate(templateStr, language)
	if err != nil {
		return "", err
	}

	return s.executeTemplate(tmpl, content)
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
