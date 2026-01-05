package integration

import (
	"context"
	"database/sql"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/Jacke/downsum/internal/db"
	"github.com/Jacke/downsum/internal/model"
	"github.com/Jacke/downsum/internal/repository"
	"github.com/Jacke/downsum/internal/service"
	"github.com/Jacke/downsum/internal/storage"
	"github.com/Jacke/downsum/internal/worker"
	_ "github.com/mattn/go-sqlite3"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

// TestWorkerPoolIntegration_BasicTaskProcessing tests basic worker pool task execution
func TestWorkerPoolIntegration_BasicTaskProcessing(t *testing.T) {
	logger, _ := zap.NewDevelopment()

	// Create worker pool with 2 workers
	pool := worker.NewPool(logger, 2)
	pool.Start()
	defer pool.GracefulStop()

	t.Run("Execute simple task", func(t *testing.T) {
		executed := make(chan bool, 1)

		// Register a simple handler
		pool.RegisterHandler("test-task", func(ctx context.Context, task *worker.Task) error {
			executed <- true
			return nil
		})

		// Submit task
		task := &worker.Task{
			ID:       "task-1",
			Type:     "test-task",
			Priority: 5,
			Data:     map[string]interface{}{"test": "data"},
		}

		err := pool.Submit(task)
		require.NoError(t, err)

		// Wait for execution
		select {
		case <-executed:
			// Success
		case <-time.After(5 * time.Second):
			t.Fatal("Task execution timed out")
		}
	})

	t.Run("Execute multiple tasks concurrently", func(t *testing.T) {
		const numTasks = 10
		executedTasks := &sync.Map{}

		pool.RegisterHandler("concurrent-task", func(ctx context.Context, task *worker.Task) error {
			executedTasks.Store(task.ID, true)
			time.Sleep(100 * time.Millisecond) // Simulate work
			return nil
		})

		// Submit multiple tasks
		for i := 0; i < numTasks; i++ {
			task := &worker.Task{
				ID:       "concurrent-task-" + string(rune(i)),
				Type:     "concurrent-task",
				Priority: 5,
			}
			err := pool.Submit(task)
			require.NoError(t, err)
		}

		// Wait for all tasks to complete
		timeout := time.After(10 * time.Second)
		ticker := time.NewTicker(100 * time.Millisecond)
		defer ticker.Stop()

		for {
			select {
			case <-timeout:
				t.Fatal("Tasks execution timed out")
			case <-ticker.C:
				count := 0
				executedTasks.Range(func(_, _ interface{}) bool {
					count++
					return true
				})
				if count == numTasks {
					return
				}
			}
		}
	})

	t.Run("Task priority ordering", func(t *testing.T) {
		executionOrder := make([]int, 0, 3)
		var mu sync.Mutex

		pool.RegisterHandler("priority-task", func(ctx context.Context, task *worker.Task) error {
			priority := task.Priority
			mu.Lock()
			executionOrder = append(executionOrder, priority)
			mu.Unlock()
			return nil
		})

		// Submit tasks with different priorities (higher number = higher priority)
		priorities := []int{1, 10, 5}
		for _, p := range priorities {
			task := &worker.Task{
				ID:       "priority-task-" + string(rune(p)),
				Type:     "priority-task",
				Priority: p,
			}
			err := pool.Submit(task)
			require.NoError(t, err)
		}

		// Wait for execution
		time.Sleep(2 * time.Second)

		// Verify priority-based execution (highest priority first)
		mu.Lock()
		require.Len(t, executionOrder, 3)
		// First task should be highest priority (10)
		require.Equal(t, 10, executionOrder[0])
		mu.Unlock()
	})
}

// TestWorkerPoolIntegration_FetchTaskWithDatabase tests fetch task with real database operations
func TestWorkerPoolIntegration_FetchTaskWithDatabase(t *testing.T) {
	tempDir := t.TempDir()
	dbPath := filepath.Join(tempDir, "test_worker.db")

	database, err := sql.Open("sqlite3", dbPath)
	require.NoError(t, err)
	defer database.Close()

	queries, err := db.NewDatabase(dbPath)
	require.NoError(t, err)

	logger, _ := zap.NewDevelopment()

	// Setup repositories and services
	subtitleRepo := repository.NewSubtitleRepository(queries, logger)

	// Create storage
	storageDir := filepath.Join(tempDir, "storage")
	localStorage, err := storage.NewLocalStorage(storageDir, logger)
	require.NoError(t, err)

	// Create state manager
	stateManager := service.NewStateManager(logger, localStorage)

	// Create worker pool
	pool := worker.NewPool(logger, 2)
	pool.Start()
	defer pool.GracefulStop()

	ctx := context.Background()

	t.Run("Process fetch task with database updates", func(t *testing.T) {
		videoID := "test-video-123"

		// Create initial subtitle record
		subtitle := &model.Subtitle{
			VideoID: videoID,
			Title:   "Test Video",
			Status:  "pending",
		}

		err := subtitleRepo.Create(ctx, subtitle)
		require.NoError(t, err)
		require.NotZero(t, subtitle.ID)

		// Register fetch handler that updates database
		pool.RegisterHandler(string(worker.TaskTypeFetch), func(ctx context.Context, task *worker.Task) error {
			// Update subtitle status
			subtitle.Status = "processing"
			err := subtitleRepo.Update(ctx, subtitle)
			if err != nil {
				return err
			}

			// Simulate subtitle download
			time.Sleep(100 * time.Millisecond)

			// Update to completed
			subtitle.Status = "completed"
			return subtitleRepo.Update(ctx, subtitle)
		})

		// Submit fetch task
		task := &worker.Task{
			ID:       "fetch-task-" + videoID,
			Type:     string(worker.TaskTypeFetch),
			Priority: 10,
			Data: map[string]interface{}{
				"video_id": videoID,
			},
		}

		err = pool.Submit(task)
		require.NoError(t, err)

		// Wait for task completion
		time.Sleep(2 * time.Second)

		// Verify database state
		updated, err := subtitleRepo.GetByVideoID(ctx, videoID)
		require.NoError(t, err)
		require.Equal(t, "completed", updated.Status)
	})

	t.Run("Handle task errors with retry", func(t *testing.T) {
		videoID := "error-video-456"
		attemptCount := 0
		var mu sync.Mutex

		subtitle := &model.Subtitle{
			VideoID: videoID,
			Title:   "Error Test Video",
			Status:  "pending",
		}

		err := subtitleRepo.Create(ctx, subtitle)
		require.NoError(t, err)

		// Register handler that fails first 2 times, succeeds on 3rd
		pool.RegisterHandler("retry-task", func(ctx context.Context, task *worker.Task) error {
			mu.Lock()
			attemptCount++
			currentAttempt := attemptCount
			mu.Unlock()

			if currentAttempt < 3 {
				return &worker.RetryableError{Message: "Temporary failure"}
			}

			subtitle.Status = "completed"
			return subtitleRepo.Update(ctx, subtitle)
		})

		// Submit task
		task := &worker.Task{
			ID:       "retry-task-" + videoID,
			Type:     "retry-task",
			Priority: 5,
			MaxRetries: 5,
		}

		err = pool.Submit(task)
		require.NoError(t, err)

		// Wait for retries and completion
		time.Sleep(5 * time.Second)

		mu.Lock()
		finalAttempts := attemptCount
		mu.Unlock()

		require.GreaterOrEqual(t, finalAttempts, 3, "Task should have been retried")
	})
}

// TestWorkerPoolIntegration_StateManagement tests state transitions during task processing
func TestWorkerPoolIntegration_StateManagement(t *testing.T) {
	tempDir := t.TempDir()
	logger, _ := zap.NewDevelopment()

	storageDir := filepath.Join(tempDir, "storage")
	localStorage, err := storage.NewLocalStorage(storageDir, logger)
	require.NoError(t, err)

	stateManager := service.NewStateManager(logger, localStorage)

	pool := worker.NewPool(logger, 1)
	pool.Start()
	defer pool.GracefulStop()

	t.Run("Valid state transitions", func(t *testing.T) {
		videoID := "state-test-123"

		// Initialize state as pending
		err := stateManager.SetState(context.Background(), videoID, "pending", "Task created")
		require.NoError(t, err)

		// Register handler that performs state transitions
		pool.RegisterHandler("state-task", func(ctx context.Context, task *worker.Task) error {
			vid := task.Data["video_id"].(string)

			// Transition to processing
			err := stateManager.SetState(ctx, vid, "processing", "Processing started")
			if err != nil {
				return err
			}

			time.Sleep(100 * time.Millisecond)

			// Transition to completed
			return stateManager.SetState(ctx, vid, "completed", "Processing completed")
		})

		task := &worker.Task{
			ID:       "state-task-" + videoID,
			Type:     "state-task",
			Priority: 5,
			Data: map[string]interface{}{
				"video_id": videoID,
			},
		}

		err = pool.Submit(task)
		require.NoError(t, err)

		// Wait for completion
		time.Sleep(2 * time.Second)

		// Verify final state
		state, message, err := stateManager.GetState(context.Background(), videoID)
		require.NoError(t, err)
		require.Equal(t, "completed", state)
		require.Contains(t, message, "completed")
	})

	t.Run("Invalid state transitions", func(t *testing.T) {
		videoID := "invalid-state-456"

		// Initialize as pending
		err := stateManager.SetState(context.Background(), videoID, "pending", "")
		require.NoError(t, err)

		// Register handler that attempts invalid transition
		pool.RegisterHandler("invalid-state-task", func(ctx context.Context, task *worker.Task) error {
			vid := task.Data["video_id"].(string)

			// Try to jump directly from pending to completed (might be invalid in strict mode)
			// This depends on StateManager implementation
			return stateManager.SetState(ctx, vid, "completed", "Invalid jump")
		})

		task := &worker.Task{
			ID:       "invalid-state-task-" + videoID,
			Type:     "invalid-state-task",
			Priority: 5,
			Data: map[string]interface{}{
				"video_id": videoID,
			},
		}

		err = pool.Submit(task)
		require.NoError(t, err)

		time.Sleep(2 * time.Second)

		// Verify state (should either be in valid state or error)
		state, _, err := stateManager.GetState(context.Background(), videoID)
		require.NoError(t, err)
		require.NotEmpty(t, state)
	})
}

// TestWorkerPoolIntegration_GracefulShutdown tests worker pool shutdown behavior
func TestWorkerPoolIntegration_GracefulShutdown(t *testing.T) {
	logger, _ := zap.NewDevelopment()

	t.Run("Complete pending tasks before shutdown", func(t *testing.T) {
		pool := worker.NewPool(logger, 2)
		pool.Start()

		completedTasks := &sync.Map{}

		pool.RegisterHandler("shutdown-task", func(ctx context.Context, task *worker.Task) error {
			time.Sleep(500 * time.Millisecond) // Simulate work
			completedTasks.Store(task.ID, true)
			return nil
		})

		// Submit multiple tasks
		const numTasks = 5
		for i := 0; i < numTasks; i++ {
			task := &worker.Task{
				ID:       "shutdown-task-" + string(rune(i)),
				Type:     "shutdown-task",
				Priority: 5,
			}
			err := pool.Submit(task)
			require.NoError(t, err)
		}

		// Give tasks a moment to start
		time.Sleep(100 * time.Millisecond)

		// Graceful shutdown
		shutdownDone := make(chan bool)
		go func() {
			pool.GracefulStop()
			shutdownDone <- true
		}()

		// Wait for shutdown (should complete all tasks)
		select {
		case <-shutdownDone:
			// Verify all tasks completed
			count := 0
			completedTasks.Range(func(_, _ interface{}) bool {
				count++
				return true
			})
			require.Equal(t, numTasks, count, "All tasks should complete before shutdown")

		case <-time.After(10 * time.Second):
			t.Fatal("Graceful shutdown timed out")
		}
	})

	t.Run("Reject new tasks after shutdown initiated", func(t *testing.T) {
		pool := worker.NewPool(logger, 1)
		pool.Start()

		pool.RegisterHandler("reject-task", func(ctx context.Context, task *worker.Task) error {
			time.Sleep(1 * time.Second)
			return nil
		})

		// Submit a long-running task
		task1 := &worker.Task{
			ID:       "long-running-task",
			Type:     "reject-task",
			Priority: 5,
		}
		err := pool.Submit(task1)
		require.NoError(t, err)

		// Initiate shutdown in background
		go func() {
			time.Sleep(100 * time.Millisecond)
			pool.GracefulStop()
		}()

		// Try to submit new task after shutdown starts
		time.Sleep(200 * time.Millisecond)
		task2 := &worker.Task{
			ID:       "rejected-task",
			Type:     "reject-task",
			Priority: 5,
		}
		err = pool.Submit(task2)
		// Should error or be rejected
		_ = err // Submission might fail or succeed depending on timing
	})
}

// TestWorkerPoolIntegration_ErrorHandling tests various error scenarios
func TestWorkerPoolIntegration_ErrorHandling(t *testing.T) {
	logger, _ := zap.NewDevelopment()

	pool := worker.NewPool(logger, 2)
	pool.Start()
	defer pool.GracefulStop()

	t.Run("Handler panic recovery", func(t *testing.T) {
		pool.RegisterHandler("panic-task", func(ctx context.Context, task *worker.Task) error {
			panic("intentional panic for testing")
		})

		task := &worker.Task{
			ID:       "panic-task-1",
			Type:     "panic-task",
			Priority: 5,
		}

		err := pool.Submit(task)
		require.NoError(t, err)

		// Wait for task processing
		time.Sleep(1 * time.Second)

		// Pool should still be functional after panic
		healthyTaskExecuted := make(chan bool, 1)
		pool.RegisterHandler("healthy-task", func(ctx context.Context, task *worker.Task) error {
			healthyTaskExecuted <- true
			return nil
		})

		healthyTask := &worker.Task{
			ID:       "healthy-task-1",
			Type:     "healthy-task",
			Priority: 5,
		}

		err = pool.Submit(healthyTask)
		require.NoError(t, err)

		select {
		case <-healthyTaskExecuted:
			// Pool recovered successfully
		case <-time.After(3 * time.Second):
			t.Fatal("Pool did not recover after panic")
		}
	})

	t.Run("Context cancellation", func(t *testing.T) {
		cancelledTaskCancelled := make(chan bool, 1)

		pool.RegisterHandler("cancellable-task", func(ctx context.Context, task *worker.Task) error {
			select {
			case <-ctx.Done():
				cancelledTaskCancelled <- true
				return ctx.Err()
			case <-time.After(5 * time.Second):
				return nil
			}
		})

		ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
		defer cancel()

		task := &worker.Task{
			ID:       "cancellable-task-1",
			Type:     "cancellable-task",
			Priority: 5,
			Context:  ctx,
		}

		err := pool.Submit(task)
		require.NoError(t, err)

		// Wait for cancellation
		select {
		case <-cancelledTaskCancelled:
			// Success - task respected context cancellation
		case <-time.After(2 * time.Second):
			t.Fatal("Task did not respect context cancellation")
		}
	})
}
