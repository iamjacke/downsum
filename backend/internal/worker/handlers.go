package worker

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"time"

	"github.com/Jacke/downsum/internal/model"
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

	// Download and save txt file
	tokenAndTitle, err := h.subtitleSvc.DownloadAndSaveSubtitle(ctx, videoID, "txt")
	if err != nil {
		h.stateManager.SetState(videoID, service.StateError, 0, err)
		return err
	}

	// Download and save srt file
	h.stateManager.SetState(videoID, service.StateDownloading, 50, nil)
	_, err = h.subtitleSvc.DownloadAndSaveSubtitle(ctx, videoID, "srt")
	if err != nil {
		h.stateManager.SetState(videoID, service.StateError, 0, err)
		return err
	}

	// Save metadata
	h.stateManager.SetState(videoID, service.StateCompleted, 100, nil)
	metadata := model.SubtitleInfo{
		VideoID: videoID,
		Title:   string(tokenAndTitle),
		AddedAt: time.Now(),
	}
	metadataBytes, err := json.Marshal(metadata)
	if err != nil {
		h.stateManager.SetState(videoID, service.StateError, 0, err)
		return err
	}
	if err := h.storageSvc.SaveMetadata(videoID, metadataBytes); err != nil {
		h.stateManager.SetState(videoID, service.StateError, 0, err)
		return err
	}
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

func (h *TaskHandlers) handleSubtitleContent(ctx context.Context, videoID string, format string) ([]byte, error) {
	return h.subtitleSvc.GetSubtitleContent(ctx, videoID, format)
}

func (h *TaskHandlers) handleDeleteSubtitleContent(ctx context.Context, videoID string) error {
	return h.subtitleSvc.DeleteSubtitleContent(ctx, videoID)
}
