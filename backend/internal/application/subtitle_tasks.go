package application

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"sync"

	"github.com/Jacke/downsum/internal/service"
	"go.uber.org/zap"
)

const defaultMaxRetries = 3

// SubtitleContentPort defines subtitle content operations needed by tasks.
type SubtitleContentPort interface {
	GetSubtitleGoOutputWithRetry(ctx context.Context, videoID string, maxRetries int) (*service.PyOutput, error)
	DownloadAndSaveSubtitleWithPyOut(ctx context.Context, videoID string, format string, pyOut *service.PyOutput) ([]byte, error)
	GetSubtitleContent(ctx context.Context, videoID string, format string) ([]byte, error)
	DeleteSubtitleContent(ctx context.Context, videoID string) error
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

// SubtitleTaskService contains business logic for subtitle-related tasks.
type SubtitleTaskService struct {
	logger       *zap.Logger
	subtitleSvc  SubtitleContentPort
	storageSvc   StoragePort
	stateManager StateManagerPort
}

func NewSubtitleTaskService(
	logger *zap.Logger,
	subtitleSvc SubtitleContentPort,
	storageSvc StoragePort,
	stateManager StateManagerPort,
) *SubtitleTaskService {
	return &SubtitleTaskService{
		logger:       logger,
		subtitleSvc:  subtitleSvc,
		storageSvc:   storageSvc,
		stateManager: stateManager,
	}
}

// FetchSubtitles downloads subtitle formats and updates status.
func (s *SubtitleTaskService) FetchSubtitles(ctx context.Context, videoID string, maxRetries int) error {
	if maxRetries <= 0 {
		maxRetries = defaultMaxRetries
	}

	s.stateManager.SetState(videoID, service.StateDownloading, 10, nil)

	pyOut, err := s.subtitleSvc.GetSubtitleGoOutputWithRetry(ctx, videoID, maxRetries)
	if err != nil {
		s.stateManager.SetState(videoID, service.StateError, 0, err)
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
		s.stateManager.SetState(videoID, service.StateError, 0, joinedErr)
		return joinedErr
	}

	s.stateManager.SetState(videoID, service.StateCompleted, 100, nil)
	return nil
}

// SummarizeSubtitle generates and stores summary for a video.
func (s *SubtitleTaskService) SummarizeSubtitle(ctx context.Context, videoID string) error {
	s.stateManager.SetState(videoID, service.StateSummarizing, 10, nil)
	s.stateManager.SetState(videoID, service.StateSummarizing, 50, nil)

	summary, err := s.subtitleSvc.GetSubtitleContent(ctx, videoID, "summary")
	if err != nil {
		s.stateManager.SetState(videoID, service.StateError, 0, err)
		return err
	}

	s.stateManager.SetState(videoID, service.StateSummarizing, 80, nil)
	if err := s.storageSvc.SaveFile(
		ctx,
		filepath.Join(videoID, "summary.txt"),
		[]byte(summary),
	); err != nil {
		s.stateManager.SetState(videoID, service.StateError, 0, err)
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
