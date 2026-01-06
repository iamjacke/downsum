//go:build integration

package integration

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Jacke/downsum/internal/storage"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestIntegrationStorage_LocalStorage tests local filesystem storage
func TestIntegrationStorage_LocalStorage(t *testing.T) {
	// Arrange
	tmpDir := t.TempDir()
	ctx := TestContext(t)

	localStorage := storage.NewLocalStorage(tmpDir)

	videoID := "test-video-123"
	filename := "subtitle.txt"
	content := []byte("This is a test subtitle")

	// Act - Save file
	err := localStorage.Put(ctx, filepath.Join(videoID, filename), content)
	require.NoError(t, err)

	// Assert - File should exist
	filePath := filepath.Join(tmpDir, videoID, filename)
	_, err = os.Stat(filePath)
	require.NoError(t, err, "File should exist on filesystem")

	// Read file back
	readContent, err := localStorage.Get(ctx, filepath.Join(videoID, filename))
	require.NoError(t, err)
	assert.Equal(t, content, readContent)
}

// TestIntegrationStorage_LocalStorage_Delete tests deleting files from local storage
func TestIntegrationStorage_LocalStorage_Delete(t *testing.T) {
	// Arrange
	tmpDir := t.TempDir()
	ctx := TestContext(t)

	localStorage := storage.NewLocalStorage(tmpDir)

	videoID := "delete-video"
	filename := "subtitle.srt"
	content := []byte("Subtitle content")

	// Save file first
	err := localStorage.Put(ctx, filepath.Join(videoID, filename), content)
	require.NoError(t, err)

	// Act - Delete file
	err = localStorage.Delete(ctx, filepath.Join(videoID, filename))
	require.NoError(t, err)

	// Assert - File should not exist
	filePath := filepath.Join(tmpDir, videoID, filename)
	_, err = os.Stat(filePath)
	assert.True(t, os.IsNotExist(err), "File should not exist after deletion")
}

// TestIntegrationStorage_LocalStorage_ListFiles tests listing files in storage
func TestIntegrationStorage_LocalStorage_ListFiles(t *testing.T) {
	// Arrange
	tmpDir := t.TempDir()
	ctx := TestContext(t)

	localStorage := storage.NewLocalStorage(tmpDir)

	videoID := "list-video"
	files := map[string][]byte{
		"subtitle.txt":  []byte("Text subtitle"),
		"subtitle.srt":  []byte("SRT subtitle"),
		"metadata.json": []byte(`{"title": "Test"}`),
	}

	// Save multiple files
	for filename, content := range files {
		err := localStorage.Put(ctx, filepath.Join(videoID, filename), content)
		require.NoError(t, err)
	}

	// Act - List files
	listedFiles, err := localStorage.List(ctx, videoID)
	require.NoError(t, err)

	// Assert - Should list all files
	assert.Len(t, listedFiles, len(files))
	for _, file := range listedFiles {
		_, exists := files[filepath.Base(file)]
		assert.True(t, exists, "File %s should be in the list", file)
	}
}

// TestIntegrationStorage_LocalStorage_FileNotFound tests getting non-existent file
func TestIntegrationStorage_LocalStorage_FileNotFound(t *testing.T) {
	// Arrange
	tmpDir := t.TempDir()
	ctx := TestContext(t)

	localStorage := storage.NewLocalStorage(tmpDir)

	// Act - Try to get non-existent file
	_, err := localStorage.Get(ctx, "non-existent/file.txt")

	// Assert
	require.Error(t, err)
}

// TestIntegrationStorage_LocalStorage_NestedDirectories tests nested directory creation
func TestIntegrationStorage_LocalStorage_NestedDirectories(t *testing.T) {
	// Arrange
	tmpDir := t.TempDir()
	ctx := TestContext(t)

	localStorage := storage.NewLocalStorage(tmpDir)

	// Act - Save file in nested path
	nestedPath := filepath.Join("video-id", "subtitles", "en", "subtitle.txt")
	content := []byte("Nested content")
	err := localStorage.Put(ctx, nestedPath, content)
	require.NoError(t, err)

	// Assert - Directory structure should be created
	fullPath := filepath.Join(tmpDir, nestedPath)
	_, err = os.Stat(fullPath)
	require.NoError(t, err)

	// Read back
	readContent, err := localStorage.Get(ctx, nestedPath)
	require.NoError(t, err)
	assert.Equal(t, content, readContent)
}

// TestIntegrationStorage_StorageService tests the storage service abstraction
func TestIntegrationStorage_StorageService(t *testing.T) {
	// Arrange
	tmpDir := t.TempDir()
	logger := TestLogger(t)
	ctx := TestContext(t)
	cwd, err := os.Getwd()
	require.NoError(t, err)
	require.NoError(t, os.Chdir(tmpDir))
	t.Cleanup(func() {
		_ = os.Chdir(cwd)
	})

	storageService := storage.NewStorageService(logger)

	videoID := "service-video"
	filename := "subtitle.txt"
	content := []byte("Service test content")

	// Act - Save file through service
	err = storageService.SaveFile(ctx, filepath.Join(videoID, filename), content)
	require.NoError(t, err)

	// Assert - Get file through service
	readContent, err := storageService.GetFile(ctx, filepath.Join(videoID, filename))
	require.NoError(t, err)
	assert.Equal(t, content, readContent)
}

