package worker

import (
	"context"
	"fmt"

	"github.com/Jacke/downsum/internal/application"
	"github.com/Jacke/downsum/internal/service"
	"github.com/Jacke/downsum/internal/storage"
	"go.uber.org/zap"
)

// TaskHandlers contains handlers for different task types
type TaskHandlers struct {
	logger      *zap.Logger
	taskService *application.SubtitleTaskService
}

// NewTaskHandlers creates new task handlers
func NewTaskHandlers(
	logger *zap.Logger,
	subtitleSvc service.SubtitleContentServiceInterface,
	storageSvc *storage.StorageService,
	stateManager *service.SubtitleStateManager,
) *TaskHandlers {
	taskService := application.NewSubtitleTaskService(logger, subtitleSvc, storageSvc, stateManager)
	return &TaskHandlers{
		logger:      logger,
		taskService: taskService,
	}
}

func videoIDFromTask(task *Task) (string, error) {
	switch payload := task.Data.(type) {
	case VideoTaskPayload:
		if payload.VideoID == "" {
			return "", fmt.Errorf("missing videoID in payload")
		}
		return payload.VideoID, nil
	case *VideoTaskPayload:
		if payload == nil || payload.VideoID == "" {
			return "", fmt.Errorf("missing videoID in payload")
		}
		return payload.VideoID, nil
	case map[string]interface{}:
		rawID, ok := payload["videoID"]
		if !ok {
			return "", fmt.Errorf("missing videoID in payload")
		}
		videoID, ok := rawID.(string)
		if !ok || videoID == "" {
			return "", fmt.Errorf("invalid videoID type")
		}
		return videoID, nil
	default:
		return "", fmt.Errorf("unsupported payload type: %T", task.Data)
	}
}

// HandleFetchTask processes a fetch task
func (h *TaskHandlers) HandleFetchTask(ctx context.Context, task *Task) error {
	h.logger.Info("HandleFetchTask", zap.Any("task", task))

	videoID, err := videoIDFromTask(task)
	if err != nil {
		h.logger.Error("HandleFetchTask invalid payload", zap.Error(err), zap.Any("task", task))
		return fmt.Errorf("invalid payload type for fetch task")
	}

	return h.taskService.FetchSubtitles(ctx, videoID, task.MaxRetries)
}

// HandleSummaryTask processes a summary task
func (h *TaskHandlers) HandleSummaryTask(ctx context.Context, task *Task) error {
	videoID, err := videoIDFromTask(task)
	if err != nil {
		return fmt.Errorf("invalid payload type for summary task")
	}

	return h.taskService.SummarizeSubtitle(ctx, videoID)
}

// HandleDeleteTask processes a delete task
func (h *TaskHandlers) HandleDeleteTask(ctx context.Context, task *Task) error {
	videoID, err := videoIDFromTask(task)
	if err != nil {
		return fmt.Errorf("invalid payload type for delete task")
	}

	return h.taskService.DeleteSubtitle(ctx, videoID)
}
