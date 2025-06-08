// Package storage provides file storage functionality for the application.
package storage

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// LocalStorage implements the Storage interface using the local filesystem.
// It provides basic file operations like reading, writing, and deleting files,
// as well as checking file existence and listing directory contents.
type LocalStorage struct {
	rootPath string // Base path for file storage
}

// NewLocalStorage creates a new instance of LocalStorage.
// It initializes the storage with the specified root path for file operations.
//
// Parameters:
//   - rootPath: The base directory path for file storage
//
// Returns:
//   - *LocalStorage: A new LocalStorage instance
func NewLocalStorage(rootPath string) *LocalStorage {
	return &LocalStorage{
		rootPath: rootPath,
	}
}

// Put stores data at the specified path.
// It creates any necessary directories and writes the data to a file.
//
// Parameters:
//   - ctx: The context for the operation
//   - path: The path where to store the data
//   - data: The data to store
//
// Returns:
//   - error: Any error that occurred during the operation
func (s *LocalStorage) Put(ctx context.Context, path string, data []byte) error {
	fullPath := filepath.Join(s.rootPath, path)
	if err := os.MkdirAll(filepath.Dir(fullPath), 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}
	return os.WriteFile(fullPath, data, 0644)
}

// Get retrieves data from the specified path.
// It reads the file content and returns it as a byte slice.
//
// Parameters:
//   - ctx: The context for the operation
//   - path: The path to read from
//
// Returns:
//   - []byte: The file content
//   - error: Any error that occurred during the operation
func (s *LocalStorage) Get(ctx context.Context, path string) ([]byte, error) {
	fullPath := filepath.Join(s.rootPath, path)
	return os.ReadFile(fullPath)
}

// GetReader returns a reader for the data at the specified path.
// This is useful for streaming large files or when you need to process
// the file content incrementally.
//
// Parameters:
//   - ctx: The context for the operation
//   - path: The path to read from
//
// Returns:
//   - io.ReadCloser: A reader for the file content
//   - error: Any error that occurred during the operation
func (s *LocalStorage) GetReader(ctx context.Context, path string) (io.ReadCloser, error) {
	fullPath := filepath.Join(s.rootPath, path)
	return os.Open(fullPath)
}

// Delete removes data at the specified path.
// It removes the file from the filesystem.
//
// Parameters:
//   - ctx: The context for the operation
//   - path: The path of the file to delete
//
// Returns:
//   - error: Any error that occurred during the operation
func (s *LocalStorage) Delete(ctx context.Context, path string) error {
	fullPath := filepath.Join(s.rootPath, path)
	return os.Remove(fullPath)
}

// Exists checks if data exists at the specified path.
// It verifies the existence of the file in the filesystem.
//
// Parameters:
//   - ctx: The context for the operation
//   - path: The path to check
//
// Returns:
//   - bool: True if the file exists, false otherwise
//   - error: Any error that occurred during the operation
func (s *LocalStorage) Exists(ctx context.Context, path string) (bool, error) {
	fullPath := filepath.Join(s.rootPath, path)
	_, err := os.Stat(fullPath)
	if err == nil {
		return true, nil
	}
	if os.IsNotExist(err) {
		return false, nil
	}
	return false, err
}

// List lists all files under the specified prefix.
// It recursively traverses the directory and returns relative paths of all files.
//
// Parameters:
//   - ctx: The context for the operation
//   - prefix: The directory prefix to list
//
// Returns:
//   - []string: List of file paths
//   - error: Any error that occurred during the operation
func (s *LocalStorage) List(ctx context.Context, prefix string) ([]string, error) {
	fullPath := filepath.Join(s.rootPath, prefix)
	var files []string
	err := filepath.Walk(fullPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() {
			relPath, err := filepath.Rel(s.rootPath, path)
			if err != nil {
				return err
			}
			files = append(files, relPath)
		}
		return nil
	})
	return files, err
}
