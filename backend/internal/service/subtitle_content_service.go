package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"path/filepath"

	"github.com/Jacke/downsub/internal/storage"
)

// SubtitleContentService handles subtitle content operations
type SubtitleContentService struct {
	storage storage.Storage
}

// NewSubtitleContentService creates a new SubtitleContentService
func NewSubtitleContentService(storage storage.Storage) *SubtitleContentService {
	return &SubtitleContentService{
		storage: storage,
	}
}

// GetSubtitleContent returns the content of a subtitle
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

// GetSubtitleMetadata returns metadata for a subtitle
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

// DeleteSubtitleContent deletes a subtitle
func (s *SubtitleContentService) DeleteSubtitleContent(ctx context.Context, videoID string) error {
	return s.storage.Delete(ctx, videoID)
}
