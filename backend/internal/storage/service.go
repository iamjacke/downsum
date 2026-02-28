// Package storage provides file storage functionality for the application.
package storage

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/Jacke/downsum/config"
	"github.com/Jacke/downsum/internal/errors"
	"go.uber.org/zap"
)

// Storage defines the interface for storage operations.
// It provides methods for basic file operations like reading, writing, and deleting files,
// as well as checking file existence and listing directory contents.
type Storage interface {
	// GetFile returns the content of a file
	GetFile(ctx context.Context, path string) ([]byte, error)
	// SaveFile saves content to a file
	SaveFile(ctx context.Context, path string, content []byte) error
	// DeleteFile deletes a file
	DeleteFile(ctx context.Context, path string) error
	// ListFiles lists files in a directory
	ListFiles(ctx context.Context, path string) ([]string, error)
	// FileExists checks if a file exists
	FileExists(ctx context.Context, path string) (bool, error)
	// Get is an alias for GetFile
	Get(ctx context.Context, path string) ([]byte, error)
	// Put is an alias for SaveFile
	Put(ctx context.Context, path string, content []byte) error
	// Delete is an alias for DeleteFile
	Delete(ctx context.Context, path string) error
	// Exists is an alias for FileExists
	Exists(ctx context.Context, path string) (bool, error)
}

// StorageService handles file storage operations for the application.
// It provides functionality for managing files in both local storage and S3,
// including caching mechanisms for improved performance.
type StorageService struct { //nolint:revive
	logger    *zap.Logger   // Logger for operation logging
	basePath  string        // Base path for local storage
	cache     *sync.Map     // Thread-safe cache for file contents
	cacheTTL  time.Duration // Time-to-live for cached items
	maxSizeMB int           // Maximum size of cached items in megabytes
	capacity  int           // Maximum number of items in cache
	bucket    string        // S3 bucket name for cloud storage
	s3Deleter S3Deleter     // S3 deleter for cloud storage operations (optional)
}

// S3Deleter defines the interface for S3 delete operations.
// This allows the StorageService to delete files from S3 without
// depending directly on the AWS SDK.
type S3Deleter interface {
	// DeletePrefix deletes all objects with the given prefix from S3.
	DeletePrefix(ctx context.Context, bucket, prefix string) error
}

// NewStorageService creates a new instance of StorageService.
// It initializes the storage service with the specified configuration and creates
// necessary directories for file storage.
//
// Parameters:
//   - logger: The logger instance for logging operations
//
// Returns:
//   - *StorageService: A new StorageService instance
func NewStorageService(logger *zap.Logger) *StorageService {
	// Get the absolute path to the backend directory
	backendDir, err := os.Getwd()
	if err != nil {
		logger.Error("Failed to get working directory",
			zap.Error(err),
		)

		backendDir = "."
	}

	// Construct absolute path to storage directory
	basePath := filepath.Join(backendDir, "data", "storage")

	// Create storage directory if it doesn't exist
	if err := os.MkdirAll(basePath, 0755); err != nil {
		logger.Error("Failed to create storage directory",
			zap.String("path", basePath),
			zap.Error(err),
		)
	}

	logger.Info("Initialized storage service",
		zap.String("base_path", basePath),
		zap.String("backend_dir", backendDir),
	)

	return &StorageService{
		logger:    logger,
		basePath:  basePath,
		cache:     &sync.Map{},
		cacheTTL:  config.AppConfig.Storage.CacheTTL,
		maxSizeMB: config.AppConfig.Storage.Cache.MaxSizeMB,
		capacity:  config.AppConfig.Storage.Cache.Capacity,
		bucket:    config.AppConfig.S3.Bucket,
	}
}

// SetS3Deleter sets the S3 deleter for cloud storage operations.
// This enables the StorageService to delete files from S3 when DeleteFromS3 is called.
//
// Parameters:
//   - deleter: The S3Deleter implementation to use
func (s *StorageService) SetS3Deleter(deleter S3Deleter) {
	s.s3Deleter = deleter
}

// cacheEntry holds cached data with expiration time.
type cacheEntry struct {
	data      []byte
	expiresAt time.Time
}

// GetFile returns the content of a file.
// It first checks the cache for the file content, and if not found,
// reads the file from storage and caches the result.
//
// Parameters:
//   - ctx: The context for the operation
//   - path: The path to the file
//
// Returns:
//   - []byte: The file content
//   - error: Any error that occurred during the operation
// safePath resolves path relative to basePath and guards against path traversal.
// Returns an error if the resolved path escapes basePath.
func (s *StorageService) safePath(path string) (string, error) {
	full := filepath.Join(s.basePath, path)
	clean := filepath.Clean(full)

	base := filepath.Clean(s.basePath)
	if !strings.HasPrefix(clean, base+string(filepath.Separator)) && clean != base {
		return "", errors.NewStorageError("path traversal detected", fmt.Errorf("path %q is outside storage root", path))
	}

	return clean, nil
}

