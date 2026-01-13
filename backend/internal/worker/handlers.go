package worker

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"

	"github.com/Jacke/downsum/internal/application"
	"github.com/Jacke/downsum/internal/downsub"
	"github.com/Jacke/downsum/internal/repository"
	"github.com/Jacke/downsum/internal/service"
	"github.com/Jacke/downsum/internal/storage"
	"go.uber.org/zap"
)

var errMissingSummaryPayload = errors.New("missing summary payload")

// TaskHandlers contains handlers for different task types.
type TaskHandlers struct {
	logger        *zap.Logger
	subtitleTasks *application.SubtitleTaskService
	summaryTasks  *application.SummaryTaskService
}

// NewTaskHandlers creates new task handlers.
func NewTaskHandlers(
	logger *zap.Logger,
	subtitleSvc service.SubtitleContentServiceInterface,
	subtitleRepo repository.SubtitleRepository,
	summarySvc *service.SummaryService,
	userSettingsSvc *service.UserSettingsService,
	storageSvc *storage.StorageService,
	stateManager *service.SubtitleStateManager,
	pool *Pool,
) *TaskHandlers {
	var scheduler application.SummaryTaskScheduler
	if pool != nil {
		scheduler = &summaryTaskEnqueuer{pool: pool}
	}

	subtitleTasks := application.NewSubtitleTaskService(
		logger,
		subtitleSvc,
		storageSvc,
		stateManager,
		subtitleRepo,
		summarySvc,
		userSettingsSvc,
		scheduler,
	)

	var summaryTasks *application.SummaryTaskService
	if summarySvc != nil {
		summaryTasks = application.NewSummaryTaskService(logger, summarySvc)
	}

	return &TaskHandlers{
		logger:        logger,
		subtitleTasks: subtitleTasks,
		summaryTasks:  summaryTasks,
	}
}

// HandleFetchTask processes a fetch task.
func (h *TaskHandlers) HandleFetchTask(ctx context.Context, task *Task) error {
	h.logger.Info("HandleFetchTask", zap.Any("task", task))

	payload, err := fetchPayloadFromTask(task)
	if err != nil {
		h.logger.Error("HandleFetchTask invalid payload", zap.Error(err), zap.Any("task", task))
		return NonRetryable(err)
	}

	if err := h.subtitleTasks.FetchSubtitles(ctx, payload.VideoID, application.FetchSubtitleOptions{
		TemplateID:  payload.TemplateID,
		Language:    payload.Language,
		SkipSummary: payload.SkipSummary,
		MaxRetries:  task.MaxRetries,
	}); err != nil {
		return classifyFetchError(task, err)
	}

	return nil
}

// HandleSummaryTask processes a summary task.
func (h *TaskHandlers) HandleSummaryTask(ctx context.Context, task *Task) error {
	payload, err := summaryPayloadFromTask(task)
	if err == nil {
		if h.summaryTasks == nil {
			return NonRetryable(fmt.Errorf("summary task service unavailable"))
		}

		if err := h.summaryTasks.ProcessSummaryTask(ctx, application.SummaryTaskRequest{
			SummaryID:  payload.SummaryID,
			SubtitleID: payload.SubtitleID,
			TemplateID: payload.TemplateID,
			Language:   payload.Language,
			Provider:   payload.Provider,
			Model:      payload.Model,
		}); err != nil {
			return classifySummaryError(task, err)
		}
		return nil
	}

	if !errors.Is(err, errMissingSummaryPayload) {
		return NonRetryable(err)
	}

	videoID, err := videoIDFromTask(task)
	if err != nil {
		return NonRetryable(err)
	}

	if err := h.subtitleTasks.SummarizeSubtitle(ctx, videoID); err != nil {
		return WithHeal(Retryable(err), healPlanForTask(task))
	}
	return nil
}

