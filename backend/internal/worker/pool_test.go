package worker

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestNewPool(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		workers int
	}{
		{
			name:    "create_pool_with_one_worker",
			workers: 1,
		},
		{
			name:    "create_pool_with_multiple_workers",
			workers: 5,
		},
		{
			name:    "create_pool_with_many_workers",
			workers: 100,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			logger, _ := zap.NewDevelopment()
			pool := NewPool(logger, tt.workers)

			assert.NotNil(t, pool)
			assert.Equal(t, tt.workers, pool.workers)
			assert.NotNil(t, pool.tasks)
			assert.NotNil(t, pool.handlers)
			assert.NotNil(t, pool.queue)
			assert.Equal(t, tt.workers*DefaultTaskBufferMultiplier, cap(pool.tasks))
		})
	}
}

func TestPool_RegisterHandler(t *testing.T) {
	t.Parallel()

	logger, _ := zap.NewDevelopment()
	pool := NewPool(logger, 2)

	handler := func(ctx context.Context, task *Task) error {
		return nil
	}

	tests := []struct {
		name     string
		taskType string
		handler  HandlerFunc
	}{
		{
			name:     "register_fetch_handler",
			taskType: "fetch_subtitle",
			handler:  handler,
		},
		{
			name:     "register_summary_handler",
			taskType: "summary",
			handler:  handler,
		},
		{
			name:     "register_custom_handler",
			taskType: "custom_task",
			handler:  handler,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pool.RegisterHandler(tt.taskType, tt.handler)

			pool.handlersMu.RLock()
			registeredHandler, exists := pool.handlers[tt.taskType]
			pool.handlersMu.RUnlock()

			assert.True(t, exists)
			assert.NotNil(t, registeredHandler)
		})
	}
}

func TestPool_SubmitTask(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	pool := NewPool(logger, 2)
	pool.Start()
	defer pool.GracefulStop()

	// Register a test handler
	pool.RegisterHandler("test", func(ctx context.Context, task *Task) error {
		return nil
	})

	tests := []struct {
		name    string
		task    *Task
		wantErr bool
		errMsg  string
	}{
		{
			name: "submit_valid_task",
			task: &Task{
				ID:         "task1",
				Type:       "test",
				Data:       map[string]interface{}{"key": "value"},
				Priority:   PriorityNormal,
				MaxRetries: 3,
			},
			wantErr: false,
		},
		{
			name:    "submit_nil_task",
			task:    nil,
			wantErr: true,
			errMsg:  "task cannot be nil",
		},
		{
			name: "submit_task_without_type",
			task: &Task{
				ID:   "task2",
				Type: "",
				Data: map[string]interface{}{},
			},
			wantErr: true,
			errMsg:  "task type cannot be empty",
		},
		{
			name: "submit_task_without_id",
			task: &Task{
				ID:   "",
				Type: "test",
				Data: map[string]interface{}{},
			},
			wantErr: true,
			errMsg:  "task ID cannot be empty",
		},
		{
			name: "submit_task_with_zero_retries_sets_default",
			task: &Task{
				ID:         "task3",
				Type:       "test",
				Data:       map[string]interface{}{},
				MaxRetries: 0,
			},
			wantErr: false,
		},
		{
			name: "submit_high_priority_task",
			task: &Task{
				ID:         "task4",
				Type:       "test",
				Data:       map[string]interface{}{},
				Priority:   PriorityHigh,
				MaxRetries: 3,
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := pool.SubmitTask(tt.task)

			if tt.wantErr {
				assert.Error(t, err)
				if tt.errMsg != "" {
					assert.Contains(t, err.Error(), tt.errMsg)
				}
			} else {
				assert.NoError(t, err)
				if tt.task != nil && tt.task.MaxRetries == 0 {
					assert.Equal(t, DefaultMaxRetries, tt.task.MaxRetries)
				}
			}
		})
	}
}

func TestPool_SubmitTask_StoppedPool(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	pool := NewPool(logger, 2)
	pool.Start()

	// Register handler
	pool.RegisterHandler("test", func(ctx context.Context, task *Task) error {
		return nil
	})

	// Stop the pool
	pool.GracefulStop()

	// Try to submit a task
	task := &Task{
		ID:         "task1",
		Type:       "test",
		Data:       map[string]interface{}{},
		MaxRetries: 3,
	}

	err := pool.SubmitTask(task)
	assert.Error(t, err)
	assert.Equal(t, ErrPoolStopped, err)
}

