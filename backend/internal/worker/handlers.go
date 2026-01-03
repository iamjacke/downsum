package worker

import (
	"context"
	"fmt"
	"path/filepath"
	"sync"

	"errors"

	"github.com/Jacke/downsum/internal/service"
	"github.com/Jacke/downsum/internal/storage"
	"go.uber.org/zap"
)

// TaskHandlers contains handlers for different task types
type TaskHandlers struct {
	logger       *zap.Logger
	subtitleSvc  service.SubtitleContentServiceInterface
	storageSvc   *storage.StorageService
	stateManager *service.SubtitleStateManager
}

// NewTaskHandlers creates new task handlers
func NewTaskHandlers(
	logger *zap.Logger,
	subtitleSvc service.SubtitleContentServiceInterface,
	storageSvc *storage.StorageService,
	stateManager *service.SubtitleStateManager,
) *TaskHandlers {
	return &TaskHandlers{
		logger:       logger,
		subtitleSvc:  subtitleSvc,
		storageSvc:   storageSvc,
		stateManager: stateManager,
	}
}

// HandleFetchTask processes a fetch task
func (h *TaskHandlers) HandleFetchTask(ctx context.Context, task *Task) error {
	h.logger.Info("HandleFetchTask", zap.Any("task", task))

	payload, ok := task.Data.(map[string]interface{})
	if !ok {
		h.logger.Error("HandleFetchTask invalid payload type for fetch task", zap.Any("task", task))
		return fmt.Errorf("invalid payload type for fetch task")
	}

	videoID := payload["videoID"].(string)

	// Update state
	h.stateManager.SetState(videoID, service.StateDownloading, 10, nil)

	// Fetch subtitle metadata with retry logic for network errors
	pyOut, err := h.subtitleSvc.GetSubtitleGoOutputWithRetry(ctx, videoID, DefaultMaxRetries)
	if err != nil {
		h.stateManager.SetState(videoID, service.StateError, 0, err)
		return err
	}

	formats := []string{"txt", "srt"}

	type downloadResult struct {
		format  string
		err     error
		content []byte
	}

	resultCh := make(chan downloadResult, len(formats))
	var wg sync.WaitGroup

	// Download all formats concurrently
	for _, format := range formats {
		wg.Add(1)
		go func(f string) {
			defer wg.Done()
			content, err := h.subtitleSvc.DownloadAndSaveSubtitleWithPyOut(ctx, videoID, f, pyOut)
			resultCh <- downloadResult{format: f, err: err, content: content}
		}(format)
	}

	// Wait for all downloads to complete
	wg.Wait()
	close(resultCh)

	// Collect errors from all download attempts
	var errs []error
	for res := range resultCh {
		if res.err != nil {
			h.logger.Error("subtitle download failed",
				zap.String("videoID", videoID),
				zap.String("format", res.format),
				zap.Error(res.err))
			errs = append(errs, fmt.Errorf("%s: %w", res.format, res.err))
		}
	}

	// If any downloads failed, return joined error
	if len(errs) > 0 {
		joinedErr := errors.Join(errs...)
		h.stateManager.SetState(videoID, service.StateError, 0, joinedErr)
		return joinedErr
	}

	// Save metadata
	h.stateManager.SetState(videoID, service.StateCompleted, 100, nil)
	return nil
}

// HandleSummaryTask processes a summary task
func (h *TaskHandlers) HandleSummaryTask(ctx context.Context, task *Task) error {
	payload, ok := task.Data.(map[string]interface{})
	if !ok {
		return fmt.Errorf("invalid payload type for summary task")
	}

	videoID := payload["videoID"].(string)

	// Update state
	h.stateManager.SetState(videoID, service.StateSummarizing, 10, nil)

	// Generate summary
	h.stateManager.SetState(videoID, service.StateSummarizing, 50, nil)
	summary, err := h.subtitleSvc.GetSubtitleContent(ctx, videoID, "summary")
	if err != nil {
		h.stateManager.SetState(videoID, service.StateError, 0, err)
		return err
	}

	// Save summary
	h.stateManager.SetState(videoID, service.StateSummarizing, 80, nil)
	if err := h.storageSvc.SaveFile(
		ctx,
		filepath.Join(videoID, "summary.txt"),
		[]byte(summary),
	); err != nil {
		h.stateManager.SetState(videoID, service.StateError, 0, err)
		return err
	}

	// Update state to completed
	h.stateManager.SetState(videoID, service.StateCompleted, 100, nil)
	return nil
}

// HandleDeleteTask processes a delete task
func (h *TaskHandlers) HandleDeleteTask(ctx context.Context, task *Task) error {
	payload, ok := task.Data.(map[string]interface{})
	if !ok {
		return fmt.Errorf("invalid payload type for delete task")
	}

	videoID := payload["videoID"].(string)

	// Update state
	h.stateManager.SetState(videoID, service.StateError, 0, nil)

	// Delete from storage
	if err := h.subtitleSvc.DeleteSubtitleContent(ctx, videoID); err != nil {
		return err
	}

	// Delete from S3
	if err := h.storageSvc.DeleteFromS3(videoID); err != nil {
		return err
	}

	return nil
}
