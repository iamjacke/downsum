package worker

import "time"

const (
	// DefaultTaskBufferMultiplier is the multiplier for task channel buffer size
	DefaultTaskBufferMultiplier = 2

	// MaxRetryBackoff is the maximum backoff duration for retries
	MaxRetryBackoff = 5 * time.Minute

	// MinRetryBackoff is the minimum backoff duration for retries
	MinRetryBackoff = 1 * time.Second
)
