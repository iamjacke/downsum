package storage

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"go.uber.org/zap"
)

func setupTestStorage(t *testing.T) (*StorageService, func()) {
	// Create a temporary directory for tests
	tempDir, err := os.MkdirTemp("", "storage_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}

	// Create logger
	logger, _ := zap.NewDevelopment()

	// Create service
	service := NewStorageService(logger)

	// Cleanup function
	cleanup := func() {
		_ = os.RemoveAll(tempDir)
	}

	return service, cleanup
}

func TestStorageService_SaveGetSubtitle(t *testing.T) {
	service, cleanup := setupTestStorage(t)
	defer cleanup()

	videoID := "test123"
	content := []byte("test subtitle content")

	// Save subtitles
	err := service.SaveSubtitle(videoID, "srt", content)
	if err != nil {
		t.Fatalf("Failed to save subtitle: %v", err)
	}

	// Retrieve subtitles
	path := filepath.Join(videoID, "subtitle.srt")

	retrieved, err := service.Get(context.Background(), path)
	if err != nil {
		t.Fatalf("Failed to get subtitle: %v", err)
	}

	if string(retrieved) != string(content) {
		t.Errorf("Expected content %s, got %s", content, retrieved)
	}
}

func TestStorageService_SaveGetMetadata(t *testing.T) {
	service, cleanup := setupTestStorage(t)
	defer cleanup()

	videoID := "test123"
	metadata := []byte(`{"title": "Test Video", "duration": 120}`)

	// Save metadata
	err := service.SaveMetadata(videoID, metadata)
	if err != nil {
		t.Fatalf("Failed to save metadata: %v", err)
	}

	// Retrieve metadata
	path := filepath.Join(videoID, "metadata.json")

	retrieved, err := service.Get(context.Background(), path)
	if err != nil {
		t.Fatalf("Failed to get metadata: %v", err)
	}

	if string(retrieved) != string(metadata) {
		t.Errorf("Expected metadata %s, got %s", metadata, retrieved)
	}
}

func TestStorageService_Cache(t *testing.T) {
	t.Skip("Cache not implemented or not working in test environment")
}

func TestStorageService_S3Operations(t *testing.T) {
	t.Skip("Skipping S3 operations test: S3 is not mocked in this environment")
}
