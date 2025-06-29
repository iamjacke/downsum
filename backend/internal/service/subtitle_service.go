// Package service provides business logic implementation for the application.
package service

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"

	"github.com/Jacke/downsum/internal/config"
	"github.com/Jacke/downsum/internal/model"
	"github.com/Jacke/downsum/internal/repository"
	"github.com/Jacke/downsum/internal/storage"
	"github.com/jmoiron/sqlx"
)

// SubtitleService handles subtitle-related business logic.
// It manages operations for retrieving, creating, updating, and deleting subtitles.
type SubtitleService struct {
	subtitleRepo repository.SubtitleRepository
	youtubeSvc   *YouTubeService
	cfg          *config.Config
	db           *sqlx.DB
	storage      storage.Storage
}

// NewSubtitleService creates a new instance of SubtitleService.
// It requires a subtitle repository, YouTube service, configuration, and database connection.
func NewSubtitleService(
	subtitleRepo repository.SubtitleRepository,
	youtubeSvc *YouTubeService,
	cfg *config.Config,
	db *sqlx.DB,
	storage storage.Storage,
) *SubtitleService {
	return &SubtitleService{
		subtitleRepo: subtitleRepo,
		youtubeSvc:   youtubeSvc,
		cfg:          cfg,
		db:           db,
		storage:      storage,
	}
}

// GetSubtitles retrieves all subtitles from the system.
//
// Parameters:
//   - ctx: The context for the operation
//
// Returns:
//   - []*model.Subtitle: List of all subtitles
//   - error: Any error that occurred during the operation
func (s *SubtitleService) GetSubtitles(ctx context.Context) ([]*model.Subtitle, error) {
	return s.subtitleRepo.GetSubtitles(ctx)
}

// GetSubtitle retrieves a subtitle by its video ID.
//
// Parameters:
//   - ctx: The context for the operation
//   - videoID: The YouTube video ID
//
// Returns:
//   - *model.Subtitle: The found subtitle
//   - error: Any error that occurred during the operation
func (s *SubtitleService) GetSubtitle(ctx context.Context, videoID string) (*model.Subtitle, error) {
	return s.subtitleRepo.GetSubtitle(ctx, videoID)
}

// GetSubtitleByID retrieves a subtitle by its internal ID.
// Note: This method is currently not implemented.
//
// Parameters:
//   - ctx: The context for the operation
//   - id: The internal subtitle ID
//
// Returns:
//   - *model.Subtitle: The found subtitle
//   - error: Any error that occurred during the operation
func (s *SubtitleService) GetSubtitleByID(ctx context.Context, id string) (*model.Subtitle, error) {
	return nil, fmt.Errorf("method not implemented")
}

// CreateSubtitle creates a new subtitle entry.
//
// Parameters:
//   - ctx: The context for the operation
//   - subtitle: The subtitle object to create
//
// Returns:
//   - error: Any error that occurred during the operation
func (s *SubtitleService) CreateSubtitle(ctx context.Context, subtitle *model.Subtitle) error {
	metadata := &model.SubtitleMetadata{
		VideoID:   subtitle.VideoID,
		Title:     subtitle.Title,
		Author:    subtitle.Author,
		AuthorURL: subtitle.AuthorURL,
		Thumbnail: subtitle.Thumbnail,
		URL:       subtitle.URL,
		CreatedAt: subtitle.CreatedAt,
		Files:     subtitle.Files,
	}
	return s.subtitleRepo.SaveSubtitleMetadata(ctx, metadata)
}

// UpdateSubtitle updates an existing subtitle entry.
//
// Parameters:
//   - ctx: The context for the operation
//   - subtitle: The updated subtitle object
//
// Returns:
//   - error: Any error that occurred during the operation
func (s *SubtitleService) UpdateSubtitle(ctx context.Context, subtitle *model.Subtitle) error {
	metadata := &model.SubtitleMetadata{
		VideoID:   subtitle.VideoID,
		Title:     subtitle.Title,
		Author:    subtitle.Author,
		AuthorURL: subtitle.AuthorURL,
		Thumbnail: subtitle.Thumbnail,
		URL:       subtitle.URL,
		CreatedAt: subtitle.CreatedAt,
		Files:     subtitle.Files,
	}
	return s.subtitleRepo.SaveSubtitleMetadata(ctx, metadata)
}

// DeleteSubtitle removes a subtitle by its video ID.
//
// Parameters:
//   - ctx: The context for the operation
//   - videoID: The YouTube video ID
//
// Returns:
//   - error: Any error that occurred during the operation
func (s *SubtitleService) DeleteSubtitle(ctx context.Context, videoID string) error {
	return s.subtitleRepo.DeleteSubtitle(ctx, videoID)
}

// HasSubtitles checks if subtitles exist for a given video ID.
//
// Parameters:
//   - ctx: The context for the operation
//   - videoID: The YouTube video ID
//
// Returns:
//   - bool: True if subtitles exist, false otherwise
func (s *SubtitleService) HasSubtitles(ctx context.Context, videoID string) bool {
	subtitle, err := s.GetSubtitle(ctx, videoID)
	return err == nil && subtitle != nil
}

// GetSubtitleWithSummaries retrieves a subtitle along with its associated summaries.
//
// Parameters:
//   - ctx: The context for the operation
//   - id: The internal subtitle ID
//
// Returns:
//   - *model.Subtitle: The found subtitle
//   - []*model.Summary: List of associated summaries
//   - error: Any error that occurred during the operation
func (s *SubtitleService) GetSubtitleWithSummaries(ctx context.Context, id int64) (*model.Subtitle, []*model.Summary, error) {
	return nil, nil, fmt.Errorf("method not implemented")
}

// GetDB returns the database connection.
//
// Returns:
//   - *sqlx.DB: The database connection
func (s *SubtitleService) GetDB() *sqlx.DB {
	return s.db
}

// GetConfig returns the service configuration.
//
// Returns:
//   - *config.Config: The service configuration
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
		Files:     subtitle.Files,
	}, nil
}

// FetchAndSaveMetadata fetches metadata from YouTube API and saves it to the database
func (s *SubtitleService) FetchAndSaveMetadata(ctx context.Context, videoID string) (*model.SubtitleMetadata, error) {
	// Get metadata from YouTube API
	metadataRaw, err := s.youtubeSvc.GetVideoMetadata(ctx, videoID, "auto")
	if err != nil {
		return nil, fmt.Errorf("failed to get video metadata: %w", err)
	}
	metadata := metadataRaw.Metadata

	// Сохраняем metadata.json (raw если есть, иначе сериализуем metadata)
	var dataToSave []byte
	if len(metadataRaw.RawJSON) > 0 {
		dataToSave = metadataRaw.RawJSON
	} else {
		dataToSave, err = json.MarshalIndent(metadata, "", "  ")
		if err != nil {
			return nil, fmt.Errorf("failed to marshal metadata: %w", err)
		}
	}
	if err := s.storage.SaveFile(ctx, filepath.Join(videoID, "metadata.json"), dataToSave); err != nil {
		return nil, fmt.Errorf("failed to save metadata.json: %w", err)
	}

	// Save metadata to database
	if err := s.subtitleRepo.SaveSubtitleMetadata(ctx, metadata); err != nil {
		return nil, fmt.Errorf("failed to save metadata: %w", err)
	}

	return metadata, nil
}
