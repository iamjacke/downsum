package handler

import (
	"encoding/json"
	"net/http"
	"regexp"

	"go.uber.org/zap"
)

// APIResponse is a standardized API response structure.
type APIResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   *APIError   `json:"error,omitempty"`
}

// APIError represents a structured error response.
type APIError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Details string `json:"details,omitempty"`
}

// Common error codes for consistent API responses.
const (
	ErrCodeBadRequest          = "BAD_REQUEST"
	ErrCodeUnauthorized        = "UNAUTHORIZED"
	ErrCodeForbidden           = "FORBIDDEN"
	ErrCodeNotFound            = "NOT_FOUND"
	ErrCodeConflict            = "CONFLICT"
	ErrCodeTooManyRequests     = "TOO_MANY_REQUESTS"
	ErrCodeInternalError       = "INTERNAL_ERROR"
	ErrCodeServiceUnavailable  = "SERVICE_UNAVAILABLE"
	ErrCodeInvalidVideoID      = "INVALID_VIDEO_ID"
	ErrCodeInvalidSubtitleID   = "INVALID_SUBTITLE_ID"
	ErrCodeValidationFailed    = "VALIDATION_FAILED"
)

// ResponseHelper provides utility methods for HTTP responses.
type ResponseHelper struct {
	logger *zap.Logger
}

// NewResponseHelper creates a new ResponseHelper.
func NewResponseHelper(logger *zap.Logger) *ResponseHelper {
	return &ResponseHelper{logger: logger}
}

// JSON sends a JSON response with the given status code.
func (h *ResponseHelper) JSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		if h.logger != nil {
			h.logger.Error("failed to encode JSON response", zap.Error(err))
		}
	}
}

// Success sends a successful JSON response.
func (h *ResponseHelper) Success(w http.ResponseWriter, data interface{}) {
	h.JSON(w, http.StatusOK, APIResponse{
		Success: true,
		Data:    data,
	})
}

// Created sends a 201 Created response.
func (h *ResponseHelper) Created(w http.ResponseWriter, data interface{}) {
	h.JSON(w, http.StatusCreated, APIResponse{
		Success: true,
		Data:    data,
	})
}

// Accepted sends a 202 Accepted response (for async operations).
func (h *ResponseHelper) Accepted(w http.ResponseWriter, data interface{}) {
	h.JSON(w, http.StatusAccepted, APIResponse{
		Success: true,
		Data:    data,
	})
}

// Error sends an error JSON response.
func (h *ResponseHelper) Error(w http.ResponseWriter, status int, code, message string) {
	h.JSON(w, status, APIResponse{
		Success: false,
		Error: &APIError{
			Code:    code,
			Message: message,
		},
	})
}

// ErrorWithDetails sends an error JSON response with additional details.
func (h *ResponseHelper) ErrorWithDetails(w http.ResponseWriter, status int, code, message, details string) {
	h.JSON(w, status, APIResponse{
		Success: false,
		Error: &APIError{
			Code:    code,
			Message: message,
			Details: details,
		},
	})
}

// BadRequest sends a 400 Bad Request response.
func (h *ResponseHelper) BadRequest(w http.ResponseWriter, message string) {
	h.Error(w, http.StatusBadRequest, ErrCodeBadRequest, message)
}

// Unauthorized sends a 401 Unauthorized response.
func (h *ResponseHelper) Unauthorized(w http.ResponseWriter, message string) {
	h.Error(w, http.StatusUnauthorized, ErrCodeUnauthorized, message)
}

// Forbidden sends a 403 Forbidden response.
func (h *ResponseHelper) Forbidden(w http.ResponseWriter, message string) {
	h.Error(w, http.StatusForbidden, ErrCodeForbidden, message)
}

// NotFound sends a 404 Not Found response.
func (h *ResponseHelper) NotFound(w http.ResponseWriter, message string) {
	h.Error(w, http.StatusNotFound, ErrCodeNotFound, message)
}

// Conflict sends a 409 Conflict response.
func (h *ResponseHelper) Conflict(w http.ResponseWriter, message string) {
	h.Error(w, http.StatusConflict, ErrCodeConflict, message)
}

// TooManyRequests sends a 429 Too Many Requests response.
func (h *ResponseHelper) TooManyRequests(w http.ResponseWriter, message string) {
	h.Error(w, http.StatusTooManyRequests, ErrCodeTooManyRequests, message)
}

// InternalError sends a 500 Internal Server Error response.
func (h *ResponseHelper) InternalError(w http.ResponseWriter, message string) {
	h.Error(w, http.StatusInternalServerError, ErrCodeInternalError, message)
}

// ServiceUnavailable sends a 503 Service Unavailable response.
func (h *ResponseHelper) ServiceUnavailable(w http.ResponseWriter, message string) {
	h.Error(w, http.StatusServiceUnavailable, ErrCodeServiceUnavailable, message)
}

// ============================================================================
// Validation helpers
// ============================================================================

var (
	// YouTube video ID: 11 characters, alphanumeric + _ -
	videoIDRegex = regexp.MustCompile(`^[a-zA-Z0-9_-]{11}$`)
	// UUID format for internal IDs
	uuidRegex = regexp.MustCompile(`^[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}$`)
)

// ValidateVideoID checks if the given string is a valid YouTube video ID.
func ValidateVideoID(videoID string) bool {
	return videoIDRegex.MatchString(videoID)
}

// ValidateUUID checks if the given string is a valid UUID.
func ValidateUUID(id string) bool {
	return uuidRegex.MatchString(id)
}

// ValidateNotEmpty checks if the given string is not empty.
func ValidateNotEmpty(s string) bool {
	return s != ""
}

// RequireVideoID extracts and validates video ID from URL param.
// Returns empty string and writes error response if invalid.
func RequireVideoID(w http.ResponseWriter, videoID string, h *ResponseHelper) string {
	if videoID == "" {
		h.BadRequest(w, "video ID is required")
		return ""
	}

	if !ValidateVideoID(videoID) {
		h.ErrorWithDetails(w, http.StatusBadRequest, ErrCodeInvalidVideoID,
			"invalid video ID format",
			"video ID must be exactly 11 characters (alphanumeric, underscore, or hyphen)")

		return ""
	}

	return videoID
}

// RequireUUID extracts and validates UUID from URL param.
// Returns empty string and writes error response if invalid.
func RequireUUID(w http.ResponseWriter, id, paramName string, h *ResponseHelper) string {
	if id == "" {
		h.BadRequest(w, paramName+" is required")
		return ""
	}

	if !ValidateUUID(id) {
		h.ErrorWithDetails(w, http.StatusBadRequest, ErrCodeValidationFailed,
			"invalid "+paramName+" format",
			paramName+" must be a valid UUID")

		return ""
	}

	return id
}

// ============================================================================
// Standalone helper functions for use without ResponseHelper instance
// ============================================================================

// RespondJSON sends a JSON response (standalone function).
func RespondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

// RespondError sends a standardized error response (standalone function).
func RespondError(w http.ResponseWriter, status int, code, message string) {
	RespondJSON(w, status, APIResponse{
		Success: false,
		Error: &APIError{
			Code:    code,
			Message: message,
		},
	})
}

// RespondSuccess sends a successful response (standalone function).
func RespondSuccess(w http.ResponseWriter, data interface{}) {
	RespondJSON(w, http.StatusOK, APIResponse{
		Success: true,
		Data:    data,
	})
}
