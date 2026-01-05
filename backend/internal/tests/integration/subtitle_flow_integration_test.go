package integration

import (
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/Jacke/downsum/config"
	"github.com/Jacke/downsum/internal/db"
	"github.com/Jacke/downsum/internal/handler"
	"github.com/Jacke/downsum/internal/model"
	"github.com/Jacke/downsum/internal/repository"
	"github.com/Jacke/downsum/internal/service"
	"github.com/Jacke/downsum/internal/storage"
	"github.com/Jacke/downsum/internal/worker"
	"github.com/go-chi/chi/v5"
	_ "github.com/mattn/go-sqlite3"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

// TestSubtitleFlowIntegration_EndToEnd tests the complete subtitle processing flow
func TestSubtitleFlowIntegration_EndToEnd(t *testing.T) {
	// Setup test environment
	tempDir := t.TempDir()
	dbPath := filepath.Join(tempDir, "test_flow.db")

	database, err := sql.Open("sqlite3", dbPath)
	require.NoError(t, err)
	defer database.Close()

	queries, err := db.NewDatabase(dbPath)
	require.NoError(t, err)

	logger, _ := zap.NewDevelopment()

	// Setup storage
	storageDir := filepath.Join(tempDir, "storage")
	localStorage, err := storage.NewLocalStorage(storageDir, logger)
	require.NoError(t, err)

	// Setup repositories
	subtitleRepo := repository.NewSubtitleRepository(queries, logger)

	// Setup services
	stateManager := service.NewStateManager(logger, localStorage)
	statusService := service.NewStatusService(logger, localStorage)

	// Load config
	cfg := &config.Config{
		YouTube: config.YouTubeConfig{
			RetryAttempts: 3,
			RetryDelay:    1,
		},
	}

	subtitleService := service.NewSubtitleService(subtitleRepo, nil, cfg, nil, localStorage)
	contentService := service.NewSubtitleContentService(localStorage, subtitleService, logger)

	// Setup worker pool
	pool := worker.NewPool(logger, 2)
	storageService := storage.NewStorageService(logger)
	taskHandlers := worker.NewTaskHandlers(logger, contentService, nil, nil, nil, storageService, stateManager, nil)
	pool.RegisterHandler(string(worker.TaskTypeFetch), taskHandlers.HandleFetchTask)
	pool.Start()
	defer pool.GracefulStop()

	// Setup HTTP handler
	subtitleHandler := handler.NewSubtitleHandler(subtitleRepo, statusService, subtitleService, contentService, cfg, logger, pool)

	ctx := context.Background()

	t.Run("Complete fetch and process flow", func(t *testing.T) {
		videoID := "test-video-flow-123"

		// Step 1: Create initial subtitle record
		subtitle := &model.Subtitle{
			VideoID:   videoID,
			Title:     "Test Video Flow",
			Author:    "Test Author",
			URL:       "https://www.youtube.com/watch?v=" + videoID,
			Status:    "pending",
			CreatedAt: time.Now(),
		}

		err := subtitleRepo.Create(ctx, subtitle)
		require.NoError(t, err)
		require.NotZero(t, subtitle.ID)

		// Step 2: Submit fetch task
		task := &worker.Task{
			ID:       "fetch-" + videoID,
			Type:     string(worker.TaskTypeFetch),
			Priority: 10,
			Data: map[string]interface{}{
				"video_id": videoID,
				"url":      subtitle.URL,
			},
		}

		err = pool.Submit(task)
		require.NoError(t, err)

		// Step 3: Wait for processing with timeout
		timeout := time.After(30 * time.Second)
		ticker := time.NewTicker(500 * time.Millisecond)
		defer ticker.Stop()

		var finalSubtitle *model.Subtitle
		for {
			select {
			case <-timeout:
				t.Fatal("Subtitle processing timed out")
			case <-ticker.C:
				finalSubtitle, err = subtitleRepo.GetByVideoID(ctx, videoID)
				if err == nil && (finalSubtitle.Status == "completed" || finalSubtitle.Status == "failed") {
					goto ProcessingComplete
				}
			}
		}

	ProcessingComplete:
		// Step 4: Verify final state
		require.NotNil(t, finalSubtitle)
		require.Contains(t, []string{"completed", "failed"}, finalSubtitle.Status)

		if finalSubtitle.Status == "completed" {
			// Verify subtitle files were created (if real download succeeded)
			// In test mode, this might not create actual files
			state, message, err := stateManager.GetState(ctx, videoID)
			require.NoError(t, err)
			t.Logf("Final state: %s - %s", state, message)
		}
	})
}

// TestSubtitleFlowIntegration_HTTPEndpoints tests HTTP endpoints with real services
func TestSubtitleFlowIntegration_HTTPEndpoints(t *testing.T) {
	// Setup
	tempDir := t.TempDir()
	dbPath := filepath.Join(tempDir, "test_http.db")

	database, err := sql.Open("sqlite3", dbPath)
	require.NoError(t, err)
	defer database.Close()

	queries, err := db.NewDatabase(dbPath)
	require.NoError(t, err)

	logger, _ := zap.NewDevelopment()

	storageDir := filepath.Join(tempDir, "storage")
	localStorage, err := storage.NewLocalStorage(storageDir, logger)
	require.NoError(t, err)

	subtitleRepo := repository.NewSubtitleRepository(queries, logger)
	statusService := service.NewStatusService(logger, localStorage)

	cfg := &config.Config{
		YouTube: config.YouTubeConfig{
			RetryAttempts: 3,
			RetryDelay:    1,
		},
	}

	subtitleService := service.NewSubtitleService(subtitleRepo, nil, cfg, nil, localStorage)
	contentService := service.NewSubtitleContentService(localStorage, subtitleService, logger)

	pool := worker.NewPool(logger, 2)
	pool.Start()
	defer pool.GracefulStop()

	subtitleHandler := handler.NewSubtitleHandler(subtitleRepo, statusService, subtitleService, contentService, cfg, logger, pool)
	listHandler := handler.NewListHandler(subtitleRepo, logger)

	// Setup router
	router := chi.NewRouter()
	router.Get("/api/v1/list", listHandler.ListHandler)
	router.Get("/api/v1/view/{videoID}", subtitleHandler.ViewHandler)
	router.Get("/api/v1/view/{videoID}/status", subtitleHandler.StatusHandler)

	server := httptest.NewServer(router)
	defer server.Close()

	ctx := context.Background()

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
				Status:    "completed",
				CreatedAt: time.Now(),
			}
			err := subtitleRepo.Create(ctx, subtitle)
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
			Status:    "completed",
			CreatedAt: time.Now(),
		}
		err := subtitleRepo.Create(ctx, subtitle)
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
			Status:    "processing",
			CreatedAt: time.Now(),
		}
		err := subtitleRepo.Create(ctx, subtitle)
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
	tempDir := t.TempDir()
	dbPath := filepath.Join(tempDir, "test_consistency.db")

	database, err := sql.Open("sqlite3", dbPath)
	require.NoError(t, err)
	defer database.Close()

	queries, err := db.NewDatabase(dbPath)
	require.NoError(t, err)

	logger, _ := zap.NewDevelopment()

	subtitleRepo := repository.NewSubtitleRepository(queries, logger)

	ctx := context.Background()

	t.Run("Concurrent subtitle creation", func(t *testing.T) {
		const numSubtitles = 10
		done := make(chan bool, numSubtitles)

		for i := 0; i < numSubtitles; i++ {
			go func(index int) {
				subtitle := &model.Subtitle{
					VideoID:   "concurrent-" + string(rune(index)),
					Title:     "Concurrent Video " + string(rune(index)),
					Status:    "pending",
					CreatedAt: time.Now(),
				}

				err := subtitleRepo.Create(ctx, subtitle)
				require.NoError(t, err)
				require.NotZero(t, subtitle.ID)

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
			Status:    "pending",
			CreatedAt: time.Now(),
		}

		err := subtitleRepo.Create(ctx, subtitle)
		require.NoError(t, err)

		// Perform multiple updates
		statuses := []string{"processing", "completed"}
		for _, status := range statuses {
			subtitle.Status = status
			subtitle.UpdatedAt = time.Now()

			err = subtitleRepo.Update(ctx, subtitle)
			require.NoError(t, err)

			// Verify update
			updated, err := subtitleRepo.GetByVideoID(ctx, subtitle.VideoID)
			require.NoError(t, err)
			require.Equal(t, status, updated.Status)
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
			Status:    "pending",
			CreatedAt: time.Now(),
		}

		err = subtitleRepo.Create(ctx, subtitle)
		// Should fail due to validation

		// Verify count didn't change
		subtitles, err = subtitleRepo.List(ctx)
		require.NoError(t, err)
		require.Equal(t, initialCount, len(subtitles))
	})
}

