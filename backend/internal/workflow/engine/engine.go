// Package engine provides the core workflow engine built on go-workflows.
// It handles workflow orchestration with durable execution, retry logic,
// and integration with the existing DownSum services.
package engine

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/cschleiden/go-workflows/backend"
	"github.com/cschleiden/go-workflows/backend/sqlite"
	"github.com/cschleiden/go-workflows/client"
	"github.com/cschleiden/go-workflows/worker"
	"github.com/cschleiden/go-workflows/workflow"
	"go.uber.org/zap"
)

// Engine is the main workflow engine that manages workflow execution.
type Engine struct {
	backend backend.Backend
	client  *client.Client
	worker  *worker.Worker
	logger  *zap.Logger
	config  Config
	mu      sync.RWMutex
	running bool
}

// Config holds the workflow engine configuration.
type Config struct {
	// Database path for SQLite backend
	DatabasePath string

	// Number of workflow worker goroutines
	WorkflowWorkers int

	// Number of activity worker goroutines
	ActivityWorkers int

	// Default timeout for activities
	DefaultActivityTimeout time.Duration

	// Default retry policy
	DefaultMaxRetries int
	DefaultRetryDelay time.Duration
	DefaultMaxDelay   time.Duration

	// Metrics enabled
	MetricsEnabled bool
}

// DefaultConfig returns sensible defaults for the workflow engine.
func DefaultConfig() Config {
	return Config{
		DatabasePath:           "storage/workflows.db",
		WorkflowWorkers:        4,
		ActivityWorkers:        8,
		DefaultActivityTimeout: 5 * time.Minute,
		DefaultMaxRetries:      3,
		DefaultRetryDelay:      time.Second,
		DefaultMaxDelay:        5 * time.Minute,
		MetricsEnabled:         true,
	}
}

// New creates a new workflow engine with the given configuration.
func New(logger *zap.Logger, config Config) (*Engine, error) {
	// Create SQLite backend for durable execution
	b := sqlite.NewSqliteBackend(config.DatabasePath)

	// Create client for starting workflows
	c := client.New(b)

	// Create worker for executing workflows and activities
	// Polling intervals optimized to reduce SQLite load while maintaining responsiveness
	w := worker.New(b, &worker.Options{
		WorkflowWorkerOptions: worker.WorkflowWorkerOptions{
			WorkflowPollers:           config.WorkflowWorkers,
			MaxParallelWorkflowTasks:  config.WorkflowWorkers * 2,
			WorkflowExecutorCacheSize: 100,
			WorkflowHeartbeatInterval: 30 * time.Second,
			WorkflowPollingInterval:   500 * time.Millisecond, // Reduced from 100ms to minimize DB load
		},
		ActivityWorkerOptions: worker.ActivityWorkerOptions{
			ActivityPollers:          config.ActivityWorkers,
			MaxParallelActivityTasks: config.ActivityWorkers * 2,
			ActivityPollingInterval:  500 * time.Millisecond, // Reduced from 100ms to minimize DB load
		},
	})

	return &Engine{
		backend: b,
		client:  c,
		worker:  w,
		logger:  logger.Named("workflow-engine"),
		config:  config,
	}, nil
}

// Start starts the workflow engine.
func (e *Engine) Start(ctx context.Context) error {
	e.mu.Lock()
	if e.running {
		e.mu.Unlock()
		return fmt.Errorf("engine already running")
	}

	e.running = true
	e.mu.Unlock()

	e.logger.Info("starting workflow engine",
		zap.String("database", e.config.DatabasePath),
		zap.Int("workflow_workers", e.config.WorkflowWorkers),
		zap.Int("activity_workers", e.config.ActivityWorkers),
	)

	// Start the worker (non-blocking, runs in background)
	if err := e.worker.Start(ctx); err != nil {
		return fmt.Errorf("failed to start worker: %w", err)
	}

	e.logger.Info("workflow engine started")

	return nil
}

// Stop stops the workflow engine gracefully.
func (e *Engine) Stop(_ context.Context) error {
	e.mu.Lock()
	if !e.running {
		e.mu.Unlock()

		return nil
	}

	e.running = false
	e.mu.Unlock()

	e.logger.Info("stopping workflow engine")

	// Wait for in-flight workflows to complete (with timeout)
	if err := e.worker.WaitForCompletion(); err != nil {
		e.logger.Warn("error waiting for workflow completion", zap.Error(err))
	}

	e.logger.Info("workflow engine stopped")

	return nil
}

// RegisterWorkflow registers a workflow function.
func (e *Engine) RegisterWorkflow(wf interface{}) {
	if err := e.worker.RegisterWorkflow(wf); err != nil {
		e.logger.Error("failed to register workflow", zap.Error(err))
	}
}

// RegisterActivity registers an activity function.
func (e *Engine) RegisterActivity(activity interface{}) {
	if err := e.worker.RegisterActivity(activity); err != nil {
		e.logger.Error("failed to register activity", zap.Error(err))
	}
}

// Client returns the workflow client for starting/querying workflows.
func (e *Engine) Client() *client.Client {
	return e.client
}

// StartWorkflow starts a new workflow instance.
func (e *Engine) StartWorkflow(ctx context.Context, options client.WorkflowInstanceOptions, wf interface{}, args ...interface{}) (*workflow.Instance, error) {
	instance, err := e.client.CreateWorkflowInstance(ctx, options, wf, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to start workflow: %w", err)
	}

	e.logger.Info("workflow started",
		zap.String("instance_id", instance.InstanceID),
	)

	return instance, nil
}

// WaitForWorkflow waits for a workflow to complete.
func (e *Engine) WaitForWorkflow(ctx context.Context, instance *workflow.Instance, timeout time.Duration) error {
	return e.client.WaitForWorkflowInstance(ctx, instance, timeout)
}

// CancelWorkflow cancels a running workflow.
func (e *Engine) CancelWorkflow(ctx context.Context, instance *workflow.Instance) error {
	return e.client.CancelWorkflowInstance(ctx, instance)
}

// DefaultRetryPolicy returns the default retry policy based on config.
func (e *Engine) DefaultRetryPolicy() workflow.RetryOptions {
	return workflow.RetryOptions{
		MaxAttempts:        e.config.DefaultMaxRetries,
		FirstRetryInterval: e.config.DefaultRetryDelay,
		MaxRetryInterval:   e.config.DefaultMaxDelay,
		BackoffCoefficient: 2.0,
	}
}

// DefaultActivityOptions returns default options for activities.
func (e *Engine) DefaultActivityOptions() workflow.ActivityOptions {
	return workflow.ActivityOptions{
		RetryOptions: e.DefaultRetryPolicy(),
	}
}

// Worker returns the underlying worker for activity registration.
func (e *Engine) Worker() *worker.Worker {
	return e.worker
}
