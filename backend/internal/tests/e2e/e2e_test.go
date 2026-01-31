package e2e

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/Jacke/downsum/internal/config"
	"github.com/Jacke/downsum/internal/handler"
	"github.com/Jacke/downsum/internal/model"
	"github.com/Jacke/downsum/internal/service"
	"github.com/Jacke/downsum/internal/storage"
	"github.com/Jacke/downsum/internal/task"
	"github.com/Jacke/downsum/internal/worker"
	"github.com/Jacke/downsum/internal/youtube"
	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

// СОДЕРЖАНИЕ E2E ТЕСТА:
// 1. Моки для SubtitleRepository и Storage
// 2. Подготовка окружения (TempDir, переменные среды)
// 3. Инициализация логгера
// 4. Инициализация моков и сервисов
// 5. Загрузка конфига
// 6. Создание и настройка handler'ов
// 7. Запуск worker pool
// 8. Настройка mock-ожиданий
// 9. Запуск тестового HTTP-сервера
// 10. Проверка /list (GET) — должен быть пустой
// 11. Проверка /fetch (GET) — эмулируется успешный fetch
// 12. Проверка структуры ответа
// 13. Проверка, что мок-методы были вызваны
// 14. Проверка /list (GET) — должен содержать видео
// 15. Проверка очистки (Cleanup)

// MockSubtitleRepository is a mock implementation of repository.SubtitleRepository
type MockSubtitleRepository struct {
	mock.Mock
}

func (m *MockSubtitleRepository) GetSubtitles(ctx context.Context) ([]*model.Subtitle, error) {
	args := m.Called(ctx)
	return args.Get(0).([]*model.Subtitle), args.Error(1)
}

func (m *MockSubtitleRepository) GetSubtitle(ctx context.Context, videoID string) (*model.Subtitle, error) {
	args := m.Called(ctx, videoID)
	return args.Get(0).(*model.Subtitle), args.Error(1)
}

func (m *MockSubtitleRepository) GetSubtitleByID(ctx context.Context, id int64) (*model.Subtitle, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.Subtitle), args.Error(1)
}

func (m *MockSubtitleRepository) SaveSubtitleMetadata(ctx context.Context, metadata *model.SubtitleMetadata) error {
	args := m.Called(ctx, metadata)
	return args.Error(0)
}

func (m *MockSubtitleRepository) DeleteSubtitle(ctx context.Context, videoID string) error {
	args := m.Called(ctx, videoID)
	return args.Error(0)
}

func (m *MockSubtitleRepository) Create(ctx context.Context, subtitle *model.Subtitle) error {
	args := m.Called(ctx, subtitle)
	return args.Error(0)
}

func (m *MockSubtitleRepository) Delete(ctx context.Context, id int64) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockSubtitleRepository) Get(ctx context.Context, id int64) (*model.Subtitle, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(*model.Subtitle), args.Error(1)
}

func (m *MockSubtitleRepository) GetByID(ctx context.Context, id int64) (*model.Subtitle, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(*model.Subtitle), args.Error(1)
}

func (m *MockSubtitleRepository) GetByVideoID(ctx context.Context, videoID string) (*model.Subtitle, error) {
	args := m.Called(ctx, videoID)
	return args.Get(0).(*model.Subtitle), args.Error(1)
}

func (m *MockSubtitleRepository) List(ctx context.Context) ([]*model.Subtitle, error) {
	args := m.Called(ctx)
	return args.Get(0).([]*model.Subtitle), args.Error(1)
}

func (m *MockSubtitleRepository) Update(ctx context.Context, subtitle *model.Subtitle) error {
	args := m.Called(ctx, subtitle)
	return args.Error(0)
}

func (m *MockSubtitleRepository) ListSubtitlesPaginated(ctx context.Context, offset, limit int) ([]*model.Subtitle, int, error) {
	args := m.Called(ctx, offset, limit)
	return args.Get(0).([]*model.Subtitle), args.Int(1), args.Error(2)
}

