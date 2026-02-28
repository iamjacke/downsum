// Package service provides business logic implementation for the application.
package service

import (
	"context"
	"sync"
	"time"

	"github.com/Jacke/downsum/internal/model"
	"github.com/Jacke/downsum/internal/storage"
	"go.uber.org/zap"
)

// StatusService manages the status of various operations in the system.
// It tracks the progress and state of subtitle processing and summary generation.
// The service maintains two types of statuses:
// 1. Subtitle processing status (for video subtitles)
// 2. Summary generation status (for text summaries)
type StatusService struct {
	logger  *zap.Logger
	storage storage.Storage
	mu      sync.RWMutex
	// Map of video ID to subtitle status
	subtitleStatuses map[string]*model.SubtitleProcessingStatus
	// Map of subtitle ID to summary status
	summaryStatuses map[int64]*model.SummaryStatus
}

// NewStatusService creates a new instance of StatusService.
// It requires a logger for logging operations and a storage service for persistence.
//
// Parameters:
//   - logger: The logger instance for logging operations
//   - storage: The storage service for persistence
//
// Returns:
//   - *StatusService: A new StatusService instance
func NewStatusService(logger *zap.Logger, storage storage.Storage) *StatusService {
	return &StatusService{
		logger:           logger,
		storage:          storage,
		subtitleStatuses: make(map[string]*model.SubtitleProcessingStatus),
		summaryStatuses:  make(map[int64]*model.SummaryStatus),
	}
}

// GetSubtitleStatus retrieves the current status of subtitle processing for a video.
// Returns a copy of the status to avoid race conditions with concurrent updates.
//
// Parameters:
//   - videoID: The YouTube video ID
//
// Returns:
//   - *model.SubtitleProcessingStatus: A copy of the current status of subtitle processing
func (s *StatusService) GetSubtitleStatus(videoID string) *model.SubtitleProcessingStatus {
	s.mu.Lock()

	status, exists := s.subtitleStatuses[videoID]
	if !exists {
		status = model.NewSubtitleProcessingStatus(videoID)
		s.subtitleStatuses[videoID] = status
	}
	// Copy the status type while holding the lock
	statusType := status.Type
	statusCopy := *status
	s.mu.Unlock()

	// Check if we need to update status based on file existence
	// This is done outside the lock since storage operations can be slow
	if statusType == model.StatusTypeUnknown {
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
			s.mu.Lock()
			// Only update if still unknown (another goroutine may have updated it)
			if status.Type == model.StatusTypeUnknown {
				status.Type = model.StatusTypeCompleted
				status.Progress = 100
				status.UpdatedAt = time.Now()
			}
			// Update the copy with the latest state
			statusCopy = *status
			s.mu.Unlock()
		}
	}

	return &statusCopy
}

// GetSummaryStatus retrieves the current status of summary generation for a subtitle.
// Returns a copy of the status to avoid race conditions with concurrent updates.
//
// Parameters:
//   - subtitleID: The ID of the subtitle
//
// Returns:
//   - *model.SummaryStatus: A copy of the current status of summary generation, or nil if not found
func (s *StatusService) GetSummaryStatus(subtitleID int64) *model.SummaryStatus {
	s.mu.RLock()
	defer s.mu.RUnlock()

	status, exists := s.summaryStatuses[subtitleID]
	if !exists {
		return nil
	}
	// Return a copy to avoid race conditions
	statusCopy := *status

	return &statusCopy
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

// CreateSummaryStatus creates a new summary status.
// Returns a copy of the status to avoid race conditions with concurrent updates.
func (s *StatusService) CreateSummaryStatus(subtitleID int64, language string, promptTemplateID int64) *model.SummaryStatus {
	s.mu.Lock()
	defer s.mu.Unlock()

	status := model.NewSummaryStatus(subtitleID, language, promptTemplateID)
	s.summaryStatuses[subtitleID] = status
	// Return a copy to avoid race conditions
	statusCopy := *status

	return &statusCopy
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

// GetStateManager returns the state manager for subtitle processing
func (s *StatusService) GetStateManager() *SubtitleStateManager {
	return NewSubtitleStateManager(s)
}
