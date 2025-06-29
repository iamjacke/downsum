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
	logger     *zap.Logger            // Логгер для записи событий
	workers    int                    // Количество воркеров
	tasks      chan *Task             // Канал для задач
	wg         sync.WaitGroup         // Группа ожидания для воркеров
	handlers   map[string]HandlerFunc // Обработчики задач по типу
	handlersMu sync.RWMutex           // Мьютекс для доступа к обработчикам
	stop       chan struct{}          // Канал для остановки пула

	queue   []*Task    // Очередь задач для мониторинга
	queueMu sync.Mutex // Мьютекс для очереди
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
	return &Pool{
		logger:   logger,
		workers:  workers,
		tasks:    make(chan *Task, workers*2),
		handlers: make(map[string]HandlerFunc),
		stop:     make(chan struct{}),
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
	select {
	case <-p.stop:
		return ErrPoolStopped
	default:
	}

	defer func() {
		if r := recover(); r != nil {
			// Канал закрыт, возвращаем ошибку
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
	close(p.stop)
	p.wg.Wait()
	close(p.tasks)
}

// GracefulStop выполняет graceful shutdown пула
// Ожидает завершения текущих задач
func (p *Pool) GracefulStop() {
	p.logger.Info("starting graceful shutdown")
	close(p.stop)

	// Ждем завершения всех воркеров
	p.wg.Wait()

	// Очищаем оставшиеся задачи
	remaining := len(p.tasks)
	if remaining > 0 {
		p.logger.Info("waiting for remaining tasks", zap.Int("count", remaining))
		for task := range p.tasks {
			p.logger.Info("skipping task", zap.String("id", task.ID), zap.String("type", task.Type))
		}
	}

	close(p.tasks)
	p.logger.Info("pool stopped gracefully")
}

// worker обрабатывает задачи из очереди
// id - идентификатор воркера
func (p *Pool) worker(id int) {
	defer p.wg.Done()
	metrics.ActiveWorkers.Inc()
	defer metrics.ActiveWorkers.Dec()

	for {
		select {
		case task, ok := <-p.tasks:
			if !ok {
				return
			}
			metrics.QueueSize.Dec()

			start := time.Now()
			err := p.processTask(task)
			duration := time.Since(start).Seconds()

			status := "success"
			if err != nil {
				status = "error"
				p.logger.Error("task processing failed",
					zap.String("id", task.ID),
					zap.String("type", task.Type),
					zap.Error(err),
				)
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
		err = handler(context.Background(), task)
		if err == nil {
			return nil
		}

		task.Retries++
		if task.Retries < task.MaxRetries {
			// Экспоненциальная задержка между попытками
			backoff := time.Duration(1<<uint(task.Retries)) * time.Second
			time.Sleep(backoff)
		}
	}

	return fmt.Errorf("task failed after %d retries: %w", task.Retries, err)
}

// AddToQueue добавляет задачу в мониторинговую очередь
func (p *Pool) AddToQueue(task *Task) {
	p.queueMu.Lock()
	defer p.queueMu.Unlock()
	p.queue = append(p.queue, task)
}

// RemoveFromQueue удаляет задачу из мониторинговой очереди по ID
func (p *Pool) RemoveFromQueue(taskID string) {
	p.queueMu.Lock()
	defer p.queueMu.Unlock()
	for i, t := range p.queue {
		if t.ID == taskID {
			p.queue = append(p.queue[:i], p.queue[i+1:]...)
			break
		}
	}
}

// GetQueueSnapshot возвращает срез TaskInfo для мониторинга
func (p *Pool) GetQueueSnapshot() []TaskInfo {
	p.queueMu.Lock()
	defer p.queueMu.Unlock()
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

// Errors
var (
	ErrPoolStopped           = errors.New("worker pool is stopped")
	ErrTaskAlreadyProcessing = errors.New("task is already being processed")
)
