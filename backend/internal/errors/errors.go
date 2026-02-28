// Package errors defines application-level error types, sentinel errors, and
// helper functions for categorising and inspecting errors throughout the
// downsum backend.
package errors

import (
	"errors"
	"fmt"
	"time"
)

// Sentinel errors for common cases
var (
	// ErrNotFound indicates that the requested resource was not found
	ErrNotFound = errors.New("resource not found")

	// ErrAlreadyExists indicates that the resource already exists
	ErrAlreadyExists = errors.New("resource already exists")

	// ErrInvalidInput indicates invalid input data
	ErrInvalidInput = errors.New("invalid input")

	// ErrUnauthorized indicates unauthorized access
	ErrUnauthorized = errors.New("unauthorized")

	// ErrForbidden indicates forbidden access
	ErrForbidden = errors.New("forbidden")

	// ErrInternal indicates an internal server error
	ErrInternal = errors.New("internal server error")

	// ErrTimeout indicates operation timeout
	ErrTimeout = errors.New("operation timeout")

	// ErrStorageUnavailable indicates storage is unavailable
	ErrStorageUnavailable = errors.New("storage unavailable")

	// ErrExternalService indicates external service error
	ErrExternalService = errors.New("external service error")
)

// ErrorType represents the type of error
type ErrorType string

const (
	// ErrorTypeValidation represents validation errors
	ErrorTypeValidation ErrorType = "validation_error"
	// ErrorTypeNotFound represents not found errors
	ErrorTypeNotFound ErrorType = "not_found_error"
	// ErrorTypeStorage represents storage errors
	ErrorTypeStorage ErrorType = "storage_error"
	// ErrorTypeExternal represents external service errors
	ErrorTypeExternal ErrorType = "external_error"
	// ErrorTypeInternal represents internal errors
	ErrorTypeInternal ErrorType = "internal_error"
	// ErrorTypeAuth represents authentication errors
	ErrorTypeAuth ErrorType = "auth_error"
	// ErrorTypeRateLimit represents rate limiting errors
	ErrorTypeRateLimit ErrorType = "rate_limit_error"
)

// AppError represents an application error
type AppError struct {
	Type      ErrorType
	Message   string
	Err       error
	Context   map[string]interface{}
	Timestamp time.Time
	Code      int
}

// Error implements the error interface
func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %s (%v)", e.Type, e.Message, e.Err)
	}

	return fmt.Sprintf("%s: %s", e.Type, e.Message)
}

// Unwrap returns the wrapped error
func (e *AppError) Unwrap() error {
	return e.Err
}

// WithContext adds context to the error
func (e *AppError) WithContext(key string, value interface{}) *AppError {
	if e.Context == nil {
		e.Context = make(map[string]interface{})
	}

	e.Context[key] = value

	return e
}

// WithCode sets the error code
func (e *AppError) WithCode(code int) *AppError {
	e.Code = code
	return e
}

// NewValidationError creates a new validation error
func NewValidationError(message string, err error) *AppError {
	return &AppError{
		Type:      ErrorTypeValidation,
		Message:   message,
		Err:       err,
		Timestamp: time.Now(),
		Code:      400,
	}
}

// NewNotFoundError creates a new not found error
func NewNotFoundError(message string, err error) *AppError {
	return &AppError{
		Type:      ErrorTypeNotFound,
		Message:   message,
		Err:       err,
		Timestamp: time.Now(),
		Code:      404,
	}
}

// NewStorageError creates a new storage error
func NewStorageError(message string, err error) *AppError {
	return &AppError{
		Type:      ErrorTypeStorage,
		Message:   message,
		Err:       err,
		Timestamp: time.Now(),
		Code:      500,
	}
}

// NewExternalError creates a new external service error
func NewExternalError(message string, err error) *AppError {
	return &AppError{
		Type:      ErrorTypeExternal,
		Message:   message,
		Err:       err,
		Timestamp: time.Now(),
		Code:      502,
	}
}

// NewInternalError creates a new internal error
func NewInternalError(message string, err error) *AppError {
	return &AppError{
		Type:      ErrorTypeInternal,
		Message:   message,
		Err:       err,
		Timestamp: time.Now(),
		Code:      500,
	}
}

// NewAuthError creates a new authentication error
func NewAuthError(message string, err error) *AppError {
	return &AppError{
		Type:      ErrorTypeAuth,
		Message:   message,
		Err:       err,
		Timestamp: time.Now(),
		Code:      401,
	}
}

// NewRateLimitError creates a new rate limit error
func NewRateLimitError(message string, err error) *AppError {
	return &AppError{
		Type:      ErrorTypeRateLimit,
		Message:   message,
		Err:       err,
		Timestamp: time.Now(),
		Code:      429,
	}
}

// IsNotFound checks if error is a not found error
func IsNotFound(err error) bool {
	if err == nil {
		return false
	}

	if errors.Is(err, ErrNotFound) {
		return true
	}

	var appErr *AppError

	if errors.As(err, &appErr) {
		return appErr.Type == ErrorTypeNotFound
	}

	return false
}

// IsValidation checks if error is a validation error
func IsValidation(err error) bool {
	if err == nil {
		return false
	}

	var appErr *AppError

	if errors.As(err, &appErr) {
		return appErr.Type == ErrorTypeValidation
	}

	return false
}

// IsInternal checks if error is an internal error
func IsInternal(err error) bool {
	if err == nil {
		return false
	}

	if errors.Is(err, ErrInternal) {
		return true
	}

	var appErr *AppError

	if errors.As(err, &appErr) {
		return appErr.Type == ErrorTypeInternal
	}

	return false
}

// IsAuth checks if error is an authentication error
func IsAuth(err error) bool {
	if err == nil {
		return false
	}

	if errors.Is(err, ErrUnauthorized) || errors.Is(err, ErrForbidden) {
		return true
	}

	var appErr *AppError

	if errors.As(err, &appErr) {
		return appErr.Type == ErrorTypeAuth
	}

	return false
}

// GetHTTPStatusCode returns HTTP status code for error
func GetHTTPStatusCode(err error) int {
	if err == nil {
		return 200
	}

	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr.Code
	}

	// Fallback to standard errors
	switch {
	case errors.Is(err, ErrNotFound):
		return 404
	case errors.Is(err, ErrInvalidInput):
		return 400
	case errors.Is(err, ErrUnauthorized):
		return 401
	case errors.Is(err, ErrForbidden):
		return 403
	case errors.Is(err, ErrTimeout):
		return 408
	case errors.Is(err, ErrExternalService):
		return 502
	default:
		return 500
	}
}
