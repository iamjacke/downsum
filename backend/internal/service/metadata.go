// Package service provides business logic implementation for the application.
package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/Jacke/downsum/internal/model"
	"github.com/Jacke/downsum/internal/storage"
	"go.uber.org/zap"
)

// MetadataService handles all metadata-related operations for subtitles.
// It provides methods to fetch, store, and manage metadata for YouTube videos,
// including information about the video, its subtitles, and associated files.
type MetadataService struct {
	Logger  *zap.Logger
	Storage storage.Storage
}

// NewMetadataService creates a new instance of MetadataService.
// It requires a logger for logging operations and a storage service for file operations.
//
// Parameters:
//   - logger: The logger instance for logging operations
//   - storage: The storage service for file operations
//
// Returns:
//   - *MetadataService: A new MetadataService instance
func NewMetadataService(logger *zap.Logger, storage storage.Storage) *MetadataService {
	return &MetadataService{
		Logger:  logger,
		Storage: storage,
	}
}

// FetchAndSaveMetadata retrieves and saves metadata for a video.
// It first checks if metadata already exists and returns it if found (unless force is true).
// If metadata needs to be fetched, it tries multiple sources in order:
// 1. noembed.com API
// 2. yt-dlp tool
//
// Parameters:
//   - ctx: The context for the operation
//   - videoID: The YouTube video ID
//   - force: Whether to force a refresh of the metadata
//
// Returns:
//   - model.SubtitleInfo: The video metadata
//   - error: Any error that occurred during the operation
func (s *MetadataService) FetchAndSaveMetadata(ctx context.Context, videoID string, force bool) (model.SubtitleInfo, error) {
	targetDir := videoID
	metadataPath := filepath.Join(targetDir, "metadata.json")

	// If file exists and no force update, read it
	if !force {
		exists, err := s.Storage.FileExists(ctx, metadataPath)
		if err == nil && exists {
			data, err := s.Storage.GetFile(ctx, metadataPath)
			if err != nil {
				return model.SubtitleInfo{}, err
			}

			var meta model.SubtitleInfo
			if err := json.Unmarshal(cleanJSONBody(data), &meta); err != nil {
				return model.SubtitleInfo{}, err
			}

			// Add date if missing
			if meta.AddedAt.IsZero() {
				meta.AddedAt = time.Now().UTC()
				newData, _ := json.MarshalIndent(meta, "", "  ")
				_ = s.Storage.SaveFile(ctx, metadataPath, newData)
			}

			return meta, nil
		}
	}

	// Try to get metadata through noembed
	meta, err := s.fetchMetadataNoEmbed(videoID)
	if err != nil {
		meta, err = s.fetchMetadataYTDLP(videoID)
		if err != nil {
			return model.SubtitleInfo{}, fmt.Errorf("failed to get metadata: %v", err)
		}
	}

	// Check for subtitle files
	txtPath := filepath.Join(targetDir, "subtitle.txt")
	srtPath := filepath.Join(targetDir, "subtitle.srt")

	txtExists, _ := s.Storage.FileExists(ctx, txtPath)
	if txtExists {
		meta.Files = append(meta.Files, "subtitle.txt")
	}

	srtExists, _ := s.Storage.FileExists(ctx, srtPath)
	if srtExists {
		meta.Files = append(meta.Files, "subtitle.srt")
	}

	// Save metadata to file
	final, err := json.MarshalIndent(meta, "", "  ")
	if err != nil {
		return model.SubtitleInfo{}, fmt.Errorf("error serializing metadata: %v", err)
	}

	if err := s.Storage.SaveFile(ctx, metadataPath, final); err != nil {
		return model.SubtitleInfo{}, fmt.Errorf("error writing metadata file: %v", err)
	}

	return meta, nil
}

