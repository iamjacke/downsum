package service

import (
	"context"
	"sync"
	"time"

	"github.com/Jacke/downsub/internal/model"
	"github.com/Jacke/downsub/internal/storage"
	"go.uber.org/zap"
)

// StatusService manages the status of various operations
type StatusService struct {
	logger  *zap.Logger
	storage storage.Storage
	mu      sync.RWMutex
	// Map of video ID to subtitle status
	subtitleStatuses map[string]*model.SubtitleProcessingStatus
	// Map of subtitle ID to summary status
	summaryStatuses map[int64]*model.SummaryStatus
}

// NewStatusService creates a new StatusService
func NewStatusService(logger *zap.Logger, storage storage.Storage) *StatusService {
	return &StatusService{
		logger:           logger,
		storage:          storage,
		subtitleStatuses: make(map[string]*model.SubtitleProcessingStatus),
		summaryStatuses:  make(map[int64]*model.SummaryStatus),
	}
}

// GetSubtitleStatus gets the status of subtitle processing
func (s *StatusService) GetSubtitleStatus(videoID string) *model.SubtitleProcessingStatus {
	s.mu.RLock()
	defer s.mu.RUnlock()

	status, exists := s.subtitleStatuses[videoID]
	if !exists {
		status = model.NewSubtitleProcessingStatus(videoID)
		s.subtitleStatuses[videoID] = status
	}

	// Если статус unknown, проверяем наличие файлов
	if status.Type == model.StatusTypeUnknown {
		ctx := context.Background()
		paths := []string{
			videoID + "/subtitle.txt",
			videoID + "/subtitle.srt",
			videoID + "/metadata.json",
		}

		allFilesExist := true
		for _, path := range paths {
			exists, err := s.storage.Exists(ctx, path)
			if err != nil {
				s.logger.Error("Failed to check file existence",
					zap.String("videoID", videoID),
					zap.String("path", path),
					zap.Error(err),
				)
				allFilesExist = false
				break
			}
			if !exists {
				s.logger.Info("File not found",
					zap.String("videoID", videoID),
					zap.String("path", path),
				)
				allFilesExist = false
				break
			}
		}

		if allFilesExist {
			s.logger.Info("All subtitle files exist, updating status to completed",
				zap.String("videoID", videoID),
			)
			status.Type = model.StatusTypeCompleted
			status.Progress = 100
			status.UpdatedAt = time.Now()
		}
	}

	return status
}

// GetSummaryStatus gets the status of summary generation
func (s *StatusService) GetSummaryStatus(subtitleID int64) *model.SummaryStatus {
	s.mu.RLock()
	defer s.mu.RUnlock()

	status, exists := s.summaryStatuses[subtitleID]
	if !exists {
		return nil
	}
	return status
}

// UpdateSubtitleStatus updates the status of subtitle processing
func (s *StatusService) UpdateSubtitleStatus(videoID string, statusType model.StatusType, progress uint8, err string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	status, exists := s.subtitleStatuses[videoID]
	if !exists {
		status = model.NewSubtitleProcessingStatus(videoID)
		s.subtitleStatuses[videoID] = status
	}

	status.Type = statusType
	status.Progress = progress
	status.Error = err
	status.UpdatedAt = time.Now()
}

// UpdateSummaryStatus updates the status of summary generation
func (s *StatusService) UpdateSummaryStatus(subtitleID int64, statusType model.StatusType, progress uint8, err string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	status, exists := s.summaryStatuses[subtitleID]
	if !exists {
		return
	}

	status.Type = statusType
	status.Progress = progress
	status.Error = err
	status.UpdatedAt = time.Now()
}

// CreateSummaryStatus creates a new summary status
func (s *StatusService) CreateSummaryStatus(subtitleID int64, language string, promptTemplateID int64) *model.SummaryStatus {
	s.mu.Lock()
	defer s.mu.Unlock()

	status := model.NewSummaryStatus(subtitleID, language, promptTemplateID)
	s.summaryStatuses[subtitleID] = status
	return status
}

// DeleteSubtitleStatus deletes the status of subtitle processing
func (s *StatusService) DeleteSubtitleStatus(videoID string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.subtitleStatuses, videoID)
}

// DeleteSummaryStatus deletes the status of summary generation
func (s *StatusService) DeleteSummaryStatus(subtitleID int64) {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.summaryStatuses, subtitleID)
}

// CleanupOldStatuses removes statuses older than the specified duration
func (s *StatusService) CleanupOldStatuses(ctx context.Context, maxAge time.Duration) {
	ticker := time.NewTicker(1 * time.Hour)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.mu.Lock()
			now := time.Now()

			// Cleanup subtitle statuses
			for videoID, status := range s.subtitleStatuses {
				if now.Sub(status.UpdatedAt) > maxAge {
					delete(s.subtitleStatuses, videoID)
				}
			}

			// Cleanup summary statuses
			for subtitleID, status := range s.summaryStatuses {
				if now.Sub(status.UpdatedAt) > maxAge {
					delete(s.summaryStatuses, subtitleID)
				}
			}
			s.mu.Unlock()
		}
	}
}
