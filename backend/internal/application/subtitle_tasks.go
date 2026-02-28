package application

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"sync"

	apperrors "github.com/Jacke/downsum/internal/errors"
	"github.com/Jacke/downsum/internal/model"
	"github.com/Jacke/downsum/internal/service"
	"go.uber.org/zap"
)

const defaultMaxRetries = 3

// SubtitleContentPort defines subtitle content operations needed by tasks.
type SubtitleContentPort interface {
	GetSubtitleGoOutputWithRetry(ctx context.Context, videoID string, maxRetries int) (*model.PyOutput, error)
	DownloadAndSaveSubtitleWithPyOut(ctx context.Context, videoID string, format string, pyOut *model.PyOutput) ([]byte, error)
	GetSubtitleContent(ctx context.Context, videoID string, format string) ([]byte, error)
	DeleteSubtitleContent(ctx context.Context, videoID string) error
	ValidateSubtitleFiles(ctx context.Context, videoID string) error
}

// StoragePort defines storage operations needed by tasks.
type StoragePort interface {
	SaveFile(ctx context.Context, path string, content []byte) error
	DeleteFromS3(videoID string) error
}

// StateManagerPort defines status operations needed by tasks.
type StateManagerPort interface {
	SetState(videoID string, state service.SubtitleState, progress uint8, err error)
}

// SubtitleRepositoryPort provides access to subtitle records.
type SubtitleRepositoryPort interface {
	GetByVideoID(ctx context.Context, videoID string) (*model.Subtitle, error)
	MarkSubtitleFailed(ctx context.Context, id int64, errorMsg, errorType string) error
}

// SummaryServicePort provides access to summary operations used by tasks.
type SummaryServicePort interface {
	GetOrCreateSummary(ctx context.Context, subtitleID int64, templateID int64, language string) (*model.Summary, bool, error)
}

// UserSettingsPort provides access to user settings.
type UserSettingsPort interface {
	GetSettings(ctx context.Context, userID int64) (*model.UserSettings, error)
}

// SummaryTaskScheduler schedules summary tasks.
type SummaryTaskScheduler interface {
	EnqueueSummaryTask(ctx context.Context, request SummaryTaskRequest) error
}

// RAGTaskScheduler schedules RAG processing tasks.
type RAGTaskScheduler interface {
	EnqueueRAGTask(ctx context.Context, subtitleID int64, videoID string) error
}

// RAGTaskRequest describes a RAG processing request.
type RAGTaskRequest struct {
	SubtitleID int64
	VideoID    string
}

// SummaryTaskRequest describes a summary generation request.
type SummaryTaskRequest struct {
	SummaryID  string
	SubtitleID int64
	TemplateID int64
	Language   string
	Provider   string
	Model      string
}

// FetchSubtitleOptions describes options for fetching subtitles.
type FetchSubtitleOptions struct {
	TemplateID  *int64
	Language    *string
	SkipSummary bool
	MaxRetries  int
}

// SubtitleTaskService contains business logic for subtitle-related tasks.
type SubtitleTaskService struct {
	logger               *zap.Logger
	subtitleSvc          SubtitleContentPort
	storageSvc           StoragePort
	stateManager         StateManagerPort
	subtitleRepo         SubtitleRepositoryPort
	summarySvc           SummaryServicePort
	userSettingsSvc      UserSettingsPort
	summaryTaskScheduler SummaryTaskScheduler
	ragTaskScheduler     RAGTaskScheduler
	ragEnabled           bool
}

// NewSubtitleTaskService creates a new SubtitleTaskService with the provided dependencies.
func NewSubtitleTaskService(
	logger *zap.Logger,
	subtitleSvc SubtitleContentPort,
	storageSvc StoragePort,
	stateManager StateManagerPort,
	subtitleRepo SubtitleRepositoryPort,
	summarySvc SummaryServicePort,
	userSettingsSvc UserSettingsPort,
	summaryTaskScheduler SummaryTaskScheduler,
) *SubtitleTaskService {
	return &SubtitleTaskService{
		logger:               logger,
		subtitleSvc:          subtitleSvc,
		storageSvc:           storageSvc,
		stateManager:         stateManager,
		subtitleRepo:         subtitleRepo,
		summarySvc:           summarySvc,
		userSettingsSvc:      userSettingsSvc,
		summaryTaskScheduler: summaryTaskScheduler,
	}
}