// fetchMetadataNoEmbed retrieves video metadata using the noembed.com API.
// This is the primary method for getting video information.
//
// Parameters:
//   - videoID: The YouTube video ID
//
// Returns:
//   - model.SubtitleInfo: The video metadata
//   - error: Any error that occurred during the operation
func (s *MetadataService) fetchMetadataNoEmbed(videoID string) (model.SubtitleInfo, error) {
	url := fmt.Sprintf("https://www.youtube.com/watch?v=%s", videoID)
	apiURL := fmt.Sprintf("https://noembed.com/embed?url=%s", url)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(apiURL)
	if err != nil {
		return model.SubtitleInfo{}, fmt.Errorf("error requesting noembed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return model.SubtitleInfo{}, fmt.Errorf("unexpected noembed response status: %s", resp.Status)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return model.SubtitleInfo{}, fmt.Errorf("error reading noembed response: %v", err)
	}

	var noembedResp model.NoEmbedResponse
	if err := json.Unmarshal(body, &noembedResp); err != nil {
		return model.SubtitleInfo{}, fmt.Errorf("error parsing noembed JSON: %v", err)
	}

	if noembedResp.Error != "" || noembedResp.Title == "" {
		return model.SubtitleInfo{}, fmt.Errorf("noembed returned error or missing title")
	}
	s.Logger.Debug("noembed response", zap.Any("response", noembedResp))

	meta := model.SubtitleInfo{
		VideoID:   videoID,
		Title:     noembedResp.Title,
		Author:    noembedResp.AuthorName,
		AuthorURL: noembedResp.AuthorURL,
		Thumbnail: noembedResp.ThumbnailURL,
		URL:       url,
		AddedAt:   time.Now().UTC(),
		Files:     []string{},
	}

	return meta, nil
}

// fetchMetadataYTDLP retrieves video metadata using the yt-dlp tool.
// This is used as a fallback when noembed.com is unavailable.
//
// Parameters:
//   - videoID: The YouTube video ID
//
// Returns:
//   - model.SubtitleInfo: The video metadata
//   - error: Any error that occurred during the operation
func (s *MetadataService) fetchMetadataYTDLP(videoID string) (model.SubtitleInfo, error) {
	url := fmt.Sprintf("https://www.youtube.com/watch?v=%s", videoID)

	cmd := exec.Command("yt-dlp", "-j", url)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return model.SubtitleInfo{}, fmt.Errorf("error executing yt-dlp: %w", err)
	}

	var ytData map[string]interface{}
	if err := json.Unmarshal(out.Bytes(), &ytData); err != nil {
		return model.SubtitleInfo{}, fmt.Errorf("error parsing yt-dlp JSON: %w", err)
	}

	title, _ := ytData["title"].(string)
	author, _ := ytData["uploader"].(string)
	authorURL, _ := ytData["uploader_url"].(string)
	thumbnail, _ := ytData["thumbnail"].(string)
	s.Logger.Debug("yt-dlp data", zap.String("title", title))

	subtitleInfo := model.SubtitleInfo{
		VideoID:   videoID,
		Title:     title,
		Author:    author,
		AuthorURL: authorURL,
		Thumbnail: thumbnail,
		URL:       url,
		AddedAt:   time.Now().UTC(),
		Files:     []string{},
	}

	return subtitleInfo, nil
}

// cleanJSONBody removes BOM and other potential issues from JSON data.
// This is a helper function used internally to clean JSON data before parsing.
//
// Parameters:
//   - data: The JSON data to clean
//
// Returns:
//   - []byte: The cleaned JSON data
func cleanJSONBody(data []byte) []byte {
	// Удаляем BOM
	data = bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))

	// Находим начало JSON (первая открывающая скобка)
	start := bytes.IndexByte(data, '{')
	if start == -1 {
		return data
	}

	// Находим конец JSON (последняя закрывающая скобка)
	end := bytes.LastIndexByte(data, '}')
	if end == -1 {
		return data
	}

	// Возвращаем только JSON часть
	return data[start : end+1]
}
