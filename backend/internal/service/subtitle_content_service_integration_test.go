package service

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"go.uber.org/zap"
)

type tempStorage struct {
	root string
}

func newTempStorage(root string) *tempStorage {
	return &tempStorage{root: root}
}

func (s *tempStorage) full(path string) string {
	return filepath.Join(s.root, path)
}

func (s *tempStorage) SaveFile(ctx context.Context, path string, content []byte) error {
	full := s.full(path)
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		return err
	}
	return os.WriteFile(full, content, 0o644)
}

func (s *tempStorage) GetFile(ctx context.Context, path string) ([]byte, error) {
	return os.ReadFile(s.full(path))
}

func (s *tempStorage) DeleteFile(ctx context.Context, path string) error {
	err := os.Remove(s.full(path))
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

func (s *tempStorage) ListFiles(ctx context.Context, path string) ([]string, error) {
	var files []string
	root := s.full(path)
	err := filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(s.root, p)
		if err != nil {
			return err
		}
		files = append(files, rel)
		return nil
	})
	if os.IsNotExist(err) {
		return nil, nil
	}
	return files, err
}

func (s *tempStorage) FileExists(ctx context.Context, path string) (bool, error) {
	_, err := os.Stat(s.full(path))
	if err == nil {
		return true, nil
	}
	if os.IsNotExist(err) {
		return false, nil
	}
	return false, err
}

func (s *tempStorage) Get(ctx context.Context, path string) ([]byte, error) {
	return s.GetFile(ctx, path)
}

func (s *tempStorage) Put(ctx context.Context, path string, content []byte) error {
	return s.SaveFile(ctx, path, content)
}

func (s *tempStorage) Delete(ctx context.Context, path string) error {
	return s.DeleteFile(ctx, path)
}

func (s *tempStorage) Exists(ctx context.Context, path string) (bool, error) {
	return s.FileExists(ctx, path)
}

func TestDownloadSubtitleRealFetch(t *testing.T) {
	if testing.Short() {
		t.Log("skipping TestDownloadSubtitleRealFetch: runs only with real Downsub fetch")
		t.Skip("requires network access")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()

	tmpRoot := t.TempDir()
	storage := newTempStorage(tmpRoot)
	logger, _ := zap.NewDevelopment()

	service := &SubtitleContentService{
		logger:  logger,
		storage: storage,
	}

	videoID := "bgXS91nXYkE"
	format := "txt"

	t.Log("starting real subtitle download",
		"videoID", videoID,
		"format", format,
		"tmpDir", tmpRoot,
	)

	content, err := service.DownloadAndSaveSubtitle(ctx, videoID, format)
	if err != nil {
		t.Fatalf("downloadSubtitle returned error: %v", err)
	}
	if len(content) == 0 {
		t.Fatal("downloaded content is empty")
	}

	savedPath := filepath.Join(videoID, "subtitle."+format)
	t.Log("checking saved file", "path", savedPath)
	if exists, err := storage.Exists(ctx, savedPath); err != nil {
		t.Fatalf("storage.Exists failed: %v", err)
	} else if !exists {
		t.Fatalf("expected file %s to be saved", savedPath)
	}

	savedContent, err := storage.Get(ctx, savedPath)
	if err != nil {
		t.Fatalf("storage.Get failed: %v", err)
	}
	if len(savedContent) == 0 {
		t.Fatal("saved subtitle file is empty")
	}

	t.Logf("download succeeded: saved %d bytes to %s", len(savedContent), filepath.Join(tmpRoot, savedPath))
}
