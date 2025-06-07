package storage

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/Jacke/downsub/config"
	"github.com/Jacke/downsub/internal/errors"
	"go.uber.org/zap"
)

// StorageService handles file storage operations
type StorageService struct {
	logger    *zap.Logger
	basePath  string
	cache     *sync.Map
	cacheTTL  time.Duration
	maxSizeMB int
	capacity  int
	bucket    string
}

// NewStorageService creates a new storage service
func NewStorageService(logger *zap.Logger) *StorageService {
	return &StorageService{
		logger:    logger,
		basePath:  config.AppConfig.Storage.Path,
		cache:     &sync.Map{},
		cacheTTL:  config.AppConfig.Storage.CacheTTL,
		maxSizeMB: config.AppConfig.Storage.Cache.MaxSizeMB,
		capacity:  config.AppConfig.Storage.Cache.Capacity,
		bucket:    config.AppConfig.S3.Bucket,
	}
}

// SaveFile saves a file to storage
func (s *StorageService) SaveFile(path string, data []byte) error {
	fullPath := filepath.Join(s.basePath, path)
	if err := os.MkdirAll(filepath.Dir(fullPath), 0755); err != nil {
		return errors.NewStorageError("failed to create directory", err)
	}
	return os.WriteFile(fullPath, data, 0644)
}

// ReadFile reads a file from storage
func (s *StorageService) ReadFile(path string) ([]byte, error) {
	fullPath := filepath.Join(s.basePath, path)
	return os.ReadFile(fullPath)
}

// DeleteFile deletes a file from storage
func (s *StorageService) DeleteFile(path string) error {
	fullPath := filepath.Join(s.basePath, path)
	return os.Remove(fullPath)
}

// SaveSubtitle saves a subtitle file
func (s *StorageService) SaveSubtitle(videoID, format string, content []byte) error {
	path := filepath.Join(videoID, fmt.Sprintf("subtitle.%s", format))
	return s.SaveFile(path, content)
}

// SaveMetadata saves metadata for a video
func (s *StorageService) SaveMetadata(videoID string, metadata []byte) error {
	path := filepath.Join(videoID, "metadata.json")
	return s.SaveFile(path, metadata)
}

// DeleteFromS3 deletes files from S3 storage
func (s *StorageService) DeleteFromS3(videoID string) error {
	// TODO: Implement S3 deletion
	return nil
}

// StoragePath returns the base storage path
func (s *StorageService) StoragePath() string {
	return s.basePath
}

// UploadToS3 uploads a directory to S3 (stubbed, needs s3Client)
func (s *StorageService) UploadToS3(videoID string) error {
	// start := time.Now()
	// localDir := filepath.Join(s.basePath, videoID)
	// err := UploadDirectoryToS3(s.s3Client, s.bucket, localDir, videoID)
	// return err
	return nil // S3 upload not implemented in this stub
}

// Delete removes data at the specified path
func (s *StorageService) Delete(ctx context.Context, path string) error {
	fullPath := filepath.Join(s.basePath, path)
	if err := os.RemoveAll(fullPath); err != nil {
		return fmt.Errorf("failed to delete file: %w", err)
	}

	// Remove from cache
	cacheKey := fmt.Sprintf("file:%s", path)
	s.cache.Delete(cacheKey)

	return nil
}

// Put stores data at the specified path
func (s *StorageService) Put(ctx context.Context, path string, data []byte) error {
	fullPath := filepath.Join(s.basePath, path)
	if err := os.MkdirAll(filepath.Dir(fullPath), 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}
	if err := os.WriteFile(fullPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	// Cache the content
	cacheKey := fmt.Sprintf("file:%s", path)
	s.cache.Store(cacheKey, data)

	return nil
}

// Get retrieves data from the specified path
func (s *StorageService) Get(ctx context.Context, path string) ([]byte, error) {
	// Check cache first
	cacheKey := fmt.Sprintf("file:%s", path)
	if data, ok := s.cache.Load(cacheKey); ok {
		return data.([]byte), nil
	}

	// Read from file
	fullPath := filepath.Join(s.basePath, path)
	data, err := os.ReadFile(fullPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	// Cache the result
	s.cache.Store(cacheKey, data)

	return data, nil
}

// GetReader returns a reader for the data at the specified path
func (s *StorageService) GetReader(ctx context.Context, path string) (io.ReadCloser, error) {
	fullPath := filepath.Join(s.basePath, path)
	return os.Open(fullPath)
}

// Exists checks if data exists at the specified path
func (s *StorageService) Exists(ctx context.Context, path string) (bool, error) {
	fullPath := filepath.Join(s.basePath, path)
	_, err := os.Stat(fullPath)
	if err == nil {
		return true, nil
	}
	if os.IsNotExist(err) {
		return false, nil
	}
	return false, err
}

// List lists all files under the specified prefix
func (s *StorageService) List(ctx context.Context, prefix string) ([]string, error) {
	fullPath := filepath.Join(s.basePath, prefix)
	var files []string

	err := filepath.WalkDir(fullPath, func(path string, d os.DirEntry, err error) error {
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
