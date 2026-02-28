package worker

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/Jacke/downsum/internal/metrics"
	"go.uber.org/zap"
)

// TaskPriority defines the priority level of a task
type TaskPriority int

const (
	// PriorityLow is the lowest task priority level.
	PriorityLow TaskPriority = iota
	// PriorityNormal is the default task priority level.
	PriorityNormal
	// PriorityHigh is the highest task priority level.
	PriorityHigh
)

// Task represents a task to be executed
type Task struct {
	ID           string       // Unique task identifier
	Type         string       // Task type
	Data         interface{}  // Task data
	Priority     TaskPriority // Task priority
	Retries      int          // Number of retry attempts made
	MaxRetries   int          // Maximum number of retry attempts allowed
	HealAttempts int          // Number of self-heal attempts made
}

// HandlerFunc defines a task handler function
type HandlerFunc func(ctx context.Context, task *Task) error

// Pool represents a worker pool for processing tasks
type Pool struct {
	ctx        context.Context        // Context for lifecycle management
	cancel     context.CancelFunc     // Context cancellation function
	logger     *zap.Logger            // Logger for event recording
	workers    int                    // Number of workers
	tasks      chan *Task             // Channel for tasks
	wg         sync.WaitGroup         // WaitGroup for workers
	handlers   map[string]HandlerFunc // Task handlers by type
	handlersMu sync.RWMutex           // Mutex for handler access
	stop       chan struct{}          // Channel for stopping the pool

	queue   map[string]*Task // Task queue for monitoring (key = task.ID)
	queueMu sync.RWMutex     // Mutex for queue access

	drainTimeout time.Duration
}

// TaskInfo describes a task for monitoring purposes
type TaskInfo struct {
	ID       string `json:"id"`
	Type     string `json:"type"`
	Retries  int    `json:"retries"`
	Priority int    `json:"priority"`
}

// NewPool creates a new worker pool
func NewPool(logger *zap.Logger, workers int) *Pool {
	ctx, cancel := context.WithCancel(context.Background())

	return &Pool{
		ctx:          ctx,
		cancel:       cancel,
		logger:       logger,
		workers:      workers,
		tasks:        make(chan *Task, workers*DefaultTaskBufferMultiplier),
		handlers:     make(map[string]HandlerFunc),
		stop:         make(chan struct{}),
		queue:        make(map[string]*Task),
		drainTimeout: DefaultDrainTimeout,
	}
}

// RegisterHandler registers a handler for a task type
func (p *Pool) RegisterHandler(taskType string, handler HandlerFunc) {
	p.handlersMu.Lock()
	defer p.handlersMu.Unlock()

	p.handlers[taskType] = handler
}

// SubmitTask submits a task to the pool
func (p *Pool) SubmitTask(task *Task) error {
	// Validate task
	if task == nil {
		return errors.New("task cannot be nil")
	}

	if task.Type == "" {
		return errors.New("task type cannot be empty")
	}

	if task.ID == "" {
		return errors.New("task ID cannot be empty")
	}

	if task.MaxRetries <= 0 {
		task.MaxRetries = DefaultMaxRetries
	} else if task.MaxRetries > MaxAllowedRetries {
		task.MaxRetries = MaxAllowedRetries
	}

	select {
	case <-p.stop:
		return ErrPoolStopped
	default:
	}

	defer func() {
		if r := recover(); r != nil {
			p.logger.Error("panic in SubmitTask",
				zap.String("task_id", task.ID),
				zap.String("task_type", task.Type),
				zap.Any("panic", r),
				zap.Stack("stack"))
		}
	}()

	select {
	case p.tasks <- task:
		metrics.QueueSize.Inc()
		p.AddToQueue(task)

		return nil
	case <-p.stop:
		return ErrPoolStopped
	}
}

// Start starts the worker pool
func (p *Pool) Start() {
	p.wg.Add(p.workers)

	for i := 0; i < p.workers; i++ {
		go p.worker(i)
	}
}

