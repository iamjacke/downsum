package service

import (
	"context"
	"fmt"
	"path/filepath"
	"time"

	"github.com/Jacke/downsub/internal/model"
	"github.com/Jacke/downsub/internal/repository"
	"github.com/Jacke/downsub/internal/storage"
	"github.com/sashabaranov/go-openai"
	"go.uber.org/zap"
)

// SummaryService handles business logic for summaries
type SummaryService struct {
	summaryRepo        repository.SummaryRepository
	subtitleRepo       model.SubtitleRepository
	promptTemplateRepo repository.PromptTemplateRepository
	storage            storage.Storage
	openaiClient       *openai.Client
	logger             *zap.Logger
	promptTemplate     string
}

// NewSummaryService creates a new SummaryService instance
func NewSummaryService(
	summaryRepo repository.SummaryRepository,
	subtitleRepo model.SubtitleRepository,
	promptTemplateRepo repository.PromptTemplateRepository,
	storage storage.Storage,
	openaiClient *openai.Client,
	logger *zap.Logger,
	promptTemplate string,
) *SummaryService {
	return &SummaryService{
		summaryRepo:        summaryRepo,
		subtitleRepo:       subtitleRepo,
		promptTemplateRepo: promptTemplateRepo,
		storage:            storage,
		openaiClient:       openaiClient,
		logger:             logger,
		promptTemplate:     promptTemplate,
	}
}

// GenerateSummary generates a new summary for a subtitle
func (s *SummaryService) GenerateSummary(ctx context.Context, subtitleID int64, language string, promptTemplateID int64, subtitleContent string) (*model.Summary, error) {
	// Get the latest revision number
	revision, err := s.summaryRepo.GetLatestRevision(ctx, subtitleID, promptTemplateID)
	if err != nil {
		return nil, fmt.Errorf("failed to get latest revision: %w", err)
	}
	revision++

	// Create storage path for the summary
	storagePath := filepath.Join(
		"summaries",
		fmt.Sprintf("%d", subtitleID),
		language,
		fmt.Sprintf("%d", promptTemplateID),
		fmt.Sprintf("summary_%d.txt", revision),
	)

	// Create summary record
	summary := &model.Summary{
		SubtitleID:       subtitleID,
		Language:         language,
		PromptTemplateID: promptTemplateID,
		RevisionNumber:   revision,
		StoragePath:      storagePath,
		Status:           "processing",
	}

	// Save initial record
	if err := s.summaryRepo.Create(ctx, summary); err != nil {
		return nil, fmt.Errorf("failed to create summary record: %w", err)
	}

	// Create the prompt using the template
	prompt := fmt.Sprintf(s.promptTemplate, subtitleContent)

	// Call OpenAI API to generate the summary
	resp, err := s.openaiClient.CreateChatCompletion(
		ctx,
		openai.ChatCompletionRequest{
			Model: openai.GPT4,
			Messages: []openai.ChatCompletionMessage{
				{
					Role:    openai.ChatMessageRoleUser,
					Content: prompt,
				},
			},
		},
	)
	if err != nil {
		summary.Status = "failed"
		summary.Error = err.Error()
		if updateErr := s.summaryRepo.Update(ctx, summary); updateErr != nil {
			s.logger.Error("failed to update summary status",
				zap.Error(updateErr),
				zap.Int64("summary_id", summary.ID))
		}
		return nil, fmt.Errorf("failed to generate summary: %w", err)
	}

	generatedContent := resp.Choices[0].Message.Content

	// Save content to storage
	if err := s.storage.Put(ctx, storagePath, []byte(generatedContent)); err != nil {
		summary.Status = "failed"
		summary.Error = err.Error()
		if updateErr := s.summaryRepo.Update(ctx, summary); updateErr != nil {
			s.logger.Error("failed to update summary status",
				zap.Error(updateErr),
				zap.Int64("summary_id", summary.ID))
		}
		return nil, fmt.Errorf("failed to save summary content: %w", err)
	}

	// Update summary record with success status
	summary.Status = "completed"
	summary.TokenCount = int32(len(generatedContent) / 4) // Rough estimate of token count
	if err := s.summaryRepo.Update(ctx, summary); err != nil {
		return nil, fmt.Errorf("failed to update summary record: %w", err)
	}

	return summary, nil
}

