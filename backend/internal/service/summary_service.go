// Package service provides business logic implementation for the application.
package service

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"time"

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
	repo         repository.SummaryRepository
	subtitleRepo repository.SubtitleRepository
	promptRepo   repository.PromptTemplateRepository
	storage      storage.Storage
	openaiClient *openai.Client
	logger       *zap.Logger
	apiURL       string
	statusSvc    *StatusService
	httpClient   *http.Client
	apiKey       string
	model        string
}

// NewSummaryService creates a new instance of SummaryService.
// It requires a logger for logging operations, a storage service for persistence,
// a status service for tracking progress, and configuration for the AI API.
//
// Parameters:
//   - logger: The logger instance for logging operations
//   - storage: The storage service for persistence
//   - status: The status service for tracking progress
//   - apiURL: The URL of the AI API endpoint
//   - apiKey: The API key for authentication
//
// Returns:
//   - *SummaryService: A new SummaryService instance
func NewSummaryService(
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
func (s *SummaryService) GetSummary(ctx context.Context, summaryID int64) (*model.Summary, error) {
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
func (s *SummaryService) DeleteSummary(ctx context.Context, summaryID int64) error {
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
func (s *SummaryService) RegenerateSummary(ctx context.Context, summaryID int64) (*model.Summary, error) {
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
