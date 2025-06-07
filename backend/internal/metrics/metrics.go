package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

// Метрики для задач
var (
	// TaskDuration измеряет время выполнения задач
	// Метки: type (тип задачи), status (success/error)
	TaskDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name: "task_duration_seconds",
			Help: "Duration of task processing in seconds",
			Buckets: []float64{
				0.1, 0.5, 1.0, 2.0, 5.0, 10.0, 30.0, 60.0,
			},
		},
		[]string{"type", "status"},
	)

	// TaskCounter подсчитывает количество выполненных задач
	// Метки: type (тип задачи), status (success/error)
	TaskCounter = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "task_total",
			Help: "Total number of tasks processed",
		},
		[]string{"type", "status"},
	)
)

// Метрики для кэша
var (
	// CacheSize показывает текущий размер кэша в байтах
	CacheSize = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "cache_size_bytes",
			Help: "Current size of the cache in bytes",
		},
		[]string{"type"},
	)

	// CacheHits подсчитывает количество попаданий в кэш
	CacheHits = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "cache_hits_total",
			Help: "Total number of cache hits",
		},
		[]string{"type"},
	)

	// CacheMisses подсчитывает количество промахов кэша
	CacheMisses = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "cache_misses_total",
			Help: "Total number of cache misses",
		},
		[]string{"type"},
	)
)

// Метрики для пула воркеров
var (
	// ActiveWorkers показывает количество активных воркеров
	ActiveWorkers = promauto.NewGauge(
		prometheus.GaugeOpts{
			Name: "active_workers",
			Help: "Number of currently active workers",
		},
	)

	// QueueSize показывает текущий размер очереди задач
	QueueSize = promauto.NewGauge(
		prometheus.GaugeOpts{
			Name: "task_queue_size",
			Help: "Current size of the task queue",
		},
	)
)

// Метрики для S3 операций
var (
	// S3Operations подсчитывает количество операций с S3
	// Метки: operation (upload/delete), status (success/error)
	S3Operations = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "s3_operations_total",
			Help: "Total number of S3 operations",
		},
		[]string{"operation", "status"},
	)

	// S3OperationDuration измеряет время выполнения операций с S3
	// Метки: operation (upload/delete)
	S3OperationDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name: "s3_operation_duration_seconds",
			Help: "Duration of S3 operations in seconds",
			Buckets: []float64{
				0.1, 0.5, 1.0, 2.0, 5.0, 10.0, 30.0, 60.0,
			},
		},
		[]string{"operation"},
	)
)