// Stop stops the worker pool immediately, cancelling all in-flight tasks.
func (p *Pool) Stop() {
	p.cancel() // Cancel context for all tasks
	close(p.stop)
	close(p.tasks) // Must close before Wait to prevent worker deadlock in drain loop
	p.wg.Wait()
}

// GracefulStop performs a graceful shutdown of the pool
// Waits for current tasks to complete
func (p *Pool) GracefulStop() {
	p.logger.Info("starting graceful shutdown")

	// Stop accepting new tasks AND close task channel
	// This order is critical to avoid deadlock:
	// 1. close(p.stop) - signals workers to enter drain mode
	// 2. close(p.tasks) - allows drain loop "for task := range p.tasks" to exit
	close(p.stop)
	close(p.tasks)

	// Done chan
	done := make(chan struct{})

	go func() {
		// Wait for all workers to finish
		p.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		p.logger.Info("all workers completed gracefully")
	case <-time.After(p.drainTimeout):
		queueSnapshot := p.GetQueueSnapshot()
		p.logger.Warn("drain timeout exceeded, forcing shutdown",
			zap.Int("in_flight_tasks", len(queueSnapshot)),
			zap.Any("tasks", queueSnapshot))
		// Force kill remaining tasks
		p.cancel()
		<-done // Wait for workers to acknowledge cancellation
	}

	p.logger.Info("pool stopped gracefully")
}

// worker processes tasks from the queue
func (p *Pool) worker(id int) {
	// Logger with worker ID for better tracing
	logger := p.logger.With(zap.Int("worker_id", id))

	defer p.wg.Done()

	metrics.ActiveWorkers.Inc()
	defer metrics.ActiveWorkers.Dec()

	logger.Info("worker started")
	defer logger.Info("worker stopped")

	for {
		select {
		case task, ok := <-p.tasks:
			if !ok {
				return
			}

			metrics.QueueSize.Dec()

			logger.Info("processing task",
				zap.String("task_id", task.ID),
				zap.String("task_type", task.Type),
				zap.Int("priority", int(task.Priority)))

			start := time.Now()
			err := p.processTask(task)
			duration := time.Since(start).Seconds()

			status := "success"
			if err != nil {
				status = "error"

				logger.Error("task processing failed",
					zap.String("id", task.ID),
					zap.String("type", task.Type),
					zap.Error(err),
				)
			} else {
				logger.Info("task completed successfully",
					zap.String("task_id", task.ID),
					zap.Duration("duration", time.Since(start)))
			}

			metrics.TaskDuration.WithLabelValues(task.Type, status).Observe(duration)
			metrics.TaskCounter.WithLabelValues(task.Type, status).Inc()

			p.RemoveFromQueue(task.ID)

		case <-p.stop:
			drainedCount := 0

			for task := range p.tasks {
				metrics.QueueSize.Dec()

				drainedCount++

				logger.Info("processing task from drain",
					zap.String("task_id", task.ID),
					zap.String("task_type", task.Type))

				start := time.Now()
				err := p.processTask(task)
				duration := time.Since(start).Seconds()

				status := "success"
				if err != nil {
					status = "error"

					logger.Error("task processing failed",
						zap.String("id", task.ID),
						zap.Error(err))
				}

				metrics.TaskDuration.WithLabelValues(task.Type, status).Observe(duration)
				metrics.TaskCounter.WithLabelValues(task.Type, status).Inc()
				p.RemoveFromQueue(task.ID)
			}

			logger.Info("drain completed", zap.Int("tasks_processed", drainedCount))

			return
		}
	}
}