// GetSummary retrieves a summary by ID
func (s *SummaryService) GetSummary(ctx context.Context, id int64) (*model.Summary, error) {
	return s.summaryRepo.Get(ctx, id)
}

// GetSummaryBySubtitleAndTemplate retrieves a summary by subtitle and template
func (s *SummaryService) GetSummaryBySubtitleAndTemplate(ctx context.Context, subtitleID int64, templateID int64) (*model.Summary, error) {
	return s.summaryRepo.GetBySubtitleAndTemplate(ctx, subtitleID, templateID)
}

// ListSummariesBySubtitle retrieves all summaries for a subtitle
func (s *SummaryService) ListSummariesBySubtitle(ctx context.Context, subtitleID int64) ([]*model.Summary, error) {
	return s.summaryRepo.ListBySubtitle(ctx, subtitleID)
}

// CreateSummary creates a new summary
func (s *SummaryService) CreateSummary(ctx context.Context, summary *model.Summary) error {
	// Get the latest revision number
	latestRevision, err := s.summaryRepo.GetLatestRevision(ctx, summary.SubtitleID, summary.PromptTemplateID)
	if err != nil {
		return fmt.Errorf("failed to get latest revision: %w", err)
	}

	// Set the new revision number
	summary.RevisionNumber = latestRevision + 1
	summary.Status = "pending"
	summary.CreatedAt = time.Now()
	summary.UpdatedAt = time.Now()

	return s.summaryRepo.Create(ctx, summary)
}

// UpdateSummary updates an existing summary
func (s *SummaryService) UpdateSummary(ctx context.Context, summary *model.Summary) error {
	summary.UpdatedAt = time.Now()
	return s.summaryRepo.Update(ctx, summary)
}

// DeleteSummary deletes a summary
func (s *SummaryService) DeleteSummary(ctx context.Context, id int64) error {
	return s.summaryRepo.Delete(ctx, id)
}

// RegenerateSummary повторно генерирует summary по его ID
func (s *SummaryService) RegenerateSummary(ctx context.Context, summaryID int64) (*model.Summary, error) {
	summary, err := s.GetSummary(ctx, summaryID)
	if err != nil {
		return nil, err
	}
	if summary == nil {
		return nil, fmt.Errorf("summary not found")
	}

	subtitle, err := s.subtitleRepo.Get(ctx, summary.SubtitleID)
	if err != nil {
		return nil, fmt.Errorf("subtitle not found: %w", err)
	}

	// Получаем путь к файлу субтитров (например, srt)
	storagePath := filepath.Join("subtitles", subtitle.VideoID, "subtitle.srt")
	subtitleContent, err := s.storage.Get(ctx, storagePath)
	if err != nil {
		return nil, fmt.Errorf("failed to get subtitle content: %w", err)
	}

	// Генерируем summary с использованием полученного контента
	return s.GenerateSummary(ctx, summary.SubtitleID, summary.Language, summary.PromptTemplateID, string(subtitleContent))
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

	if err := s.summaryRepo.Create(ctx, summary); err != nil {
		return nil, fmt.Errorf("failed to create summary: %w", err)
	}

	// TODO: Implement OpenAI summary generation
	// This is a placeholder for the actual implementation
	summary.Status = "completed"
	summary.StoragePath = filepath.Join(subtitle.VideoID, "summary.txt")

	if err := s.summaryRepo.Update(ctx, summary); err != nil {
		return nil, fmt.Errorf("failed to update summary: %w", err)
	}

	return summary, nil
}