func TestPool_TaskExecution(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	pool := NewPool(logger, 2)
	pool.Start()
	defer pool.GracefulStop()

	var executed atomic.Int32
	var mu sync.Mutex
	executedTasks := make(map[string]bool)

	handler := func(ctx context.Context, task *Task) error {
		executed.Add(1)
		mu.Lock()
		executedTasks[task.ID] = true
		mu.Unlock()
		time.Sleep(10 * time.Millisecond) // Simulate work
		return nil
	}

	pool.RegisterHandler("test", handler)

	// Submit multiple tasks
	numTasks := 10
	for i := 0; i < numTasks; i++ {
		task := &Task{
			ID:         string(rune('A' + i)),
			Type:       "test",
			Data:       map[string]interface{}{"index": i},
			Priority:   PriorityNormal,
			MaxRetries: 3,
		}
		err := pool.SubmitTask(task)
		require.NoError(t, err)
	}

	// Wait for all tasks to complete
	time.Sleep(500 * time.Millisecond)

	assert.Equal(t, int32(numTasks), executed.Load())
	assert.Equal(t, numTasks, len(executedTasks))
}

func TestPool_RetryLogic(t *testing.T) {
	tests := []struct {
		name          string
		maxRetries    int
		failUntil     int
		expectedCalls int
		expectedErr   bool
		waitTime      time.Duration
	}{
		{
			name:          "task_succeeds_on_first_attempt",
			maxRetries:    3,
			failUntil:     0,
			expectedCalls: 1,
			expectedErr:   false,
			waitTime:      500 * time.Millisecond,
		},
		{
			name:          "task_succeeds_on_second_attempt",
			maxRetries:    3,
			failUntil:     1,
			expectedCalls: 2,
			expectedErr:   false,
			waitTime:      3 * time.Second, // First attempt + 2s backoff + second attempt
		},
		{
			name:          "task_succeeds_on_third_attempt",
			maxRetries:    3,
			failUntil:     2,
			expectedCalls: 3,
			expectedErr:   false,
			waitTime:      7 * time.Second, // First + 2s + second + 4s + third
		},
		{
			name:          "task_fails_after_max_retries",
			maxRetries:    3,
			failUntil:     10, // Always fail
			expectedCalls: 3,
			expectedErr:   true,
			waitTime:      8 * time.Second, // All retries with backoff
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create separate pool for each test to avoid state sharing
			logger, _ := zap.NewDevelopment()
			pool := NewPool(logger, 1)
			pool.Start()
			defer pool.GracefulStop()

			var callCount atomic.Int32
			taskErr := errors.New("temporary error")

			handler := func(ctx context.Context, task *Task) error {
				count := int(callCount.Add(1))
				if count <= tt.failUntil {
					return taskErr
				}
				return nil
			}

			pool.RegisterHandler(tt.name, handler)

			task := &Task{
				ID:         tt.name,
				Type:       tt.name,
				Data:       map[string]interface{}{},
				Priority:   PriorityNormal,
				MaxRetries: tt.maxRetries,
			}

			err := pool.SubmitTask(task)
			require.NoError(t, err)

			// Wait for task processing with retries (with extra time for backoff)
			time.Sleep(tt.waitTime)

			assert.Equal(t, tt.expectedCalls, int(callCount.Load()))
		})
	}
}

func TestPool_ExponentialBackoff(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	pool := NewPool(logger, 1)
	pool.Start()
	defer pool.GracefulStop()

	var attemptTimes []time.Time
	var mu sync.Mutex
	taskErr := errors.New("retry error")

	handler := func(ctx context.Context, task *Task) error {
		mu.Lock()
		attemptTimes = append(attemptTimes, time.Now())
		mu.Unlock()
		return taskErr
	}

	pool.RegisterHandler("backoff_test", handler)

	task := &Task{
		ID:         "backoff_task",
		Type:       "backoff_test",
		Data:       map[string]interface{}{},
		Priority:   PriorityNormal,
		MaxRetries: 3,
	}

	err := pool.SubmitTask(task)
	require.NoError(t, err)

	// Wait for all retries to complete
	time.Sleep(10 * time.Second)

	// Verify we had the expected number of attempts
	mu.Lock()
	defer mu.Unlock()
	assert.Equal(t, 3, len(attemptTimes))

	// Verify exponential backoff (approximate)
	if len(attemptTimes) >= 3 {
		// First retry should be ~2s after first attempt (2^1 * 1s)
		delay1 := attemptTimes[1].Sub(attemptTimes[0])
		assert.GreaterOrEqual(t, delay1, 2*time.Second)
		assert.Less(t, delay1, 3*time.Second)

		// Second retry should be ~4s after second attempt (2^2 * 1s)
		delay2 := attemptTimes[2].Sub(attemptTimes[1])
		assert.GreaterOrEqual(t, delay2, 4*time.Second)
		assert.Less(t, delay2, 5*time.Second)
	}
}

