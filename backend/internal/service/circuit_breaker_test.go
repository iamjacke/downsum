package service

import (
	"testing"
	"time"

	"go.uber.org/zap"
)

func TestCircuitBreaker_ClosedState(t *testing.T) {
	logger := zap.NewNop()
	config := DefaultCircuitBreakerConfig()
	cb := NewCircuitBreaker("test", config, logger)

	// Initially closed
	if cb.State() != CircuitClosed {
		t.Errorf("expected CircuitClosed, got %s", cb.State())
	}

	// Should allow requests in closed state
	if err := cb.Allow(); err != nil {
		t.Errorf("expected nil error in closed state, got %v", err)
	}
}

func TestCircuitBreaker_OpensAfterFailures(t *testing.T) {
	logger := zap.NewNop()
	config := CircuitBreakerConfig{
		FailureThreshold:    3,
		SuccessThreshold:    2,
		OpenTimeout:         1 * time.Second,
		HalfOpenMaxRequests: 1,
	}
	cb := NewCircuitBreaker("test", config, logger)

	// Record failures until threshold
	for i := 0; i < 3; i++ {
		_ = cb.Allow()
		cb.RecordFailure()
	}

	// Should be open now
	if cb.State() != CircuitOpen {
		t.Errorf("expected CircuitOpen after %d failures, got %s", 3, cb.State())
	}

	// Should reject requests
	err := cb.Allow()
	if err != ErrCircuitOpen {
		t.Errorf("expected ErrCircuitOpen, got %v", err)
	}
}

func TestCircuitBreaker_HalfOpenAfterTimeout(t *testing.T) {
	logger := zap.NewNop()
	config := CircuitBreakerConfig{
		FailureThreshold:    2,
		SuccessThreshold:    1,
		OpenTimeout:         50 * time.Millisecond,
		HalfOpenMaxRequests: 1,
	}
	cb := NewCircuitBreaker("test", config, logger)

	// Open the circuit
	_ = cb.Allow()
	cb.RecordFailure()
	_ = cb.Allow()
	cb.RecordFailure()

	if cb.State() != CircuitOpen {
		t.Errorf("expected CircuitOpen, got %s", cb.State())
	}

	// Wait for timeout
	time.Sleep(60 * time.Millisecond)

	// Should transition to half-open on Allow()
	err := cb.Allow()
	if err != nil {
		t.Errorf("expected nil error after timeout, got %v", err)
	}

	if cb.State() != CircuitHalfOpen {
		t.Errorf("expected CircuitHalfOpen, got %s", cb.State())
	}
}

func TestCircuitBreaker_ClosesAfterSuccesses(t *testing.T) {
	logger := zap.NewNop()
	config := CircuitBreakerConfig{
		FailureThreshold:    2,
		SuccessThreshold:    2,
		OpenTimeout:         50 * time.Millisecond,
		HalfOpenMaxRequests: 2,
	}
	cb := NewCircuitBreaker("test", config, logger)

	// Open the circuit
	_ = cb.Allow()
	cb.RecordFailure()
	_ = cb.Allow()
	cb.RecordFailure()

	// Wait for timeout to transition to half-open
	time.Sleep(60 * time.Millisecond)

	_ = cb.Allow()

	// Record successes in half-open
	cb.RecordSuccess()
	_ = cb.Allow()
	cb.RecordSuccess()

	// Should be closed now
	if cb.State() != CircuitClosed {
		t.Errorf("expected CircuitClosed after successes, got %s", cb.State())
	}
}

func TestCircuitBreaker_ReopensOnHalfOpenFailure(t *testing.T) {
	logger := zap.NewNop()
	config := CircuitBreakerConfig{
		FailureThreshold:    2,
		SuccessThreshold:    2,
		OpenTimeout:         50 * time.Millisecond,
		HalfOpenMaxRequests: 1,
	}
	cb := NewCircuitBreaker("test", config, logger)

	// Open the circuit
	_ = cb.Allow()
	cb.RecordFailure()
	_ = cb.Allow()
	cb.RecordFailure()

	// Wait for timeout to transition to half-open
	time.Sleep(60 * time.Millisecond)

	_ = cb.Allow()

	// Record failure in half-open
	cb.RecordFailure()

	// Should be open again
	if cb.State() != CircuitOpen {
		t.Errorf("expected CircuitOpen after half-open failure, got %s", cb.State())
	}
}

func TestCircuitBreaker_Stats(t *testing.T) {
	logger := zap.NewNop()
	config := DefaultCircuitBreakerConfig()
	cb := NewCircuitBreaker("test-provider", config, logger)

	// Record some activity
	_ = cb.Allow()
	cb.RecordSuccess()
	_ = cb.Allow()
	cb.RecordFailure()
	_ = cb.Allow()
	cb.RecordSuccess()

	stats := cb.Stats()

	if stats.Name != "test-provider" {
		t.Errorf("expected name 'test-provider', got '%s'", stats.Name)
	}

	if stats.TotalRequests != 3 {
		t.Errorf("expected 3 total requests, got %d", stats.TotalRequests)
	}

	if stats.TotalSuccesses != 2 {
		t.Errorf("expected 2 successes, got %d", stats.TotalSuccesses)
	}

	if stats.TotalFailures != 1 {
		t.Errorf("expected 1 failure, got %d", stats.TotalFailures)
	}
}

func TestCircuitBreaker_Reset(t *testing.T) {
	logger := zap.NewNop()
	config := CircuitBreakerConfig{
		FailureThreshold:    2,
		SuccessThreshold:    1,
		OpenTimeout:         1 * time.Second,
		HalfOpenMaxRequests: 1,
	}
	cb := NewCircuitBreaker("test", config, logger)

	// Open the circuit
	_ = cb.Allow()
	cb.RecordFailure()
	_ = cb.Allow()
	cb.RecordFailure()

	if cb.State() != CircuitOpen {
		t.Errorf("expected CircuitOpen, got %s", cb.State())
	}

	// Reset
	cb.Reset()

	// Should be closed
	if cb.State() != CircuitClosed {
		t.Errorf("expected CircuitClosed after reset, got %s", cb.State())
	}

	// Should allow requests
	if err := cb.Allow(); err != nil {
		t.Errorf("expected nil error after reset, got %v", err)
	}
}

func TestCircuitState_String(t *testing.T) {
	tests := []struct {
		state    CircuitState
		expected string
	}{
		{CircuitClosed, "closed"},
		{CircuitOpen, "open"},
		{CircuitHalfOpen, "half-open"},
		{CircuitState(99), "unknown"},
	}

	for _, tt := range tests {
		result := tt.state.String()
		if result != tt.expected {
			t.Errorf("CircuitState(%d).String() = %s, expected %s", tt.state, result, tt.expected)
		}
	}
}
