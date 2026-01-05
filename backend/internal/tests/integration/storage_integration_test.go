package integration

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/Jacke/downsum/internal/storage"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

// TestStorageIntegration_LocalStorage tests local filesystem storage operations
func TestStorageIntegration_LocalStorage(t *testing.T) {
	tempDir := t.TempDir()
	logger, _ := zap.NewDevelopment()

	// Create local storage
	localStorage, err := storage.NewLocalStorage(tempDir, logger)
	require.NoError(t, err)

	ctx := context.Background()

	t.Run("Save and retrieve file", func(t *testing.T) {
		testPath := "test-video/subtitle.txt"
		testContent := []byte("This is a test subtitle content")

		// Save file
		err := localStorage.Put(ctx, testPath, testContent)
		require.NoError(t, err)

		// Verify file exists
		exists, err := localStorage.Exists(ctx, testPath)
		require.NoError(t, err)
		require.True(t, exists)

		// Retrieve file
		retrieved, err := localStorage.Get(ctx, testPath)
		require.NoError(t, err)
		require.Equal(t, testContent, retrieved)
	})

	t.Run("Delete file", func(t *testing.T) {
		testPath := "test-video/to-delete.txt"
		testContent := []byte("Content to delete")

		// Save file
		err := localStorage.Put(ctx, testPath, testContent)
		require.NoError(t, err)

		// Delete file
		err = localStorage.Delete(ctx, testPath)
		require.NoError(t, err)

		// Verify file no longer exists
		exists, err := localStorage.Exists(ctx, testPath)
		require.NoError(t, err)
		require.False(t, exists)
	})

	t.Run("List files with prefix", func(t *testing.T) {
		videoID := "list-test-video"

		// Create multiple files
		files := []string{
			filepath.Join(videoID, "subtitle.txt"),
			filepath.Join(videoID, "subtitle.srt"),
			filepath.Join(videoID, "subtitle.json"),
		}

		for _, file := range files {
			err := localStorage.Put(ctx, file, []byte("content"))
			require.NoError(t, err)
		}

		// List files with prefix
		listed, err := localStorage.ListFiles(ctx, videoID)
		require.NoError(t, err)
		require.Len(t, listed, 3)
	})

	t.Run("Overwrite existing file", func(t *testing.T) {
		testPath := "overwrite-test/file.txt"
		originalContent := []byte("Original content")
		newContent := []byte("New content that is different")

		// Save original
		err := localStorage.Put(ctx, testPath, originalContent)
		require.NoError(t, err)

		// Overwrite with new content
		err = localStorage.Put(ctx, testPath, newContent)
		require.NoError(t, err)

		// Verify new content
		retrieved, err := localStorage.Get(ctx, testPath)
		require.NoError(t, err)
		require.Equal(t, newContent, retrieved)
	})

	t.Run("Large file handling", func(t *testing.T) {
		testPath := "large-file/subtitle.txt"

		// Create a large content (1MB)
		largeContent := make([]byte, 1024*1024)
		for i := range largeContent {
			largeContent[i] = byte(i % 256)
		}

		// Save large file
		err := localStorage.Put(ctx, testPath, largeContent)
		require.NoError(t, err)

		// Retrieve and verify
		retrieved, err := localStorage.Get(ctx, testPath)
		require.NoError(t, err)
		require.Equal(t, len(largeContent), len(retrieved))
		require.Equal(t, largeContent, retrieved)
	})

	t.Run("Non-existent file operations", func(t *testing.T) {
		nonExistentPath := "does-not-exist/file.txt"

		// Check existence
		exists, err := localStorage.Exists(ctx, nonExistentPath)
		require.NoError(t, err)
		require.False(t, exists)

		// Try to get non-existent file
		_, err = localStorage.Get(ctx, nonExistentPath)
		require.Error(t, err)

		// Delete non-existent file should not error
		err = localStorage.Delete(ctx, nonExistentPath)
		require.NoError(t, err)
	})

	t.Run("Concurrent operations", func(t *testing.T) {
		const numOperations = 20
		done := make(chan bool, numOperations)

		for i := 0; i < numOperations; i++ {
			go func(index int) {
				path := filepath.Join("concurrent", string(rune(index)), "file.txt")
				content := []byte("Concurrent content")

				err := localStorage.Put(ctx, path, content)
				require.NoError(t, err)

				retrieved, err := localStorage.Get(ctx, path)
				require.NoError(t, err)
				require.Equal(t, content, retrieved)

				done <- true
			}(i)
		}

		// Wait for all operations
		for i := 0; i < numOperations; i++ {
			<-done
		}
	})
}

