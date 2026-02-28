package service

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/Jacke/downsum/internal/downsub"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.uber.org/zap"
)

// --- Mocks ---
type mockStorage struct{ mock.Mock }

func (m *mockStorage) SaveFile(ctx context.Context, path string, content []byte) error {
	args := m.Called(ctx, path, content)
	return args.Error(0)
}
func (m *mockStorage) Get(ctx context.Context, path string) ([]byte, error) {
	args := m.Called(ctx, path)
	return args.Get(0).([]byte), args.Error(1)
}

// Stubs for the full storage.Storage interface
func (m *mockStorage) Delete(_ context.Context, _ string) error                { return nil }
func (m *mockStorage) GetFile(_ context.Context, _ string) ([]byte, error)     { return nil, nil }
func (m *mockStorage) DeleteFile(_ context.Context, _ string) error            { return nil }
func (m *mockStorage) ListFiles(_ context.Context, _ string) ([]string, error) { return nil, nil }
func (m *mockStorage) FileExists(_ context.Context, _ string) (bool, error)    { return false, nil }
func (m *mockStorage) Put(_ context.Context, _ string, _ []byte) error         { return nil }
func (m *mockStorage) Exists(_ context.Context, _ string) (bool, error)        { return false, nil }

// --- Test downloadSubtitle ---

func TestDownloadSubtitle2_Success(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	storageMock := new(mockStorage)
	testContent := []byte("fake subtitle content")
	storageMock.On("SaveFile", mock.Anything, mock.Anything, testContent).Return(nil).Once()

	origFetch := downsubFetch
	origDownload := downsubDownload
	downsubFetch = func(_ context.Context, _ string) (*downsub.Result, error) {
		return &downsub.Result{Title: "Test Title", Token: "test-token", Status: "200"}, nil
	}
	downsubDownload = func(_ context.Context, _ *downsub.Result, _ string) ([]byte, error) {
		return testContent, nil
	}

	t.Cleanup(func() {
		downsubFetch = origFetch
		downsubDownload = origDownload
	})

	service := &SubtitleContentService{
		logger:  logger,
		storage: storageMock,
	}
	videoID := "gGJ8kR0pSzU"

	content, err := service.DownloadAndSaveSubtitle(context.Background(), videoID, "txt")
	assert.NoError(t, err)
	assert.NotEmpty(t, content)
	logger.Info("content", zap.Int("content length", int(len(content))))
	assert.Equal(t, testContent, content)
	assert.NotContains(t, strings.ToLower(string(content)), "404", "Response must not contain 404")
	assert.NotContains(t, strings.ToLower(string(content)), "not found", "Response must not contain 'not found'")
	storageMock.AssertExpectations(t)
}

func TestDownloadSubtitle2_BadJSON(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	service := &SubtitleContentService{logger: logger, storage: new(mockStorage)}
	origFetch := downsubFetch
	downsubFetch = func(_ context.Context, _ string) (*downsub.Result, error) {
		return nil, downsub.ErrNoSubtitleToken
	}

	t.Cleanup(func() { downsubFetch = origFetch })

	_, err := service.DownloadAndSaveSubtitle(context.Background(), "invalid", "srt")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "downsub did not return title/token")
}

func TestDownloadSubtitle2_EmptyToken(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	service := &SubtitleContentService{logger: logger, storage: new(mockStorage)}
	origFetch := downsubFetch
	downsubFetch = func(_ context.Context, _ string) (*downsub.Result, error) {
		return &downsub.Result{Title: "", Token: ""}, nil
	}

	t.Cleanup(func() { downsubFetch = origFetch })

	_, err := service.DownloadAndSaveSubtitle(context.Background(), "notarealvideoid", "srt")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "downsub did not return title/token")
}

func TestDownloadSubtitle2_DownsubError(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	service := &SubtitleContentService{logger: logger, storage: new(mockStorage)}
	origFetch := downsubFetch
	downsubFetch = func(_ context.Context, _ string) (*downsub.Result, error) {
		return nil, fmt.Errorf("request failed")
	}

	t.Cleanup(func() { downsubFetch = origFetch })
	// Pass a non-existent videoID to trigger a launch error
	badID := "not_a_url"
	_, err := service.DownloadAndSaveSubtitle(context.Background(), badID, "srt")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "request failed")
}
