package middleware

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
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
	handler := http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {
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
	handler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(ErrorResponse{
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
			handler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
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

func TestAdminAuthMiddleware_NoCredentialsConfigured(t *testing.T) {
	logger, _ := zap.NewDevelopment()

	// Clear any existing env vars
	originalUsername := os.Getenv("ADMIN_USERNAME")
	originalPassword := os.Getenv("ADMIN_PASSWORD")
	originalEnv := os.Getenv("APP_ENV")

	defer func() {
		_ = os.Setenv("ADMIN_USERNAME", originalUsername)
		_ = os.Setenv("ADMIN_PASSWORD", originalPassword)
		_ = os.Setenv("APP_ENV", originalEnv)
	}()

	_ = os.Unsetenv("ADMIN_USERNAME")
	_ = os.Unsetenv("ADMIN_PASSWORD")

	tests := []struct {
		name           string
		appEnv         string
		expectedStatus int
		expectedBody   string
	}{
		{
			name:           "no credentials in development",
			appEnv:         "development",
			expectedStatus: http.StatusForbidden,
			expectedBody:   "Admin credentials not configured\n",
		},
		{
			name:           "no credentials in production",
			appEnv:         "production",
			expectedStatus: http.StatusForbidden,
			expectedBody:   "Admin access disabled\n",
		},
		{
			name:           "no credentials in PROD",
			appEnv:         "PROD",
			expectedStatus: http.StatusForbidden,
			expectedBody:   "Admin access disabled\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_ = os.Setenv("APP_ENV", tt.appEnv)

			config := &AdminAuthConfig{
				Username:            "",
				Password:            "",
				Logger:              logger,
				DisableInProduction: tt.appEnv == "production" || tt.appEnv == "PROD",
			}

			req := httptest.NewRequest("GET", "/admin", nil)
			w := httptest.NewRecorder()

			handler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusOK)
			})

			AdminAuthMiddlewareWithConfig(config)(handler).ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			assert.Equal(t, tt.expectedBody, w.Body.String())
		})
	}
}

func TestAdminAuthMiddleware_ValidCredentials(t *testing.T) {
	logger, _ := zap.NewDevelopment()

	config := &AdminAuthConfig{
		Username:            "testadmin",
		Password:            "testpassword",
		Logger:              logger,
		DisableInProduction: false,
	}

	tests := []struct {
		name           string
		username       string
		password       string
		expectedStatus int
	}{
		{
			name:           "valid credentials",
			username:       "testadmin",
			password:       "testpassword",
			expectedStatus: http.StatusOK,
		},
		{
			name:           "wrong username",
			username:       "wronguser",
			password:       "testpassword",
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "wrong password",
			username:       "testadmin",
			password:       "wrongpassword",
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "no credentials provided",
			username:       "",
			password:       "",
			expectedStatus: http.StatusUnauthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/admin", nil)

			if tt.username != "" || tt.password != "" {
				auth := base64.StdEncoding.EncodeToString([]byte(tt.username + ":" + tt.password))
				req.Header.Set("Authorization", "Basic "+auth)
			}

			w := httptest.NewRecorder()

			handler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusOK)
			})

			AdminAuthMiddlewareWithConfig(config)(handler).ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectedStatus == http.StatusUnauthorized {
				assert.Contains(t, w.Header().Get("WWW-Authenticate"), "Basic realm=")
			}
		})
	}
}

func TestAdminAuthConfig_IsConfigured(t *testing.T) {
	tests := []struct {
		name     string
		username string
		password string
		want     bool
	}{
		{
			name:     "both set",
			username: "admin",
			password: "password",
			want:     true,
		},
		{
			name:     "only username",
			username: "admin",
			password: "",
			want:     false,
		},
		{
			name:     "only password",
			username: "",
			password: "password",
			want:     false,
		},
		{
			name:     "neither set",
			username: "",
			password: "",
			want:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := &AdminAuthConfig{
				Username: tt.username,
				Password: tt.password,
			}
			assert.Equal(t, tt.want, config.IsConfigured())
		})
	}
}
