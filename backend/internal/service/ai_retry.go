package service

import (
	"context"
	"errors"
	"math/rand"
	"net"
	"strings"
	"time"

	"go.uber.org/zap"
)

// RetryConfig holds configuration for retry behavior
type RetryConfig struct {
	// MaxRetries is the maximum number of retry attempts
	MaxRetries int
	// InitialBackoff is the initial backoff duration
	InitialBackoff time.Duration
	// MaxBackoff is the maximum backoff duration
	MaxBackoff time.Duration
	// BackoffMultiplier is the multiplier for exponential backoff
	BackoffMultiplier float64
	// Jitter adds randomness to backoff to prevent thundering herd
	Jitter float64
}

// DefaultRetryConfig returns sensible defaults for AI API calls
func DefaultRetryConfig() RetryConfig {
	return RetryConfig{
		MaxRetries:        3,
		InitialBackoff:    1 * time.Second,
		MaxBackoff:        30 * time.Second,
		BackoffMultiplier: 2.0,
		Jitter:            0.2,
	}
}

// IsRetryableError checks if an error should trigger a retry
func IsRetryableError(err error) bool {
	if err == nil {
		return false
	}

	errStr := strings.ToLower(err.Error())

	// Rate limit errors (429)
	if strings.Contains(errStr, "rate limit") ||
		strings.Contains(errStr, "429") ||
		strings.Contains(errStr, "too many requests") {
		return true
	}

	// Server errors (5xx)
	if strings.Contains(errStr, "500") ||
		strings.Contains(errStr, "502") ||
		strings.Contains(errStr, "503") ||
		strings.Contains(errStr, "504") ||
		strings.Contains(errStr, "internal server error") ||
		strings.Contains(errStr, "bad gateway") ||
		strings.Contains(errStr, "service unavailable") ||
		strings.Contains(errStr, "gateway timeout") {
		return true
	}

	// Timeout errors
	if strings.Contains(errStr, "timeout") ||
		strings.Contains(errStr, "deadline exceeded") {
		return true
	}

	// Network errors
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return true
	}

	// Connection errors
	if strings.Contains(errStr, "connection refused") ||
		strings.Contains(errStr, "connection reset") ||
		strings.Contains(errStr, "no such host") ||
		strings.Contains(errStr, "network is unreachable") {
		return true
	}

	// OpenAI specific transient errors
	if strings.Contains(errStr, "overloaded") ||
		strings.Contains(errStr, "engine is currently overloaded") {
		return true
	}

	return false
}

// IsPermanentError checks if an error should NOT be retried
func IsPermanentError(err error) bool {
	if err == nil {
		return false
	}

	errStr := strings.ToLower(err.Error())

	// Authentication errors
	if strings.Contains(errStr, "401") ||
		strings.Contains(errStr, "403") ||
		strings.Contains(errStr, "unauthorized") ||
		strings.Contains(errStr, "forbidden") ||
		strings.Contains(errStr, "invalid api key") {
		return true
	}

	// Bad request errors
	if strings.Contains(errStr, "400") ||
		strings.Contains(errStr, "bad request") ||
		strings.Contains(errStr, "invalid") {
		return true
	}

	// Not found errors
	if strings.Contains(errStr, "404") ||
		strings.Contains(errStr, "not found") ||
		strings.Contains(errStr, "model not found") {
		return true
	}

	// Content policy violations
	if strings.Contains(errStr, "content policy") ||
		strings.Contains(errStr, "content filter") {
		return true
	}

	// Context length exceeded
	if strings.Contains(errStr, "context length") ||
		strings.Contains(errStr, "maximum context") ||
		strings.Contains(errStr, "token limit") {
		return true
	}

	return false
}

// CalculateBackoff calculates the backoff duration for a given attempt
func CalculateBackoff(attempt int, config RetryConfig) time.Duration {
	if attempt <= 0 {
		return config.InitialBackoff
	}

	// Exponential backoff
	backoff := float64(config.InitialBackoff)
	for i := 0; i < attempt; i++ {
		backoff *= config.BackoffMultiplier
	}

	// Apply max backoff
	if backoff > float64(config.MaxBackoff) {
		backoff = float64(config.MaxBackoff)
	}

	// Apply jitter
	if config.Jitter > 0 {
		jitter := backoff * config.Jitter
		backoff = backoff - jitter + (rand.Float64() * 2 * jitter)
	}

	return time.Duration(backoff)
}

// RetryableFunc is a function that can be retried
type RetryableFunc func(ctx context.Context) error

// ExecuteWithRetry executes a function with retry logic
func ExecuteWithRetry(
	ctx context.Context,
	fn RetryableFunc,
	config RetryConfig,
	logger *zap.Logger,
	operationName string,
) error {
	var lastErr error

	for attempt := 0; attempt <= config.MaxRetries; attempt++ {
		// Check context before attempting
		if ctx.Err() != nil {
			return ctx.Err()
		}

		// Execute the function
		err := fn(ctx)
		if err == nil {
			if attempt > 0 {
				logger.Info("retry succeeded",
					zap.String("operation", operationName),
					zap.Int("attempt", attempt+1),
				)
			}

			return nil
		}

		lastErr = err

		// Don't retry permanent errors
		if IsPermanentError(err) {
			logger.Debug("permanent error, not retrying",
				zap.String("operation", operationName),
				zap.Error(err),
			)

			return err
		}

		// Check if we should retry
		if !IsRetryableError(err) {
			logger.Debug("non-retryable error",
				zap.String("operation", operationName),
				zap.Error(err),
			)

			return err
		}

		// Don't retry if we've exhausted attempts
		if attempt >= config.MaxRetries {
			break
		}

		// Calculate backoff
		backoff := CalculateBackoff(attempt, config)

		logger.Warn("retrying after error",
			zap.String("operation", operationName),
			zap.Int("attempt", attempt+1),
			zap.Int("max_attempts", config.MaxRetries+1),
			zap.Duration("backoff", backoff),
			zap.Error(err),
		)

		// Wait with context awareness
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(backoff):
			// Continue to next attempt
		}
	}

	logger.Error("all retry attempts exhausted",
		zap.String("operation", operationName),
		zap.Int("attempts", config.MaxRetries+1),
		zap.Error(lastErr),
	)

	return lastErr
}
