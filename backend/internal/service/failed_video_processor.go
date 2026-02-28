package service

import (
	"context"
	"time"

	apperrors "github.com/Jacke/downsum/internal/errors"
	"github.com/Jacke/downsum/internal/model"
	"go.uber.org/zap"
)

// FailedVideoProcessorConfig contains configuration for the processor
type FailedVideoProcessorConfig struct {
	// How often to run cleanup (0 = disabled)
	CleanupInterval time.Duration
	// Auto-delete terminal failures older than this
	AutoDeleteAfter time.Duration
	// Mark terminal failures for deletion after this many failed retries
	MaxRetryAttempts int
}

// DefaultFailedVideoProcessorConfig returns sensible defaults
func DefaultFailedVideoProcessorConfig() FailedVideoProcessorConfig {
	return FailedVideoProcessorConfig{
		CleanupInterval:  1 * time.Hour,
		AutoDeleteAfter:  7 * 24 * time.Hour, // 7 days
		MaxRetryAttempts: 3,
	}
}

// FailedVideoRepository defines database operations for failed video processing
type FailedVideoRepository interface {
	GetFailedSubtitles(ctx context.Context) ([]*model.Subtitle, error)
	UpdateSubtitleErrorClassification(ctx context.Context, id int64, errorType string, isTerminal bool) error
	DeleteSubtitle(ctx context.Context, id int64) error
	GetSubtitleByID(ctx context.Context, id int64) (*model.Subtitle, error)
}

// VideoClassification represents the classification result for a video
type VideoClassification struct {
	SubtitleID        int64
	VideoID           string
	Title             string
	Error             string
	ErrorType         string
	IsTerminal        bool
	IsRetryable       bool
	RecommendedAction apperrors.ActionType
	UserMessage       string
	FailedAt          time.Time
	RetryCount        int
}

// FailedVideoProcessor handles classification and cleanup of failed videos
type FailedVideoProcessor struct {
	logger *zap.Logger
	repo   FailedVideoRepository
	config FailedVideoProcessorConfig
	ctx    context.Context
	cancel context.CancelFunc
}

// NewFailedVideoProcessor creates a new processor
func NewFailedVideoProcessor(
	logger *zap.Logger,
	repo FailedVideoRepository,
	config FailedVideoProcessorConfig,
) *FailedVideoProcessor {
	ctx, cancel := context.WithCancel(context.Background())

	return &FailedVideoProcessor{
		logger: logger,
		repo:   repo,
		config: config,
		ctx:    ctx,
		cancel: cancel,
	}
}

// Start begins the background cleanup process
func (p *FailedVideoProcessor) Start() {
	if p.config.CleanupInterval <= 0 {
		p.logger.Info("failed video processor disabled (cleanup interval = 0)")
		return
	}

	go p.runCleanupLoop()

	p.logger.Info("failed video processor started",
		zap.Duration("cleanup_interval", p.config.CleanupInterval),
		zap.Duration("auto_delete_after", p.config.AutoDeleteAfter),
	)
}

// Stop stops the background cleanup process
func (p *FailedVideoProcessor) Stop() {
	p.cancel()
	p.logger.Info("failed video processor stopped")
}

func (p *FailedVideoProcessor) runCleanupLoop() {
	// Run immediately on start
	p.ProcessFailedVideos(p.ctx)

	ticker := time.NewTicker(p.config.CleanupInterval)
	defer ticker.Stop()

	for {
		select {
		case <-p.ctx.Done():
			return
		case <-ticker.C:
			p.ProcessFailedVideos(p.ctx)
		}
	}
}

// ProcessFailedVideos scans all failed videos and classifies them
func (p *FailedVideoProcessor) ProcessFailedVideos(ctx context.Context) *ProcessingResult {
	result := &ProcessingResult{
		ProcessedAt: time.Now(),
	}

	subtitles, err := p.repo.GetFailedSubtitles(ctx)
	if err != nil {
		p.logger.Error("failed to get failed subtitles", zap.Error(err))
		result.Error = err.Error()

		return result
	}

	result.TotalFailed = len(subtitles)
	p.logger.Info("processing failed videos", zap.Int("count", len(subtitles)))

	for _, sub := range subtitles {
		classification := p.ClassifyVideo(sub)
		result.Classifications = append(result.Classifications, classification)

		if classification.IsTerminal {
			result.TerminalCount++

			// Update error classification in DB
			if err := p.repo.UpdateSubtitleErrorClassification(
				ctx,
				sub.ID,
				classification.ErrorType,
				true,
			); err != nil {
				p.logger.Error("failed to update error classification",
					zap.Int64("subtitle_id", sub.ID),
					zap.Error(err))
			}
		} else if classification.IsRetryable {
			result.RetryableCount++
		}
	}

	p.logger.Info("failed video processing completed",
		zap.Int("total", result.TotalFailed),
		zap.Int("terminal", result.TerminalCount),
		zap.Int("retryable", result.RetryableCount),
	)

	return result
}

