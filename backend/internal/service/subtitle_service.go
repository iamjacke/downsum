package service

import (
	"context"
	"fmt"

	"github.com/Jacke/downsub/internal/config"
	"github.com/Jacke/downsub/internal/model"
	"github.com/Jacke/downsub/internal/repository"
	"github.com/jmoiron/sqlx"
)

// SubtitleService handles subtitle-related business logic
type SubtitleService struct {
	subtitleRepo repository.SubtitleRepository
	youtubeSvc   *YouTubeService
	cfg          *config.Config
	db           *sqlx.DB
}

// NewSubtitleService creates a new SubtitleService instance
func NewSubtitleService(
	subtitleRepo repository.SubtitleRepository,
	youtubeSvc *YouTubeService,
	cfg *config.Config,
	db *sqlx.DB,
) *SubtitleService {
	return &SubtitleService{
		subtitleRepo: subtitleRepo,
		youtubeSvc:   youtubeSvc,
		cfg:          cfg,
		db:           db,
	}
}

// GetSubtitles retrieves all subtitles
func (s *SubtitleService) GetSubtitles(ctx context.Context) ([]*model.Subtitle, error) {
	return s.subtitleRepo.GetSubtitles(ctx)
}

// GetSubtitle retrieves a subtitle by video ID
func (s *SubtitleService) GetSubtitle(ctx context.Context, videoID string) (*model.Subtitle, error) {
	return s.subtitleRepo.GetSubtitle(ctx, videoID)
}

// GetSubtitleByID retrieves a subtitle by its ID
func (s *SubtitleService) GetSubtitleByID(ctx context.Context, id string) (*model.Subtitle, error) {
	// Since we don't have a direct Get method, we'll return an error
	return nil, fmt.Errorf("method not implemented")
}

// CreateSubtitle creates a new subtitle
func (s *SubtitleService) CreateSubtitle(ctx context.Context, subtitle *model.Subtitle) error {
	// Check if subtitle already exists
	existing, err := s.subtitleRepo.GetSubtitle(ctx, subtitle.VideoID)
	if err == nil && existing != nil {
		return fmt.Errorf("subtitle already exists")
	}

	// Save metadata
	return s.subtitleRepo.SaveSubtitleMetadata(ctx, &model.SubtitleMetadata{
		VideoID:   subtitle.VideoID,
		Title:     subtitle.Title,
		Author:    subtitle.Author,
		AuthorURL: subtitle.AuthorURL,
		Thumbnail: subtitle.Thumbnail,
		URL:       subtitle.URL,
		CreatedAt: subtitle.CreatedAt,
		Status:    subtitle.Status,
		Files:     subtitle.Files,
	})
}

// UpdateSubtitle updates an existing subtitle
func (s *SubtitleService) UpdateSubtitle(ctx context.Context, subtitle *model.Subtitle) error {
	// Check if subtitle exists
	existing, err := s.subtitleRepo.GetSubtitle(ctx, subtitle.VideoID)
	if err != nil || existing == nil {
		return fmt.Errorf("subtitle not found")
	}

	// Save metadata
	return s.subtitleRepo.SaveSubtitleMetadata(ctx, &model.SubtitleMetadata{
		VideoID:   subtitle.VideoID,
		Title:     subtitle.Title,
		Author:    subtitle.Author,
		AuthorURL: subtitle.AuthorURL,
		Thumbnail: subtitle.Thumbnail,
		URL:       subtitle.URL,
		CreatedAt: subtitle.CreatedAt,
		Status:    subtitle.Status,
		Files:     subtitle.Files,
	})
}

// DeleteSubtitle deletes a subtitle by video ID
func (s *SubtitleService) DeleteSubtitle(ctx context.Context, videoID string) error {
	return s.subtitleRepo.DeleteSubtitle(ctx, videoID)
}

// HasSubtitles checks if a subtitle exists for a video
func (s *SubtitleService) HasSubtitles(ctx context.Context, videoID string) bool {
	subtitle, err := s.subtitleRepo.GetSubtitle(ctx, videoID)
	return err == nil && subtitle != nil
}

// GetSubtitleWithSummaries retrieves a subtitle with its summaries
func (s *SubtitleService) GetSubtitleWithSummaries(ctx context.Context, id int64) (*model.Subtitle, []*model.Summary, error) {
	// Since we don't have a direct Get method, we'll return an error
	return nil, nil, fmt.Errorf("method not implemented")
}

// GetDB returns the database connection
func (s *SubtitleService) GetDB() *sqlx.DB {
	return s.db
}

// GetConfig returns the configuration
func (s *SubtitleService) GetConfig() *config.Config {
	return s.cfg
}

// GetSubtitleMetadata retrieves metadata for a subtitle
func (s *SubtitleService) GetSubtitleMetadata(ctx context.Context, videoID string) (*model.SubtitleMetadata, error) {
	subtitle, err := s.subtitleRepo.GetSubtitle(ctx, videoID)
	if err != nil {
		return nil, err
	}

	return &model.SubtitleMetadata{
		VideoID:   subtitle.VideoID,
		Title:     subtitle.Title,
		Author:    subtitle.Author,
		AuthorURL: subtitle.AuthorURL,
		Thumbnail: subtitle.Thumbnail,
		URL:       subtitle.URL,
		CreatedAt: subtitle.CreatedAt,
		Status:    subtitle.Status,
		Files:     subtitle.Files,
	}, nil
}

// FetchAndSaveMetadata fetches metadata from YouTube API and saves it to the database
func (s *SubtitleService) FetchAndSaveMetadata(ctx context.Context, videoID string) (*model.SubtitleMetadata, error) {
	// Get metadata from YouTube API
	metadata, err := s.youtubeSvc.GetVideoMetadata(ctx, videoID)
	if err != nil {
		return nil, fmt.Errorf("failed to get video metadata: %w", err)
	}

	// Save metadata to database
	if err := s.subtitleRepo.SaveSubtitleMetadata(ctx, metadata); err != nil {
		return nil, fmt.Errorf("failed to save metadata: %w", err)
	}

	return metadata, nil
}
