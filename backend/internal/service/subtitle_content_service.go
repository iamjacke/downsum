// Package service provides business logic implementation for the application.
package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"bufio"

	"github.com/Jacke/downsum/internal/storage"
	"github.com/Jacke/downsum/pkg/utils"
	"go.uber.org/zap"
)

// Для тестируемости: подменяемые функции
var httpGet = http.Get
var execCommandContext = exec.CommandContext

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

// GetSubtitlePyOutput получает PyOutput (title/token)
func (s *SubtitleContentService) GetSubtitlePyOutput(ctx context.Context, videoID string) (*PyOutput, error) {
	videoURL := fmt.Sprintf("https://www.youtube.com/watch?v=%s", videoID)
	pythonBin, err := utils.GetPythonBin()
	if err != nil {
		s.logger.Error("python not found in .venv", zap.Error(err))
		return nil, err
	}
	pythonScript, err := utils.GetMainPy()
	if err != nil {
		s.logger.Error("main.py not found", zap.Error(err))
		return nil, err
	}

	ctxTimeout, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()

	cmd := execCommandContext(ctxTimeout, pythonBin, pythonScript, videoURL)

	stdoutPipe, err := cmd.StdoutPipe()
	if err != nil {
		s.logger.Error("ошибка при получении stdout", zap.Error(err))
		return nil, err
	}
	stderrPipe, err := cmd.StderrPipe()
	if err != nil {
		s.logger.Error("ошибка при получении stderr", zap.Error(err))
		return nil, err
	}

	if err := cmd.Start(); err != nil {
		s.logger.Error("ошибка при запуске python", zap.Error(err))
		return nil, err
	}

	var stdoutBuf bytes.Buffer
	stdoutScanner := bufio.NewScanner(stdoutPipe)
	go func() {
		for stdoutScanner.Scan() {
			line := stdoutScanner.Text()
			stdoutBuf.WriteString(line)
		}
	}()

	stderrScanner := bufio.NewScanner(stderrPipe)
	go func() {
		for stderrScanner.Scan() {
			s.logger.Error("stderr python", zap.String("stderr", stderrScanner.Text()))
		}
	}()

	if err := cmd.Wait(); err != nil {
		if errors.Is(err, context.DeadlineExceeded) || ctxTimeout.Err() == context.DeadlineExceeded {
			s.logger.Error("python script timeout", zap.Error(err))
			return nil, fmt.Errorf("python script timeout: %w", err)
		}
		s.logger.Error("python завершился с ошибкой", zap.Error(err))
		return nil, err
	}

	var pyOut PyOutput
	if err := json.Unmarshal(stdoutBuf.Bytes(), &pyOut); err != nil {
		s.logger.Error("ошибка при разборе JSON", zap.Error(err), zap.String("stdout", stdoutBuf.String()))
		return nil, err
	}

	if pyOut.Token == "" || pyOut.Title == "" {
		s.logger.Error("python не вернул title/token", zap.String("stdout", stdoutBuf.String()))
		return nil, fmt.Errorf("python не вернул title/token: %s", stdoutBuf.String())
	}
	s.logger.Info("python вернул", zap.Any("pyOut", pyOut))

	return &pyOut, nil
}

// DownloadAndSaveSubtitleWithPyOut скачивает и сохраняет файл по pyOut
func (s *SubtitleContentService) DownloadAndSaveSubtitleWithPyOut(ctx context.Context, videoID string, format string, pyOut *PyOutput) ([]byte, error) {
	baseURL := "https://download.subtitle.to/"
	encodedTitle := strings.ReplaceAll(url.QueryEscape(pyOut.Title), "+", "%20")
	downloadURL := fmt.Sprintf("%s?title=%s&url=%s&type=%s", baseURL, encodedTitle, pyOut.Token, format)
	s.logger.Info("Downloading subtitle (py)", zap.String("format", format), zap.String("url", downloadURL))

	resp, err := httpGet(downloadURL)
	if err != nil {
		s.logger.Error("download error", zap.Error(err), zap.String("url", downloadURL))
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		s.logger.Error("can't load subtitle", zap.Int("status", resp.StatusCode), zap.String("url", downloadURL))
		return nil, fmt.Errorf("can't load subtitle: HTTP %d", resp.StatusCode)
	}

	content, err := io.ReadAll(resp.Body)
	if err != nil {
		s.logger.Error("failed to read response body", zap.Error(err))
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
