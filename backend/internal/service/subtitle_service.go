// Package service provides business logic implementation for the application.
package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"path/filepath"
	"time"

	"github.com/Jacke/downsum/internal/config"
	"github.com/Jacke/downsum/internal/model"
	"github.com/Jacke/downsum/internal/repository"
	"github.com/Jacke/downsum/internal/storage"
	"github.com/jmoiron/sqlx"
	"go.uber.org/zap"
)

// SubtitleService handles subtitle-related business logic.
// It manages operations for retrieving, creating, updating, and deleting subtitles.
// This service acts as a facade combining subtitle metadata and content operations.
type SubtitleService struct {
	subtitleRepo repository.SubtitleRepository
	contentSvc   *SubtitleContentService
	youtubeSvc   *YouTubeService
	cfg          *config.Config
	db           *sqlx.DB
	storage      storage.Storage
	logger       *zap.Logger
}

// NewSubtitleService creates a new instance of SubtitleService.
// It requires a subtitle repository, content service, YouTube service, configuration, and database connection.
func NewSubtitleService(
	subtitleRepo repository.SubtitleRepository,
	contentSvc *SubtitleContentService,
	youtubeSvc *YouTubeService,
	cfg *config.Config,
	db *sqlx.DB,
	storage storage.Storage,
	logger *zap.Logger,
) *SubtitleService {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &SubtitleService{
		subtitleRepo: subtitleRepo,
		contentSvc:   contentSvc,
		youtubeSvc:   youtubeSvc,
		cfg:          cfg,
		db:           db,
		storage:      storage,
		logger:       logger,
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
		Error:     subtitle.Error,
	}
	if subtitle.GetStatus() != "" {
		metadata.Status = &model.SubtitleStatus{
			State:    subtitle.GetStatus(),
			Progress: 0,
		}
	}
	return s.subtitleRepo.SaveSubtitleMetadata(ctx, metadata)
}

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
		Error:     subtitle.Error,
	}
	if subtitle.GetStatus() != "" {
		metadata.Status = &model.SubtitleStatus{
			State:    subtitle.GetStatus(),
			Progress: 0,
		}
	}
	return s.subtitleRepo.SaveSubtitleMetadata(ctx, metadata)
}

func (s *SubtitleService) DeleteSubtitle(ctx context.Context, videoID string) error {
	return s.subtitleRepo.DeleteSubtitle(ctx, videoID)
}

func (s *SubtitleService) HasSubtitles(ctx context.Context, videoID string) bool {
	subtitle, err := s.GetSubtitle(ctx, videoID)
	return err == nil && subtitle != nil
}

// GetSubtitleWithSummaries is not currently implemented
func (s *SubtitleService) GetSubtitleWithSummaries(ctx context.Context, id int64) (*model.Subtitle, []*model.Summary, error) {
	return nil, nil, fmt.Errorf("method not implemented")
}

func (s *SubtitleService) GetDB() *sqlx.DB {
	return s.db
}

func (s *SubtitleService) GetConfig() *config.Config {
	return s.cfg
}

func (s *SubtitleService) GetSubtitleMetadata(ctx context.Context, videoID string) (*model.SubtitleMetadata, error) {
	subtitle, err := s.subtitleRepo.GetSubtitle(ctx, videoID)
	if err != nil {
		return nil, err
	}

	metadata := &model.SubtitleMetadata{
		VideoID:   subtitle.VideoID,
		Title:     subtitle.Title,
		Author:    subtitle.Author,
		AuthorURL: subtitle.AuthorURL,
		Thumbnail: subtitle.Thumbnail,
		URL:       subtitle.URL,
		CreatedAt: subtitle.CreatedAt,
		Files:     subtitle.Files,
		Error:     subtitle.Error,
	}

	if subtitle.GetStatus() != "" {
		metadata.Status = &model.SubtitleStatus{
			State:    subtitle.GetStatus(),
			Progress: 0,
		}
	}

	return metadata, nil
}

func (s *SubtitleService) FetchAndSaveMetadata(ctx context.Context, videoID string) (*model.SubtitleMetadata, error) {
	metadataRaw, err := s.youtubeSvc.GetVideoMetadata(ctx, videoID, "auto")
	if err != nil {
		return nil, fmt.Errorf("failed to get video metadata: %w", err)
	}
	metadata := metadataRaw.Metadata

	// Save metadata.json (always use structured metadata, not raw JSON)
	dataToSave, err := json.MarshalIndent(metadata, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("failed to marshal metadata: %w", err)
	}
	if err := s.storage.SaveFile(ctx, filepath.Join(videoID, "metadata.json"), dataToSave); err != nil {
		return nil, fmt.Errorf("failed to save metadata.json: %w", err)
	}

	if err := s.subtitleRepo.SaveSubtitleMetadata(ctx, metadata); err != nil {
		return nil, fmt.Errorf("failed to save metadata: %w", err)
	}

	return metadata, nil
}

