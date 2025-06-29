// Package service provides business logic implementation for the application.
package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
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
	YouTube *YouTubeService
}

// NewMetadataService creates a new instance of MetadataService.
// It requires a logger for logging operations and a storage service for file operations.
//
// Parameters:
//   - logger: The logger instance for logging operations
//   - storage: The storage service for file operations
//   - youTube: The YouTube service for fetching video metadata
//
// Returns:
//   - *MetadataService: A new MetadataService instance
func NewMetadataService(logger *zap.Logger, storage *storage.StorageService, youTube *YouTubeService) *MetadataService {
	return &MetadataService{
		Logger:  logger,
		Storage: storage,
		YouTube: youTube,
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

			if meta.AddedAt.IsZero() {
				meta.AddedAt = time.Now().UTC()
				newData, _ := json.MarshalIndent(meta, "", "  ")
				_ = s.Storage.SaveFile(ctx, metadataPath, newData)
			}

			return meta, nil
		}
	}

	metaRaw, err := s.YouTube.GetVideoMetadata(ctx, videoID, "auto")
	if err != nil {
		return model.SubtitleInfo{}, fmt.Errorf("failed to get metadata: %v", err)
	}
	m := metaRaw.Metadata
	meta := model.SubtitleInfo{
		VideoID:   m.VideoID,
		Title:     m.Title,
		Author:    m.Author,
		AuthorURL: m.AuthorURL,
		Thumbnail: m.Thumbnail,
		URL:       m.URL,
		AddedAt:   m.CreatedAt,
		Files:     []string{},
	}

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

	final, err := json.MarshalIndent(meta, "", "  ")
	if err != nil {
		return model.SubtitleInfo{}, fmt.Errorf("error serializing metadata: %v", err)
	}

	if err := s.Storage.SaveFile(ctx, filepath.Join(videoID, "metadata.json"), final); err != nil {
		return model.SubtitleInfo{}, fmt.Errorf("error writing metadata file: %v", err)
	}

	return meta, nil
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
