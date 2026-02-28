// Package apperr provides typed application errors with HTTP status codes.
package apperr

import (
	"errors"
	"fmt"
	"net/http"
)

// Code identifies the category of an application error.
type Code string

// Application error codes identifying the category of each error.
const (
	CodeNotFound     Code = "NOT_FOUND"
	CodeUnauthorized Code = "UNAUTHORIZED"
	CodeForbidden    Code = "FORBIDDEN"
	CodeValidation   Code = "VALIDATION"
	CodeConflict     Code = "CONFLICT"
	CodeInternal     Code = "INTERNAL"
	CodeRateLimit    Code = "RATE_LIMIT"
	CodeBadRequest   Code = "BAD_REQUEST"
)

// AppError is a structured application error that carries an HTTP status code.
type AppError struct {
	Code    Code
	Message string
	Err     error
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %s: %v", e.Code, e.Message, e.Err)
	}

	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

func (e *AppError) Unwrap() error {
	return e.Err
}

// HTTPStatus returns the HTTP status code corresponding to the error code.
func (e *AppError) HTTPStatus() int {
	switch e.Code {
	case CodeNotFound:
		return http.StatusNotFound
	case CodeUnauthorized:
		return http.StatusUnauthorized
	case CodeForbidden:
		return http.StatusForbidden
	case CodeValidation, CodeBadRequest:
		return http.StatusBadRequest
	case CodeConflict:
		return http.StatusConflict
	case CodeRateLimit:
		return http.StatusTooManyRequests
	default:
		return http.StatusInternalServerError
	}
}

// New creates a new AppError with the given code and message.
func New(code Code, message string) *AppError {
	return &AppError{Code: code, Message: message}
}

// Wrap wraps an existing error with a code and message.
func Wrap(code Code, message string, err error) *AppError {
	return &AppError{Code: code, Message: message, Err: err}
}

// NotFound returns an AppError with CodeNotFound.
func NotFound(message string) *AppError {
	return New(CodeNotFound, message)
}

// Unauthorized returns an AppError with CodeUnauthorized.
func Unauthorized(message string) *AppError {
	return New(CodeUnauthorized, message)
}

// Forbidden returns an AppError with CodeForbidden.
func Forbidden(message string) *AppError {
	return New(CodeForbidden, message)
}

// Validation returns an AppError with CodeValidation.
func Validation(message string) *AppError {
	return New(CodeValidation, message)
}

// Internal returns an AppError with CodeInternal.
func Internal(message string, err error) *AppError {
	return Wrap(CodeInternal, message, err)
}

// BadRequest returns an AppError with CodeBadRequest.
func BadRequest(message string) *AppError {
	return New(CodeBadRequest, message)
}

// IsCode reports whether err (or any error in its chain) is an *AppError with
// the given code.
func IsCode(err error, code Code) bool {
	var ae *AppError

	if errors.As(err, &ae) {
		return ae.Code == code
	}

	return false
}