// TestIntegrationStorage_Cache tests storage caching functionality
func TestIntegrationStorage_Cache(t *testing.T) {
	// Arrange
	cache := storage.NewLRUCache(10, 1024*1024) // 10 items, 1MB max
	key := "cached-video/subtitle.txt"
	content := []byte("Cached content")

	// Act
	cache.Set(key, content, time.Minute)
	content1, ok := cache.Get(key)
	require.True(t, ok)

	// Assert
	assert.Equal(t, content, content1)
}

// TestIntegrationStorage_CacheEviction tests cache eviction
func TestIntegrationStorage_CacheEviction(t *testing.T) {
	// Arrange
	cache := storage.NewLRUCache(2, 1024) // Only 2 items

	cache.Set("video1/sub.txt", []byte("Content 1"), time.Minute)
	cache.Set("video2/sub.txt", []byte("Content 2"), time.Minute)
	cache.Set("video3/sub.txt", []byte("Content 3"), time.Minute)

	// Assert - Cache should evict oldest entry
	_, ok := cache.Get("video1/sub.txt")
	assert.False(t, ok, "Oldest entry should be evicted")
}

// TestIntegrationStorage_ConcurrentAccess tests concurrent storage access
func TestIntegrationStorage_ConcurrentAccess(t *testing.T) {
	// Arrange
	tmpDir := t.TempDir()
	ctx := TestContext(t)

	localStorage := storage.NewLocalStorage(tmpDir)

	const numGoroutines = 10

	// Act - Write files concurrently
	done := make(chan bool, numGoroutines)
	for i := 0; i < numGoroutines; i++ {
		go func(index int) {
			videoID := fmt.Sprintf("concurrent-video-%d", index)
			content := []byte(fmt.Sprintf("Content %d", index))
			err := localStorage.Put(ctx, filepath.Join(videoID, "subtitle.txt"), content)
			require.NoError(t, err)
			done <- true
		}(i)
	}

	// Wait for all writes
	for i := 0; i < numGoroutines; i++ {
		<-done
	}

	// Assert - All files should exist
	for i := 0; i < numGoroutines; i++ {
		videoID := fmt.Sprintf("concurrent-video-%d", i)
		content, err := localStorage.Get(ctx, filepath.Join(videoID, "subtitle.txt"))
		require.NoError(t, err)
		assert.Equal(t, []byte(fmt.Sprintf("Content %d", i)), content)
	}
}

// TestIntegrationStorage_LargeFile tests handling of large files
func TestIntegrationStorage_LargeFile(t *testing.T) {
	// Arrange
	tmpDir := t.TempDir()
	ctx := TestContext(t)

	localStorage := storage.NewLocalStorage(tmpDir)

	// Create 1MB content
	content := make([]byte, 1024*1024)
	for i := range content {
		content[i] = byte(i % 256)
	}

	// Act - Save large file
	err := localStorage.Put(ctx, "large-video/subtitle.txt", content)
	require.NoError(t, err)

	// Assert - Read it back
	readContent, err := localStorage.Get(ctx, "large-video/subtitle.txt")
	require.NoError(t, err)
	assert.Equal(t, len(content), len(readContent))
	assert.Equal(t, content, readContent)
}

// TestIntegrationStorage_UpdateFile tests updating existing files
func TestIntegrationStorage_UpdateFile(t *testing.T) {
	// Arrange
	tmpDir := t.TempDir()
	ctx := TestContext(t)

	localStorage := storage.NewLocalStorage(tmpDir)

	path := "update-video/subtitle.txt"
	originalContent := []byte("Original content")
	updatedContent := []byte("Updated content - much longer now")

	// Act - Save original
	err := localStorage.Put(ctx, path, originalContent)
	require.NoError(t, err)

	// Update file
	err = localStorage.Put(ctx, path, updatedContent)
	require.NoError(t, err)

	// Assert - Should have updated content
	readContent, err := localStorage.Get(ctx, path)
	require.NoError(t, err)
	assert.Equal(t, updatedContent, readContent)
	assert.NotEqual(t, originalContent, readContent)
}

// TestIntegrationStorage_SpecialCharactersInPath tests handling of special characters
func TestIntegrationStorage_SpecialCharactersInPath(t *testing.T) {
	// Arrange
	tmpDir := t.TempDir()
	ctx := TestContext(t)

	localStorage := storage.NewLocalStorage(tmpDir)

	// Note: Some special characters may not be valid on all filesystems
	// Testing with safe special characters
	tests := []struct {
		name    string
		videoID string
	}{
		{"spaces", "video with spaces"},
		{"underscores", "video_with_underscores"},
		{"hyphens", "video-with-hyphens"},
		{"dots", "video.with.dots"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Act
			path := filepath.Join(tt.videoID, "subtitle.txt")
			content := []byte("Test content")
			err := localStorage.Put(ctx, path, content)
			require.NoError(t, err)

			// Assert
			readContent, err := localStorage.Get(ctx, path)
			require.NoError(t, err)
			assert.Equal(t, content, readContent)
		})
	}
}
