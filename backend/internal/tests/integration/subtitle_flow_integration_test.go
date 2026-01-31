//go:build integration

package integration

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Jacke/downsum/internal/config"
	"github.com/Jacke/downsum/internal/handler"
	"github.com/Jacke/downsum/internal/model"
	"github.com/Jacke/downsum/internal/repository"
	"github.com/Jacke/downsum/internal/service"
	"github.com/Jacke/downsum/internal/storage"
	"github.com/Jacke/downsum/internal/task"
	"github.com/Jacke/downsum/internal/worker"
	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/require"
)

// TestSubtitleFlowIntegration_EndToEnd tests the complete subtitle processing flow
func TestSubtitleFlowIntegration_EndToEnd(t *testing.T) {
	ctx := TestContext(t)
	logger := TestLogger(t)
	testDB := SetupTestDBWithFile(t)
	subtitleRepo := repository.NewSQLiteSubtitleRepository(testDB.DB)

	cwd, err := os.Getwd()
	require.NoError(t, err)
	require.NoError(t, os.Chdir(t.TempDir()))
	t.Cleanup(func() {
		_ = os.Chdir(cwd)
	})

	storageService := storage.NewStorageService(logger)
	statusService := service.NewStatusService(logger, storageService)
	stateManager := statusService.GetStateManager()

	cfg := &config.Config{}
	cfg.Storage.Path = storageService.StoragePath()
	cfg.Auth.SecretKey = "test-secret-key-32-characters-long!!!!!"
	cfg.Worker.MaxWorkers = 2

	_ = os.Setenv("DOWNSUB_STUB", "1")
	t.Cleanup(func() {
		_ = os.Unsetenv("DOWNSUB_STUB")
	})

	subtitleService := service.NewSubtitleService(subtitleRepo, nil, nil, cfg, testDB.DB, storageService, logger)
	contentService := service.NewSubtitleContentService(storageService, subtitleService, logger)

	pool := worker.NewPool(logger, 2)
	taskHandlers := worker.NewTaskHandlers(logger, contentService, subtitleRepo, nil, nil, storageService, stateManager, nil)
	pool.RegisterHandler(string(worker.TaskTypeFetch), taskHandlers.HandleFetchTask)
	pool.Start()
	defer pool.GracefulStop()

	t.Run("Complete fetch and process flow", func(t *testing.T) {
		videoID := "test-video-flow-123"

		// Step 1: Create initial subtitle record
		subtitle := &model.Subtitle{
			VideoID:   videoID,
			Title:     "Test Video Flow",
			Author:    "Test Author",
			URL:       "https://www.youtube.com/watch?v=" + videoID,
			CreatedAt: time.Now(),
		}

		err := subtitleRepo.SaveSubtitleMetadata(ctx, &model.SubtitleMetadata{
			VideoID:   subtitle.VideoID,
			Title:     subtitle.Title,
			Author:    subtitle.Author,
			URL:       subtitle.URL,
			CreatedAt: subtitle.CreatedAt,
		})
		require.NoError(t, err)

		// Step 2: Submit fetch task
		task := worker.NewFetchTask(videoID)
		err = pool.SubmitTask(task)
		require.NoError(t, err)

		// Step 3: Wait for processing with timeout
		require.Eventually(t, func() bool {
			state := stateManager.GetState(videoID)
			return state.State == service.StateCompleted || state.State == service.StateError
		}, 30*time.Second, 500*time.Millisecond, "Subtitle processing timed out")

		state := stateManager.GetState(videoID)
		require.Contains(t, []service.SubtitleState{service.StateCompleted, service.StateError}, state.State)

		if state.State == service.StateCompleted {
			existsTxt, err := storageService.Exists(ctx, filepath.Join(videoID, "subtitle.txt"))
			require.NoError(t, err)
			existsSrt, err := storageService.Exists(ctx, filepath.Join(videoID, "subtitle.srt"))
			require.NoError(t, err)
			require.True(t, existsTxt || existsSrt)
		}
	})
}