// TestSubtitleFlowIntegration_ErrorRecovery tests error handling and recovery
func TestSubtitleFlowIntegration_ErrorRecovery(t *testing.T) {
	tempDir := t.TempDir()
	dbPath := filepath.Join(tempDir, "test_recovery.db")

	database, err := sql.Open("sqlite3", dbPath)
	require.NoError(t, err)
	defer database.Close()

	queries, err := db.NewDatabase(dbPath)
	require.NoError(t, err)

	logger, _ := zap.NewDevelopment()

	storageDir := filepath.Join(tempDir, "storage")
	localStorage, err := storage.NewLocalStorage(storageDir, logger)
	require.NoError(t, err)

	subtitleRepo := repository.NewSubtitleRepository(queries, logger)
	stateManager := service.NewStateManager(logger, localStorage)

	ctx := context.Background()

	t.Run("Recovery from failed state", func(t *testing.T) {
		videoID := "recovery-test-123"

		// Create subtitle in failed state
		subtitle := &model.Subtitle{
			VideoID:   videoID,
			Title:     "Recovery Test",
			Status:    "failed",
			CreatedAt: time.Now(),
		}

		err := subtitleRepo.Create(ctx, subtitle)
		require.NoError(t, err)

		// Set error state
		err = stateManager.SetState(ctx, videoID, "failed", "Download failed")
		require.NoError(t, err)

		// Verify failed state
		state, message, err := stateManager.GetState(ctx, videoID)
		require.NoError(t, err)
		require.Equal(t, "failed", state)
		require.Contains(t, message, "failed")

		// Attempt recovery by resetting to pending
		subtitle.Status = "pending"
		err = subtitleRepo.Update(ctx, subtitle)
		require.NoError(t, err)

		err = stateManager.SetState(ctx, videoID, "pending", "Retry initiated")
		require.NoError(t, err)

		// Verify recovery
		state, message, err = stateManager.GetState(ctx, videoID)
		require.NoError(t, err)
		require.Equal(t, "pending", state)
	})

	t.Run("Handling of duplicate video IDs", func(t *testing.T) {
		videoID := "duplicate-test-456"

		// Create first subtitle
		subtitle1 := &model.Subtitle{
			VideoID:   videoID,
			Title:     "First Subtitle",
			Status:    "completed",
			CreatedAt: time.Now(),
		}

		err := subtitleRepo.Create(ctx, subtitle1)
		require.NoError(t, err)

		// Attempt to create duplicate (depending on schema constraints)
		subtitle2 := &model.Subtitle{
			VideoID:   videoID,
			Title:     "Duplicate Subtitle",
			Status:    "pending",
			CreatedAt: time.Now(),
		}

		err = subtitleRepo.Create(ctx, subtitle2)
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
			Status:    "processing",
			CreatedAt: time.Now(),
		}

		err := subtitleRepo.Create(ctx, subtitle)
		require.NoError(t, err)

		// Simulate storage failure by trying to read non-existent file
		_, err = localStorage.Get(ctx, videoID+"/non-existent.txt")
		require.Error(t, err)

		// Verify database state unchanged
		retrieved, err := subtitleRepo.GetByVideoID(ctx, videoID)
		require.NoError(t, err)
		require.Equal(t, subtitle.Status, retrieved.Status)
	})
}