// processTask processes a task with priority and retry logic
func (p *Pool) processTask(task *Task) error {
	p.handlersMu.RLock()
	handler, ok := p.handlers[task.Type]
	p.handlersMu.RUnlock()

	if !ok {
		return fmt.Errorf("no handler registered for task type: %s", task.Type)
	}

	var err error

	var lastFailure *TaskFailure

	for task.Retries < task.MaxRetries {
		// Create context with timeout for each attempt
		ctx, cancel := context.WithTimeout(p.ctx, DefaultTaskTimeout)

		err = handler(ctx, task)

		cancel() // Always cancel context after execution

		if err == nil {
			return nil
		}

		lastFailure = ensureTaskFailure(err)
		if !lastFailure.Retryable {
			return p.finalizeFailure(task, lastFailure)
		}

		// Check if main context is cancelled
		select {
		case <-p.ctx.Done():
			return fmt.Errorf("task cancelled due to pool shutdown: %w", p.ctx.Err())
		default:
		}

		task.Retries++
		if task.Retries < task.MaxRetries {
			// Exponential backoff with maximum limit
			backoff := time.Duration(1<<uint(task.Retries)) * MinRetryBackoff
			if backoff > MaxRetryBackoff {
				backoff = MaxRetryBackoff
			}

			p.logger.Info("retrying task",
				zap.String("task_id", task.ID),
				zap.Int("retry", task.Retries),
				zap.Duration("backoff", backoff),
				zap.Error(err))

			// Use timer instead of sleep to allow cancellation
			timer := time.NewTimer(backoff)
			select {
			case <-timer.C:
				// Continue after delay
			case <-p.ctx.Done():
				timer.Stop()
				return fmt.Errorf("task cancelled during retry backoff: %w", p.ctx.Err())
			}
		}
	}

	if lastFailure == nil {
		lastFailure = ensureTaskFailure(err)
	}

	return p.finalizeFailure(task, lastFailure)
}

func (p *Pool) finalizeFailure(task *Task, failure *TaskFailure) error {
	if failure == nil {
		return fmt.Errorf("task failed after %d retries", task.Retries)
	}

	if p.maybeScheduleHeal(task, failure) {
		return fmt.Errorf("task scheduled for self-heal: %w", failure.Err)
	}

	if failure.Retryable {
		return fmt.Errorf("task failed after %d retries: %w", task.Retries, failure.Err)
	}

	return fmt.Errorf("task failed (non-retryable): %w", failure.Err)
}

func (p *Pool) maybeScheduleHeal(task *Task, failure *TaskFailure) bool {
	if DefaultMaxHealAttempts <= 0 {
		return false
	}

	if failure.Heal == nil || task == nil {
		return false
	}

	maxAttempts := failure.Heal.MaxAttempts
	if maxAttempts <= 0 {
		maxAttempts = DefaultMaxHealAttempts
	}

	if task.HealAttempts >= maxAttempts {
		return false
	}

	healTask := p.buildHealTask(task, *failure.Heal)
	if healTask == nil {
		return false
	}

	delay := failure.Heal.Delay
	if delay <= 0 {
		delay = DefaultHealBackoff
	}

	p.logger.Info("scheduling task self-heal",
		zap.String("task_id", task.ID),
		zap.String("heal_task_id", healTask.ID),
		zap.Int("heal_attempt", healTask.HealAttempts),
		zap.Int("max_heal_attempts", maxAttempts),
		zap.Duration("delay", delay),
		zap.Error(failure.Err))

	go func() {
		timer := time.NewTimer(delay)
		defer timer.Stop()

		select {
		case <-p.stop:
			return
		case <-p.ctx.Done():
			return
		case <-timer.C:
			if err := p.SubmitTask(healTask); err != nil {
				p.logger.Error("failed to submit self-heal task",
					zap.String("task_id", task.ID),
					zap.String("heal_task_id", healTask.ID),
					zap.Error(err))
			}
		}
	}()

	return true
}

func (p *Pool) buildHealTask(task *Task, plan HealPlan) *Task {
	if task == nil {
		return nil
	}

	var next *Task
	if plan.Task != nil {
		next = plan.Task.Clone()
	} else {
		next = task.Clone()
	}

	if next == nil {
		return nil
	}

	next.HealAttempts = task.HealAttempts + 1

	next.Retries = 0
	if next.MaxRetries <= 0 {
		next.MaxRetries = DefaultMaxRetries
	}

	if next.ID == task.ID {
		next.ID = fmt.Sprintf("%s_heal_%d", task.ID, next.HealAttempts)
	}

	return next
}

