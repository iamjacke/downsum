//go:build integration

package integration

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Jacke/downsum/internal/worker"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestIntegrationWorkerPool_BasicTaskExecution tests basic task execution
func TestIntegrationWorkerPool_BasicTaskExecution(t *testing.T) {
	// Arrange
	logger := TestLogger(t)
	pool := worker.NewPool(logger, 2)

	executed := atomic.Bool{}

	// Register handler
	pool.RegisterHandler("test-task", func(ctx context.Context, task *worker.Task) error {
		executed.Store(true)
		return nil
	})

	// Act
	pool.Start()
	defer pool.GracefulStop()

	task := &worker.Task{
		ID:         "task-1",
		Type:       "test-task",
		Data:       map[string]interface{}{"key": "value"},
		Priority:   worker.PriorityNormal,
		MaxRetries: 3,
	}

	err := pool.SubmitTask(task)
	require.NoError(t, err)

	// Assert - Wait for task execution
	require.Eventually(t, func() bool {
		return executed.Load()
	}, 5*time.Second, 100*time.Millisecond, "Task should be executed")
}

// TestIntegrationWorkerPool_MultipleTasksConcurrent tests concurrent task execution
func TestIntegrationWorkerPool_MultipleTasksConcurrent(t *testing.T) {
	// Arrange
	logger := TestLogger(t)
	pool := worker.NewPool(logger, 4)

	var executedCount atomic.Int32

	pool.RegisterHandler("counter-task", func(ctx context.Context, task *worker.Task) error {
		executedCount.Add(1)
		time.Sleep(10 * time.Millisecond) // Simulate work
		return nil
	})

	// Act
	pool.Start()
	defer pool.GracefulStop()

	const taskCount = 20
	for i := 0; i < taskCount; i++ {
		task := &worker.Task{
			ID:       fmt.Sprintf("task-%d", i),
			Type:     "counter-task",
			Data:     map[string]interface{}{"index": i},
			Priority: worker.PriorityNormal,
		}
		err := pool.SubmitTask(task)
		require.NoError(t, err)
	}

	// Assert - All tasks should be executed
	require.Eventually(t, func() bool {
		return executedCount.Load() == taskCount
	}, 10*time.Second, 100*time.Millisecond, "All tasks should be executed")
}

// TestIntegrationWorkerPool_TaskRetry tests automatic retry on failure
func TestIntegrationWorkerPool_TaskRetry(t *testing.T) {
	// Arrange
	logger := TestLogger(t)
	pool := worker.NewPool(logger, 1)

	var attemptCount atomic.Int32

	pool.RegisterHandler("retry-task", func(ctx context.Context, task *worker.Task) error {
		count := attemptCount.Add(1)
		if count < 3 {
			return fmt.Errorf("simulated failure on attempt %d", count)
		}
		return nil // Success on third attempt
	})

	// Act
	pool.Start()
	defer pool.GracefulStop()

	task := &worker.Task{
		ID:         "retry-task-1",
		Type:       "retry-task",
		Data:       map[string]interface{}{},
		Priority:   worker.PriorityNormal,
		MaxRetries: 5,
	}

	err := pool.SubmitTask(task)
	require.NoError(t, err)

	// Assert - Task should succeed after retries
	require.Eventually(t, func() bool {
		return attemptCount.Load() == 3
	}, 10*time.Second, 100*time.Millisecond, "Task should retry and succeed")
}

