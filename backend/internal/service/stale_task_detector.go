package service

import (
	"context"
	"sync"
	"time"

	"go.uber.org/zap"
)

// WorkerPoolChecker interface for checking tasks in worker pool
// This avoids import cycle with worker package
type WorkerPoolChecker interface {
	HasTask(taskID string) bool
	HasTaskByVideoID(videoID string) bool
	GetTaskIDs() []string
}

// StaleTaskDetectorConfig holds configuration for the stale task detector
type StaleTaskDetectorConfig struct {
	// CheckInterval is how often to check for stale tasks
	CheckInterval time.Duration
	// StaleThreshold is how long a task can be in pending/processing before being considered stale
	StaleThreshold time.Duration
	// AutoRequeue if true, stale tasks will be re-queued; if false, marked as failed
	AutoRequeue bool
	// MaxStaleAge is the maximum age after which a task is marked failed instead of requeued
	MaxStaleAge time.Duration
}

// DefaultStaleTaskDetectorConfig returns sensible defaults
func DefaultStaleTaskDetectorConfig() StaleTaskDetectorConfig {
	return StaleTaskDetectorConfig{
		CheckInterval:  5 * time.Minute,
		StaleThreshold: 30 * time.Minute,
		AutoRequeue:    false, // Default to marking as failed
		MaxStaleAge:    24 * time.Hour,
	}
}

// StaleSubtitleRepository is the interface for stale task detection.
type StaleSubtitleRepository interface {
	FindStaleSubtitles(ctx context.Context, staleThreshold time.Duration) ([]*StaleSubtitle, error)
	MarkSubtitleFailed(ctx context.Context, id int64, errorMsg, errorType string) error
	ResetSubtitleToPending(ctx context.Context, id int64) error
}

// StaleSubtitle represents a potentially stale subtitle task
type StaleSubtitle struct {
	ID        int64
	VideoID   string
	Status    string
	UpdatedAt time.Time
}

// StaleTaskDetector periodically checks for and handles stale tasks
type StaleTaskDetector struct {
	config     StaleTaskDetectorConfig
	pool       WorkerPoolChecker
	repository StaleSubtitleRepository
	logger     *zap.Logger

	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup
}

// NewStaleTaskDetector creates a new stale task detector
func NewStaleTaskDetector(
	config StaleTaskDetectorConfig,
	pool WorkerPoolChecker,
	repository StaleSubtitleRepository,
	logger *zap.Logger,
) *StaleTaskDetector {
	ctx, cancel := context.WithCancel(context.Background())

	return &StaleTaskDetector{
		config:     config,
		pool:       pool,
		repository: repository,
		logger:     logger.Named("stale-task-detector"),
		ctx:        ctx,
		cancel:     cancel,
	}
}

// Start begins the periodic stale task detection
func (d *StaleTaskDetector) Start() {
	d.wg.Add(1)

	go d.run()

	d.logger.Info("stale task detector started",
		zap.Duration("check_interval", d.config.CheckInterval),
		zap.Duration("stale_threshold", d.config.StaleThreshold),
	)
}

// Stop gracefully stops the detector
func (d *StaleTaskDetector) Stop() {
	d.cancel()
	d.wg.Wait()
	d.logger.Info("stale task detector stopped")
}

// run is the main loop for the detector
func (d *StaleTaskDetector) run() {
	defer d.wg.Done()

	// Run immediately on start
	d.checkStaleTasks()

	ticker := time.NewTicker(d.config.CheckInterval)
	defer ticker.Stop()

	for {
		select {
		case <-d.ctx.Done():
			return
		case <-ticker.C:
			d.checkStaleTasks()
		}
	}
}

