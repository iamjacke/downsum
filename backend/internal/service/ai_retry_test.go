package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"go.uber.org/zap"
)

func TestIsRetryableError(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		expected bool
	}{
		{"nil error", nil, false},
		{"rate limit 429", errors.New("rate limit exceeded (429)"), true},
		{"too many requests", errors.New("too many requests"), true},
		{"500 error", errors.New("500 internal server error"), true},
		{"502 bad gateway", errors.New("502 bad gateway"), true},
		{"503 unavailable", errors.New("service unavailable (503)"), true},
		{"504 timeout", errors.New("504 gateway timeout"), true},
		{"timeout", errors.New("request timeout"), true},
		{"deadline exceeded", errors.New("context deadline exceeded"), true},
		{"connection refused", errors.New("connection refused"), true},
		{"connection reset", errors.New("connection reset by peer"), true},
		{"overloaded", errors.New("engine is currently overloaded"), true},
		{"regular error", errors.New("something went wrong"), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IsRetryableError(tt.err)
			if result != tt.expected {
				t.Errorf("IsRetryableError(%v) = %v, expected %v", tt.err, result, tt.expected)
			}
		})
	}
}

func TestIsPermanentError(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		expected bool
	}{
		{"nil error", nil, false},
		{"401 unauthorized", errors.New("401 unauthorized"), true},
		{"403 forbidden", errors.New("403 forbidden"), true},
		{"invalid api key", errors.New("invalid api key"), true},
		{"400 bad request", errors.New("400 bad request"), true},
		{"404 not found", errors.New("404 not found"), true},
		{"model not found", errors.New("model not found"), true},
		{"content policy", errors.New("content policy violation"), true},
		{"context length", errors.New("maximum context length exceeded"), true},
		{"token limit", errors.New("token limit exceeded"), true},
		{"regular error", errors.New("something went wrong"), false},
		{"retryable error", errors.New("503 service unavailable"), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IsPermanentError(tt.err)
			if result != tt.expected {
				t.Errorf("IsPermanentError(%v) = %v, expected %v", tt.err, result, tt.expected)
			}
		})
	}
}

func TestCalculateBackoff(t *testing.T) {
	config := RetryConfig{
		MaxRetries:        3,
		InitialBackoff:    100 * time.Millisecond,
		MaxBackoff:        1 * time.Second,
		BackoffMultiplier: 2.0,
		Jitter:            0, // Disable jitter for predictable tests
	}

	tests := []struct {
		attempt  int
		expected time.Duration
	}{
		{0, 100 * time.Millisecond},
		{1, 200 * time.Millisecond},
		{2, 400 * time.Millisecond},
		{3, 800 * time.Millisecond},
		{4, 1 * time.Second}, // Capped at MaxBackoff
		{5, 1 * time.Second}, // Still capped
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			result := CalculateBackoff(tt.attempt, config)
			if result != tt.expected {
				t.Errorf("CalculateBackoff(%d) = %v, expected %v", tt.attempt, result, tt.expected)
			}
		})
	}
}

func TestCalculateBackoff_WithJitter(t *testing.T) {
	config := RetryConfig{
		MaxRetries:        3,
		InitialBackoff:    100 * time.Millisecond,
		MaxBackoff:        1 * time.Second,
		BackoffMultiplier: 2.0,
		Jitter:            0.2, // 20% jitter
	}

	// Run multiple times to check jitter variation
	results := make(map[time.Duration]bool)

	for i := 0; i < 100; i++ {
		result := CalculateBackoff(1, config)
		results[result] = true

		// Should be within jitter range (160ms - 240ms for attempt 1)
		expected := 200 * time.Millisecond
		jitterRange := float64(expected) * 0.2
		minDuration := time.Duration(float64(expected) - jitterRange)
		maxDuration := time.Duration(float64(expected) + jitterRange)

		if result < minDuration || result > maxDuration {
			t.Errorf("CalculateBackoff(1) = %v, expected between %v and %v", result, minDuration, maxDuration)
		}
	}

	// With jitter, we should get some variation
	if len(results) < 2 {
		t.Error("Expected jitter to produce varied results")
	}
}

