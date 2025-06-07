package middleware

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
)

func TestRecoveryMiddleware(t *testing.T) {
	logger, _ := zap.NewDevelopment()

	// Create a request
	req := httptest.NewRequest("GET", "/", nil)
	w := httptest.NewRecorder()

	// Create a handler that will panic
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("test panic")
	})

	// Apply the middleware
	RecoveryMiddleware(logger)(handler).ServeHTTP(w, req)

	// Check the response
	assert.Equal(t, http.StatusInternalServerError, w.Code)

	var response ErrorResponse
	err := json.NewDecoder(w.Body).Decode(&response)
	assert.NoError(t, err)
	assert.Equal(t, "Internal Server Error", response.Error)
	assert.Equal(t, http.StatusInternalServerError, response.Code)
	assert.Equal(t, "An unexpected error occurred", response.Message)
}

func TestErrorHandlerMiddleware(t *testing.T) {
	logger, _ := zap.NewDevelopment()

	// Create a request
	req := httptest.NewRequest("GET", "/", nil)
	w := httptest.NewRecorder()

	// Create a handler that returns an error
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ErrorResponse{
			Error:   "Bad Request",
			Code:    http.StatusBadRequest,
			Message: "test error",
		})
	})

	// Apply the middleware
	ErrorHandlerMiddleware(logger)(handler).ServeHTTP(w, req)

	// Check the response
	assert.Equal(t, http.StatusBadRequest, w.Code)

	var response ErrorResponse
	err := json.NewDecoder(w.Body).Decode(&response)
	assert.NoError(t, err)
	assert.Equal(t, "Bad Request", response.Error)
	assert.Equal(t, http.StatusBadRequest, response.Code)
	assert.Equal(t, "test error", response.Message)
}

func TestValidationMiddleware(t *testing.T) {
	logger, _ := zap.NewDevelopment()

	tests := []struct {
		name           string
		body           map[string]interface{}
		expectedStatus int
		expectedError  string
	}{
		{
			name: "valid request",
			body: map[string]interface{}{
				"video_id": "valid_video_id_123",
			},
			expectedStatus: http.StatusOK,
			expectedError:  "",
		},
		{
			name: "invalid video_id",
			body: map[string]interface{}{
				"video_id": "123",
			},
			expectedStatus: http.StatusBadRequest,
			expectedError:  "video_id: video_id must be between 5 and 64 characters.",
		},
		{
			name: "missing video_id",
			body: map[string]interface{}{
				"other_field": "value",
			},
			expectedStatus: http.StatusBadRequest,
			expectedError:  "video_id: video_id is required.",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create a request with the test body
			body, _ := json.Marshal(tt.body)
			req := httptest.NewRequest("POST", "/", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			// Create a handler that will be wrapped by the middleware
			handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
			})

			// Apply the middleware
			ValidationMiddleware(logger, &FetchRequest{})(handler).ServeHTTP(w, req)

			// Check the response
			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectedError != "" {
				var response ErrorResponse
				err := json.NewDecoder(w.Body).Decode(&response)
				assert.NoError(t, err)
				assert.Equal(t, tt.expectedError, response.Message)
			}
		})
	}
}