// checkStaleTasks finds and handles stale tasks
func (d *StaleTaskDetector) checkStaleTasks() {
	ctx, cancel := context.WithTimeout(d.ctx, 30*time.Second)
	defer cancel()

	staleSubtitles, err := d.repository.FindStaleSubtitles(ctx, d.config.StaleThreshold)
	if err != nil {
		d.logger.Error("failed to find stale subtitles", zap.Error(err))
		return
	}

	if len(staleSubtitles) == 0 {
		d.logger.Debug("no stale tasks found")
		return
	}

	d.logger.Info("found stale tasks", zap.Int("count", len(staleSubtitles)))

	// Get current task IDs from worker pool
	poolTaskIDs := make(map[string]bool)
	for _, id := range d.pool.GetTaskIDs() {
		poolTaskIDs[id] = true
	}

	for _, subtitle := range staleSubtitles {
		// Check if task is actually in the worker pool
		taskID := subtitle.VideoID // Task ID is usually the video ID
		if d.pool.HasTask(taskID) || d.pool.HasTaskByVideoID(subtitle.VideoID) {
			d.logger.Debug("stale subtitle has active task in pool, skipping",
				zap.Int64("subtitle_id", subtitle.ID),
				zap.String("video_id", subtitle.VideoID),
			)

			continue
		}

		// Task is not in pool - it's orphaned
		d.handleOrphanedTask(ctx, subtitle)
	}
}

// handleOrphanedTask handles a task that is stale and not in the worker pool
func (d *StaleTaskDetector) handleOrphanedTask(ctx context.Context, subtitle *StaleSubtitle) {
	age := time.Since(subtitle.UpdatedAt)

	// If too old, always mark as failed
	if age > d.config.MaxStaleAge {
		d.markTaskFailed(ctx, subtitle, "task exceeded maximum stale age")
		return
	}

	// Either requeue or mark as failed based on config
	if d.config.AutoRequeue {
		d.requeueTask(ctx, subtitle)
	} else {
		d.markTaskFailed(ctx, subtitle, "task became stale without completion")
	}
}

// markTaskFailed marks a stale task as failed
func (d *StaleTaskDetector) markTaskFailed(ctx context.Context, subtitle *StaleSubtitle, reason string) {
	err := d.repository.MarkSubtitleFailed(ctx, subtitle.ID, reason, "stale_task")
	if err != nil {
		d.logger.Error("failed to mark stale task as failed",
			zap.Int64("subtitle_id", subtitle.ID),
			zap.String("video_id", subtitle.VideoID),
			zap.Error(err),
		)

		return
	}

	d.logger.Info("marked stale task as failed",
		zap.Int64("subtitle_id", subtitle.ID),
		zap.String("video_id", subtitle.VideoID),
		zap.String("previous_status", subtitle.Status),
		zap.Duration("stale_duration", time.Since(subtitle.UpdatedAt)),
		zap.String("reason", reason),
	)
}

// requeueTask resets a stale task to pending for retry
func (d *StaleTaskDetector) requeueTask(ctx context.Context, subtitle *StaleSubtitle) {
	err := d.repository.ResetSubtitleToPending(ctx, subtitle.ID)
	if err != nil {
		d.logger.Error("failed to reset stale task to pending",
			zap.Int64("subtitle_id", subtitle.ID),
			zap.String("video_id", subtitle.VideoID),
			zap.Error(err),
		)

		return
	}

	d.logger.Info("reset stale task to pending for retry",
		zap.Int64("subtitle_id", subtitle.ID),
		zap.String("video_id", subtitle.VideoID),
		zap.String("previous_status", subtitle.Status),
		zap.Duration("stale_duration", time.Since(subtitle.UpdatedAt)),
	)
}

// CheckNow forces an immediate check for stale tasks (useful for testing)
func (d *StaleTaskDetector) CheckNow() {
	d.checkStaleTasks()
}

// StaleTaskDetectorStats holds current statistics about the detector.
type StaleTaskDetectorStats struct {
	LastCheckTime   time.Time `json:"last_check_time"`
	StaleTasksFound int       `json:"stale_tasks_found"`
	TasksMarkedFail int       `json:"tasks_marked_failed"`
	TasksRequeued   int       `json:"tasks_requeued"`
}