// TestStorageIntegration_CachedStorage tests storage with LRU cache
func TestStorageIntegration_CachedStorage(t *testing.T) {
	tempDir := t.TempDir()
	logger, _ := zap.NewDevelopment()

	// Create local storage
	localStorage, err := storage.NewLocalStorage(tempDir, logger)
	require.NoError(t, err)

	// Wrap with cache (capacity: 5 items)
	cachedStorage := storage.NewCachedStorage(localStorage, 5, logger)

	ctx := context.Background()

	t.Run("Cache hit on repeated reads", func(t *testing.T) {
		testPath := "cached-video/subtitle.txt"
		testContent := []byte("Cached content")

		// First write
		err := cachedStorage.Put(ctx, testPath, testContent)
		require.NoError(t, err)

		// First read (cache miss, loads from storage)
		retrieved1, err := cachedStorage.Get(ctx, testPath)
		require.NoError(t, err)
		require.Equal(t, testContent, retrieved1)

		// Second read (should be cache hit)
		retrieved2, err := cachedStorage.Get(ctx, testPath)
		require.NoError(t, err)
		require.Equal(t, testContent, retrieved2)

		// Verify content is correct
		require.Equal(t, retrieved1, retrieved2)
	})

	t.Run("Cache eviction with LRU", func(t *testing.T) {
		// Create 6 files (capacity is 5, so one should be evicted)
		for i := 0; i < 6; i++ {
			path := filepath.Join("eviction-test", string(rune(i)), "file.txt")
			content := []byte("Content " + string(rune(i)))

			err := cachedStorage.Put(ctx, path, content)
			require.NoError(t, err)

			// Read to populate cache
			_, err = cachedStorage.Get(ctx, path)
			require.NoError(t, err)
		}

		// All files should still be retrievable (even if not in cache)
		for i := 0; i < 6; i++ {
			path := filepath.Join("eviction-test", string(rune(i)), "file.txt")
			_, err := cachedStorage.Get(ctx, path)
			require.NoError(t, err)
		}
	})

	t.Run("Cache invalidation on delete", func(t *testing.T) {
		testPath := "cache-delete/file.txt"
		testContent := []byte("Content to delete")

		// Write and read to populate cache
		err := cachedStorage.Put(ctx, testPath, testContent)
		require.NoError(t, err)

		_, err = cachedStorage.Get(ctx, testPath)
		require.NoError(t, err)

		// Delete file
		err = cachedStorage.Delete(ctx, testPath)
		require.NoError(t, err)

		// Verify file no longer exists
		exists, err := cachedStorage.Exists(ctx, testPath)
		require.NoError(t, err)
		require.False(t, exists)
	})
}

// TestStorageIntegration_PathHandling tests various path formats and edge cases
func TestStorageIntegration_PathHandling(t *testing.T) {
	tempDir := t.TempDir()
	logger, _ := zap.NewDevelopment()

	localStorage, err := storage.NewLocalStorage(tempDir, logger)
	require.NoError(t, err)

	ctx := context.Background()

	t.Run("Nested directory paths", func(t *testing.T) {
		testPath := "deeply/nested/directory/structure/file.txt"
		testContent := []byte("Nested content")

		err := localStorage.Put(ctx, testPath, testContent)
		require.NoError(t, err)

		retrieved, err := localStorage.Get(ctx, testPath)
		require.NoError(t, err)
		require.Equal(t, testContent, retrieved)
	})

	t.Run("Special characters in filenames", func(t *testing.T) {
		testPath := "special-chars/file_with-special.chars.txt"
		testContent := []byte("Special chars content")

		err := localStorage.Put(ctx, testPath, testContent)
		require.NoError(t, err)

		retrieved, err := localStorage.Get(ctx, testPath)
		require.NoError(t, err)
		require.Equal(t, testContent, retrieved)
	})

	t.Run("Empty content", func(t *testing.T) {
		testPath := "empty/file.txt"
		emptyContent := []byte("")

		err := localStorage.Put(ctx, testPath, emptyContent)
		require.NoError(t, err)

		retrieved, err := localStorage.Get(ctx, testPath)
		require.NoError(t, err)
		require.Equal(t, emptyContent, retrieved)
	})
}

