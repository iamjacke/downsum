// Package service provides business logic implementation for the application.
package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/Jacke/downsum/internal/downsub"
	"github.com/Jacke/downsum/internal/storage"
	"go.uber.org/zap"
)

const (
	// DefaultDownloadTimeout is the default timeout for subtitle downloads
	DefaultDownloadTimeout = 60 * time.Second

	// DefaultMaxRetries is the default maximum number of retry attempts
	DefaultMaxRetries = 3

	// RetryBackoffMultiplier is the multiplier for exponential backoff (in seconds)
	RetryBackoffMultiplier = 30
)

var (
	downsubFetch    = downsub.Fetch
	downsubDownload = downsub.Download
	downsubInitOnce sync.Once
)

// SubtitleContentService handles the storage and retrieval of subtitle content files.
// It provides functionality to manage subtitle files in different formats,
// including raw text, SRT, and metadata files.
type SubtitleContentService struct {
	storage storage.Storage
	subSvc  SubtitleServiceInterface
	logger  *zap.Logger
}

// NewSubtitleContentService creates a new instance of SubtitleContentService.
// It requires a storage service for file operations.
//
// Parameters:
//   - storage: The storage service for file operations
//   - subSvc: The subtitle service for metadata operations
//   - logger: The logger instance
//
// Returns:
//   - *SubtitleContentService: A new SubtitleContentService instance
func NewSubtitleContentService(storage storage.Storage, subSvc SubtitleServiceInterface, logger *zap.Logger) *SubtitleContentService {
	downsubInitOnce.Do(initDownsubOverrides)
	return &SubtitleContentService{
		storage: storage,
		subSvc:  subSvc,
		logger:  logger,
	}
}

// GetSubtitleContent retrieves the content of a subtitle file.
// It looks for the file in the storage using the video ID and filename.
//
// Parameters:
//   - ctx: The context for the operation
//   - videoID: The YouTube video ID
//   - filename: The name of the subtitle file to retrieve
//
// Returns:
//   - []byte: The content of the subtitle file
//   - error: Any error that occurred during retrieval
func (s *SubtitleContentService) GetSubtitleContent(ctx context.Context, videoID string, filename string) ([]byte, error) {
	path := filepath.Join(videoID, filename)

	s.logger.Debug("looking for subtitle file",
		zap.String("path", path),
		zap.String("videoID", videoID),
		zap.String("filename", filename))

	content, err := s.storage.Get(ctx, path)
	if err != nil {
		s.logger.Error("error getting subtitle content",
			zap.String("path", path),
			zap.Error(err))
		return nil, fmt.Errorf("subtitle not found: %w", err)
	}
	return content, nil
}

// GetSubtitleMetadata retrieves metadata for a subtitle.
// It reads and parses the metadata.json file associated with the video.
//
// Parameters:
//   - ctx: The context for the operation
//   - videoID: The YouTube video ID
//
// Returns:
//   - map[string]interface{}: The parsed metadata
//   - error: Any error that occurred during retrieval
func (s *SubtitleContentService) GetSubtitleMetadata(ctx context.Context, videoID string) (map[string]interface{}, error) {
	path := filepath.Join(videoID, "metadata.json")
	data, err := s.storage.Get(ctx, path)
	if err != nil {
		return nil, err
	}

	var metadata map[string]interface{}
	if err := json.Unmarshal(data, &metadata); err != nil {
		return nil, fmt.Errorf("failed to unmarshal metadata: %w", err)
	}

	return metadata, nil
}

// HasSubtitleFiles checks whether at least one subtitle file exists for a video.
func (s *SubtitleContentService) HasSubtitleFiles(ctx context.Context, videoID string) (bool, error) {
	for _, filename := range []string{"subtitle.txt", "subtitle.srt"} {
		exists, err := s.storage.Exists(ctx, filepath.Join(videoID, filename))
		if err != nil {
			return false, err
		}
		if exists {
			return true, nil
		}
	}
	return false, nil
}