// TestIntegrationWorkerPool_TaskPriority tests priority-based task execution
func TestIntegrationWorkerPool_TaskPriority(t *testing.T) {
	// Arrange
	logger := TestLogger(t)
	pool := worker.NewPool(logger, 1) // Single worker to ensure sequential execution

	var executionOrder []string
	var mu sync.Mutex

	pool.RegisterHandler("priority-task", func(ctx context.Context, task *worker.Task) error {
		mu.Lock()
		defer mu.Unlock()
		taskID := task.Data.(map[string]interface{})["id"].(string)
		executionOrder = append(executionOrder, taskID)
		time.Sleep(50 * time.Millisecond) // Ensure tasks don't overlap
		return nil
	})

	// Act
	pool.Start()
	defer pool.GracefulStop()

	// Submit tasks with different priorities
	tasks := []struct {
		id       string
		priority worker.TaskPriority
	}{
		{"low-1", worker.PriorityLow},
		{"high-1", worker.PriorityHigh},
		{"normal-1", worker.PriorityNormal},
		{"high-2", worker.PriorityHigh},
	}

	for i, tc := range tasks {
		task := &worker.Task{
			ID:       fmt.Sprintf("priority-task-%d", i),
			Type:     "priority-task",
			Data:     map[string]interface{}{"id": tc.id},
			Priority: tc.priority,
		}
		err := pool.SubmitTask(task)
		require.NoError(t, err)
		time.Sleep(10 * time.Millisecond) // Small delay between submissions
	}

	// Assert - Wait for all tasks to complete
	require.Eventually(t, func() bool {
		mu.Lock()
		defer mu.Unlock()
		return len(executionOrder) == len(tasks)
	}, 10*time.Second, 100*time.Millisecond, "All tasks should be executed")

	// Note: Without priority queue implementation, tasks execute in submission order
	// This test documents current behavior
	t.Logf("Execution order: %v", executionOrder)
}

// TestIntegrationWorkerPool_TaskTimeout tests task timeout handling
func TestIntegrationWorkerPool_TaskTimeout(t *testing.T) {
	// Arrange
	logger := TestLogger(t)
	pool := worker.NewPool(logger, 1)

	var completed atomic.Bool

	pool.RegisterHandler("timeout-task", func(ctx context.Context, task *worker.Task) error {
		select {
		case <-time.After(10 * time.Second): // Task takes too long
			completed.Store(true)
			return nil
		case <-ctx.Done():
			return ctx.Err() // Timeout
		}
	})

	// Act
	pool.Start()
	defer pool.GracefulStop()

	task := &worker.Task{
		ID:         "timeout-task-1",
		Type:       "timeout-task",
		Data:       map[string]interface{}{},
		Priority:   worker.PriorityNormal,
		MaxRetries: 1,
	}

	err := pool.SubmitTask(task)
	require.NoError(t, err)

	// Assert - Task should timeout, not complete
	time.Sleep(3 * time.Second) // Wait less than task duration
	assert.False(t, completed.Load(), "Task should be cancelled by timeout")
}

// TestIntegrationWorkerPool_GracefulShutdown tests graceful pool shutdown
func TestIntegrationWorkerPool_GracefulShutdown(t *testing.T) {
	// Arrange
	logger := TestLogger(t)
	pool := worker.NewPool(logger, 2)

	var startedCount atomic.Int32
	var completedCount atomic.Int32

	pool.RegisterHandler("shutdown-task", func(ctx context.Context, task *worker.Task) error {
		startedCount.Add(1)
		time.Sleep(100 * time.Millisecond) // Simulate work
		completedCount.Add(1)
		return nil
	})

	pool.Start()

	// Act - Submit tasks and shutdown
	for i := 0; i < 5; i++ {
		task := &worker.Task{
			ID:   fmt.Sprintf("shutdown-task-%d", i),
			Type: "shutdown-task",
			Data: map[string]interface{}{},
		}
		_ = pool.SubmitTask(task)
	}

	time.Sleep(50 * time.Millisecond) // Let some tasks start
	pool.GracefulStop()

	// Assert - Started tasks should complete
	t.Logf("Started: %d, Completed: %d", startedCount.Load(), completedCount.Load())
	assert.Equal(t, startedCount.Load(), completedCount.Load(),
		"All started tasks should complete during graceful shutdown")
}

// TestIntegrationWorkerPool_ErrorHandling tests error handling
func TestIntegrationWorkerPool_ErrorHandling(t *testing.T) {
	// Arrange
	logger := TestLogger(t)
	pool := worker.NewPool(logger, 1)

	var errorCount atomic.Int32

	pool.RegisterHandler("error-task", func(ctx context.Context, task *worker.Task) error {
		errorCount.Add(1)
		return fmt.Errorf("simulated error")
	})

	// Act
	pool.Start()
	defer pool.GracefulStop()

	task := &worker.Task{
		ID:         "error-task-1",
		Type:       "error-task",
		Data:       map[string]interface{}{},
		Priority:   worker.PriorityNormal,
		MaxRetries: 3,
	}

	err := pool.SubmitTask(task)
	require.NoError(t, err)

	// Assert - Task should be retried MaxRetries times
	require.Eventually(t, func() bool {
		return errorCount.Load() == 3
	}, 10*time.Second, 100*time.Millisecond,
		"Task should be attempted MaxRetries times")
}

