// Package worker provides a concurrent task worker pool with priority queues,
// retry logic, and graceful shutdown capabilities.
package worker

import "time"

const (
	// DefaultTaskBufferMultiplier is the multiplier for task channel buffer size.
	// Buffer = workers * multiplier, allowing for task queueing without blocking submitters.
	DefaultTaskBufferMultiplier = 2

	// DefaultTaskTimeout is the default timeout for task execution.
	// Tasks exceeding this duration will be cancelled.
	// 15 minutes to handle long subtitle summarizations (4+ hour videos).
	DefaultTaskTimeout = 15 * time.Minute

	// DefaultMaxRetries is the default number of retry attempts for retryable errors.
	DefaultMaxRetries = 3

	// MaxAllowedRetries is the hard limit on retry attempts to prevent infinite loops.
	MaxAllowedRetries = 10

	// DefaultMaxHealAttempts is the default number of self-heal attempts.
	// Set to 0 to disable self-healing by default.
	DefaultMaxHealAttempts = 0

	// DefaultHealBackoff is the default delay before a self-heal attempt.
	DefaultHealBackoff = 5 * time.Minute

	// MaxRetryBackoff is the maximum backoff duration for retries.
	// Prevents exponential backoff from growing too large.
	MaxRetryBackoff = 5 * time.Minute

	// MinRetryBackoff is the base backoff duration for retries.
	// Actual backoff = MinRetryBackoff * 2^(retry_count).
	MinRetryBackoff = 1 * time.Second

	// DefaultDrainTimeout is the maximum time to wait for graceful shutdown.
	// After this, the pool will force-cancel remaining tasks.
	DefaultDrainTimeout = 30 * time.Second
)
