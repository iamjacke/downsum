// Package service provides business logic implementation for the application.
package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"bufio"

	"github.com/Jacke/downsum/internal/storage"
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
	// Ждём появления файла до 15 секунд, проверяя раз в 200мс
	fullPath := ""
	if fs, ok := s.storage.(interface{ GetBasePath() string }); ok {
		fullPath = filepath.Join(fs.GetBasePath(), path)
	}
	waited := 0
	for waited < 15000 {
		if fullPath != "" {
			if _, err := os.Stat(fullPath); err == nil {
				break
			}
		}
		time.Sleep(200 * time.Millisecond)
		waited += 200
	}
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

// DownloadAndSaveSubtitle downloads and saves a subtitle file.
// It downloads the subtitle from YouTube and saves it to storage.
//
// Parameters:
//   - ctx: The context for the operation
//   - videoID: The YouTube video ID
//   - format: The subtitle format (e.g., "srt", "txt")
//
// Returns:
//   - []byte: The downloaded subtitle content
//   - error: Any error that occurred during the operation
func (s *SubtitleContentService) DownloadAndSaveSubtitle(ctx context.Context, videoID string, format string) ([]byte, error) {
	// Download subtitle from YouTube
	content, err := s.downloadSubtitle2(ctx, videoID, format)
	if err != nil {
		return nil, fmt.Errorf("failed to download subtitle: %w", err)
	}

	// Save to storage
	path := filepath.Join(videoID, fmt.Sprintf("subtitle.%s", format))
	if err := s.storage.SaveFile(ctx, path, content); err != nil {
		return nil, fmt.Errorf("failed to save subtitle: %w", err)
	}

	return content, nil
}

// downloadSubtitle downloads a subtitle from YouTube.
//
// Parameters:
//   - ctx: The context for the operation
//   - videoID: The YouTube video ID
//   - format: The subtitle format (e.g., "srt", "txt")
//
// Returns:
//   - []byte: The downloaded subtitle content
//   - error: Any error that occurred during the operation
func (s *SubtitleContentService) downloadSubtitle(ctx context.Context, videoID string, format string) ([]byte, error) {
	// Get metadata to get title and token
	sub, err := s.subSvc.GetSubtitle(ctx, videoID)
	if err != nil {
		return nil, fmt.Errorf("failed to get metadata: %w", err)
	}
	metadata := map[string]interface{}{"Title": sub.Title}

	// Get token from txt file
	txtContent, err := s.GetSubtitleContent(ctx, videoID, "subtitle.txt")
	if err != nil {
		return nil, fmt.Errorf("failed to get token: %w", err)
	}

	// Parse token from txt content
	// Assuming the token is in the second line of the txt file
	lines := strings.Split(string(txtContent), "\n")
	if len(lines) < 2 {
		return nil, fmt.Errorf("invalid txt content format")
	}
	token := strings.TrimSpace(lines[1])

	baseURL := "https://download.subtitle.to/"
	encodedTitle := strings.ReplaceAll(url.QueryEscape(metadata["Title"].(string)), "+", "%20")

	downloadURL := fmt.Sprintf("%s?title=%s&url=%s&type=%s", baseURL, encodedTitle, token, format)
	s.logger.Info("Downloading subtitle",
		zap.String("format", format),
		zap.String("url", downloadURL),
	)

	resp, err := httpGet(downloadURL)
	if err != nil {
		return nil, fmt.Errorf("download error: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("can't load subtitle: HTTP %d", resp.StatusCode)
	}

	content, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	return content, nil
}

// PyOutput описывает результат работы python-скрипта
// (title и token для скачивания субтитров)
type PyOutput struct {
	Title string `json:"title"`
	Token string `json:"token"`
}

// downloadSubtitle2 вызывает python-скрипт для получения title/token и скачивает субтитры
func (s *SubtitleContentService) downloadSubtitle2(ctx context.Context, videoURL string, format string) ([]byte, error) {
	// Определяем абсолютный путь к main.py относительно корня проекта
	cwd, err := os.Getwd()
	s.logger.Info("cwd", zap.String("cwd", cwd))
	if err != nil {
		s.logger.Error("ошибка при получении текущей директории", zap.Error(err))
		return nil, err
	}
	pythonScript := filepath.Join(cwd, "../../../main.py")

	cmd := execCommandContext(ctx, "python3", pythonScript, videoURL)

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

	return content, nil
}
