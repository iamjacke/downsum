package worker

import (
	"errors"
	"time"
)

// TODO: Expand error taxonomy to avoid string matching and tune heal backoffs per provider.

// HealPlan describes how to reschedule a failed task.
type HealPlan struct {
	Task        *Task
	Delay       time.Duration
	MaxAttempts int
}

// TaskFailure classifies task errors for retry and heal logic.
type TaskFailure struct {
	Err       error
	Retryable bool
	Heal      *HealPlan
}

func (e *TaskFailure) Error() string {
	if e == nil || e.Err == nil {
		return "task failed"
	}

	return e.Err.Error()
}

func (e *TaskFailure) Unwrap() error {
	if e == nil {
		return nil
	}

	return e.Err
}

// Retryable wraps an error as retryable.
func Retryable(err error) error {
	return &TaskFailure{Err: err, Retryable: true}
}

// NonRetryable wraps an error as non-retryable.
func NonRetryable(err error) error {
	return &TaskFailure{Err: err, Retryable: false}
}

// WithHeal attaches a heal plan to a task error.
func WithHeal(err error, plan HealPlan) error {
	failure := ensureTaskFailure(err)
	failure.Heal = &plan

	return failure
}

// AsTaskFailure extracts TaskFailure if present.
func AsTaskFailure(err error) (*TaskFailure, bool) {
	if err == nil {
		return nil, false
	}

	var failure *TaskFailure

	if errors.As(err, &failure) {
		return failure, true
	}

	return nil, false
}

func ensureTaskFailure(err error) *TaskFailure {
	if err == nil {
		return &TaskFailure{Err: errors.New("task failed"), Retryable: true}
	}

	if failure, ok := AsTaskFailure(err); ok {
		return failure
	}

	return &TaskFailure{Err: err, Retryable: true}
}