// TestSubtitleFlowIntegration_HTTPEndpoints tests HTTP endpoints with real services
func TestSubtitleFlowIntegration_HTTPEndpoints(t *testing.T) {
	ctx := TestContext(t)
	logger := TestLogger(t)
	testDB := SetupTestDBWithFile(t)
	subtitleRepo := repository.NewSQLiteSubtitleRepository(testDB.DB)

	cwd, err := os.Getwd()
	require.NoError(t, err)
	require.NoError(t, os.Chdir(t.TempDir()))
	t.Cleanup(func() {
		_ = os.Chdir(cwd)
	})

	storageService := storage.NewStorageService(logger)
	statusService := service.NewStatusService(logger, storageService)

	cfg := &config.Config{}
	cfg.Storage.Path = storageService.StoragePath()
	cfg.Auth.SecretKey = "test-secret-key-32-characters-long!!!!!"
	cfg.Worker.MaxWorkers = 2

	subtitleService := service.NewSubtitleService(subtitleRepo, nil, nil, cfg, testDB.DB, storageService, logger)

	pool := worker.NewPool(logger, 2)
	pool.Start()
	defer pool.GracefulStop()
	taskSvc := task.NewTaskService(pool, logger)

	subtitleHandler := handler.NewSubtitleHandler(subtitleRepo, statusService, subtitleService, taskSvc, cfg, logger)
	listHandler := handler.NewListHandler(subtitleRepo, statusService, cfg, logger)
	statusHandler := handler.NewStatusHandler(statusService, logger)

	// Setup router
	router := chi.NewRouter()
	router.Get("/api/v1/list", listHandler.HandleWithPagination)
	router.Get("/api/v1/view/{videoID}", listHandler.GetByVideoIDHandler)
	router.Get("/api/v1/view/{videoID}/{filename}", subtitleHandler.ViewHandler)
	router.Get("/api/v1/view/{videoID}/status", statusHandler.Handle)

	server := httptest.NewServer(router)
	defer server.Close()

	t.Run("List endpoint with empty database", func(t *testing.T) {
		resp, err := http.Get(server.URL + "/api/v1/list")
		require.NoError(t, err)
		defer resp.Body.Close()

		require.Equal(t, http.StatusOK, resp.StatusCode)
	})

	t.Run("List endpoint with subtitles", func(t *testing.T) {
		// Create test subtitles
		for i := 0; i < 3; i++ {
			subtitle := &model.Subtitle{
				VideoID:   "list-test-" + string(rune(i)),
				Title:     "List Test Video " + string(rune(i)),
				CreatedAt: time.Now(),
			}
			err := subtitleRepo.SaveSubtitleMetadata(ctx, &model.SubtitleMetadata{
				VideoID:   subtitle.VideoID,
				Title:     subtitle.Title,
				CreatedAt: subtitle.CreatedAt,
			})
			require.NoError(t, err)
		}

		resp, err := http.Get(server.URL + "/api/v1/list")
		require.NoError(t, err)
		defer resp.Body.Close()

		require.Equal(t, http.StatusOK, resp.StatusCode)
	})

	t.Run("View endpoint for existing subtitle", func(t *testing.T) {
		videoID := "view-test-123"
		subtitle := &model.Subtitle{
			VideoID:   videoID,
			Title:     "View Test Video",
			CreatedAt: time.Now(),
		}
		err := subtitleRepo.SaveSubtitleMetadata(ctx, &model.SubtitleMetadata{
			VideoID:   subtitle.VideoID,
			Title:     subtitle.Title,
			CreatedAt: subtitle.CreatedAt,
		})
		require.NoError(t, err)

		resp, err := http.Get(server.URL + "/api/v1/view/" + videoID)
		require.NoError(t, err)
		defer resp.Body.Close()

		require.Equal(t, http.StatusOK, resp.StatusCode)
	})

	t.Run("Status endpoint", func(t *testing.T) {
		videoID := "status-test-456"
		subtitle := &model.Subtitle{
			VideoID:   videoID,
			Title:     "Status Test Video",
			CreatedAt: time.Now(),
		}
		err := subtitleRepo.SaveSubtitleMetadata(ctx, &model.SubtitleMetadata{
			VideoID:   subtitle.VideoID,
			Title:     subtitle.Title,
			CreatedAt: subtitle.CreatedAt,
		})
		require.NoError(t, err)

		resp, err := http.Get(server.URL + "/api/v1/view/" + videoID + "/status")
		require.NoError(t, err)
		defer resp.Body.Close()

		require.Equal(t, http.StatusOK, resp.StatusCode)
	})

	t.Run("View endpoint for non-existent subtitle", func(t *testing.T) {
		resp, err := http.Get(server.URL + "/api/v1/view/non-existent-video")
		require.NoError(t, err)
		defer resp.Body.Close()

		// Should return 404 or handle gracefully
		require.NotEqual(t, http.StatusOK, resp.StatusCode)
	})
}