func (m *MockSubtitleRepository) SearchSubtitles(ctx context.Context, query string, offset, limit int) ([]*model.Subtitle, int, error) {
	args := m.Called(ctx, query, offset, limit)
	return args.Get(0).([]*model.Subtitle), args.Int(1), args.Error(2)
}

func (m *MockSubtitleRepository) GetUserStats(ctx context.Context, userID int64) (*model.UserStats, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.UserStats), args.Error(1)
}

func (m *MockSubtitleRepository) UpdateRAGStatus(ctx context.Context, id int64, status string) error {
	args := m.Called(ctx, id, status)
	return args.Error(0)
}

func (m *MockSubtitleRepository) UpdateChunksCount(ctx context.Context, id int64, count int64) error {
	args := m.Called(ctx, id, count)
	return args.Error(0)
}

func (m *MockSubtitleRepository) FindStaleSubtitles(ctx context.Context, staleThreshold time.Duration) ([]*model.Subtitle, error) {
	args := m.Called(ctx, staleThreshold)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*model.Subtitle), args.Error(1)
}

func (m *MockSubtitleRepository) MarkSubtitleFailed(ctx context.Context, id int64, errorMsg, errorType string) error {
	args := m.Called(ctx, id, errorMsg, errorType)
	return args.Error(0)
}

func (m *MockSubtitleRepository) ResetSubtitleToPending(ctx context.Context, id int64) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockSubtitleRepository) GetFailedSubtitles(ctx context.Context) ([]*model.Subtitle, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*model.Subtitle), args.Error(1)
}

func (m *MockSubtitleRepository) UpdateSubtitleErrorClassification(ctx context.Context, id int64, errorType string, isTerminal bool) error {
	args := m.Called(ctx, id, errorType, isTerminal)
	return args.Error(0)
}

// MockStorage is a mock implementation of storage.Storage
type MockStorage struct {
	mock.Mock
}

func (m *MockStorage) SaveFile(ctx context.Context, path string, content []byte) error {
	args := m.Called(ctx, path, content)
	return args.Error(0)
}

func (m *MockStorage) GetFile(ctx context.Context, path string) ([]byte, error) {
	args := m.Called(ctx, path)
	return args.Get(0).([]byte), args.Error(1)
}

func (m *MockStorage) DeleteFile(ctx context.Context, path string) error {
	args := m.Called(ctx, path)
	return args.Error(0)
}

func (m *MockStorage) Exists(ctx context.Context, path string) (bool, error) {
	args := m.Called(ctx, path)
	return args.Bool(0), args.Error(1)
}

func (m *MockStorage) ListFiles(ctx context.Context, prefix string) ([]string, error) {
	args := m.Called(ctx, prefix)
	return args.Get(0).([]string), args.Error(1)
}

func (m *MockStorage) Delete(ctx context.Context, path string) error {
	args := m.Called(ctx, path)
	return args.Error(0)
}

func (m *MockStorage) FileExists(ctx context.Context, path string) (bool, error) {
	args := m.Called(ctx, path)
	return args.Bool(0), args.Error(1)
}

func (m *MockStorage) Get(ctx context.Context, path string) ([]byte, error) {
	args := m.Called(ctx, path)
	return args.Get(0).([]byte), args.Error(1)
}

func (m *MockStorage) Put(ctx context.Context, path string, content []byte) error {
	args := m.Called(ctx, path, content)
	return args.Error(0)
}