// DeleteSubtitleContent removes all subtitle files for a video.
// It deletes the entire directory containing the subtitle files.
//
// Parameters:
//   - ctx: The context for the operation
//   - videoID: The YouTube video ID
//
// Returns:
//   - error: Any error that occurred during deletion
func (s *SubtitleContentService) DeleteSubtitleContent(ctx context.Context, videoID string) error {
	return s.storage.Delete(ctx, videoID)
}

// GetSubtitleGoOutput retrieves subtitle metadata using the built-in downsub client
func (s *SubtitleContentService) GetSubtitleGoOutput(ctx context.Context, videoID string) (*PyOutput, error) {
	videoURL := fmt.Sprintf("https://www.youtube.com/watch?v=%s", videoID)
	ctxTimeout, cancel := context.WithTimeout(ctx, DefaultDownloadTimeout)
	defer cancel()

	result, err := downsubFetch(ctxTimeout, videoURL)
	if err != nil {
		if errors.Is(err, downsub.ErrNoSubtitleToken) {
			s.logger.Error("downsub did not return token",
				zap.String("videoID", videoID),
				zap.Error(err))
			return nil, fmt.Errorf("downsub did not return title/token: %w", err)
		}
		s.logger.Error("error fetching from downsub",
			zap.String("videoID", videoID),
			zap.Error(err))
		return nil, err
	}

	if result == nil || result.Token == "" || result.Title == "" {
		s.logger.Error("downsub returned empty result",
			zap.String("videoID", videoID))
		return nil, fmt.Errorf("downsub did not return title/token")
	}

	pyOut := &PyOutput{
		Title: result.Title,
		Token: result.Token,
	}
	s.logger.Info("downsub fetch successful",
		zap.String("videoID", videoID),
		zap.String("title", pyOut.Title))

	return pyOut, nil
}

// GetSubtitlePyOutput получает PyOutput (title/token) - DEPRECATED: используйте GetSubtitleGoOutput
func (s *SubtitleContentService) GetSubtitlePyOutput(ctx context.Context, videoID string) (*PyOutput, error) {
	return s.GetSubtitleGoOutput(ctx, videoID)
}

// GetSubtitleGoOutputWithRetry retrieves subtitle metadata with retry logic for network errors
func (s *SubtitleContentService) GetSubtitleGoOutputWithRetry(ctx context.Context, videoID string, maxRetries int) (*PyOutput, error) {
	var lastErr error

	for attempt := 0; attempt <= maxRetries; attempt++ {
		if attempt > 0 {
			s.logger.Info("retrying subtitle fetch",
				zap.String("videoID", videoID),
				zap.Int("attempt", attempt),
				zap.Error(lastErr))

			delay := time.Duration(RetryBackoffMultiplier*attempt) * time.Second
			time.Sleep(delay)
		}

		pyOut, err := s.GetSubtitleGoOutput(ctx, videoID)
		if err == nil {
			if attempt > 0 {
				s.logger.Info("subtitle fetch succeeded after retry",
					zap.String("videoID", videoID),
					zap.Int("attempts", attempt+1))
			}
			return pyOut, nil
		}

		lastErr = err

		if !s.shouldRetryError(err) {
			s.logger.Info("error is not retryable, aborting",
				zap.String("videoID", videoID),
				zap.Error(err))
			return nil, err
		}
	}

	s.logger.Error("failed to fetch subtitle after all retries",
		zap.String("videoID", videoID),
		zap.Int("maxRetries", maxRetries),
		zap.Error(lastErr))
	return nil, fmt.Errorf("failed after %d retries: %w", maxRetries, lastErr)
}

// GetSubtitlePyOutputWithRetry is deprecated, use GetSubtitleGoOutputWithRetry instead
func (s *SubtitleContentService) GetSubtitlePyOutputWithRetry(ctx context.Context, videoID string, maxRetries int) (*PyOutput, error) {
	return s.GetSubtitleGoOutputWithRetry(ctx, videoID, maxRetries)
}

