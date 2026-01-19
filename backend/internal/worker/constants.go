package worker

import "time"

const (
	// DefaultTaskBufferMultiplier is the multiplier for task channel buffer size
	DefaultTaskBufferMultiplier = 2

	// DefaultTaskTimeout is the default timeout for task execution
	DefaultTaskTimeout = 5 * time.Minute

	// DefaultMaxRetries is the default number of retry attempts
	DefaultMaxRetries = 3

	// MaxAllowedRetries is the maximum number of retry attempts allowed
	MaxAllowedRetries = 10

	// DefaultMaxHealAttempts is the default number of self-heal attempts
	DefaultMaxHealAttempts = 0

	// DefaultHealBackoff is the default delay before a self-heal attempt
	DefaultHealBackoff = 5 * time.Minute

	// MaxRetryBackoff is the maximum backoff duration for retries
	MaxRetryBackoff = 5 * time.Minute

	// MinRetryBackoff is the minimum backoff duration for retries
	MinRetryBackoff = 1 * time.Second
)