func TestPool_NonRetryableSkipsRetries(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	pool := NewPool(logger, 1)
	pool.Start()
	defer pool.GracefulStop()

	var callCount atomic.Int32
	handler := func(ctx context.Context, task *Task) error {
		callCount.Add(1)
		return NonRetryable(errors.New("non-retryable error"))
	}

	pool.RegisterHandler("non_retryable", handler)

	task := &Task{
		ID:         "non_retry_task",
		Type:       "non_retryable",
		Data:       map[string]interface{}{},
		Priority:   PriorityNormal,
		MaxRetries: 3,
	}

	err := pool.SubmitTask(task)
	require.NoError(t, err)

	time.Sleep(200 * time.Millisecond)

	assert.Equal(t, int32(1), callCount.Load())
}

func TestPool_SelfHealResubmits(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	pool := NewPool(logger, 1)
	pool.Start()
	defer pool.GracefulStop()

	var callCount atomic.Int32
	handler := func(ctx context.Context, task *Task) error {
		if callCount.Add(1) == 1 {
			return WithHeal(Retryable(errors.New("retryable error")), HealPlan{
				Delay:       10 * time.Millisecond,
				MaxAttempts: 1,
			})
		}
		return nil
	}

	pool.RegisterHandler("heal_test", handler)

	task := &Task{
		ID:         "heal_task",
		Type:       "heal_test",
		Data:       map[string]interface{}{},
		Priority:   PriorityNormal,
		MaxRetries: 1,
	}

	err := pool.SubmitTask(task)
	require.NoError(t, err)

	time.Sleep(200 * time.Millisecond)

	assert.Equal(t, int32(2), callCount.Load())
}

func TestPool_NoHandlerRegistered(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	pool := NewPool(logger, 1)
	pool.Start()
	defer pool.GracefulStop()

	task := &Task{
		ID:         "unhandled_task",
		Type:       "unregistered_type",
		Data:       map[string]interface{}{},
		Priority:   PriorityNormal,
		MaxRetries: 1,
	}

	err := pool.SubmitTask(task)
	require.NoError(t, err)

	// Wait for task processing
	time.Sleep(200 * time.Millisecond)

	// Task should have been processed but failed due to no handler
	// Check queue is empty (task was removed after failure)
	stats := pool.Stats()
	assert.Equal(t, 0, stats.QueuedTasks)
}

func TestPool_ContextCancellation(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	pool := NewPool(logger, 1)
	pool.Start()

	var canceled atomic.Bool
	handler := func(ctx context.Context, task *Task) error {
		select {
		case <-ctx.Done():
			canceled.Store(true)
			return ctx.Err()
		case <-time.After(5 * time.Second):
			return nil
		}
	}

	pool.RegisterHandler("long_task", handler)

	task := &Task{
		ID:         "cancelable_task",
		Type:       "long_task",
		Data:       map[string]interface{}{},
		Priority:   PriorityNormal,
		MaxRetries: 1,
	}

	err := pool.SubmitTask(task)
	require.NoError(t, err)

	// Give task time to start
	time.Sleep(100 * time.Millisecond)

	// Stop pool (which cancels context)
	pool.GracefulStop()

	// Verify task was canceled
	assert.True(t, canceled.Load())
}

func TestPool_ConcurrentSubmission(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	pool := NewPool(logger, 5)
	pool.Start()
	defer pool.GracefulStop()

	var executed atomic.Int32
	handler := func(ctx context.Context, task *Task) error {
		executed.Add(1)
		time.Sleep(10 * time.Millisecond)
		return nil
	}

	pool.RegisterHandler("concurrent", handler)

	// Submit tasks concurrently
	numGoroutines := 10
	tasksPerGoroutine := 10
	var wg sync.WaitGroup

	for g := 0; g < numGoroutines; g++ {
		wg.Add(1)
		go func(goroutineID int) {
			defer wg.Done()
			for i := 0; i < tasksPerGoroutine; i++ {
				task := &Task{
					ID:         string(rune('A' + goroutineID*tasksPerGoroutine + i)),
					Type:       "concurrent",
					Data:       map[string]interface{}{"g": goroutineID, "i": i},
					Priority:   PriorityNormal,
					MaxRetries: 3,
				}
				_ = pool.SubmitTask(task)
			}
		}(g)
	}

	wg.Wait()

	// Wait for all tasks to complete
	time.Sleep(2 * time.Second)

	expectedTasks := int32(numGoroutines * tasksPerGoroutine)
	assert.Equal(t, expectedTasks, executed.Load())
}