// GetFile returns the content of a file from storage, checking the cache first.
func (s *StorageService) GetFile(_ context.Context, path string) ([]byte, error) {
	cacheKey := fmt.Sprintf("file:%s", path)

	// Check cache first
	if entry, ok := s.cache.Load(cacheKey); ok {
		if ce, ok := entry.(*cacheEntry); ok && time.Now().Before(ce.expiresAt) {
			s.logger.Debug("cache hit",
				zap.String("path", path),
			)

			return ce.data, nil
		}
		// Entry expired, delete it
		s.cache.Delete(cacheKey)
	}

	// Read from file
	fullPath, err := s.safePath(path)
	if err != nil {
		return nil, err
	}

	s.logger.Debug("reading file from disk",
		zap.String("relative_path", path),
		zap.String("full_path", fullPath),
	)

	data, err := os.ReadFile(fullPath)
	if err != nil {
		s.logger.Error("failed to read file",
			zap.String("path", fullPath),
			zap.Error(err),
		)

		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	// Cache the result with TTL
	s.cache.Store(cacheKey, &cacheEntry{
		data:      data,
		expiresAt: time.Now().Add(s.cacheTTL),
	})

	s.logger.Debug("file read and cached",
		zap.String("path", fullPath),
		zap.Int("size", len(data)),
	)

	return data, nil
}

// SaveFile saves content to a file.
// It creates any necessary directories and caches the content for future reads.
//
// Parameters:
//   - ctx: The context for the operation
//   - path: The path where to save the file
//   - content: The content to save
//
// Returns:
//   - error: Any error that occurred during the operation
func (s *StorageService) SaveFile(_ context.Context, path string, content []byte) error {
	fullPath, err := s.safePath(path)
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(fullPath), 0755); err != nil {
		return errors.NewStorageError("failed to create directory", err)
	}

	if err := os.WriteFile(fullPath, content, 0644); err != nil {
		return errors.NewStorageError("failed to write file", err)
	}

	// Cache the content
	cacheKey := fmt.Sprintf("file:%s", path)
	s.cache.Store(cacheKey, content)

	return nil
}

// DeleteFile deletes a file from storage.
// It also removes the file from the cache if it exists there.
//
// Parameters:
//   - ctx: The context for the operation
//   - path: The path of the file to delete
//
// Returns:
//   - error: Any error that occurred during the operation
func (s *StorageService) DeleteFile(_ context.Context, path string) error {
	fullPath, err := s.safePath(path)
	if err != nil {
		return err
	}

	if err := os.Remove(fullPath); err != nil && !os.IsNotExist(err) {
		return errors.NewStorageError("failed to delete file", err)
	}

	// Remove from cache
	cacheKey := fmt.Sprintf("file:%s", path)
	s.cache.Delete(cacheKey)

	return nil
}

// ListFiles lists all files in a directory.
// It recursively traverses the directory and returns relative paths of all files.
//
// Parameters:
//   - ctx: The context for the operation
//   - path: The directory path to list
//
// Returns:
//   - []string: List of file paths
//   - error: Any error that occurred during the operation
func (s *StorageService) ListFiles(_ context.Context, path string) ([]string, error) {
	fullPath, err := s.safePath(path)
	if err != nil {
		return nil, err
	}

	var files []string

	err = filepath.WalkDir(fullPath, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if !d.IsDir() {
			relPath, err := filepath.Rel(s.basePath, path)
			if err != nil {
				return err
			}

			files = append(files, relPath)
		}

		return nil
	})

	return files, err
}

// FileExists checks if a file exists in storage.
//
// Parameters:
//   - ctx: The context for the operation
//   - path: The path to check
//
// Returns:
//   - bool: True if the file exists, false otherwise
//   - error: Any error that occurred during the operation
func (s *StorageService) FileExists(_ context.Context, path string) (bool, error) {
	fullPath, err := s.safePath(path)
	if err != nil {
		return false, err
	}
	// s.logger.Info("Checking if file exists",
	// 	zap.String("relative_path", path),
	// 	zap.String("full_path", fullPath),
	// 	zap.String("base_path", s.basePath),
	// )

	_, err = os.Stat(fullPath)
	if err == nil {
		// s.logger.Info("File exists",
		// 	zap.String("path", fullPath),
		// )
		return true, nil
	}

	if os.IsNotExist(err) {
		s.logger.Info("File does not exist",
			zap.String("path", fullPath),
		)

		return false, nil
	}

	s.logger.Error("Error checking file existence",
		zap.String("path", fullPath),
		zap.Error(err),
	)

	return false, err
}

