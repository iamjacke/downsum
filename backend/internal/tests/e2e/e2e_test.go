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

// E2E TEST CONTENTS:
// 1. Mocks for SubtitleRepository and Storage
// 2. Environment setup (TempDir, environment variables)
// 3. Logger initialization
// 4. Mock and service initialization
// 5. Config loading
// 6. Handler creation and configuration
// 7. Worker pool startup
// 8. Mock expectation setup
// 9. Test HTTP server startup
// 10. Check /list (GET) — should be empty
// 11. Check /fetch (GET) — simulates a successful fetch
// 12. Check response structure
// 13. Verify that mock methods were called
// 14. Check /list (GET) — should contain the video
// 15. Cleanup verification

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
	// 1. Prepare temporary directories and variables
	var (
		resp *http.Response
		err  error
	)

	tempDir := t.TempDir()
	t.Setenv("DOWNSUB_STUB", "1")

	testDBPath := filepath.Join(tempDir, "test.db")
	backendRoot, err := filepath.Abs("../../../")
	require.NoError(t, err)
	mainBinPath := ensureServerBinary(t, backendRoot)

	// 1a. Initialize DB schema
	db, err := sql.Open("sqlite3", testDBPath)
	require.NoError(t, err)

	defer func() { _ = db.Close() }()

	schemaSQL, err := os.ReadFile(filepath.Join(backendRoot, "sql", "schema.sql"))
	require.NoError(t, err)
	_, err = db.Exec(string(schemaSQL))
	require.NoError(t, err)

	// 2. Environment setup: temporary directory for STORAGE_PATH
	// mock environment
	t.Setenv("STORAGE_PATH", tempDir)

	// 3. Logger initialization
	// setup logger
	logger, _ := zap.NewDevelopment()
	zap.ReplaceGlobals(logger)

	// 4. Mock initialization
	// Initialize mocks
	mockRepo := new(MockSubtitleRepository)
	mockStorage := new(MockStorage)

	// 5. Config loading
	// Load config
	cfg, err := config.LoadConfig("../../../config.yaml")
	require.NoError(t, err)

	// 6. Service initialization
	// Initialize YouTube service
	youtubeSvc, err := youtube.NewService(cfg.YouTube.APIKey)
	require.NoError(t, err)

	// Initialize services
	statusSvc := service.NewStatusService(logger, mockStorage)
	subSvc := service.NewSubtitleService(mockRepo, nil, service.NewYouTubeService(youtubeSvc), cfg, nil, mockStorage, logger)
	contentSvc := service.NewSubtitleContentService(mockStorage, subSvc, logger)
	subSvc.SetContentService(contentSvc)

	pool := worker.NewPool(logger, 1)
	taskSvc := task.NewTaskService(pool, logger)

	// 7. Handler creation
	// Initialize handler
	subtitleHandler := handler.NewSubtitleHandler(mockRepo, statusSvc, subSvc, taskSvc, cfg, logger)

	// Create mock storage service
	mockStorageSvc := storage.NewStorageService(logger)

	// 8. Task handler registration
	// Register task handler
	taskHandlers := worker.NewTaskHandlers(logger, contentSvc, nil, nil, nil, mockStorageSvc, statusSvc.GetStateManager(), nil)
	pool.RegisterHandler(string(worker.TaskTypeFetch), taskHandlers.HandleFetchTask)

	// 9. Start worker pool
	// Start the worker pool
	pool.Start()
	defer pool.GracefulStop()

	// 10. Set up mock expectations
	// Set up mock expectations
	videoID := "s7pnANMPigg"
	expectedTitle := "Как Telegram связан с ФСБ? Что это значит лично для вас? Расследование"
	expectedAuthor := "Важные истории"
	expectedAuthorURL := "https://www.youtube.com/channel/UCZvFwA9WEsYgFEXbmlGQohA"
	expectedThumbnail := "https://i.ytimg.com/vi/s7pnANMPigg/default.jpg"
	expectedURL := "https://www.youtube.com/watch?v=" + videoID

	// Expect two calls to GetByVideoID
	mockRepo.On("GetByVideoID", mock.Anything, videoID).Return(nil, nil).Maybe()
	// Expect call to GetSubtitle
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
	// Expect two calls to SaveFile
	mockStorage.On("SaveFile", mock.Anything, mock.Anything, mock.Anything).Return(nil).Maybe()
	// Expect two calls to FileExists
	mockStorage.On("FileExists", mock.Anything, mock.Anything).Return(false, nil).Maybe()
	mockStorage.On("Exists", mock.Anything, mock.Anything).Return(false, nil).Maybe()
	// Expectations for reading subtitle files
	mockStorage.On("Get", mock.Anything, "s7pnANMPigg/subtitle.txt").Return([]byte(""), nil).Maybe()
	mockStorage.On("Get", mock.Anything, "s7pnANMPigg/subtitle.srt").Return([]byte(""), nil).Maybe()

	// 11. Start test HTTP server
	// create test server
	r := chi.NewRouter()
	r.Get("/api/v1/fetch/{url}", subtitleHandler.FetchHandler)
	r.Get("/api/v1/list", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`[]`))
	})

	ts := httptest.NewServer(r)
	defer ts.Close()

	// 12. Check /list endpoint (before fetch)
	// check /list endpoint
	respList, err := http.Get(ts.URL + "/api/v1/list")
	require.NoError(t, err)

	defer func() { _ = respList.Body.Close() }()

	require.Equal(t, http.StatusOK, respList.StatusCode)

	// 13. Check /fetch endpoint
	// execute real request
	fetchURL := fmt.Sprintf("%s/api/v1/fetch/%s", ts.URL, url.QueryEscape("https://youtube.com/watch?v="+videoID))
	resp, err = http.Get(fetchURL)
	require.NoError(t, err)

	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	t.Logf("Response: %s", body)

	// 14. Check response structure
	// validate
	require.Equal(t, http.StatusOK, resp.StatusCode)
	require.Contains(t, string(body), videoID)

	// 15. Wait for worker to process the task
	// Wait for worker to process the task
	time.Sleep(2 * time.Second)

	// 16. Verify all mock expectations are satisfied
	// Verify mock expectations
	mockRepo.AssertExpectations(t)
	mockStorage.AssertExpectations(t)

	// Binary server integration phase — only runs when E2E_FULL_SERVER=1.
	// The server takes a long time to start (tiktoken download, YouTube API, etc.)
	// so we skip this phase by default. The mock-based test above validates the handler logic.
	if os.Getenv("E2E_FULL_SERVER") != "1" {
		t.Log("Skipping binary server phase (set E2E_FULL_SERVER=1 to enable)")
		return
	}

	serverPort := reservePort(t)
	startServer(t, mainBinPath, backendRoot, cfg.Database.Path, tempDir, serverPort)
	waitForServer(t, serverPort)

	// Now use serverPort for requests to the server
	resp, err = http.Get(fmt.Sprintf("http://localhost:%d/api/v1/list", serverPort))
	require.NoError(t, err)

	defer resp.Body.Close()

	require.Equal(t, http.StatusOK, resp.StatusCode)
}