func TestPool_QueueManagement(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	pool := NewPool(logger, 1)
	pool.Start()
	defer pool.GracefulStop()

	// Handler that blocks
	blockCh := make(chan struct{})
	handler := func(ctx context.Context, task *Task) error {
		<-blockCh
		return nil
	}

	pool.RegisterHandler("block", handler)

	// Submit first task (will block)
	task1 := &Task{
		ID:         "task1",
		Type:       "block",
		Data:       map[string]interface{}{},
		Priority:   PriorityNormal,
		MaxRetries: 1,
	}
	err := pool.SubmitTask(task1)
	require.NoError(t, err)

	// Give task time to start processing
	time.Sleep(50 * time.Millisecond)

	// Submit second task (should be queued)
	task2 := &Task{
		ID:         "task2",
		Type:       "block",
		Data:       map[string]interface{}{},
		Priority:   PriorityNormal,
		MaxRetries: 1,
	}
	err = pool.SubmitTask(task2)
	require.NoError(t, err)

	// Verify queue snapshot contains task2
	snapshot := pool.GetQueueSnapshot()
	assert.GreaterOrEqual(t, len(snapshot), 1)

	// Verify stats
	stats := pool.Stats()
	assert.GreaterOrEqual(t, stats.QueuedTasks, 1)
	assert.Equal(t, 1, stats.ActiveWorkers)

	// Unblock tasks
	close(blockCh)

	// Wait for tasks to complete
	time.Sleep(200 * time.Millisecond)

	// Verify queue is empty
	stats = pool.Stats()
	assert.Equal(t, 0, stats.QueuedTasks)
}

func TestPool_GracefulStop(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	pool := NewPool(logger, 2)
	pool.Start()

	var completed atomic.Int32
	handler := func(ctx context.Context, task *Task) error {
		time.Sleep(100 * time.Millisecond)
		completed.Add(1)
		return nil
	}

	pool.RegisterHandler("test", handler)

	// Submit tasks
	for i := 0; i < 5; i++ {
		task := &Task{
			ID:         string(rune('A' + i)),
			Type:       "test",
			Data:       map[string]interface{}{},
			Priority:   PriorityNormal,
			MaxRetries: 1,
		}
		err := pool.SubmitTask(task)
		require.NoError(t, err)
	}

	// Stop the pool gracefully
	pool.GracefulStop()

	// Try to submit another task after stop
	task := &Task{
		ID:         "after_stop",
		Type:       "test",
		Data:       map[string]interface{}{},
		Priority:   PriorityNormal,
		MaxRetries: 1,
	}
	err := pool.SubmitTask(task)
	assert.Error(t, err)
	assert.Equal(t, ErrPoolStopped, err)

	// Verify at least some tasks completed
	assert.Greater(t, completed.Load(), int32(0))
}

func TestPool_Stats(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	workers := 5
	pool := NewPool(logger, workers)

	stats := pool.Stats()
	assert.Equal(t, workers, stats.ActiveWorkers)
	assert.Equal(t, 0, stats.QueuedTasks)
	assert.Equal(t, workers*DefaultTaskBufferMultiplier, stats.BufferCapacity)
	assert.Equal(t, 0, stats.BufferUsed)
}

func TestPool_PriorityHandling(t *testing.T) {
	// Note: Current implementation doesn't have priority queue,
	// but we test that different priorities are accepted
	logger, _ := zap.NewDevelopment()
	pool := NewPool(logger, 2)
	pool.Start()
	defer pool.GracefulStop()

	var executed atomic.Int32
	handler := func(ctx context.Context, task *Task) error {
		executed.Add(1)
		return nil
	}

	pool.RegisterHandler("priority_test", handler)

	tests := []struct {
		name     string
		priority TaskPriority
	}{
		{"low_priority", PriorityLow},
		{"normal_priority", PriorityNormal},
		{"high_priority", PriorityHigh},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			task := &Task{
				ID:         tt.name,
				Type:       "priority_test",
				Data:       map[string]interface{}{},
				Priority:   tt.priority,
				MaxRetries: 1,
			}
			err := pool.SubmitTask(task)
			assert.NoError(t, err)
		})
	}

	time.Sleep(200 * time.Millisecond)
	assert.Equal(t, int32(len(tests)), executed.Load())
}
