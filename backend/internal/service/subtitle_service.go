package service

import (
	"context"
	"fmt"
	"path/filepath"
	"strconv"

	"github.com/Jacke/downsub/internal/config"
	"github.com/Jacke/downsub/internal/model"
	"github.com/Jacke/downsub/internal/repository"
	"github.com/Jacke/downsub/internal/storage"
	"github.com/jmoiron/sqlx"
	"go.uber.org/zap"
)

// SubtitleService handles business logic for subtitles
type SubtitleService struct {
	subtitleRepo       repository.SubtitleRepository
	summaryRepo        repository.SummaryRepository
	promptTemplateRepo repository.PromptTemplateRepository
	storage            storage.Storage
	logger             *zap.Logger
	cfg                *config.Config
	db                 *sqlx.DB
	youtubeSvc         *YouTubeService
	repo               repository.SubtitleRepository
}

// NewSubtitleService creates a new SubtitleService instance
func NewSubtitleService(
	subtitleRepo repository.SubtitleRepository,
	summaryRepo repository.SummaryRepository,
	promptTemplateRepo repository.PromptTemplateRepository,
	storage storage.Storage,
	logger *zap.Logger,
	cfg *config.Config,
	db *sqlx.DB,
	youtubeSvc *YouTubeService,
	repo repository.SubtitleRepository,
) *SubtitleService {
	return &SubtitleService{
		subtitleRepo:       subtitleRepo,
		summaryRepo:        summaryRepo,
		promptTemplateRepo: promptTemplateRepo,
		storage:            storage,
		logger:             logger,
		cfg:                cfg,
		db:                 db,
		youtubeSvc:         youtubeSvc,
		repo:               repo,
	}
}

// GetSubtitles retrieves all subtitles
func (s *SubtitleService) GetSubtitles(ctx context.Context) ([]*model.Subtitle, error) {
	subtitles, err := s.subtitleRepo.GetSubtitles(ctx)
	if err != nil {
		return nil, err
	}

	// Проверяем наличие файлов для каждого субтитра
	for _, subtitle := range subtitles {
		s.updateSubtitleStatus(ctx, subtitle)
	}

	return subtitles, nil
}

// GetSubtitle retrieves a subtitle by video ID
func (s *SubtitleService) GetSubtitle(ctx context.Context, videoID string) (*model.Subtitle, error) {
	subtitle, err := s.subtitleRepo.GetSubtitle(ctx, videoID)
	if err != nil {
		return nil, err
	}

	if subtitle != nil {
		s.updateSubtitleStatus(ctx, subtitle)
	}

	return subtitle, nil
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

// DeleteSubtitle deletes a subtitle
func (s *SubtitleService) DeleteSubtitle(ctx context.Context, videoID string) error {
	return s.subtitleRepo.DeleteSubtitle(ctx, videoID)
}

// HasSubtitles checks if a subtitle exists for a video
func (s *SubtitleService) HasSubtitles(ctx context.Context, videoID string) bool {
	s.logger.Info("Checking subtitles existence",
		zap.String("videoID", videoID),
	)

	// Проверяем наличие записи в БД
	subtitle, err := s.subtitleRepo.GetSubtitle(ctx, videoID)
	if err != nil {
		s.logger.Error("Failed to get subtitle from DB",
			zap.String("videoID", videoID),
			zap.Error(err),
		)
		return false
	}
	if subtitle == nil {
		s.logger.Info("No subtitle record in DB",
			zap.String("videoID", videoID),
		)
		return false
	}
	s.logger.Info("Found subtitle in DB",
		zap.String("videoID", videoID),
		zap.Int64("id", subtitle.ID),
	)

	// Проверяем наличие файлов в хранилище
	paths := []string{
		videoID + "/subtitle.txt",
		videoID + "/subtitle.srt",
		videoID + "/metadata.json",
	}

	for _, path := range paths {
		exists, err := s.storage.Exists(ctx, path)
		if err != nil {
			s.logger.Error("Failed to check file existence",
				zap.String("videoID", videoID),
				zap.String("path", path),
				zap.Error(err),
			)
			return false
		}
		if !exists {
			s.logger.Info("File not found in storage",
				zap.String("videoID", videoID),
				zap.String("path", path),
			)
			return false
		}
		s.logger.Info("File exists in storage",
			zap.String("videoID", videoID),
			zap.String("path", path),
		)
	}

	s.logger.Info("All subtitle files exist",
		zap.String("videoID", videoID),
	)
	return true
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

// GetDB returns the database connection
func (s *SubtitleService) GetDB() *sqlx.DB {
	return s.db
}

// GetConfig returns the configuration
func (s *SubtitleService) GetConfig() *config.Config {
	return s.cfg
}

// updateSubtitleStatus обновляет статус субтитра на основе наличия файлов
func (s *SubtitleService) updateSubtitleStatus(ctx context.Context, subtitle *model.Subtitle) {
	// Проверяем наличие всех необходимых файлов
	paths := []string{
		filepath.Join(subtitle.VideoID, "subtitle.txt"),
		filepath.Join(subtitle.VideoID, "subtitle.srt"),
		filepath.Join(subtitle.VideoID, "metadata.json"),
	}

	s.logger.Info("Checking subtitle files",
		zap.String("video_id", subtitle.VideoID),
		zap.Strings("paths", paths),
	)

	allFilesExist := true
	subtitle.Files = []string{} // Инициализируем пустой слайс для файлов

	for _, path := range paths {
		exists, err := s.storage.Exists(ctx, path)
		if err != nil {
			s.logger.Error("Failed to check file existence",
				zap.String("path", path),
				zap.Error(err),
			)
			allFilesExist = false
		} else if !exists {
			s.logger.Info("File not found",
				zap.String("path", path),
			)
			allFilesExist = false
		} else {
			// Если файл существует, добавляем его имя в список файлов
			filename := filepath.Base(path)
			subtitle.Files = append(subtitle.Files, filename)
			s.logger.Info("File found",
				zap.String("path", path),
				zap.String("filename", filename),
			)
		}
	}

	if allFilesExist {
		subtitle.Status = &model.SubtitleStatus{
			State:    "completed",
			Progress: 100,
		}
		/*
			s.logger.Info("All files exist for subtitle",
				zap.String("video_id", subtitle.VideoID),
				zap.Strings("files", subtitle.Files),
			)
		*/
	} else {
		subtitle.Status = &model.SubtitleStatus{
			State:    "error",
			Progress: 0,
		}
		/*
			s.logger.Info("Some files are missing for subtitle",
				zap.String("video_id", subtitle.VideoID),
				zap.Strings("found_files", subtitle.Files),
			)
		*/
	}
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