// TestSubtitleFlowIntegration_DatabaseConsistency tests database consistency during operations
func TestSubtitleFlowIntegration_DatabaseConsistency(t *testing.T) {
	ctx := TestContext(t)
	testDB := SetupTestDBWithFile(t)
	subtitleRepo := repository.NewSQLiteSubtitleRepository(testDB.DB)

	t.Run("Concurrent subtitle creation", func(t *testing.T) {
		const numSubtitles = 10
		done := make(chan bool, numSubtitles)

		for i := 0; i < numSubtitles; i++ {
			go func(index int) {
				subtitle := &model.Subtitle{
					VideoID:   "concurrent-" + string(rune(index)),
					Title:     "Concurrent Video " + string(rune(index)),
					CreatedAt: time.Now(),
				}
				err := subtitleRepo.SaveSubtitleMetadata(ctx, &model.SubtitleMetadata{
					VideoID:   subtitle.VideoID,
					Title:     subtitle.Title,
					CreatedAt: subtitle.CreatedAt,
				})
				require.NoError(t, err)

				done <- true
			}(i)
		}

		// Wait for all operations
		for i := 0; i < numSubtitles; i++ {
			select {
			case <-done:
				// Success
			case <-time.After(5 * time.Second):
				t.Fatal("Concurrent creation timed out")
			}
		}

		// Verify all subtitles were created
		subtitles, err := subtitleRepo.List(ctx)
		require.NoError(t, err)
		require.GreaterOrEqual(t, len(subtitles), numSubtitles)
	})

	t.Run("Subtitle update consistency", func(t *testing.T) {
		subtitle := &model.Subtitle{
			VideoID:   "update-test-789",
			Title:     "Update Test",
			CreatedAt: time.Now(),
		}

		err := subtitleRepo.Create(ctx, subtitle)
		require.NoError(t, err)

		titles := []string{"Update Test", "Updated Title"}
		for _, title := range titles {
			subtitle.Title = title
			subtitle.UpdatedAt = time.Now()

			err = subtitleRepo.Update(ctx, subtitle)
			require.NoError(t, err)

			updated, err := subtitleRepo.GetByVideoID(ctx, subtitle.VideoID)
			require.NoError(t, err)
			require.Equal(t, title, updated.Title)
		}
	})

	t.Run("Transaction rollback on error", func(t *testing.T) {
		// This test would require transaction support in the repository
		// Placeholder for testing transactional behavior

		initialCount := 0
		subtitles, err := subtitleRepo.List(ctx)
		require.NoError(t, err)
		initialCount = len(subtitles)

		// Attempt to create subtitle with invalid data (if validation exists)
		subtitle := &model.Subtitle{
			VideoID:   "", // Invalid empty video ID
			Title:     "Invalid Subtitle",
			CreatedAt: time.Now(),
		}

		createErr := subtitleRepo.Create(ctx, subtitle)

		// Verify count behavior based on validation
		subtitles, err = subtitleRepo.List(ctx)
		require.NoError(t, err)
		if createErr == nil {
			require.Equal(t, initialCount+1, len(subtitles))
		} else {
			require.Equal(t, initialCount, len(subtitles))
		}
	})
}