// shouldRetryError determines if an error is retryable (network-related)
func (s *SubtitleContentService) shouldRetryError(err error) bool {
	errStr := strings.ToLower(err.Error())

	retryableErrors := []string{
		"read timed out",
		"timeout",
		"connection refused",
		"network is unreachable",
		"no route to host",
		"connection reset",
		"broken pipe",
		"context deadline exceeded",
	}

	for _, retryable := range retryableErrors {
		if strings.Contains(errStr, retryable) {
			return true
		}
	}

	return false
}

// DownloadAndSaveSubtitleWithPyOut downloads and saves subtitle file using downsub metadata
func (s *SubtitleContentService) DownloadAndSaveSubtitleWithPyOut(ctx context.Context, videoID string, format string, pyOut *PyOutput) ([]byte, error) {
	baseURL := "https://download.subtitle.to/"
	encodedTitle := strings.ReplaceAll(url.QueryEscape(pyOut.Title), "+", "%20")
	downloadURL := fmt.Sprintf("%s?title=%s&url=%s&type=%s", baseURL, encodedTitle, pyOut.Token, format)

	s.logger.Info("downloading subtitle",
		zap.String("videoID", videoID),
		zap.String("format", format),
		zap.String("url", downloadURL))

	content, err := downsubDownload(ctx, &downsub.Result{
		Title: pyOut.Title,
		Token: pyOut.Token,
	}, format)
	if err != nil {
		s.logger.Error("subtitle download failed",
			zap.Error(err),
			zap.String("videoID", videoID),
			zap.String("format", format))
		return nil, err
	}

	path := filepath.Join(videoID, fmt.Sprintf("subtitle.%s", format))
	if err := s.storage.SaveFile(ctx, path, content); err != nil {
		return nil, fmt.Errorf("failed to save subtitle: %w", err)
	}

	return content, nil
}

// DownloadAndSaveSubtitle downloads and saves a subtitle file
func (s *SubtitleContentService) DownloadAndSaveSubtitle(ctx context.Context, videoID string, format string) ([]byte, error) {
	pyOut, err := s.GetSubtitleGoOutput(ctx, videoID)
	if err != nil {
		return nil, fmt.Errorf("failed to get subtitle metadata: %w", err)
	}
	return s.DownloadAndSaveSubtitleWithPyOut(ctx, videoID, format, pyOut)
}

// downloadSubtitle is deprecated, use DownloadAndSaveSubtitle instead
func (s *SubtitleContentService) downloadSubtitle(ctx context.Context, videoID string, format string) ([]byte, error) {
	return s.DownloadAndSaveSubtitle(ctx, videoID, format)
}

// GetAbsolutePath returns the absolute file path if storage is local (StorageService)
func (s *SubtitleContentService) GetAbsolutePath(videoID, filename string) (string, bool) {
	if svc, ok := s.storage.(*storage.StorageService); ok {
		return filepath.Join(svc.StoragePath(), videoID, filename), true
	}
	return "", false
}

// ValidateSubtitleFiles validates all downloaded subtitle files for a video.
// It checks that subtitle.txt, subtitle.srt, and metadata.json exist,
// have valid content (minimum 2 words for subtitles), and valid UTF-8 encoding.
//
// Parameters:
//   - ctx: The context for the operation
//   - videoID: The YouTube video ID
//
// Returns:
//   - error: Any validation error that occurred
func (s *SubtitleContentService) ValidateSubtitleFiles(ctx context.Context, videoID string) error {
	validator := NewSubtitleFilesValidator(s.storage, s.logger)
	return validator.ValidateAll(ctx, videoID)
}

func initDownsubOverrides() {
	if os.Getenv("DOWNSUB_STUB") == "" {
		return
	}

	downsubFetch = func(ctx context.Context, videoURL string) (*downsub.Result, error) {
		return &downsub.Result{
			Title:  "stub-title",
			Token:  "stub-token",
			Status: "200",
		}, nil
	}

	downsubDownload = func(ctx context.Context, res *downsub.Result, format string) ([]byte, error) {
		if res == nil || res.Token == "" {
			return nil, downsub.ErrNoSubtitleToken
		}
		return []byte("stub subtitles"), nil
	}
}