// AddToQueue adds a task to the monitoring queue
func (p *Pool) AddToQueue(task *Task) {
	p.queueMu.Lock()
	defer p.queueMu.Unlock()

	p.queue[task.ID] = task // O(1) operation instead of O(n)
}

// RemoveFromQueue removes a task from the monitoring queue by ID
func (p *Pool) RemoveFromQueue(taskID string) {
	p.queueMu.Lock()
	defer p.queueMu.Unlock()

	delete(p.queue, taskID) // O(1) operation instead of O(n)
}

// GetQueueSnapshot returns a slice of TaskInfo for monitoring
func (p *Pool) GetQueueSnapshot() []TaskInfo {
	p.queueMu.RLock()
	defer p.queueMu.RUnlock()

	res := make([]TaskInfo, 0, len(p.queue))
	for _, t := range p.queue {
		res = append(res, TaskInfo{
			ID:       t.ID,
			Type:     t.Type,
			Retries:  t.Retries,
			Priority: int(t.Priority),
		})
	}

	return res
}

// PoolStats contains pool statistics for monitoring
type PoolStats struct {
	ActiveWorkers  int `json:"active_workers"`  // Number of active workers
	QueuedTasks    int `json:"queued_tasks"`    // Number of tasks in queue
	BufferCapacity int `json:"buffer_capacity"` // Channel buffer capacity
	BufferUsed     int `json:"buffer_used"`     // Used buffer capacity
}

// Stats returns the current pool statistics
func (p *Pool) Stats() PoolStats {
	p.queueMu.RLock()
	queuedTasks := len(p.queue)
	p.queueMu.RUnlock()

	return PoolStats{
		ActiveWorkers:  p.workers,
		QueuedTasks:    queuedTasks,
		BufferCapacity: cap(p.tasks),
		BufferUsed:     len(p.tasks),
	}
}

// HasTask checks if a task with the given ID exists in the queue
func (p *Pool) HasTask(taskID string) bool {
	p.queueMu.RLock()
	defer p.queueMu.RUnlock()

	_, exists := p.queue[taskID]

	return exists
}

// HasTaskByVideoID checks if any task for a given video ID exists in the queue
func (p *Pool) HasTaskByVideoID(videoID string) bool {
	p.queueMu.RLock()
	defer p.queueMu.RUnlock()

	for _, task := range p.queue {
		if task.ID == videoID || (task.Data != nil && taskContainsVideoID(task, videoID)) {
			return true
		}
	}

	return false
}

// taskContainsVideoID checks if task data contains a specific video ID
func taskContainsVideoID(task *Task, videoID string) bool {
	// Check FetchTaskPayload struct
	if payload, ok := task.Data.(FetchTaskPayload); ok {
		return payload.VideoID == videoID
	}

	// Check SummaryTaskPayload struct (has SubtitleID, not VideoID)
	// Skip this type as it doesn't contain VideoID

	// Check DeepSummaryPayload struct (has SubtitleID, not VideoID)
	// Skip this type as it doesn't contain VideoID

	// Check map patterns (for generic task data)
	if data, ok := task.Data.(map[string]interface{}); ok {
		if vid, exists := data["video_id"]; exists && vid == videoID {
			return true
		}
	}

	// Check if task ID contains the videoID (pattern: "fetch_{videoID}")
	if len(task.ID) > 6 && task.ID[:6] == "fetch_" {
		return task.ID[6:] == videoID
	}

	return false
}

// GetTaskIDs returns all task IDs currently in the queue
func (p *Pool) GetTaskIDs() []string {
	p.queueMu.RLock()
	defer p.queueMu.RUnlock()

	ids := make([]string, 0, len(p.queue))
	for id := range p.queue {
		ids = append(ids, id)
	}

	return ids
}

// Errors
var (
	ErrPoolStopped           = errors.New("worker pool is stopped")
	ErrTaskAlreadyProcessing = errors.New("task is already being processed")
)