func TestExecuteWithRetry_Success(t *testing.T) {
	logger := zap.NewNop()
	config := RetryConfig{
		MaxRetries:        3,
		InitialBackoff:    10 * time.Millisecond,
		MaxBackoff:        100 * time.Millisecond,
		BackoffMultiplier: 2.0,
		Jitter:            0,
	}

	callCount := 0
	fn := func(_ context.Context) error {
		callCount++
		return nil
	}

	err := ExecuteWithRetry(context.Background(), fn, config, logger, "test")
	if err != nil {
		t.Errorf("expected nil error, got %v", err)
	}

	if callCount != 1 {
		t.Errorf("expected 1 call, got %d", callCount)
	}
}

func TestExecuteWithRetry_RetrySuccess(t *testing.T) {
	logger := zap.NewNop()
	config := RetryConfig{
		MaxRetries:        3,
		InitialBackoff:    10 * time.Millisecond,
		MaxBackoff:        100 * time.Millisecond,
		BackoffMultiplier: 2.0,
		Jitter:            0,
	}

	callCount := 0
	fn := func(_ context.Context) error {
		callCount++
		if callCount < 3 {
			return errors.New("503 service unavailable") // Retryable
		}

		return nil
	}

	err := ExecuteWithRetry(context.Background(), fn, config, logger, "test")
	if err != nil {
		t.Errorf("expected nil error after retry, got %v", err)
	}

	if callCount != 3 {
		t.Errorf("expected 3 calls, got %d", callCount)
	}
}

func TestExecuteWithRetry_ExhaustedRetries(t *testing.T) {
	logger := zap.NewNop()
	config := RetryConfig{
		MaxRetries:        2,
		InitialBackoff:    10 * time.Millisecond,
		MaxBackoff:        100 * time.Millisecond,
		BackoffMultiplier: 2.0,
		Jitter:            0,
	}

	callCount := 0
	fn := func(_ context.Context) error {
		callCount++
		return errors.New("503 service unavailable") // Always fail
	}

	err := ExecuteWithRetry(context.Background(), fn, config, logger, "test")
	if err == nil {
		t.Error("expected error after exhausted retries")
	}

	if callCount != 3 { // Initial + 2 retries
		t.Errorf("expected 3 calls (1 initial + 2 retries), got %d", callCount)
	}
}

func TestExecuteWithRetry_PermanentError(t *testing.T) {
	logger := zap.NewNop()
	config := RetryConfig{
		MaxRetries:        3,
		InitialBackoff:    10 * time.Millisecond,
		MaxBackoff:        100 * time.Millisecond,
		BackoffMultiplier: 2.0,
		Jitter:            0,
	}

	callCount := 0
	fn := func(_ context.Context) error {
		callCount++
		return errors.New("401 unauthorized") // Permanent, no retry
	}

	err := ExecuteWithRetry(context.Background(), fn, config, logger, "test")
	if err == nil {
		t.Error("expected error on permanent failure")
	}

	if callCount != 1 {
		t.Errorf("expected 1 call (no retry for permanent error), got %d", callCount)
	}
}

func TestExecuteWithRetry_ContextCancellation(t *testing.T) {
	logger := zap.NewNop()
	config := RetryConfig{
		MaxRetries:        5,
		InitialBackoff:    100 * time.Millisecond,
		MaxBackoff:        1 * time.Second,
		BackoffMultiplier: 2.0,
		Jitter:            0,
	}

	ctx, cancel := context.WithCancel(context.Background())

	callCount := 0
	fn := func(_ context.Context) error {
		callCount++
		if callCount == 2 {
			cancel() // Cancel after second attempt
		}

		return errors.New("503 service unavailable")
	}

	err := ExecuteWithRetry(ctx, fn, config, logger, "test")
	if !errors.Is(err, context.Canceled) {
		t.Errorf("expected context.Canceled, got %v", err)
	}
}

func TestDefaultRetryConfig(t *testing.T) {
	config := DefaultRetryConfig()

	if config.MaxRetries != 3 {
		t.Errorf("expected MaxRetries=3, got %d", config.MaxRetries)
	}

	if config.InitialBackoff != 1*time.Second {
		t.Errorf("expected InitialBackoff=1s, got %v", config.InitialBackoff)
	}

	if config.MaxBackoff != 30*time.Second {
		t.Errorf("expected MaxBackoff=30s, got %v", config.MaxBackoff)
	}

	if config.BackoffMultiplier != 2.0 {
		t.Errorf("expected BackoffMultiplier=2.0, got %v", config.BackoffMultiplier)
	}

	if config.Jitter != 0.2 {
		t.Errorf("expected Jitter=0.2, got %v", config.Jitter)
	}
}
