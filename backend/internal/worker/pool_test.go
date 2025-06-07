package worker

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
)

func TestPool_SubmitTask(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	pool := NewPool(logger, 2)
	pool.Start()
	defer pool.GracefulStop()

	// Register a test handler
	pool.RegisterHandler("test", func(ctx context.Context, task *Task) error {
		return nil
	})

	// Submit a task
	task := NewFetchTask("test_video")

	err := pool.SubmitTask(task)
	if err != nil {
		t.Errorf("SubmitTask failed: %v", err)
	}
}

func TestPool_HandlerError(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	pool := NewPool(logger, 2)
	pool.Start()
	defer pool.GracefulStop()

	// Register a handler that returns an error
	pool.RegisterHandler("error", func(ctx context.Context, task *Task) error {
		return assert.AnError
	})

	// Submit a task
	task := NewFetchTask("test_video")

	err := pool.SubmitTask(task)
	if err != nil {
		t.Errorf("SubmitTask failed: %v", err)
	}

	// Wait for task processing
	time.Sleep(100 * time.Millisecond)
}

func TestPool_GracefulStop(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	pool := NewPool(logger, 2)
	pool.Start()

	// Submit a task
	task := NewFetchTask("test_video")

	err := pool.SubmitTask(task)
	if err != nil {
		t.Errorf("SubmitTask failed: %v", err)
	}

	// Stop the pool
	pool.GracefulStop()

	// Try to submit another task
	err = pool.SubmitTask(task)
	assert.Error(t, err, "Expected error when submitting task to stopped pool")
	assert.Equal(t, ErrPoolStopped, err, "Error should be ErrPoolStopped")
}