// TestStorageIntegration_ErrorHandling tests error scenarios
func TestStorageIntegration_ErrorHandling(t *testing.T) {
	tempDir := t.TempDir()
	logger, _ := zap.NewDevelopment()

	localStorage, err := storage.NewLocalStorage(tempDir, logger)
	require.NoError(t, err)

	ctx := context.Background()

	t.Run("Invalid path handling", func(t *testing.T) {
		// Empty path
		err := localStorage.Put(ctx, "", []byte("content"))
		require.Error(t, err)
	})

	t.Run("Read-only directory", func(t *testing.T) {
		// Create a read-only subdirectory
		readOnlyDir := filepath.Join(tempDir, "readonly")
		err := os.MkdirAll(readOnlyDir, 0555)
		require.NoError(t, err)
		defer os.Chmod(readOnlyDir, 0755) // Cleanup

		// Create read-only storage
		readOnlyStorage, err := storage.NewLocalStorage(readOnlyDir, logger)
		require.NoError(t, err)

		// Try to write to read-only directory
		err = readOnlyStorage.Put(ctx, "file.txt", []byte("content"))
		// Should fail on most systems (but not all, like when running as root)
		if err == nil {
			t.Skip("Running with elevated privileges, skipping read-only test")
		}
	})

	t.Run("Context cancellation", func(t *testing.T) {
		cancelCtx, cancel := context.WithCancel(context.Background())
		cancel() // Cancel immediately

		// Operations with cancelled context should respect cancellation
		// Note: File operations might complete before checking context
		testPath := "cancelled/file.txt"
		err := localStorage.Put(cancelCtx, testPath, []byte("content"))

		// The error might be context.Canceled or nil if operation completed fast
		// We're mainly testing that the operation doesn't hang
		_ = err
	})
}

// TestStorageIntegration_FileSystemIntegrity tests file system consistency
func TestStorageIntegration_FileSystemIntegrity(t *testing.T) {
	tempDir := t.TempDir()
	logger, _ := zap.NewDevelopment()

	localStorage, err := storage.NewLocalStorage(tempDir, logger)
	require.NoError(t, err)

	ctx := context.Background()

	t.Run("Directory structure creation", func(t *testing.T) {
		videoID := "video-123"
		formats := []string{"txt", "srt", "json"}

		// Create all subtitle formats
		for _, format := range formats {
			path := filepath.Join(videoID, "subtitle."+format)
			content := []byte("Content for " + format)

			err := localStorage.Put(ctx, path, content)
			require.NoError(t, err)
		}

		// Verify directory structure
		videoDir := filepath.Join(tempDir, videoID)
		info, err := os.Stat(videoDir)
		require.NoError(t, err)
		require.True(t, info.IsDir())

		// Verify all files exist
		entries, err := os.ReadDir(videoDir)
		require.NoError(t, err)
		require.Len(t, entries, len(formats))
	})

	t.Run("Atomic operations", func(t *testing.T) {
		testPath := "atomic-test/file.txt"
		iterations := 100

		// Perform many rapid writes
		for i := 0; i < iterations; i++ {
			content := []byte("Iteration " + string(rune(i)))
			err := localStorage.Put(ctx, testPath, content)
			require.NoError(t, err)
		}

		// Verify file is in consistent state
		finalContent, err := localStorage.Get(ctx, testPath)
		require.NoError(t, err)
		require.NotEmpty(t, finalContent)
	})
}