// setErrorState sets error state both in-memory and persists to database.
func (s *SubtitleTaskService) setErrorState(ctx context.Context, videoID string, err error, errorType string) {
	s.stateManager.SetState(videoID, service.StateError, 0, err)

	// Also persist error to database so retry logic works correctly
	// Skip if repository is not available (e.g., in some tests)
	if s.subtitleRepo == nil {
		return
	}

	subtitle, getErr := s.subtitleRepo.GetByVideoID(ctx, videoID)
	if getErr != nil || subtitle == nil {
		s.logger.Warn("failed to get subtitle for error persistence",
			zap.String("video_id", videoID),
			zap.Error(getErr))

		return
	}

	if markErr := s.subtitleRepo.MarkSubtitleFailed(ctx, subtitle.ID, err.Error(), errorType); markErr != nil {
		s.logger.Warn("failed to persist error to database",
			zap.String("video_id", videoID),
			zap.Int64("subtitle_id", subtitle.ID),
			zap.Error(markErr))
	}
}

// FetchSubtitles downloads subtitle formats and updates status.
func (s *SubtitleTaskService) FetchSubtitles(ctx context.Context, videoID string, opts FetchSubtitleOptions) error {
	maxRetries := opts.MaxRetries
	if maxRetries <= 0 {
		maxRetries = defaultMaxRetries
	}

	s.stateManager.SetState(videoID, service.StateDownloading, 10, nil)

	pyOut, err := s.subtitleSvc.GetSubtitleGoOutputWithRetry(ctx, videoID, maxRetries)
	if err != nil {
		errType := "fetch_error"
		if c := apperrors.ClassifyError(err); c != nil && c.TechnicalReason != "" && c.TechnicalReason != string(apperrors.YouTubeErrorUnknown) {
			errType = c.TechnicalReason
		}

		s.setErrorState(ctx, videoID, err, errType)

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

	for _, format := range formats {
		wg.Add(1)

		go func(f string) {
			defer wg.Done()

			content, err := s.subtitleSvc.DownloadAndSaveSubtitleWithPyOut(ctx, videoID, f, pyOut)

			resultCh <- downloadResult{format: f, err: err, content: content}
		}(format)
	}

	wg.Wait()
	close(resultCh)

	var errs []error

	for res := range resultCh {
		if res.err != nil {
			s.logger.Error("subtitle download failed",
				zap.String("videoID", videoID),
				zap.String("format", res.format),
				zap.Error(res.err))
			errs = append(errs, fmt.Errorf("%s: %w", res.format, res.err))
		}
	}

	if len(errs) > 0 {
		joinedErr := errors.Join(errs...)
		s.setErrorState(ctx, videoID, joinedErr, "download_error")

		return joinedErr
	}

	// Validate downloaded subtitle files
	s.stateManager.SetState(videoID, service.StateDownloading, 90, nil)

	if err := s.subtitleSvc.ValidateSubtitleFiles(ctx, videoID); err != nil {
		s.logger.Error("subtitle validation failed",
			zap.String("videoID", videoID),
			zap.Error(err))
		s.setErrorState(ctx, videoID, err, "validation_error")

		return fmt.Errorf("subtitle validation failed: %w", err)
	}

	s.stateManager.SetState(videoID, service.StateCompleted, 100, nil)
	s.maybeScheduleAutoSummary(videoID, opts)
	s.maybeScheduleRAGProcessing(videoID)

	return nil
}

// SummarizeSubtitle generates and stores summary for a video.
func (s *SubtitleTaskService) SummarizeSubtitle(ctx context.Context, videoID string) error {
	s.stateManager.SetState(videoID, service.StateSummarizing, 10, nil)
	s.stateManager.SetState(videoID, service.StateSummarizing, 50, nil)

	summary, err := s.subtitleSvc.GetSubtitleContent(ctx, videoID, "summary")
	if err != nil {
		s.setErrorState(ctx, videoID, err, "summary_error")
		return err
	}

	s.stateManager.SetState(videoID, service.StateSummarizing, 80, nil)

	if err := s.storageSvc.SaveFile(
		ctx,
		filepath.Join(videoID, "summary.txt"),
		[]byte(summary),
	); err != nil {
		s.setErrorState(ctx, videoID, err, "summary_storage_error")
		return err
	}

	s.stateManager.SetState(videoID, service.StateCompleted, 100, nil)

	return nil
}

// DeleteSubtitle removes subtitle content and storage entries.
func (s *SubtitleTaskService) DeleteSubtitle(ctx context.Context, videoID string) error {
	s.stateManager.SetState(videoID, service.StateError, 0, nil)

	if err := s.subtitleSvc.DeleteSubtitleContent(ctx, videoID); err != nil {
		return err
	}

	if err := s.storageSvc.DeleteFromS3(videoID); err != nil {
		return err
	}

	return nil
}

func (s *SubtitleTaskService) maybeScheduleAutoSummary(videoID string, opts FetchSubtitleOptions) {
	if s.summarySvc == nil || s.userSettingsSvc == nil || s.subtitleRepo == nil || s.summaryTaskScheduler == nil {
		return
	}

	if opts.SkipSummary {
		s.logger.Debug("auto-summary skipped (skip_summary flag)", zap.String("videoID", videoID))
		return
	}

	go func() {
		bgCtx := context.Background()

		subtitle, err := s.subtitleRepo.GetByVideoID(bgCtx, videoID)
		if err != nil {
			s.logger.Debug("failed to get subtitle for auto-summary",
				zap.String("videoID", videoID),
				zap.Error(err))

			return
		}

		if subtitle == nil || subtitle.UserID <= 0 {
			s.logger.Debug("subtitle has no user, skipping auto-summary",
				zap.String("videoID", videoID))

			return
		}

		settings, err := s.userSettingsSvc.GetSettings(bgCtx, subtitle.UserID)
		if err != nil {
			s.logger.Debug("failed to get user settings for auto-summary",
				zap.Int64("userID", subtitle.UserID),
				zap.Error(err))

			return
		}

		if !settings.AutoGenerateSummary {
			s.logger.Debug("auto-summary disabled for user",
				zap.Int64("userID", subtitle.UserID))

			return
		}

		templateID := settings.PreferredSummaryTemplateID
		if opts.TemplateID != nil && *opts.TemplateID > 0 {
			templateID = *opts.TemplateID
			s.logger.Debug("using template_id from request",
				zap.Int64("template_id", templateID))
		}

		if templateID == 0 {
			templateID = 1
		}

		language := settings.Language
		if opts.Language != nil && *opts.Language != "" {
			language = *opts.Language
			s.logger.Debug("using language from request",
				zap.String("language", language))
		}

		summary, cached, err := s.summarySvc.GetOrCreateSummary(bgCtx, subtitle.ID, templateID, language)
		if err != nil {
			s.logger.Error("failed to create summary for auto-generation",
				zap.Int64("subtitle_id", subtitle.ID),
				zap.Int64("template_id", templateID),
				zap.Error(err))

			return
		}

		if cached {
			s.logger.Debug("summary already exists (cached)",
				zap.String("summary_id", summary.ID))

			return
		}

		request := SummaryTaskRequest{
			SummaryID:  summary.ID,
			SubtitleID: subtitle.ID,
			TemplateID: templateID,
			Language:   language,
		}

		if err := s.summaryTaskScheduler.EnqueueSummaryTask(bgCtx, request); err != nil {
			s.logger.Error("failed to enqueue auto-summary task",
				zap.String("summary_id", summary.ID),
				zap.Error(err))

			return
		}

		s.logger.Info("auto-summary task submitted",
			zap.String("videoID", videoID),
			zap.String("summaryID", summary.ID),
			zap.Int64("templateID", templateID),
			zap.String("language", language),
			zap.Int64("userID", subtitle.UserID))
	}()
}

// SetRAGTaskScheduler configures the RAG task scheduler.
func (s *SubtitleTaskService) SetRAGTaskScheduler(scheduler RAGTaskScheduler, enabled bool) {
	s.ragTaskScheduler = scheduler
	s.ragEnabled = enabled
}

func (s *SubtitleTaskService) maybeScheduleRAGProcessing(videoID string) {
	if !s.ragEnabled || s.ragTaskScheduler == nil || s.subtitleRepo == nil {
		return
	}

	go func() {
		bgCtx := context.Background()

		subtitle, err := s.subtitleRepo.GetByVideoID(bgCtx, videoID)
		if err != nil {
			s.logger.Debug("failed to get subtitle for RAG processing",
				zap.String("videoID", videoID),
				zap.Error(err))

			return
		}

		if subtitle == nil {
			s.logger.Debug("subtitle not found, skipping RAG processing",
				zap.String("videoID", videoID))

			return
		}

		if err := s.ragTaskScheduler.EnqueueRAGTask(bgCtx, subtitle.ID, videoID); err != nil {
			s.logger.Error("failed to enqueue RAG task",
				zap.Int64("subtitle_id", subtitle.ID),
				zap.String("videoID", videoID),
				zap.Error(err))

			return
		}

		s.logger.Info("RAG processing task submitted",
			zap.String("videoID", videoID),
			zap.Int64("subtitleID", subtitle.ID))
	}()
}
