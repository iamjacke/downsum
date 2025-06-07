package service

import (
	"context"
	"fmt"
	"os"
	"strconv"

	"github.com/Jacke/downsub/internal/model"
	"github.com/Jacke/downsub/internal/repository"
	"github.com/Jacke/downsub/internal/storage"
	"go.uber.org/zap"
)

// SubtitleService handles business logic for subtitles
type SubtitleService struct {
	subtitleRepo       repository.SubtitleRepository
	summaryRepo        repository.SummaryRepository
	promptTemplateRepo repository.PromptTemplateRepository
	storage            storage.Storage
	logger             *zap.Logger
}

// NewSubtitleService creates a new SubtitleService instance
func NewSubtitleService(
	subtitleRepo repository.SubtitleRepository,
	summaryRepo repository.SummaryRepository,
	promptTemplateRepo repository.PromptTemplateRepository,
	storage storage.Storage,
	logger *zap.Logger,
) *SubtitleService {
	return &SubtitleService{
		subtitleRepo:       subtitleRepo,
		summaryRepo:        summaryRepo,
		promptTemplateRepo: promptTemplateRepo,
		storage:            storage,
		logger:             logger,
	}
}

// GetSubtitles retrieves all subtitles
func (s *SubtitleService) GetSubtitles(ctx context.Context) ([]*model.Subtitle, error) {
	return s.subtitleRepo.List(ctx)
}

// GetSubtitle retrieves a subtitle by video ID
func (s *SubtitleService) GetSubtitle(ctx context.Context, videoID string) (*model.Subtitle, error) {
	return s.subtitleRepo.GetByVideoID(ctx, videoID)
}

// GetSubtitleByID retrieves a subtitle by its ID
func (s *SubtitleService) GetSubtitleByID(ctx context.Context, id string) (*model.Subtitle, error) {
	intID, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("invalid subtitle id: %w", err)
	}
	return s.subtitleRepo.Get(ctx, intID)
}

// CreateSubtitle creates a new subtitle
func (s *SubtitleService) CreateSubtitle(ctx context.Context, subtitle *model.Subtitle) error {
	if os.Getenv("ENV") == "DEV" {
		subtitle.UserID = 1
	}
	return s.subtitleRepo.Create(ctx, subtitle)
}

// UpdateSubtitle updates an existing subtitle
func (s *SubtitleService) UpdateSubtitle(ctx context.Context, subtitle *model.Subtitle) error {
	return s.subtitleRepo.Update(ctx, subtitle)
}

// DeleteSubtitle deletes a subtitle
func (s *SubtitleService) DeleteSubtitle(ctx context.Context, videoID string) error {
	subtitle, err := s.subtitleRepo.GetByVideoID(ctx, videoID)
	if err != nil {
		return err
	}

	// Delete from storage
	if err := s.storage.Delete(ctx, subtitle.URL); err != nil {
		return fmt.Errorf("failed to delete subtitle from storage: %w", err)
	}

	// Delete all associated summaries first
	summaries, err := s.summaryRepo.ListBySubtitle(ctx, subtitle.ID)
	if err != nil {
		return fmt.Errorf("failed to list summaries: %w", err)
	}

	for _, summary := range summaries {
		if err := s.summaryRepo.Delete(ctx, summary.ID); err != nil {
			return fmt.Errorf("failed to delete summary %d: %w", summary.ID, err)
		}
	}

	// Delete from database
	return s.subtitleRepo.Delete(ctx, subtitle.ID)
}

// HasSubtitles checks if a subtitle exists for a video
func (s *SubtitleService) HasSubtitles(ctx context.Context, videoID string) bool {
	subtitle, err := s.subtitleRepo.GetByVideoID(ctx, videoID)
	return err == nil && subtitle != nil
}

func (s *SubtitleService) GetSubtitleWithSummaries(ctx context.Context, id int64) (*model.Subtitle, []*model.Summary, error) {
	subtitle, err := s.subtitleRepo.Get(ctx, id)
	if err != nil {
		return nil, nil, err
	}

	summaries, err := s.summaryRepo.ListBySubtitle(ctx, id)
	if err != nil {
		return nil, nil, err
	}

	return subtitle, summaries, nil
}