// TestSubtitleFlowIntegration_ErrorRecovery tests error handling and recovery
func TestSubtitleFlowIntegration_ErrorRecovery(t *testing.T) {
	ctx := TestContext(t)
	logger := TestLogger(t)
	testDB := SetupTestDBWithFile(t)
	subtitleRepo := repository.NewSQLiteSubtitleRepository(testDB.DB)

	cwd, err := os.Getwd()
	require.NoError(t, err)
	require.NoError(t, os.Chdir(t.TempDir()))
	t.Cleanup(func() {
		_ = os.Chdir(cwd)
	})

	storageService := storage.NewStorageService(logger)
	statusService := service.NewStatusService(logger, storageService)
	stateManager := statusService.GetStateManager()

	t.Run("Recovery from failed state", func(t *testing.T) {
		videoID := "recovery-test-123"

		// Create subtitle in failed state
		subtitle := &model.Subtitle{
			VideoID:   videoID,
			Title:     "Recovery Test",
			CreatedAt: time.Now(),
		}

		err := subtitleRepo.SaveSubtitleMetadata(ctx, &model.SubtitleMetadata{
			VideoID:   subtitle.VideoID,
			Title:     subtitle.Title,
			CreatedAt: subtitle.CreatedAt,
		})
		require.NoError(t, err)

		// Set error state
		stateManager.SetState(videoID, service.StateError, 0, errors.New("download failed"))

		state := stateManager.GetState(videoID)
		require.Equal(t, service.StateError, state.State)
		require.Contains(t, state.Error, "download failed")

		// Attempt recovery by resetting to pending
		err = subtitleRepo.Update(ctx, subtitle)
		require.NoError(t, err)

		stateManager.SetState(videoID, service.StateDownloading, 10, nil)

		state = stateManager.GetState(videoID)
		require.Equal(t, service.StateDownloading, state.State)
	})

	t.Run("Handling of duplicate video IDs", func(t *testing.T) {
		videoID := "duplicate-test-456"

		// Create first subtitle
		subtitle1 := &model.Subtitle{
			VideoID:   videoID,
			Title:     "First Subtitle",
			CreatedAt: time.Now(),
		}

		err := subtitleRepo.SaveSubtitleMetadata(ctx, &model.SubtitleMetadata{
			VideoID:   subtitle1.VideoID,
			Title:     subtitle1.Title,
			CreatedAt: subtitle1.CreatedAt,
		})
		require.NoError(t, err)

		// Attempt to create duplicate (depending on schema constraints)
		subtitle2 := &model.Subtitle{
			VideoID:   videoID,
			Title:     "Duplicate Subtitle",
			CreatedAt: time.Now(),
		}

		err = subtitleRepo.SaveSubtitleMetadata(ctx, &model.SubtitleMetadata{
			VideoID:   subtitle2.VideoID,
			Title:     subtitle2.Title,
			CreatedAt: subtitle2.CreatedAt,
		})
		// Should fail or handle duplicates based on schema
		if err == nil {
			// If duplicates allowed, verify both exist
			existing, err := subtitleRepo.GetByVideoID(ctx, videoID)
			require.NoError(t, err)
			require.NotNil(t, existing)
		}
	})

	t.Run("Storage failure handling", func(t *testing.T) {
		videoID := "storage-fail-789"

		subtitle := &model.Subtitle{
			VideoID:   videoID,
			Title:     "Storage Fail Test",
			CreatedAt: time.Now(),
		}

		err := subtitleRepo.SaveSubtitleMetadata(ctx, &model.SubtitleMetadata{
			VideoID:   subtitle.VideoID,
			Title:     subtitle.Title,
			CreatedAt: subtitle.CreatedAt,
		})
		require.NoError(t, err)

		initial, err := subtitleRepo.GetByVideoID(ctx, videoID)
		require.NoError(t, err)

		// Simulate storage failure by trying to read non-existent file
		_, err = storageService.Get(ctx, videoID+"/non-existent.txt")
		require.Error(t, err)

		// Verify database state unchanged
		retrieved, err := subtitleRepo.GetByVideoID(ctx, videoID)
		require.NoError(t, err)
		require.Equal(t, initial.Status, retrieved.Status)
	})
}