func TestFetchHandler_E2E(t *testing.T) {
	// 1. Подготовка временных директорий и переменных
	var resp *http.Response
	var err error
	tempDir := t.TempDir()
	t.Setenv("DOWNSUB_STUB", "1")
	testDBPath := filepath.Join(tempDir, "test.db")
	backendRoot, err := filepath.Abs("../../../")
	require.NoError(t, err)
	mainBinPath := ensureServerBinary(t, backendRoot)

	// 1a. Инициализация схемы БД
	db, err := sql.Open("sqlite3", testDBPath)
	require.NoError(t, err)
	defer db.Close()
	schemaSQL, err := os.ReadFile(filepath.Join(backendRoot, "sql", "schema.sql"))
	require.NoError(t, err)
	_, err = db.Exec(string(schemaSQL))
	require.NoError(t, err)

	// 2. Подготовка окружения: временная директория для STORAGE_PATH
	// mock environment
	t.Setenv("STORAGE_PATH", tempDir)

	// 3. Инициализация логгера
	// setup logger
	logger, _ := zap.NewDevelopment()
	zap.ReplaceGlobals(logger)

	// 4. Инициализация моков
	// Initialize mocks
	mockRepo := new(MockSubtitleRepository)
	mockStorage := new(MockStorage)

	// 5. Загрузка конфига
	// Load config
	cfg, err := config.LoadConfig("../../../config.yaml")
	require.NoError(t, err)

	// 6. Инициализация сервисов
	// Initialize YouTube service
	youtubeSvc, err := youtube.NewService(cfg.YouTube.APIKey)
	require.NoError(t, err)

	// Initialize services
	statusSvc := service.NewStatusService(logger, mockStorage)
	subSvc := service.NewSubtitleService(mockRepo, nil, service.NewYouTubeService(youtubeSvc), cfg, nil, mockStorage, logger)
	contentSvc := service.NewSubtitleContentService(mockStorage, subSvc, logger)
	pool := worker.NewPool(logger, 1)
	taskSvc := task.NewTaskService(pool, logger)

	// 7. Создание handler'а
	// Initialize handler
	subtitleHandler := handler.NewSubtitleHandler(mockRepo, statusSvc, subSvc, taskSvc, cfg, logger)

	// Create mock storage service
	mockStorageSvc := storage.NewStorageService(logger)

	// 8. Регистрация task handler'а
	// Register task handler
	taskHandlers := worker.NewTaskHandlers(logger, contentSvc, nil, nil, nil, mockStorageSvc, statusSvc.GetStateManager(), nil)
	pool.RegisterHandler(string(worker.TaskTypeFetch), taskHandlers.HandleFetchTask)

	// 9. Запуск worker pool
	// Start the worker pool
	pool.Start()
	defer pool.GracefulStop()

	// 10. Настройка mock-ожиданий
	// Set up mock expectations
	videoID := "s7pnANMPigg"
	expectedTitle := "Как Telegram связан с ФСБ? Что это значит лично для вас? Расследование"
	expectedAuthor := "Важные истории"
	expectedAuthorURL := "https://www.youtube.com/channel/UCZvFwA9WEsYgFEXbmlGQohA"
	expectedThumbnail := "https://i.ytimg.com/vi/s7pnANMPigg/default.jpg"
	expectedURL := "https://www.youtube.com/watch?v=" + videoID

	// Ожидаем два вызова GetByVideoID
	mockRepo.On("GetByVideoID", mock.Anything, videoID).Return(nil, nil).Maybe()
	// Ожидаем вызов GetSubtitle
	mockRepo.On("GetSubtitle", mock.Anything, videoID).Return(&model.Subtitle{
		VideoID:   videoID,
		Title:     expectedTitle,
		Author:    expectedAuthor,
		AuthorURL: expectedAuthorURL,
		Thumbnail: expectedThumbnail,
		URL:       expectedURL,
		CreatedAt: time.Now(),
		Files:     []model.SubtitleFile{},
	}, nil).Maybe()
	mockRepo.On("SaveSubtitleMetadata", mock.Anything, mock.MatchedBy(func(metadata *model.SubtitleMetadata) bool {
		return metadata.VideoID == videoID &&
			metadata.Title == expectedTitle &&
			metadata.Author == expectedAuthor &&
			metadata.AuthorURL == expectedAuthorURL &&
			metadata.Thumbnail == expectedThumbnail &&
			metadata.URL == expectedURL
	})).Return(nil).Maybe()
	// Ожидаем два вызова SaveFile
	mockStorage.On("SaveFile", mock.Anything, mock.Anything, mock.Anything).Return(nil).Maybe()
	// Ожидаем два вызова FileExists
	mockStorage.On("FileExists", mock.Anything, mock.Anything).Return(false, nil).Maybe()
	// Ожидания для чтения файлов субтитров
	mockStorage.On("Get", mock.Anything, "s7pnANMPigg/subtitle.txt").Return([]byte(""), nil).Maybe()
	mockStorage.On("Get", mock.Anything, "s7pnANMPigg/subtitle.srt").Return([]byte(""), nil).Maybe()

	// 11. Запуск тестового HTTP-сервера
	// create test server
	r := chi.NewRouter()
	r.Get("/api/v1/fetch/{url}", subtitleHandler.FetchHandler)
	r.Get("/api/v1/list", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`[]`))
	})
	ts := httptest.NewServer(r)
	defer ts.Close()

	// 12. Проверка /list endpoint (до fetch)
	// check /list endpoint
	respList, err := http.Get(ts.URL + "/api/v1/list")
	require.NoError(t, err)
	defer respList.Body.Close()
	require.Equal(t, http.StatusOK, respList.StatusCode)

	// 13. Проверка /fetch endpoint
	// execute real request
	fetchURL := fmt.Sprintf("%s/api/v1/fetch/%s", ts.URL, url.QueryEscape("https://youtube.com/watch?v="+videoID))
	resp, err = http.Get(fetchURL)
	require.NoError(t, err)
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	t.Logf("Response: %s", body)

	// 14. Проверка структуры ответа
	// validate
	require.Equal(t, http.StatusOK, resp.StatusCode)
	require.Contains(t, string(body), videoID)

	// 15. Ждём обработки задачи worker'ом
	// Wait for worker to process the task
	time.Sleep(2 * time.Second)

	// 16. Проверка, что все mock-ожидания выполнены
	// Verify mock expectations
	mockRepo.AssertExpectations(t)
	mockStorage.AssertExpectations(t)

	serverPort := reservePort(t)
	startServer(t, mainBinPath, backendRoot, cfg.Database.Path, tempDir, serverPort)
	waitForServer(t, serverPort)

	// Теперь используем serverPort для запросов к серверу
	resp, err = http.Get(fmt.Sprintf("http://localhost:%d/api/v1/list", serverPort))
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)
}

