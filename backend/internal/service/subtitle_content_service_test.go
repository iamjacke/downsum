package service

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/Jacke/downsum/internal/config"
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

// --- Тест downloadSubtitle2 ---

func TestDownloadSubtitle2_Success(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	service := &SubtitleContentService{logger: logger}
	videoID := "bgXS91nXYkE"
	videoURL := "https://youtube.com/watch?v=" + videoID

	httpGetOrig := httpGet
	tokenCh := make(chan string, 1)
	httpGet = func(url string) (*http.Response, error) {
		parts := strings.Split(url, "url=")
		if len(parts) > 1 {
			token := strings.Split(parts[1], "&")[0]
			tokenCh <- token
		}
		return &http.Response{
			StatusCode: 200,
			Body:       io.NopCloser(strings.NewReader("subtitles py here")),
		}, nil
	}
	defer func() { httpGet = httpGetOrig }()

	content, err := service.downloadSubtitle2(context.Background(), videoURL, "txt")
	assert.NoError(t, err)
	assert.Equal(t, []byte("subtitles py here"), content)

	select {
	case token := <-tokenCh:
		assert.NotEmpty(t, token)
	case <-time.After(2 * time.Second):
		t.Fatal("Token was not passed to httpGet")
	}
}

func TestDownloadSubtitle2_BadJSON(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	service := &SubtitleContentService{logger: logger}
	// Передаём некорректный URL, чтобы python-скрипт вывел невалидный JSON
	_, err := service.downloadSubtitle2(context.Background(), "https://youtube.com/watch?v=invalid", "srt")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "python не вернул title/token")
}

func TestDownloadSubtitle2_EmptyToken(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	service := &SubtitleContentService{logger: logger}
	// Передаём URL, который гарантированно не вернёт token (например, несуществующее видео)
	_, err := service.downloadSubtitle2(context.Background(), "https://youtube.com/watch?v=notarealvideoid", "srt")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "python не вернул title/token")
}

func TestDownloadSubtitle2_PythonError(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	service := &SubtitleContentService{logger: logger}
	// Передаём несуществующий путь к python-скрипту (или невалидный аргумент), чтобы получить ошибку запуска
	badURL := "not_a_url"
	_, err := service.downloadSubtitle2(context.Background(), badURL, "srt")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "unexpected end of JSON input")
}