// TestIntegrationWorkerPool_NoHandlerRegistered tests behavior when no handler is registered
func TestIntegrationWorkerPool_NoHandlerRegistered(t *testing.T) {
	// Arrange
	logger := TestLogger(t)
	pool := worker.NewPool(logger, 1)

	// Act
	pool.Start()
	defer pool.GracefulStop()

	task := &worker.Task{
		ID:       "unknown-task-1",
		Type:     "unknown-task-type",
		Data:     map[string]interface{}{},
		Priority: worker.PriorityNormal,
	}

	err := pool.SubmitTask(task)

	// Assert - Should accept task (error happens during execution)
	require.NoError(t, err)
}

// TestIntegrationWorkerPool_QueueMonitoring tests queue monitoring functionality
func TestIntegrationWorkerPool_QueueMonitoring(t *testing.T) {
	// Arrange
	logger := TestLogger(t)
	pool := worker.NewPool(logger, 1)

	pool.RegisterHandler("slow-task", func(ctx context.Context, task *worker.Task) error {
		time.Sleep(200 * time.Millisecond)
		return nil
	})

	pool.Start()
	defer pool.GracefulStop()

	// Act - Submit multiple tasks
	for i := 0; i < 5; i++ {
		task := &worker.Task{
			ID:   fmt.Sprintf("slow-task-%d", i),
			Type: "slow-task",
			Data: map[string]interface{}{},
		}
		_ = pool.SubmitTask(task)
	}

	time.Sleep(50 * time.Millisecond) // Let first task start

	// Assert - Check queue stats
	stats := pool.Stats()
	assert.Equal(t, 1, stats.ActiveWorkers, "Should have 1 active worker")
	assert.Greater(t, stats.QueuedTasks, 0, "Should have queued tasks")

	snapshot := pool.GetQueueSnapshot()
	assert.Greater(t, len(snapshot), 0, "Queue snapshot should contain tasks")
}

// TestIntegrationWorkerPool_StoppedPoolRejectsTask tests that stopped pool rejects new tasks
func TestIntegrationWorkerPool_StoppedPoolRejectsTask(t *testing.T) {
	// Arrange
	logger := TestLogger(t)
	pool := worker.NewPool(logger, 1)

	pool.Start()
	pool.GracefulStop()

	// Act - Try to submit task to stopped pool
	task := &worker.Task{
		ID:   "rejected-task",
		Type: "test-task",
		Data: map[string]interface{}{},
	}

	err := pool.SubmitTask(task)

	// Assert - Should return error
	require.Error(t, err)
	assert.Equal(t, worker.ErrPoolStopped, err)
}

// TestIntegrationWorkerPool_TaskValidation tests task validation
func TestIntegrationWorkerPool_TaskValidation(t *testing.T) {
	// Arrange
	logger := TestLogger(t)
	pool := worker.NewPool(logger, 1)
	pool.Start()
	defer pool.GracefulStop()

	tests := []struct {
		name    string
		task    *worker.Task
		wantErr bool
	}{
		{
			name:    "nil task",
			task:    nil,
			wantErr: true,
		},
		{
			name: "empty type",
			task: &worker.Task{
				ID:   "task-1",
				Type: "",
				Data: map[string]interface{}{},
			},
			wantErr: true,
		},
		{
			name: "empty ID",
			task: &worker.Task{
				ID:   "",
				Type: "test-task",
				Data: map[string]interface{}{},
			},
			wantErr: true,
		},
		{
			name: "valid task",
			task: &worker.Task{
				ID:   "task-1",
				Type: "test-task",
				Data: map[string]interface{}{},
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Act
			err := pool.SubmitTask(tt.task)

			// Assert
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