// HandleDeleteTask processes a delete task.
func (h *TaskHandlers) HandleDeleteTask(ctx context.Context, task *Task) error {
	videoID, err := videoIDFromTask(task)
	if err != nil {
		return NonRetryable(err)
	}

	if err := h.subtitleTasks.DeleteSubtitle(ctx, videoID); err != nil {
		return Retryable(err)
	}
	return nil
}

type summaryTaskEnqueuer struct {
	pool *Pool
}

func (s *summaryTaskEnqueuer) EnqueueSummaryTask(ctx context.Context, request application.SummaryTaskRequest) error {
	if s.pool == nil {
		return fmt.Errorf("task pool is not available")
	}

	if request.Provider != "" || request.Model != "" {
		return s.pool.SubmitTask(NewSummaryTaskWithProvider(
			request.SummaryID,
			request.SubtitleID,
			request.TemplateID,
			request.Language,
			request.Provider,
			request.Model,
		))
	}

	return s.pool.SubmitTask(NewSummaryTask(
		request.SummaryID,
		request.SubtitleID,
		request.TemplateID,
		request.Language,
	))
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
	case FetchTaskPayload:
		if payload.VideoID == "" {
			return "", fmt.Errorf("missing videoID in payload")
		}
		return payload.VideoID, nil
	case *FetchTaskPayload:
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

func fetchPayloadFromTask(task *Task) (FetchTaskPayload, error) {
	if payload, ok := PayloadAs[FetchTaskPayload](task); ok {
		if payload.VideoID == "" {
			return FetchTaskPayload{}, fmt.Errorf("missing videoID in payload")
		}
		return payload, nil
	}
	if payload, ok := PayloadAs[*FetchTaskPayload](task); ok {
		if payload == nil || payload.VideoID == "" {
			return FetchTaskPayload{}, fmt.Errorf("missing videoID in payload")
		}
		return *payload, nil
	}
	switch payload := task.Data.(type) {
	case VideoTaskPayload:
		if payload.VideoID == "" {
			return FetchTaskPayload{}, fmt.Errorf("missing videoID in payload")
		}
		return FetchTaskPayload{VideoID: payload.VideoID}, nil
	case *VideoTaskPayload:
		if payload == nil || payload.VideoID == "" {
			return FetchTaskPayload{}, fmt.Errorf("missing videoID in payload")
		}
		return FetchTaskPayload{VideoID: payload.VideoID}, nil
	case map[string]interface{}:
		videoID, err := videoIDFromMap(payload)
		if err != nil {
			return FetchTaskPayload{}, err
		}

		options := FetchTaskPayload{VideoID: videoID}
		if rawSkip, ok := payload["skip_summary"]; ok {
			skipSummary, ok := rawSkip.(bool)
			if !ok {
				return FetchTaskPayload{}, fmt.Errorf("invalid skip_summary type")
			}
			options.SkipSummary = skipSummary
		}

		if rawTemplate, ok := payload["template_id"]; ok {
			templateID, ok := int64FromValue(rawTemplate)
			if !ok {
				return FetchTaskPayload{}, fmt.Errorf("invalid template_id type")
			}
			options.TemplateID = &templateID
		}

		if rawLanguage, ok := payload["language"]; ok {
			language, ok := rawLanguage.(string)
			if !ok {
				return FetchTaskPayload{}, fmt.Errorf("invalid language type")
			}
			if language != "" {
				options.Language = &language
			}
		}

		return options, nil
	default:
		return FetchTaskPayload{}, fmt.Errorf("unsupported payload type: %T", task.Data)
	}
}

func summaryPayloadFromTask(task *Task) (SummaryTaskPayload, error) {
	if payload, ok := PayloadAs[SummaryTaskPayload](task); ok {
		if payload.SummaryID == "" || payload.SubtitleID <= 0 || payload.TemplateID <= 0 {
			return SummaryTaskPayload{}, fmt.Errorf("invalid summary payload")
		}
		if payload.Language == "" {
			payload.Language = "en"
		}
		return payload, nil
	}
	if payload, ok := PayloadAs[*SummaryTaskPayload](task); ok {
		if payload == nil {
			return SummaryTaskPayload{}, fmt.Errorf("invalid summary payload")
		}
		return summaryPayloadFromTask(&Task{Data: *payload})
	}
	switch task.Data.(type) {
	case VideoTaskPayload, *VideoTaskPayload, FetchTaskPayload, *FetchTaskPayload:
		return SummaryTaskPayload{}, errMissingSummaryPayload
	case map[string]interface{}:
		payload := task.Data.(map[string]interface{})
		rawSummaryID, ok := payload["summary_id"]
		if !ok {
			return SummaryTaskPayload{}, errMissingSummaryPayload
		}

		summaryID, ok := stringFromValue(rawSummaryID)
		if !ok {
			return SummaryTaskPayload{}, fmt.Errorf("missing or invalid summary_id in task data")
		}

		subtitleID, ok := int64FromValue(payload["subtitle_id"])
		if !ok || subtitleID <= 0 {
			return SummaryTaskPayload{}, fmt.Errorf("missing or invalid subtitle_id in task data")
		}

		templateID, ok := int64FromValue(payload["template_id"])
		if !ok || templateID <= 0 {
			return SummaryTaskPayload{}, fmt.Errorf("missing or invalid template_id in task data")
		}

		language, _ := payload["language"].(string)
		if language == "" {
			language = "en"
		}

		provider, _ := payload["provider"].(string)
		model, _ := payload["model"].(string)

		return SummaryTaskPayload{
			SummaryID:  summaryID,
			SubtitleID: subtitleID,
			TemplateID: templateID,
			Language:   language,
			Provider:   provider,
			Model:      model,
		}, nil
	default:
		return SummaryTaskPayload{}, errMissingSummaryPayload
	}
}

func videoIDFromMap(payload map[string]interface{}) (string, error) {
	rawID, ok := payload["videoID"]
	if !ok {
		return "", fmt.Errorf("missing videoID in payload")
	}
	videoID, ok := rawID.(string)
	if !ok || videoID == "" {
		return "", fmt.Errorf("invalid videoID type")
	}
	return videoID, nil
}

func int64FromValue(value interface{}) (int64, bool) {
	switch typed := value.(type) {
	case int:
		return int64(typed), true
	case int32:
		return int64(typed), true
	case int64:
		return typed, true
	case float32:
		return int64(typed), true
	case float64:
		return int64(typed), true
	case json.Number:
		parsed, err := typed.Int64()
		return parsed, err == nil
	case string:
		parsed, err := strconv.ParseInt(typed, 10, 64)
		return parsed, err == nil
	default:
		return 0, false
	}
}

func stringFromValue(value interface{}) (string, bool) {
	switch v := value.(type) {
	case string:
		if v == "" {
			return "", false
		}
		return v, true
	case fmt.Stringer:
		str := v.String()
		if str == "" {
			return "", false
		}
		return str, true
	case float64:
		return strconv.FormatInt(int64(v), 10), true
	case int:
		return strconv.Itoa(v), true
	case int64:
		return strconv.FormatInt(v, 10), true
	default:
		return "", false
	}
}

func classifyFetchError(task *Task, err error) error {
	if errors.Is(err, downsub.ErrEmptyURL) || errors.Is(err, downsub.ErrNoSubtitleToken) {
		return NonRetryable(err)
	}
	return WithHeal(Retryable(err), healPlanForTask(task))
}

func classifySummaryError(task *Task, err error) error {
	return WithHeal(Retryable(err), healPlanForTask(task))
}

func healPlanForTask(task *Task) HealPlan {
	next := task.Clone()
	if next != nil {
		next.Priority = PriorityLow
	}
	return HealPlan{
		Task:        next,
		Delay:       DefaultHealBackoff,
		MaxAttempts: DefaultMaxHealAttempts,
	}
}
