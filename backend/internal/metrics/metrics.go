// Package metrics provides Prometheus metrics registration and instrumentation.
package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

// Task metrics
var (
	// TaskDuration measures task execution time.
	// Labels: type (task type), status (success/error)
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

	// TaskCounter counts the number of completed tasks.
	// Labels: type (task type), status (success/error)
	TaskCounter = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "task_total",
			Help: "Total number of tasks processed",
		},
		[]string{"type", "status"},
	)
)

// Cache metrics
var (
	// CacheSize shows the current size of the cache in bytes.
	CacheSize = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "cache_size_bytes",
			Help: "Current size of the cache in bytes",
		},
		[]string{"type"},
	)

	// CacheHits counts the number of cache hits.
	CacheHits = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "cache_hits_total",
			Help: "Total number of cache hits",
		},
		[]string{"type"},
	)

	// CacheMisses counts the number of cache misses.
	CacheMisses = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "cache_misses_total",
			Help: "Total number of cache misses",
		},
		[]string{"type"},
	)
)

// Worker pool metrics
var (
	// ActiveWorkers shows the number of currently active workers.
	ActiveWorkers = promauto.NewGauge(
		prometheus.GaugeOpts{
			Name: "active_workers",
			Help: "Number of currently active workers",
		},
	)

	// QueueSize shows the current size of the task queue.
	QueueSize = promauto.NewGauge(
		prometheus.GaugeOpts{
			Name: "task_queue_size",
			Help: "Current size of the task queue",
		},
	)
)

// S3 operation metrics
var (
	// S3Operations counts the number of S3 operations.
	// Labels: operation (upload/delete), status (success/error)
	S3Operations = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "s3_operations_total",
			Help: "Total number of S3 operations",
		},
		[]string{"operation", "status"},
	)

	// S3OperationDuration measures the execution time of S3 operations.
	// Labels: operation (upload/delete)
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

// RAG-specific metrics
var (
	// RAGProcessingDuration measures RAG processing time
	// Labels: operation (chunking/embedding/base_summary/deep_summary), status (success/error)
	RAGProcessingDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name: "rag_processing_duration_seconds",
			Help: "Duration of RAG processing operations in seconds",
			Buckets: []float64{
				0.5, 1.0, 2.0, 5.0, 10.0, 30.0, 60.0, 120.0, 300.0,
			},
		},
		[]string{"operation", "status"},
	)

	// RAGOperations counts RAG operations
	// Labels: operation (chunking/embedding/base_summary/deep_summary), status (success/error)
	RAGOperations = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "rag_operations_total",
			Help: "Total number of RAG operations",
		},
		[]string{"operation", "status"},
	)

	// EmbeddingBatchSize tracks embedding batch sizes
	EmbeddingBatchSize = promauto.NewHistogram(
		prometheus.HistogramOpts{
			Name:    "embedding_batch_size",
			Help:    "Size of embedding batches",
			Buckets: []float64{1, 5, 10, 25, 50, 100, 200},
		},
	)

	// VectorSearchDuration measures vector search time
	VectorSearchDuration = promauto.NewHistogram(
		prometheus.HistogramOpts{
			Name: "vector_search_duration_seconds",
			Help: "Duration of vector search operations in seconds",
			Buckets: []float64{
				0.01, 0.05, 0.1, 0.25, 0.5, 1.0, 2.0,
			},
		},
	)

	// VectorSearchResults tracks number of search results
	VectorSearchResults = promauto.NewHistogram(
		prometheus.HistogramOpts{
			Name:    "vector_search_results_count",
			Help:    "Number of results returned from vector search",
			Buckets: []float64{0, 1, 5, 10, 20, 50, 100},
		},
	)

	// ChunksPerSubtitle tracks number of chunks per subtitle
	ChunksPerSubtitle = promauto.NewHistogram(
		prometheus.HistogramOpts{
			Name:    "chunks_per_subtitle",
			Help:    "Number of chunks created per subtitle",
			Buckets: []float64{1, 5, 10, 25, 50, 100, 200, 500},
		},
	)

	// SummaryCacheHits tracks summary cache hits
	SummaryCacheHits = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "summary_cache_hits_total",
			Help: "Total number of summary cache hits",
		},
		[]string{"tier"}, // base or deep
	)

	// SummaryCacheMisses tracks summary cache misses
	SummaryCacheMisses = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "summary_cache_misses_total",
			Help: "Total number of summary cache misses",
		},
		[]string{"tier"}, // base or deep
	)

	// SummaryTokens tracks tokens used per summary
	SummaryTokens = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name: "summary_tokens_total",
			Help: "Total tokens used for summary generation",
			Buckets: []float64{
				100, 500, 1000, 2000, 4000, 8000, 16000, 32000,
			},
		},
		[]string{"tier", "provider"},
	)

	// SummaryCost tracks cost per summary
	SummaryCost = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name: "summary_cost_dollars",
			Help: "Cost of summary generation in dollars",
			Buckets: []float64{
				0.001, 0.005, 0.01, 0.05, 0.1, 0.5, 1.0,
			},
		},
		[]string{"tier", "provider"},
	)
)