// GetContent retrieves subtitle content by video ID and filename.
// This method delegates to SubtitleContentService.
//
// Parameters:
//   - ctx: The context for the operation
//   - videoID: The YouTube video ID
//   - filename: The name of the subtitle file
//
// Returns:
//   - []byte: The file content
//   - error: Any error that occurred during retrieval
func (s *SubtitleService) GetContent(ctx context.Context, videoID string, filename string) ([]byte, error) {
	return s.contentSvc.GetSubtitleContent(ctx, videoID, filename)
}

// HasSubtitleFiles checks whether subtitle files exist for a video.
// This method combines database check and file system check.
//
// Parameters:
//   - ctx: The context for the operation
//   - videoID: The YouTube video ID
//
// Returns:
//   - bool: True if subtitle files exist
//   - error: Any error that occurred during the check
func (s *SubtitleService) HasSubtitleFiles(ctx context.Context, videoID string) (bool, error) {
	// Check database first
	if !s.HasSubtitles(ctx, videoID) {
		return false, nil
	}

	// Check file system
	return s.contentSvc.HasSubtitleFiles(ctx, videoID)
}

// SubtitlesExist checks if subtitles exist both in database and file system.
// This is the canonical method for checking subtitle existence.
//
// Parameters:
//   - ctx: The context for the operation
//   - videoID: The YouTube video ID
//
// Returns:
//   - bool: True if subtitles exist in both database and file system
//   - error: Any error that occurred during the check
func (s *SubtitleService) SubtitlesExist(ctx context.Context, videoID string) (bool, error) {
	return s.HasSubtitleFiles(ctx, videoID)
}

// GetAbsolutePath returns the absolute file path for a subtitle file.
// This method delegates to SubtitleContentService.
//
// Parameters:
//   - videoID: The YouTube video ID
//   - filename: The name of the subtitle file
//
// Returns:
//   - string: The absolute file path
//   - bool: True if the path is available (local storage only)
func (s *SubtitleService) GetAbsolutePath(videoID, filename string) (string, bool) {
	return s.contentSvc.GetAbsolutePath(videoID, filename)
}

// DownloadAndSaveSubtitle downloads and saves a subtitle file.
// This method delegates to SubtitleContentService.
//
// Parameters:
//   - ctx: The context for the operation
//   - videoID: The YouTube video ID
//   - format: The subtitle format (srt, txt, etc.)
//
// Returns:
//   - []byte: The downloaded content
//   - error: Any error that occurred during download
func (s *SubtitleService) DownloadAndSaveSubtitle(ctx context.Context, videoID string, format string) ([]byte, error) {
	return s.contentSvc.DownloadAndSaveSubtitle(ctx, videoID, format)
}

// RetrySubtitle resets a failed subtitle back to pending status for retry.
// This is used when a subtitle download failed and the user wants to retry.
//
// Parameters:
//   - ctx: The context for the operation
//   - videoID: The video ID of the failed subtitle to retry
//
// Returns:
//   - *model.Subtitle: The subtitle with updated status (pending)
//   - error: Any error that occurred during the retry setup
func (s *SubtitleService) RetrySubtitle(ctx context.Context, videoID string) (*model.Subtitle, error) {
	// Get the existing subtitle
	subtitle, err := s.subtitleRepo.GetSubtitle(ctx, videoID)
	if err != nil {
		return nil, fmt.Errorf("failed to get subtitle: %w", err)
	}

	// Only allow retry for failed subtitles
	currentStatus := subtitle.GetStatus()
	if currentStatus != "failed" && currentStatus != "error" {
		return nil, fmt.Errorf("cannot retry subtitle with status '%s': only failed subtitles can be retried", currentStatus)
	}

	// Reset status to pending and clear error fields
	subtitle.Status = sql.NullString{String: "pending", Valid: true}
	subtitle.Error = ""
	subtitle.ErrorType = ""
	subtitle.UpdatedAt = time.Now()

	// Update the subtitle in database
	if err := s.subtitleRepo.Update(ctx, subtitle); err != nil {
		return nil, fmt.Errorf("failed to update subtitle status: %w", err)
	}

	s.logger.Info("subtitle reset to pending for retry",
		zap.String("video_id", videoID),
		zap.Int64("subtitle_id", subtitle.ID),
	)

	return subtitle, nil
}
