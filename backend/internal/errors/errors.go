package errors

import (
	"fmt"
	"time"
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