// ClassifyVideo classifies a single video based on its error
func (p *FailedVideoProcessor) ClassifyVideo(sub *model.Subtitle) *VideoClassification {
	classification := apperrors.ClassifyErrorString(sub.Error)

	return &VideoClassification{
		SubtitleID:        sub.ID,
		VideoID:           sub.VideoID,
		Title:             sub.Title,
		Error:             sub.Error,
		ErrorType:         classification.TechnicalReason,
		IsTerminal:        classification.IsTerminal,
		IsRetryable:       classification.IsRetryable,
		RecommendedAction: classification.RecommendedAction,
		UserMessage:       classification.UserMessage,
		FailedAt:          sub.UpdatedAt,
	}
}

// GetVideoClassification returns classification for a specific video
func (p *FailedVideoProcessor) GetVideoClassification(ctx context.Context, subtitleID int64) (*VideoClassification, error) {
	sub, err := p.repo.GetSubtitleByID(ctx, subtitleID)
	if err != nil {
		return nil, err
	}

	return p.ClassifyVideo(sub), nil
}

// CanRetry checks if a video can be retried
func (p *FailedVideoProcessor) CanRetry(ctx context.Context, subtitleID int64) (bool, string) {
	sub, err := p.repo.GetSubtitleByID(ctx, subtitleID)
	if err != nil {
		return false, "Video not found"
	}

	status := sub.GetStatus()

	// Already completed - no need to retry
	if status == "completed" {
		return false, "Video already completed"
	}

	// Check if it's a terminal failure
	if status == "failed" || status == "error" {
		classification := apperrors.ClassifyErrorString(sub.Error)

		if classification.IsTerminal {
			return false, classification.UserMessage
		}

		if classification.ShouldWait {
			return false, "Rate limited - please wait before retrying"
		}

		return true, ""
	}

	// Pending/processing - check if stale
	if status == "pending" || status == "processing" || status == "downloading" {
		staleTime := time.Since(sub.UpdatedAt)
		if staleTime > 5*time.Minute {
			return true, "" // Stale - allow retry
		}

		return false, "Still processing"
	}

	return false, "Unknown status"
}

// CleanupTerminalFailures removes old terminal failures
func (p *FailedVideoProcessor) CleanupTerminalFailures(ctx context.Context, olderThan time.Duration) (int, error) {
	subtitles, err := p.repo.GetFailedSubtitles(ctx)
	if err != nil {
		return 0, err
	}

	deleted := 0
	cutoff := time.Now().Add(-olderThan)

	for _, sub := range subtitles {
		classification := p.ClassifyVideo(sub)

		if classification.IsTerminal && sub.UpdatedAt.Before(cutoff) {
			if err := p.repo.DeleteSubtitle(ctx, sub.ID); err != nil {
				p.logger.Error("failed to delete terminal failure",
					zap.Int64("subtitle_id", sub.ID),
					zap.Error(err))

				continue
			}

			deleted++

			p.logger.Info("deleted terminal failure",
				zap.Int64("subtitle_id", sub.ID),
				zap.String("video_id", sub.VideoID),
				zap.String("error_type", classification.ErrorType),
			)
		}
	}

	return deleted, nil
}

// ProcessingResult contains results of a processing run
type ProcessingResult struct {
	ProcessedAt     time.Time
	TotalFailed     int
	TerminalCount   int
	RetryableCount  int
	Classifications []*VideoClassification
	Error           string
}

// GetActionableSummary returns a summary of what can be done with failed videos
func (p *FailedVideoProcessor) GetActionableSummary(ctx context.Context) (*ActionableSummary, error) {
	result := p.ProcessFailedVideos(ctx)

	summary := &ActionableSummary{
		TotalFailed:    result.TotalFailed,
		TerminalCount:  result.TerminalCount,
		RetryableCount: result.RetryableCount,
		ByErrorType:    make(map[string]int),
		ByAction:       make(map[apperrors.ActionType]int),
	}

	for _, c := range result.Classifications {
		summary.ByErrorType[c.ErrorType]++
		summary.ByAction[c.RecommendedAction]++

		if c.IsTerminal {
			summary.TerminalVideos = append(summary.TerminalVideos, VideoSummary{
				VideoID:     c.VideoID,
				Title:       c.Title,
				ErrorType:   c.ErrorType,
				UserMessage: c.UserMessage,
			})
		} else if c.IsRetryable {
			summary.RetryableVideos = append(summary.RetryableVideos, VideoSummary{
				VideoID:     c.VideoID,
				Title:       c.Title,
				ErrorType:   c.ErrorType,
				UserMessage: c.UserMessage,
			})
		}
	}

	return summary, nil
}

// ActionableSummary provides a high-level view of failed videos
type ActionableSummary struct {
	TotalFailed     int
	TerminalCount   int
	RetryableCount  int
	ByErrorType     map[string]int
	ByAction        map[apperrors.ActionType]int
	TerminalVideos  []VideoSummary
	RetryableVideos []VideoSummary
}

// VideoSummary is a brief summary of a video
type VideoSummary struct {
	VideoID     string
	Title       string
	ErrorType   string
	UserMessage string
}
