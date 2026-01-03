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

// TaskPriority определяет приоритет задачи
type TaskPriority int

const (
	PriorityLow TaskPriority = iota
	PriorityNormal
	PriorityHigh
)

// Task представляет задачу для выполнения
type Task struct {
	ID         string       // Уникальный идентификатор задачи
	Type       string       // Тип задачи
	Data       interface{}  // Данные задачи
	Priority   TaskPriority // Приоритет задачи
	Retries    int          // Количество попыток выполнения
	MaxRetries int          // Максимальное количество попыток
}

// HandlerFunc определяет функцию-обработчик задачи
type HandlerFunc func(ctx context.Context, task *Task) error

// Pool представляет пул воркеров для обработки задач
type Pool struct {
	ctx        context.Context        // Контекст для управления жизненным циклом
	cancel     context.CancelFunc     // Функция отмены контекста
	logger     *zap.Logger            // Логгер для записи событий
	workers    int                    // Количество воркеров
	tasks      chan *Task             // Канал для задач
	wg         sync.WaitGroup         // Группа ожидания для воркеров
	handlers   map[string]HandlerFunc // Обработчики задач по типу
	handlersMu sync.RWMutex           // Мьютекс для доступа к обработчикам
	stop       chan struct{}          // Канал для остановки пула

	queue   map[string]*Task // Очередь задач для мониторинга (key = task.ID)
	queueMu sync.RWMutex     // Мьютекс для очереди
}

// TaskInfo описывает задачу для мониторинга
type TaskInfo struct {
	ID       string `json:"id"`
	Type     string `json:"type"`
	Retries  int    `json:"retries"`
	Priority int    `json:"priority"`
}

// NewPool создает новый пул воркеров
// logger - логгер для записи событий
// workers - количество воркеров
func NewPool(logger *zap.Logger, workers int) *Pool {
	ctx, cancel := context.WithCancel(context.Background())
	return &Pool{
		ctx:      ctx,
		cancel:   cancel,
		logger:   logger,
		workers:  workers,
		tasks:    make(chan *Task, workers*DefaultTaskBufferMultiplier),
		handlers: make(map[string]HandlerFunc),
		stop:     make(chan struct{}),
		queue:    make(map[string]*Task),
	}
}

// RegisterHandler регистрирует обработчик для типа задачи
// taskType - тип задачи
// handler - функция-обработчик
func (p *Pool) RegisterHandler(taskType string, handler HandlerFunc) {
	p.handlersMu.Lock()
	defer p.handlersMu.Unlock()
	p.handlers[taskType] = handler
}

// SubmitTask отправляет задачу в пул
// task - задача для выполнения
func (p *Pool) SubmitTask(task *Task) error {
	// Валидация задачи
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
		task.MaxRetries = 3 // значение по умолчанию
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

// Start запускает пул воркеров
func (p *Pool) Start() {
	p.wg.Add(p.workers)
	for i := 0; i < p.workers; i++ {
		go p.worker(i)
	}
}

// Stop останавливает пул воркеров
func (p *Pool) Stop() {
	p.cancel() // Отменяем контекст для всех задач
	close(p.stop)
	p.wg.Wait()
	close(p.tasks)
}

// GracefulStop выполняет graceful shutdown пула
// Ожидает завершения текущих задач
func (p *Pool) GracefulStop() {
	p.logger.Info("starting graceful shutdown")

	// Останавливаем прием новых задач
	close(p.stop)

	// Отменяем контекст для всех задач
	p.cancel()

	// Ждем завершения всех воркеров
	p.wg.Wait()

	// Теперь безопасно закрыть канал задач
	close(p.tasks)

	p.logger.Info("pool stopped gracefully")
}

// worker обрабатывает задачи из очереди
// id - идентификатор воркера
func (p *Pool) worker(id int) {
	// Логгер с ID воркера для лучшей трассировки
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
			return
		}
	}
}

// processTask обрабатывает задачу с учетом приоритета и повторных попыток
// task - задача для обработки
func (p *Pool) processTask(task *Task) error {
	p.handlersMu.RLock()
	handler, ok := p.handlers[task.Type]
	p.handlersMu.RUnlock()

	if !ok {
		return fmt.Errorf("no handler registered for task type: %s", task.Type)
	}

	var err error
	for task.Retries < task.MaxRetries {
		// Создаем контекст с таймаутом для каждой попытки
		ctx, cancel := context.WithTimeout(p.ctx, 5*time.Minute)

		err = handler(ctx, task)
		cancel() // Всегда отменяем контекст после выполнения

		if err == nil {
			return nil
		}

		// Проверяем, не отменен ли главный контекст
		select {
		case <-p.ctx.Done():
			return fmt.Errorf("task cancelled due to pool shutdown: %w", p.ctx.Err())
		default:
		}

		task.Retries++
		if task.Retries < task.MaxRetries {
			// Экспоненциальная задержка между попытками с максимальным ограничением
			backoff := time.Duration(1<<uint(task.Retries)) * MinRetryBackoff
			if backoff > MaxRetryBackoff {
				backoff = MaxRetryBackoff
			}

			p.logger.Info("retrying task",
				zap.String("task_id", task.ID),
				zap.Int("retry", task.Retries),
				zap.Duration("backoff", backoff),
				zap.Error(err))

			// Используем таймер вместо sleep для возможности отмены
			timer := time.NewTimer(backoff)
			select {
			case <-timer.C:
				// Продолжаем после задержки
			case <-p.ctx.Done():
				timer.Stop()
				return fmt.Errorf("task cancelled during retry backoff: %w", p.ctx.Err())
			}
		}
	}

	return fmt.Errorf("task failed after %d retries: %w", task.Retries, err)
}

// AddToQueue добавляет задачу в мониторинговую очередь
func (p *Pool) AddToQueue(task *Task) {
	p.queueMu.Lock()
	defer p.queueMu.Unlock()
	p.queue[task.ID] = task // O(1) операция вместо O(n)
}

// RemoveFromQueue удаляет задачу из мониторинговой очереди по ID
func (p *Pool) RemoveFromQueue(taskID string) {
	p.queueMu.Lock()
	defer p.queueMu.Unlock()
	delete(p.queue, taskID) // O(1) операция вместо O(n)
}

// GetQueueSnapshot возвращает срез TaskInfo для мониторинга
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

// PoolStats содержит статистику пула для мониторинга
type PoolStats struct {
	ActiveWorkers  int `json:"active_workers"`  // Количество активных воркеров
	QueuedTasks    int `json:"queued_tasks"`    // Количество задач в очереди
	BufferCapacity int `json:"buffer_capacity"` // Емкость буфера канала
	BufferUsed     int `json:"buffer_used"`     // Используемая емкость буфера
}

// Stats возвращает текущую статистику пула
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

// Errors
var (
	ErrPoolStopped           = errors.New("worker pool is stopped")
	ErrTaskAlreadyProcessing = errors.New("task is already being processed")
)
