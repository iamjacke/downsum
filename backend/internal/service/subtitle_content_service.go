// Package service provides business logic implementation for the application.
package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/url"
	"path/filepath"
	"strings"
	"time"

	"github.com/Jacke/downsum/internal/downsub"
	"github.com/Jacke/downsum/internal/storage"
	"go.uber.org/zap"
)

var (
	downsubFetch    = downsub.Fetch
	downsubDownload = downsub.Download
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

	log.Printf("Looking for subtitle file at path: %s", path)
	content, err := s.storage.Get(ctx, path)
	if err != nil {
		log.Printf("Error getting subtitle content: %v", err)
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

// GetSubtitleGoOutput получает PyOutput используя встроенную реализацию short_en
func (s *SubtitleContentService) GetSubtitleGoOutput(ctx context.Context, videoID string) (*PyOutput, error) {
	videoURL := fmt.Sprintf("https://www.youtube.com/watch?v=%s", videoID)
	ctxTimeout, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()

	result, err := downsubFetch(ctxTimeout, videoURL)
	if err != nil {
		if errors.Is(err, downsub.ErrNoSubtitleToken) {
			s.logger.Error("downsub не вернул token", zap.String("videoID", videoID), zap.Error(err))
			return nil, fmt.Errorf("downsub не вернул title/token: %w", err)
		}
		s.logger.Error("ошибка при запросе downsub", zap.String("videoID", videoID), zap.Error(err))
		return nil, err
	}

	if result == nil || result.Token == "" || result.Title == "" {
		s.logger.Error("downsub вернул пустой результат", zap.String("videoID", videoID))
		return nil, fmt.Errorf("downsub не вернул title/token")
	}

	pyOut := &PyOutput{
		Title: result.Title,
		Token: result.Token,
	}
	s.logger.Info("downsub вернул", zap.Any("pyOut", pyOut))

	return pyOut, nil
}

// GetSubtitlePyOutput получает PyOutput (title/token) - DEPRECATED: используйте GetSubtitleGoOutput
func (s *SubtitleContentService) GetSubtitlePyOutput(ctx context.Context, videoID string) (*PyOutput, error) {
	return s.GetSubtitleGoOutput(ctx, videoID)
}

// GetSubtitleGoOutputWithRetry получает pyOut с повторными попытками для сетевых ошибок, используя встроенный клиент DownSub
func (s *SubtitleContentService) GetSubtitleGoOutputWithRetry(ctx context.Context, videoID string, maxRetries int) (*PyOutput, error) {
	var lastErr error

	for attempt := 0; attempt <= maxRetries; attempt++ {
		if attempt > 0 {
			s.logger.Info("повторная попытка получения pyOut (downsub)",
				zap.String("videoID", videoID),
				zap.Int("attempt", attempt),
				zap.Error(lastErr),
			)
			// Экспоненциальная задержка: 30с, 60с, 90с
			delay := time.Duration(30*attempt) * time.Second
			time.Sleep(delay)
		}

		pyOut, err := s.GetSubtitleGoOutput(ctx, videoID)
		if err == nil {
			if attempt > 0 {
				s.logger.Info("pyOut успешно получен после повторной попытки (downsub)",
					zap.String("videoID", videoID),
					zap.Int("attempts", attempt+1),
				)
			}
			return pyOut, nil
		}

		lastErr = err

		// Проверяем, стоит ли повторять попытку
		if !s.shouldRetryError(err) {
			s.logger.Info("ошибка не является сетевой, прекращаем повторы (downsub)",
				zap.String("videoID", videoID),
				zap.Error(err),
			)
			return nil, err
		}
	}

	s.logger.Error("не удалось получить pyOut после всех попыток (downsub)",
		zap.String("videoID", videoID),
		zap.Int("maxRetries", maxRetries),
		zap.Error(lastErr),
	)
	return nil, fmt.Errorf("failed after %d retries: %w", maxRetries, lastErr)
}

// GetSubtitlePyOutputWithRetry получает pyOut с повторными попытками для сетевых ошибок
func (s *SubtitleContentService) GetSubtitlePyOutputWithRetry(ctx context.Context, videoID string, maxRetries int) (*PyOutput, error) {
	var lastErr error

	for attempt := 0; attempt <= maxRetries; attempt++ {
		if attempt > 0 {
			s.logger.Info("повторная попытка получения pyOut",
				zap.String("videoID", videoID),
				zap.Int("attempt", attempt),
				zap.Error(lastErr))

			// Увеличиваем таймаут с каждой попыткой
			backoff := time.Duration(30*attempt) * time.Second
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(backoff):
			}
		}

		pyOut, err := s.GetSubtitlePyOutput(ctx, videoID)
		if err == nil {
			if attempt > 0 {
				s.logger.Info("pyOut успешно получен после повторной попытки",
					zap.String("videoID", videoID),
					zap.Int("attempts", attempt+1))
			}
			return pyOut, nil
		}

		lastErr = err

		// Проверяем, стоит ли повторять попытку
		if !s.shouldRetryError(err) {
			s.logger.Info("ошибка не подходит для повторной попытки",
				zap.String("videoID", videoID),
				zap.Error(err))
			break
		}

		if attempt == maxRetries {
			s.logger.Error("превышено максимальное количество попыток",
				zap.String("videoID", videoID),
				zap.Int("maxRetries", maxRetries),
				zap.Error(lastErr))
			break
		}
	}

	return nil, fmt.Errorf("failed after %d attempts, last error: %w", maxRetries+1, lastErr)
}

// shouldRetryError определяет, стоит ли повторять попытку для данной ошибки
func (s *SubtitleContentService) shouldRetryError(err error) bool {
	errStr := err.Error()

	// Повторяем для сетевых ошибок и таймаутов
	retryableErrors := []string{
		"Read timed out",
		"timeout",
		"connection refused",
		"network is unreachable",
		"no route to host",
		"connection reset",
		"broken pipe",
		"context deadline exceeded",
	}

	for _, retryable := range retryableErrors {
		if strings.Contains(strings.ToLower(errStr), strings.ToLower(retryable)) {
			return true
		}
	}

	return false
}

// DownloadAndSaveSubtitleWithPyOut скачивает и сохраняет файл по pyOut
func (s *SubtitleContentService) DownloadAndSaveSubtitleWithPyOut(ctx context.Context, videoID string, format string, pyOut *PyOutput) ([]byte, error) {
	baseURL := "https://download.subtitle.to/"
	encodedTitle := strings.ReplaceAll(url.QueryEscape(pyOut.Title), "+", "%20")
	downloadURL := fmt.Sprintf("%s?title=%s&url=%s&type=%s", baseURL, encodedTitle, pyOut.Token, format)
	s.logger.Info("Downloading subtitle (go)", zap.String("format", format), zap.String("url", downloadURL))

	content, err := downsubDownload(ctx, &downsub.Result{
		Title: pyOut.Title,
		Token: pyOut.Token,
	}, format)
	if err != nil {
		s.logger.Error("download error", zap.Error(err), zap.String("url", downloadURL))
		return nil, err
	}

	// Save to storage
	path := filepath.Join(videoID, fmt.Sprintf("subtitle.%s", format))
	if err := s.storage.SaveFile(ctx, path, content); err != nil {
		return nil, fmt.Errorf("failed to save subtitle: %w", err)
	}

	return content, nil
}

// DownloadAndSaveSubtitle теперь вызывает новые методы для обратной совместимости
func (s *SubtitleContentService) DownloadAndSaveSubtitle(ctx context.Context, videoID string, format string) ([]byte, error) {
	pyOut, err := s.GetSubtitlePyOutput(ctx, videoID)
	if err != nil {
		return nil, fmt.Errorf("failed to get pyOut: %w", err)
	}
	return s.DownloadAndSaveSubtitleWithPyOut(ctx, videoID, format, pyOut)
}

// downloadSubtitle теперь вызывает новые методы для обратной совместимости
func (s *SubtitleContentService) downloadSubtitle(ctx context.Context, videoID string, format string) ([]byte, error) {
	return s.DownloadAndSaveSubtitle(ctx, videoID, format)
}

// GetAbsolutePath возвращает абсолютный путь к файлу, если storage — StorageService (локальный диск)
func (s *SubtitleContentService) GetAbsolutePath(videoID, filename string) (string, bool) {
	if svc, ok := s.storage.(*storage.StorageService); ok {
		return filepath.Join(svc.StoragePath(), videoID, filename), true
	}
	return "", false
}