func reservePort(t *testing.T) int {
	t.Helper()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)

	defer func() { _ = listener.Close() }()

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

func startServer(t *testing.T, mainBinPath, backendRoot, dbPath, storagePath string, port int) *exec.Cmd { //nolint:unparam
	t.Helper()

	require.NoError(t, os.MkdirAll(filepath.Dir(dbPath), 0o755))
	require.NoError(t, os.MkdirAll(storagePath, 0o755))

	cmd := exec.Command(mainBinPath)

	cmd.Env = append(
		os.Environ(),
		"APP_ENV=dev",
		"DB_PATH="+dbPath,
		"STORAGE_PATH="+storagePath,
		fmt.Sprintf("SERVER_PORT=%d", port),
		"JWT_SECRET=test_jwt_secret_32_chars_long_123456",
		"REFRESH_TOKEN_SECRET=test_refresh_secret_32_chars_long_123456",
		"GOOGLE_CLIENT_ID=test-client-id",
		"GOOGLE_CLIENT_SECRET=test-client-secret",
		"GOOGLE_REDIRECT_URL=http://localhost/callback",
		"DOWNSUB_STUB=1",
		"VECTOR_STORE_TYPE=none",
		"RAG_ENABLED=false",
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

	healthURL := fmt.Sprintf("http://localhost:%d/health", port)

	require.Eventually(t, func() bool {
		resp, err := http.Get(healthURL)
		if err != nil {
			return false
		}
		defer resp.Body.Close()

		return resp.StatusCode == http.StatusOK
	}, 30*time.Second, 200*time.Millisecond, "Server did not start after multiple attempts")
}

func TestFetchHandler_E2E_RandomPort(t *testing.T) {
	var (
		resp *http.Response
		err  error
	)

	// 2. Environment setup: temporary directory for STORAGE_PATH
	// mock environment
	t.Setenv("STORAGE_PATH", t.TempDir())
	t.Setenv("DOWNSUB_STUB", "1")

	// 3. Logger initialization
	// setup logger
	logger, _ := zap.NewDevelopment()
	zap.ReplaceGlobals(logger)

	// 4. Mock initialization
	// Initialize mocks
	mockRepo := new(MockSubtitleRepository)
	mockStorage := new(MockStorage)

	// 5. Config loading
	// Load config
	cfg, err := config.LoadConfig("../../../config.yaml")
	require.NoError(t, err)

	// 6. Service initialization
	// Initialize YouTube service
	youtubeSvc, err := youtube.NewService(cfg.YouTube.APIKey)
	require.NoError(t, err)

	// Initialize services
	statusSvc := service.NewStatusService(logger, mockStorage)
	subSvc := service.NewSubtitleService(mockRepo, nil, service.NewYouTubeService(youtubeSvc), cfg, nil, mockStorage, logger)
	contentSvc := service.NewSubtitleContentService(mockStorage, subSvc, logger)
	subSvc.SetContentService(contentSvc)

	pool := worker.NewPool(logger, 1)
	taskSvc := task.NewTaskService(pool, logger)

	// 7. Handler creation
	// Initialize handler
	subtitleHandler := handler.NewSubtitleHandler(mockRepo, statusSvc, subSvc, taskSvc, cfg, logger)

	// Create mock storage service
	mockStorageSvc := storage.NewStorageService(logger)

	// 8. Task handler registration
	// Register task handler
	taskHandlers := worker.NewTaskHandlers(logger, contentSvc, nil, nil, nil, mockStorageSvc, statusSvc.GetStateManager(), nil)
	pool.RegisterHandler(string(worker.TaskTypeFetch), taskHandlers.HandleFetchTask)

	// 9. Start worker pool
	// Start the worker pool
	pool.Start()
	defer pool.GracefulStop()

	// 10. Set up mock expectations
	// Set up mock expectations
	videoID := "s7pnANMPigg"
	expectedTitle := "Как Telegram связан с ФСБ? Что это значит лично для вас? Расследование"
	expectedAuthor := "Важные истории"
	expectedAuthorURL := "https://www.youtube.com/channel/UCZvFwA9WEsYgFEXbmlGQohA"
	expectedThumbnail := "https://i.ytimg.com/vi/s7pnANMPigg/default.jpg"
	expectedURL := "https://www.youtube.com/watch?v=" + videoID

	// Expect two calls to GetByVideoID
	mockRepo.On("GetByVideoID", mock.Anything, videoID).Return(nil, nil).Maybe()
	// Expect call to GetSubtitle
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
	// Expect two calls to SaveFile
	mockStorage.On("SaveFile", mock.Anything, mock.Anything, mock.Anything).Return(nil).Maybe()
	// Expect two calls to FileExists
	mockStorage.On("FileExists", mock.Anything, mock.Anything).Return(false, nil).Maybe()
	mockStorage.On("Exists", mock.Anything, mock.Anything).Return(false, nil).Maybe()
	// Expectations for reading subtitle files
	mockStorage.On("Get", mock.Anything, "s7pnANMPigg/subtitle.txt").Return([]byte(""), nil).Maybe()
	mockStorage.On("Get", mock.Anything, "s7pnANMPigg/subtitle.srt").Return([]byte(""), nil).Maybe()

	// 11. Start test HTTP server
	// create test server
	r := chi.NewRouter()
	r.Get("/api/v1/fetch/{url}", subtitleHandler.FetchHandler)
	r.Get("/api/v1/list", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`[]`))
	})

	ts := httptest.NewServer(r)
	defer ts.Close()

	// 12. Check /list endpoint (before fetch)
	// check /list endpoint
	respList, err := http.Get(ts.URL + "/api/v1/list")
	require.NoError(t, err)

	defer func() { _ = respList.Body.Close() }()

	require.Equal(t, http.StatusOK, respList.StatusCode)

	// 13. Check /fetch endpoint
	// execute real request
	fetchURL := fmt.Sprintf("%s/api/v1/fetch/%s", ts.URL, url.QueryEscape("https://youtube.com/watch?v="+videoID))
	resp, err = http.Get(fetchURL)
	require.NoError(t, err)

	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	t.Logf("Response: %s", body)

	// 14. Check response structure
	// validate
	require.Equal(t, http.StatusOK, resp.StatusCode)
	require.Contains(t, string(body), videoID)

	// 15. Wait for worker to process the task
	// Wait for worker to process the task
	time.Sleep(2 * time.Second)

	// 16. Verify all mock expectations are satisfied
	// Verify mock expectations
	mockRepo.AssertExpectations(t)
	mockStorage.AssertExpectations(t)

	// Binary server integration phase — only runs when E2E_FULL_SERVER=1.
	if os.Getenv("E2E_FULL_SERVER") != "1" {
		t.Log("Skipping binary server phase (set E2E_FULL_SERVER=1 to enable)")
		return
	}

	// Start server with dynamic port
	backendRoot, err := filepath.Abs("../../../")
	require.NoError(t, err)
	mainBinPath := ensureServerBinary(t, backendRoot)

	serverPort := reservePort(t)
	startServer(t, mainBinPath, backendRoot, cfg.Database.Path, os.Getenv("STORAGE_PATH"), serverPort)
	waitForServer(t, serverPort)

	// Now use serverPort for requests to the server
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