// SaveSubtitle saves a subtitle file in the specified format.
//
// Parameters:
//   - videoID: The YouTube video ID
//   - format: The subtitle format (e.g., "srt", "txt")
//   - content: The subtitle content
//
// Returns:
//   - error: Any error that occurred during the operation
func (s *StorageService) SaveSubtitle(videoID, format string, content []byte) error {
	path := filepath.Join(videoID, fmt.Sprintf("subtitle.%s", format))
	return s.SaveFile(context.Background(), path, content)
}

// SaveMetadata saves metadata for a video.
//
// Parameters:
//   - videoID: The YouTube video ID
//   - metadata: The metadata content
//
// Returns:
//   - error: Any error that occurred during the operation
func (s *StorageService) SaveMetadata(videoID string, metadata []byte) error {
	path := filepath.Join(videoID, "metadata.json")
	return s.SaveFile(context.Background(), path, metadata)
}

// DeleteFromS3 deletes files from S3 storage for the given video ID.
// All files with the videoID prefix will be deleted.
//
// Parameters:
//   - videoID: The YouTube video ID
//
// Returns:
//   - error: Any error that occurred during the operation
func (s *StorageService) DeleteFromS3(videoID string) error {
	if s.s3Deleter == nil {
		s.logger.Debug("S3 deleter not configured, skipping S3 deletion",
			zap.String("video_id", videoID))

		return nil
	}

	if s.bucket == "" {
		return errors.NewStorageError("S3 bucket not configured", nil)
	}

	// Delete all objects with the videoID prefix
	// Using background context as interface doesn't support context parameter
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	prefix := videoID + "/"
	if err := s.s3Deleter.DeletePrefix(ctx, s.bucket, prefix); err != nil {
		s.logger.Error("Failed to delete from S3",
			zap.String("video_id", videoID),
			zap.String("bucket", s.bucket),
			zap.Error(err))

		return errors.NewStorageError("failed to delete from S3", err)
	}

	s.logger.Info("Deleted files from S3",
		zap.String("video_id", videoID),
		zap.String("bucket", s.bucket))

	return nil
}

// StoragePath returns the base storage path.
//
// Returns:
//   - string: The base path for storage
func (s *StorageService) StoragePath() string {
	return s.basePath
}

// UploadToS3 uploads a directory to S3.
// Note: This is a placeholder for future S3 implementation.
//
// Parameters:
//   - videoID: The YouTube video ID
//
// Returns:
//   - error: Any error that occurred during the operation
// UploadToS3 uploads a directory to S3.
//
// Note: This is a placeholder for future S3 implementation.
func (s *StorageService) UploadToS3(_ string) error {
	return nil // S3 upload not implemented in this stub
}

// Get is an alias for GetFile.
func (s *StorageService) Get(ctx context.Context, path string) ([]byte, error) {
	return s.GetFile(ctx, path)
}

// Put is an alias for SaveFile.
func (s *StorageService) Put(ctx context.Context, path string, content []byte) error {
	return s.SaveFile(ctx, path, content)
}

// Delete is an alias for DeleteFile.
func (s *StorageService) Delete(ctx context.Context, path string) error {
	return s.DeleteFile(ctx, path)
}

// Exists is an alias for FileExists.
func (s *StorageService) Exists(ctx context.Context, path string) (bool, error) {
	return s.FileExists(ctx, path)
}

// GetReader returns a reader for the data at the specified path.
//
// Parameters:
//   - ctx: The context for the operation
//   - path: The path to read from
//
// Returns:
//   - io.ReadCloser: A reader for the file content
//   - error: Any error that occurred during the operation
func (s *StorageService) GetReader(_ context.Context, path string) (io.ReadCloser, error) {
	fullPath, err := s.safePath(path)
	if err != nil {
		return nil, err
	}

	return os.Open(fullPath)
}

// List lists all files under the specified prefix.
//
// Parameters:
//   - ctx: The context for the operation
//   - prefix: The directory prefix to list
//
// Returns:
//   - []string: List of file paths
//   - error: Any error that occurred during the operation
func (s *StorageService) List(_ context.Context, prefix string) ([]string, error) {
	fullPath, err := s.safePath(prefix)
	if err != nil {
		return nil, err
	}

	var files []string

	err = filepath.WalkDir(fullPath, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if !d.IsDir() {
			relPath, err := filepath.Rel(s.basePath, path)
			if err != nil {
				return err
			}

			files = append(files, relPath)
		}

		return nil
	})

	return files, err
}