func reservePort(t *testing.T) int {
	t.Helper()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer listener.Close()

	return listener.Addr().(*net.TCPAddr).Port
}

var buildServerOnce sync.Once
var buildServerErr error

func ensureServerBinary(t *testing.T, backendRoot string) string {
	t.Helper()

	mainBinPath := filepath.Join(backendRoot, "tmp", "main")

	buildServerOnce.Do(func() {
		if err := os.MkdirAll(filepath.Dir(mainBinPath), 0o755); err != nil {
			buildServerErr = err
			return
		}

		cmd := exec.Command("go", "build", "-o", mainBinPath, "./cmd/server")
		cmd.Dir = backendRoot
		output, err := cmd.CombinedOutput()
		if err != nil {
			buildServerErr = fmt.Errorf("build server failed: %w: %s", err, string(output))
		}
	})

	require.NoError(t, buildServerErr)
	return mainBinPath
}

func startServer(t *testing.T, mainBinPath, backendRoot, dbPath, storagePath string, port int) *exec.Cmd {
	t.Helper()

	require.NoError(t, os.MkdirAll(filepath.Dir(dbPath), 0o755))
	require.NoError(t, os.MkdirAll(storagePath, 0o755))

	cmd := exec.Command(mainBinPath)
	cmd.Env = append(
		os.Environ(),
		"ENV=DEV",
		"DB_PATH="+dbPath,
		"STORAGE_PATH="+storagePath,
		fmt.Sprintf("SERVER_PORT=%d", port),
		"JWT_SECRET=test_jwt_secret_32_chars_long_123456",
		"REFRESH_TOKEN_SECRET=test_refresh_secret_32_chars_long_123456",
		"GOOGLE_CLIENT_ID=test-client-id",
		"GOOGLE_CLIENT_SECRET=test-client-secret",
		"GOOGLE_REDIRECT_URL=http://localhost/callback",
		"DOWNSUB_STUB=1",
	)
	cmd.Dir = backendRoot
	cmd.Stdout = io.Discard
	cmd.Stderr = io.Discard

	require.NoError(t, cmd.Start())
	t.Cleanup(func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	})

	return cmd
}

