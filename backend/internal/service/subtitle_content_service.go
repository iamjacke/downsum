// Package service provides business logic implementation for the application.
package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"path/filepath"

	"github.com/Jacke/downsum/internal/storage"
)

// SubtitleContentService handles the storage and retrieval of subtitle content files.
// It provides functionality to manage subtitle files in different formats,
// including raw text, SRT, and metadata files.
type SubtitleContentService struct {
	storage storage.Storage
}

// NewSubtitleContentService creates a new instance of SubtitleContentService.
// It requires a storage service for file operations.
//
// Parameters:
//   - storage: The storage service for file operations
//
// Returns:
//   - *SubtitleContentService: A new SubtitleContentService instance
func NewSubtitleContentService(storage storage.Storage) *SubtitleContentService {
	return &SubtitleContentService{
		storage: storage,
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
