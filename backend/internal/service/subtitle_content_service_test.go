package service

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/Jacke/downsum/internal/config"
	"github.com/Jacke/downsum/internal/downsub"
	"github.com/Jacke/downsum/internal/model"
	"github.com/jmoiron/sqlx"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.uber.org/zap"
)

// --- Моки ---
type mockStorage struct{ mock.Mock }

func (m *mockStorage) SaveFile(ctx context.Context, path string, content []byte) error {
	args := m.Called(ctx, path, content)
	return args.Error(0)
}
func (m *mockStorage) Get(ctx context.Context, path string) ([]byte, error) {
	args := m.Called(ctx, path)
	return args.Get(0).([]byte), args.Error(1)
}

// Заглушки для полного интерфейса storage.Storage
func (m *mockStorage) Delete(ctx context.Context, path string) error                { return nil }
func (m *mockStorage) GetFile(ctx context.Context, path string) ([]byte, error)     { return nil, nil }
func (m *mockStorage) DeleteFile(ctx context.Context, path string) error            { return nil }
func (m *mockStorage) ListFiles(ctx context.Context, path string) ([]string, error) { return nil, nil }
func (m *mockStorage) FileExists(ctx context.Context, path string) (bool, error)    { return false, nil }
func (m *mockStorage) Put(ctx context.Context, path string, content []byte) error   { return nil }
func (m *mockStorage) Exists(ctx context.Context, path string) (bool, error)        { return false, nil }

// Мок для SubtitleServiceInterface
func (m *mockSubtitleService) GetSubtitle(ctx context.Context, videoID string) (*model.Subtitle, error) {
	args := m.Called(ctx, videoID)
	return args.Get(0).(*model.Subtitle), args.Error(1)
}
func (m *mockSubtitleService) GetSubtitles(ctx context.Context) ([]*model.Subtitle, error) {
	return nil, nil
}
func (m *mockSubtitleService) GetSubtitleByID(ctx context.Context, id string) (*model.Subtitle, error) {
	return nil, nil
}
func (m *mockSubtitleService) CreateSubtitle(ctx context.Context, subtitle *model.Subtitle) error {
	return nil
}
func (m *mockSubtitleService) UpdateSubtitle(ctx context.Context, subtitle *model.Subtitle) error {
	return nil
}
func (m *mockSubtitleService) DeleteSubtitle(ctx context.Context, videoID string) error { return nil }
func (m *mockSubtitleService) HasSubtitles(ctx context.Context, videoID string) bool    { return false }
func (m *mockSubtitleService) GetSubtitleWithSummaries(ctx context.Context, id int64) (*model.Subtitle, []*model.Summary, error) {
	return nil, nil, nil
}
func (m *mockSubtitleService) GetDB() *sqlx.DB           { return nil }
func (m *mockSubtitleService) GetConfig() *config.Config { return nil }

// Остальные методы не нужны для этих тестов

type mockSubtitleService struct{ mock.Mock }

// --- Тест downloadSubtitle ---

func TestDownloadSubtitle2_Success(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	storageMock := new(mockStorage)
	testContent := []byte("fake subtitle content")
	storageMock.On("SaveFile", mock.Anything, mock.Anything, testContent).Return(nil).Once()

	origFetch := downsubFetch
	origDownload := downsubDownload
	downsubFetch = func(ctx context.Context, videoURL string) (*downsub.Result, error) {
		return &downsub.Result{Title: "Test Title", Token: "test-token", Status: "200"}, nil
	}
	downsubDownload = func(ctx context.Context, res *downsub.Result, format string) ([]byte, error) {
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

	content, err := service.downloadSubtitle(context.Background(), videoID, "txt")
	assert.NoError(t, err)
	assert.NotEmpty(t, content)
	logger.Info("content", zap.Int("content length", int(len(content))))
	assert.Equal(t, testContent, content)
	assert.NotContains(t, strings.ToLower(string(content)), "404", "В ответе не должно быть 404")
	assert.NotContains(t, strings.ToLower(string(content)), "not found", "В ответе не должно быть 'not found'")
	storageMock.AssertExpectations(t)
}

func TestDownloadSubtitle2_BadJSON(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	service := &SubtitleContentService{logger: logger, storage: new(mockStorage)}
	origFetch := downsubFetch
	downsubFetch = func(ctx context.Context, videoURL string) (*downsub.Result, error) {
		return nil, downsub.ErrNoSubtitleToken
	}
	t.Cleanup(func() { downsubFetch = origFetch })
	// Передаём некорректный videoID, чтобы downsub не смог вернуть корректный token
	_, err := service.downloadSubtitle(context.Background(), "invalid", "srt")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "downsub не вернул title/token")
}

func TestDownloadSubtitle2_EmptyToken(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	service := &SubtitleContentService{logger: logger, storage: new(mockStorage)}
	origFetch := downsubFetch
	downsubFetch = func(ctx context.Context, videoURL string) (*downsub.Result, error) {
		return &downsub.Result{Title: "", Token: ""}, nil
	}
	t.Cleanup(func() { downsubFetch = origFetch })
	// Передаём videoID, который гарантированно не вернёт token (например, несуществующее видео)
	_, err := service.downloadSubtitle(context.Background(), "notarealvideoid", "srt")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "downsub не вернул title/token")
}

func TestDownloadSubtitle2_DownsubError(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	service := &SubtitleContentService{logger: logger, storage: new(mockStorage)}
	origFetch := downsubFetch
	downsubFetch = func(ctx context.Context, videoURL string) (*downsub.Result, error) {
		return nil, fmt.Errorf("request failed")
	}
	t.Cleanup(func() { downsubFetch = origFetch })
	// Передаём несуществующий videoID, чтобы получить ошибку запуска
	badID := "not_a_url"
	_, err := service.downloadSubtitle(context.Background(), badID, "srt")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "request failed")
}