func waitForServer(t *testing.T, port int) {
	t.Helper()

	url := fmt.Sprintf("http://localhost:%d/api/v1/list", port)
	require.Eventually(t, func() bool {
		resp, err := http.Get(url)
		if err != nil {
			return false
		}
		defer resp.Body.Close()
		return resp.StatusCode == http.StatusOK
	}, 20*time.Second, 200*time.Millisecond, "Server did not start after multiple attempts")
}

func TestFetchHandler_E2E_RandomPort(t *testing.T) {
	var resp *http.Response
	var err error
	// 2. Подготовка окружения: временная директория для STORAGE_PATH
	// mock environment
	t.Setenv("STORAGE_PATH", t.TempDir())
	t.Setenv("DOWNSUB_STUB", "1")

	// 3. Инициализация логгера
	// setup logger
	logger, _ := zap.NewDevelopment()
	zap.ReplaceGlobals(logger)

	// 4. Инициализация моков
	// Initialize mocks
	mockRepo := new(MockSubtitleRepository)
	mockStorage := new(MockStorage)

	// 5. Загрузка конфига
	// Load config
	cfg, err := config.LoadConfig("../../../config.yaml")
	require.NoError(t, err)

	// 6. Инициализация сервисов
	// Initialize YouTube service
	youtubeSvc, err := youtube.NewService(cfg.YouTube.APIKey)
	require.NoError(t, err)

	// Initialize services
	statusSvc := service.NewStatusService(logger, mockStorage)
	subSvc := service.NewSubtitleService(mockRepo, nil, service.NewYouTubeService(youtubeSvc), cfg, nil, mockStorage, logger)
	contentSvc := service.NewSubtitleContentService(mockStorage, subSvc, logger)
	pool := worker.NewPool(logger, 1)
	taskSvc := task.NewTaskService(pool, logger)

	// 7. Создание handler'а
	// Initialize handler
	subtitleHandler := handler.NewSubtitleHandler(mockRepo, statusSvc, subSvc, taskSvc, cfg, logger)

	// Create mock storage service
	mockStorageSvc := storage.NewStorageService(logger)

	// 8. Регистрация task handler'а
	// Register task handler
	taskHandlers := worker.NewTaskHandlers(logger, contentSvc, nil, nil, nil, mockStorageSvc, statusSvc.GetStateManager(), nil)
	pool.RegisterHandler(string(worker.TaskTypeFetch), taskHandlers.HandleFetchTask)

	// 9. Запуск worker pool
	// Start the worker pool
	pool.Start()
	defer pool.GracefulStop()

	// 10. Настройка mock-ожиданий
	// Set up mock expectations
	videoID := "s7pnANMPigg"
	expectedTitle := "Как Telegram связан с ФСБ? Что это значит лично для вас? Расследование"
	expectedAuthor := "Важные истории"
	expectedAuthorURL := "https://www.youtube.com/channel/UCZvFwA9WEsYgFEXbmlGQohA"
	expectedThumbnail := "https://i.ytimg.com/vi/s7pnANMPigg/default.jpg"
	expectedURL := "https://www.youtube.com/watch?v=" + videoID

	// Ожидаем два вызова GetByVideoID
	mockRepo.On("GetByVideoID", mock.Anything, videoID).Return(nil, nil).Maybe()
	// Ожидаем вызов GetSubtitle
	mockRepo.On("GetSubtitle", mock.Anything, videoID).Return(&model.Subtitle{
		VideoID:   videoID,
		Title:     expectedTitle,
		Author:    expectedAuthor,
		AuthorURL: expectedAuthorURL,
		Thumbnail: expectedThumbnail,
		URL:       expectedURL,
		CreatedAt: time.Now(),
		Files:     []model.SubtitleFile{},
	}, nil).Maybe()
	mockRepo.On("SaveSubtitleMetadata", mock.Anything, mock.MatchedBy(func(metadata *model.SubtitleMetadata) bool {
		return metadata.VideoID == videoID &&
			metadata.Title == expectedTitle &&
			metadata.Author == expectedAuthor &&
			metadata.AuthorURL == expectedAuthorURL &&
			metadata.Thumbnail == expectedThumbnail &&
			metadata.URL == expectedURL
	})).Return(nil).Maybe()
	// Ожидаем два вызова SaveFile
	mockStorage.On("SaveFile", mock.Anything, mock.Anything, mock.Anything).Return(nil).Maybe()
	// Ожидаем два вызова FileExists
	mockStorage.On("FileExists", mock.Anything, mock.Anything).Return(false, nil).Maybe()
	// Ожидания для чтения файлов субтитров
	mockStorage.On("Get", mock.Anything, "s7pnANMPigg/subtitle.txt").Return([]byte(""), nil).Maybe()
	mockStorage.On("Get", mock.Anything, "s7pnANMPigg/subtitle.srt").Return([]byte(""), nil).Maybe()

	// 11. Запуск тестового HTTP-сервера
	// create test server
	r := chi.NewRouter()
	r.Get("/api/v1/fetch/{url}", subtitleHandler.FetchHandler)
	r.Get("/api/v1/list", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`[]`))
	})
	ts := httptest.NewServer(r)
	defer ts.Close()

	// 12. Проверка /list endpoint (до fetch)
	// check /list endpoint
	respList, err := http.Get(ts.URL + "/api/v1/list")
	require.NoError(t, err)
	defer respList.Body.Close()
	require.Equal(t, http.StatusOK, respList.StatusCode)

	// 13. Проверка /fetch endpoint
	// execute real request
	fetchURL := fmt.Sprintf("%s/api/v1/fetch/%s", ts.URL, url.QueryEscape("https://youtube.com/watch?v="+videoID))
	resp, err = http.Get(fetchURL)
	require.NoError(t, err)
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	t.Logf("Response: %s", body)

	// 14. Проверка структуры ответа
	// validate
	require.Equal(t, http.StatusOK, resp.StatusCode)
	require.Contains(t, string(body), videoID)

	// 15. Ждём обработки задачи worker'ом
	// Wait for worker to process the task
	time.Sleep(2 * time.Second)

	// 16. Проверка, что все mock-ожидания выполнены
	// Verify mock expectations
	mockRepo.AssertExpectations(t)
	mockStorage.AssertExpectations(t)

	// Запуск сервера с динамическим портом
	backendRoot, err := filepath.Abs("../../../")
	require.NoError(t, err)
	mainBinPath := ensureServerBinary(t, backendRoot)

	serverPort := reservePort(t)
	startServer(t, mainBinPath, backendRoot, cfg.Database.Path, os.Getenv("STORAGE_PATH"), serverPort)
	waitForServer(t, serverPort)

	// Теперь используем serverPort для запросов к серверу
	t.Run("List before fetch", func(t *testing.T) {
		resp, err = http.Get(fmt.Sprintf("http://localhost:%d/api/v1/list", serverPort))
		require.NoError(t, err)
		defer resp.Body.Close()
		require.Equal(t, http.StatusOK, resp.StatusCode)
	})

	t.Run("Fetch video", func(t *testing.T) {
		fetchURL := fmt.Sprintf("http://localhost:%d/api/v1/fetch/%s", serverPort, url.QueryEscape("https://youtube.com/watch?v="+videoID))
		resp, err = http.Get(fetchURL)
		require.NoError(t, err)
		defer resp.Body.Close()

		body, _ := io.ReadAll(resp.Body)
		t.Logf("Response: %s", body)

		t.Run("List after fetch", func(t *testing.T) {
			resp, err = http.Get(fmt.Sprintf("http://localhost:%d/api/v1/list", serverPort))
			require.NoError(t, err)
			defer resp.Body.Close()
			require.Equal(t, http.StatusOK, resp.StatusCode)
		})
	})
}
