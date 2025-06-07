package service

import (
	"context"
	"sync"
	"time"

	"github.com/Jacke/downsub/internal/models"
	"go.uber.org/zap"
)

// StatusService manages the status of various operations
type StatusService struct {
	logger *zap.Logger
	mu     sync.RWMutex
	// Map of video ID to subtitle status
	subtitleStatuses map[string]*models.SubtitleProcessingStatus
	// Map of subtitle ID to summary status
	summaryStatuses map[int64]*models.SummaryStatus
}

// NewStatusService creates a new StatusService
func NewStatusService(logger *zap.Logger) *StatusService {
	return &StatusService{
		logger:           logger,
		subtitleStatuses: make(map[string]*models.SubtitleProcessingStatus),
		summaryStatuses:  make(map[int64]*models.SummaryStatus),
	}
}

// GetSubtitleStatus gets the status of subtitle processing
func (s *StatusService) GetSubtitleStatus(videoID string) *models.SubtitleProcessingStatus {
	s.mu.RLock()
	defer s.mu.RUnlock()

	status, exists := s.subtitleStatuses[videoID]
	if !exists {
		status = models.NewSubtitleProcessingStatus(videoID)
		s.subtitleStatuses[videoID] = status
	}
	return status
}

// GetSummaryStatus gets the status of summary generation
func (s *StatusService) GetSummaryStatus(subtitleID int64) *models.SummaryStatus {
	s.mu.RLock()
	defer s.mu.RUnlock()

	status, exists := s.summaryStatuses[subtitleID]
	if !exists {
		return nil
	}
	return status
}

// UpdateSubtitleStatus updates the status of subtitle processing
func (s *StatusService) UpdateSubtitleStatus(videoID string, statusType models.StatusType, progress uint8, err string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	status, exists := s.subtitleStatuses[videoID]
	if !exists {
		status = models.NewSubtitleProcessingStatus(videoID)
		s.subtitleStatuses[videoID] = status
	}

	status.Type = statusType
	status.Progress = progress
	status.Error = err
	status.UpdatedAt = time.Now()
}

// UpdateSummaryStatus updates the status of summary generation
func (s *StatusService) UpdateSummaryStatus(subtitleID int64, statusType models.StatusType, progress uint8, err string) {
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
func (s *StatusService) CreateSummaryStatus(subtitleID int64, language string, promptTemplateID int64) *models.SummaryStatus {
	s.mu.Lock()
	defer s.mu.Unlock()

	status := models.NewSummaryStatus(subtitleID, language, promptTemplateID)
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
