package app

import (
	"context"
	"time"

	"github.com/Jacke/downsum/internal/model"
	"github.com/Jacke/downsum/internal/service"
)

// SubtitleRepositoryForStaleDetection defines the subset of repository methods needed
type SubtitleRepositoryForStaleDetection interface {
	FindStaleSubtitles(ctx context.Context, staleThreshold time.Duration) ([]*model.Subtitle, error)
	MarkSubtitleFailed(ctx context.Context, id int64, errorMsg, errorType string) error
	ResetSubtitleToPending(ctx context.Context, id int64) error
}

// StaleSubtitleRepositoryAdapter adapts the subtitle repository to the StaleSubtitleRepository interface
type StaleSubtitleRepositoryAdapter struct {
	repo SubtitleRepositoryForStaleDetection
}

// NewStaleSubtitleRepositoryAdapter creates a new adapter
func NewStaleSubtitleRepositoryAdapter(repo SubtitleRepositoryForStaleDetection) *StaleSubtitleRepositoryAdapter {
	return &StaleSubtitleRepositoryAdapter{repo: repo}
}

// FindStaleSubtitles finds stale subtitles and converts them to the service type
func (a *StaleSubtitleRepositoryAdapter) FindStaleSubtitles(ctx context.Context, staleThreshold time.Duration) ([]*service.StaleSubtitle, error) {
	subtitles, err := a.repo.FindStaleSubtitles(ctx, staleThreshold)
	if err != nil {
		return nil, err
	}

	result := make([]*service.StaleSubtitle, len(subtitles))
	for i, s := range subtitles {
		result[i] = &service.StaleSubtitle{
			ID:        s.ID,
			VideoID:   s.VideoID,
			Status:    s.GetStatus(),
			UpdatedAt: s.UpdatedAt,
		}
	}

	return result, nil
}

// MarkSubtitleFailed marks a subtitle as failed
func (a *StaleSubtitleRepositoryAdapter) MarkSubtitleFailed(ctx context.Context, id int64, errorMsg, errorType string) error {
	return a.repo.MarkSubtitleFailed(ctx, id, errorMsg, errorType)
}

// ResetSubtitleToPending resets a subtitle to pending status
func (a *StaleSubtitleRepositoryAdapter) ResetSubtitleToPending(ctx context.Context, id int64) error {
	return a.repo.ResetSubtitleToPending(ctx, id)
}
