// Package task provides a service layer for submitting and managing
// asynchronous tasks via the worker pool.
package task

import (
	"context"
	"fmt"

	"github.com/Jacke/downsum/internal/worker"
	"go.uber.org/zap"
)

// TaskService encapsulates worker pool operations and provides a clean interface
// for submitting asynchronous tasks. This service hides the implementation details
// of the worker pool from handlers and other services.
type TaskService struct { //nolint:revive
	pool   *worker.Pool
	logger *zap.Logger
}

// NewTaskService creates a new TaskService instance.
//
// Parameters:
//   - pool: The worker pool for task execution
//   - logger: The logger instance
//
// Returns:
//   - *TaskService: A new TaskService instance
func NewTaskService(pool *worker.Pool, logger *zap.Logger) *TaskService {
	return &TaskService{
		pool:   pool,
		logger: logger,
	}
}

// SubmitSubtitleFetch submits a subtitle download task to the worker pool.
// This method handles the creation of the task and submission to the pool.
//
// Parameters:
//   - ctx: The context for the operation
//   - videoID: The YouTube video ID
//   - templateID: Optional template ID for auto-generated summary
//   - language: Optional language for summary
//   - skipSummary: If true, skip automatic summary generation
//
// Returns:
//   - error: Any error that occurred during task submission
func (s *TaskService) SubmitSubtitleFetch(_ context.Context, videoID string, templateID *int64, language *string, skipSummary bool) error {
	task := worker.NewFetchTaskWithOptions(videoID, templateID, language, skipSummary)

	if err := s.pool.SubmitTask(task); err != nil {
		s.logger.Error("failed to submit subtitle fetch task",
			zap.String("videoID", videoID),
			zap.Error(err))

		return fmt.Errorf("failed to submit subtitle fetch task: %w", err)
	}

	s.logger.Info("subtitle fetch task submitted successfully",
		zap.String("videoID", videoID),
		zap.String("taskID", task.ID))

	return nil
}

// SubmitSummaryGeneration submits a summary generation task to the worker pool.
//
// Parameters:
//   - ctx: The context for the operation
//   - summaryID: The ID of the summary record
//   - subtitleID: The ID of the subtitle to summarize
//   - templateID: The ID of the prompt template to use
//   - language: The language for the summary
//
// Returns:
//   - error: Any error that occurred during task submission
func (s *TaskService) SubmitSummaryGeneration(_ context.Context, summaryID string, subtitleID, templateID int64, language string) error {
	task := worker.NewSummaryTask(summaryID, subtitleID, templateID, language)

	if err := s.pool.SubmitTask(task); err != nil {
		s.logger.Error("failed to submit summary generation task",
			zap.String("summaryID", summaryID),
			zap.Int64("subtitleID", subtitleID),
			zap.Error(err))

		return fmt.Errorf("failed to submit summary generation task: %w", err)
	}

	s.logger.Info("summary generation task submitted successfully",
		zap.String("summaryID", summaryID),
		zap.String("taskID", task.ID))

	return nil
}

// SubmitDelete submits a subtitle deletion task to the worker pool.
//
// Parameters:
//   - ctx: The context for the operation
//   - videoID: The YouTube video ID
//
// Returns:
//   - error: Any error that occurred during task submission
func (s *TaskService) SubmitDelete(_ context.Context, videoID string) error {
	task := worker.NewDeleteTask(videoID)

	if err := s.pool.SubmitTask(task); err != nil {
		s.logger.Error("failed to submit delete task",
			zap.String("videoID", videoID),
			zap.Error(err))

		return fmt.Errorf("failed to submit delete task: %w", err)
	}

	s.logger.Info("delete task submitted successfully",
		zap.String("videoID", videoID),
		zap.String("taskID", task.ID))

	return nil
}

// GetPoolStatus returns the current status of the worker pool.
//
// Parameters:
//   - ctx: The context for the operation
//
// Returns:
//   - map[string]interface{}: Pool status information
func (s *TaskService) GetPoolStatus(_ context.Context) map[string]interface{} {
	if s.pool == nil {
		return map[string]interface{}{
			"error": "worker pool not initialized",
		}
	}

	// Note: Pool status methods may need to be added to worker.Pool interface
	return map[string]interface{}{
		"pool": "initialized",
	}
}
