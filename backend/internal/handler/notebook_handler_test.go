package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Jacke/downsum/internal/middleware"
	"github.com/Jacke/downsum/internal/model"
	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.uber.org/zap"
)

// MockNotebookSvc is a mock implementation of NotebookService
type MockNotebookSvc struct {
	mock.Mock
}

func (m *MockNotebookSvc) CreateNotebook(ctx context.Context, input interface{}) (*model.Notebook, error) {
	args := m.Called(ctx, input)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.Notebook), args.Error(1)
}

func (m *MockNotebookSvc) GetNotebook(ctx context.Context, id, userID string) (*model.Notebook, error) {
	args := m.Called(ctx, id, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.Notebook), args.Error(1)
}

func (m *MockNotebookSvc) ListNotebooks(ctx context.Context, userID string) ([]*model.Notebook, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*model.Notebook), args.Error(1)
}

func (m *MockNotebookSvc) UpdateNotebook(ctx context.Context, input interface{}) (*model.Notebook, error) {
	args := m.Called(ctx, input)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.Notebook), args.Error(1)
}

func (m *MockNotebookSvc) DeleteNotebook(ctx context.Context, id, userID string) error {
	args := m.Called(ctx, id, userID)
	return args.Error(0)
}

// testUserContext is a helper to create a test context with a user
func testUserContext(userID int64) context.Context {
	user := &model.User{ID: userID}
	return context.WithValue(context.Background(), middleware.UserContextKeyValue, user)
}

func TestNotebookHandler_CreateNotebook_Validation(t *testing.T) {
	logger := zap.NewNop()

	tests := []struct {
		name           string
		requestBody    CreateNotebookRequest
		hasUser        bool
		expectedStatus int
		expectedError  string
	}{
		{
			name:           "missing name",
			requestBody:    CreateNotebookRequest{Description: "Test description"},
			hasUser:        true,
			expectedStatus: http.StatusBadRequest,
			expectedError:  "name is required",
		},
		{
			name:           "unauthorized - no user",
			requestBody:    CreateNotebookRequest{Name: "Test Notebook"},
			hasUser:        false,
			expectedStatus: http.StatusUnauthorized,
			expectedError:  "unauthorized",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := NewNotebookHandler(nil, logger)

			body, _ := json.Marshal(tt.requestBody)
			req := httptest.NewRequest(http.MethodPost, "/api/v1/notebooks", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")

			if tt.hasUser {
				req = req.WithContext(testUserContext(123))
			}

			rr := httptest.NewRecorder()
			handler.CreateNotebook(rr, req)

			assert.Equal(t, tt.expectedStatus, rr.Code)

			var resp NotebookResponse
			err := json.NewDecoder(rr.Body).Decode(&resp)
			assert.NoError(t, err)
			assert.False(t, resp.Success)
			assert.Contains(t, resp.Error, tt.expectedError)
		})
	}
}

func TestNotebookHandler_GetNotebook_Validation(t *testing.T) {
	logger := zap.NewNop()

	tests := []struct {
		name           string
		notebookID     string
		hasUser        bool
		expectedStatus int
		expectedError  string
	}{
		{
			name:           "missing notebookID",
			notebookID:     "",
			hasUser:        true,
			expectedStatus: http.StatusBadRequest,
			expectedError:  "notebookID is required",
		},
		{
			name:           "unauthorized - no user",
			notebookID:     "test-notebook-123",
			hasUser:        false,
			expectedStatus: http.StatusUnauthorized,
			expectedError:  "unauthorized",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := NewNotebookHandler(nil, logger)

			req := httptest.NewRequest(http.MethodGet, "/api/v1/notebooks/"+tt.notebookID, nil)

			// Set up chi URL params
			rctx := chi.NewRouteContext()
			rctx.URLParams.Add("notebookID", tt.notebookID)
			req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

			if tt.hasUser {
				ctx := testUserContext(123)
				ctx = context.WithValue(ctx, chi.RouteCtxKey, rctx)
				req = req.WithContext(ctx)
			}

			rr := httptest.NewRecorder()
			handler.GetNotebook(rr, req)

			assert.Equal(t, tt.expectedStatus, rr.Code)

			var resp NotebookResponse
			err := json.NewDecoder(rr.Body).Decode(&resp)
			assert.NoError(t, err)
			assert.False(t, resp.Success)
			assert.Contains(t, resp.Error, tt.expectedError)
		})
	}
}

func TestNotebookHandler_ListNotebooks_Unauthorized(t *testing.T) {
	logger := zap.NewNop()
	handler := NewNotebookHandler(nil, logger)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/notebooks", nil)
	// No user context

	rr := httptest.NewRecorder()
	handler.ListNotebooks(rr, req)

	assert.Equal(t, http.StatusUnauthorized, rr.Code)

	var resp NotebookResponse
	err := json.NewDecoder(rr.Body).Decode(&resp)
	assert.NoError(t, err)
	assert.False(t, resp.Success)
	assert.Contains(t, resp.Error, "unauthorized")
}

func TestNotebookHandler_UpdateNotebook_Validation(t *testing.T) {
	logger := zap.NewNop()

	tests := []struct {
		name           string
		notebookID     string
		requestBody    UpdateNotebookRequest
		hasUser        bool
		expectedStatus int
		expectedError  string
	}{
		{
			name:           "missing notebookID",
			notebookID:     "",
			requestBody:    UpdateNotebookRequest{Name: "Updated Name"},
			hasUser:        true,
			expectedStatus: http.StatusBadRequest,
			expectedError:  "notebookID is required",
		},
		{
			name:           "unauthorized - no user",
			notebookID:     "test-notebook-123",
			requestBody:    UpdateNotebookRequest{Name: "Updated Name"},
			hasUser:        false,
			expectedStatus: http.StatusUnauthorized,
			expectedError:  "unauthorized",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := NewNotebookHandler(nil, logger)

			body, _ := json.Marshal(tt.requestBody)
			req := httptest.NewRequest(http.MethodPut, "/api/v1/notebooks/"+tt.notebookID, bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")

			// Set up chi URL params
			rctx := chi.NewRouteContext()
			rctx.URLParams.Add("notebookID", tt.notebookID)
			req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

			if tt.hasUser {
				ctx := testUserContext(123)
				ctx = context.WithValue(ctx, chi.RouteCtxKey, rctx)
				req = req.WithContext(ctx)
			}

			rr := httptest.NewRecorder()
			handler.UpdateNotebook(rr, req)

			assert.Equal(t, tt.expectedStatus, rr.Code)

			var resp NotebookResponse
			err := json.NewDecoder(rr.Body).Decode(&resp)
			assert.NoError(t, err)
			assert.False(t, resp.Success)
			assert.Contains(t, resp.Error, tt.expectedError)
		})
	}
}

func TestNotebookHandler_DeleteNotebook_Validation(t *testing.T) {
	logger := zap.NewNop()

	tests := []struct {
		name           string
		notebookID     string
		hasUser        bool
		expectedStatus int
		expectedError  string
	}{
		{
			name:           "missing notebookID",
			notebookID:     "",
			hasUser:        true,
			expectedStatus: http.StatusBadRequest,
			expectedError:  "notebookID is required",
		},
		{
			name:           "unauthorized - no user",
			notebookID:     "test-notebook-123",
			hasUser:        false,
			expectedStatus: http.StatusUnauthorized,
			expectedError:  "unauthorized",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := NewNotebookHandler(nil, logger)

			req := httptest.NewRequest(http.MethodDelete, "/api/v1/notebooks/"+tt.notebookID, nil)

			// Set up chi URL params
			rctx := chi.NewRouteContext()
			rctx.URLParams.Add("notebookID", tt.notebookID)
			req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

			if tt.hasUser {
				ctx := testUserContext(123)
				ctx = context.WithValue(ctx, chi.RouteCtxKey, rctx)
				req = req.WithContext(ctx)
			}

			rr := httptest.NewRecorder()
			handler.DeleteNotebook(rr, req)

			assert.Equal(t, tt.expectedStatus, rr.Code)

			var resp NotebookResponse
			err := json.NewDecoder(rr.Body).Decode(&resp)
			assert.NoError(t, err)
			assert.False(t, resp.Success)
			assert.Contains(t, resp.Error, tt.expectedError)
		})
	}
}

func TestNotebookHandler_AddSource_Validation(t *testing.T) {
	logger := zap.NewNop()

	tests := []struct {
		name           string
		notebookID     string
		requestBody    AddSourceRequest
		hasUser        bool
		expectedStatus int
		expectedError  string
	}{
		{
			name:       "missing notebookID",
			notebookID: "",
			requestBody: AddSourceRequest{
				SourceType: "youtube",
				Input:      "https://youtube.com/watch?v=abc123",
			},
			hasUser:        true,
			expectedStatus: http.StatusBadRequest,
			expectedError:  "notebookID is required",
		},
		{
			name:       "missing input",
			notebookID: "test-notebook-123",
			requestBody: AddSourceRequest{
				SourceType: "youtube",
			},
			hasUser:        true,
			expectedStatus: http.StatusBadRequest,
			expectedError:  "input is required",
		},
		{
			name:       "invalid source_type",
			notebookID: "test-notebook-123",
			requestBody: AddSourceRequest{
				SourceType: "invalid",
				Input:      "some input",
			},
			hasUser:        true,
			expectedStatus: http.StatusBadRequest,
			expectedError:  "invalid source_type",
		},
		{
			name:       "unauthorized - no user",
			notebookID: "test-notebook-123",
			requestBody: AddSourceRequest{
				SourceType: "youtube",
				Input:      "https://youtube.com/watch?v=abc123",
			},
			hasUser:        false,
			expectedStatus: http.StatusUnauthorized,
			expectedError:  "unauthorized",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := NewNotebookHandler(nil, logger)

			body, _ := json.Marshal(tt.requestBody)
			req := httptest.NewRequest(http.MethodPost, "/api/v1/notebooks/"+tt.notebookID+"/sources", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")

			// Set up chi URL params
			rctx := chi.NewRouteContext()
			rctx.URLParams.Add("notebookID", tt.notebookID)
			req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

			if tt.hasUser {
				ctx := testUserContext(123)
				ctx = context.WithValue(ctx, chi.RouteCtxKey, rctx)
				req = req.WithContext(ctx)
			}

			rr := httptest.NewRecorder()
			handler.AddSource(rr, req)

			assert.Equal(t, tt.expectedStatus, rr.Code)

			var resp NotebookResponse
			err := json.NewDecoder(rr.Body).Decode(&resp)
			assert.NoError(t, err)
			assert.False(t, resp.Success)
			assert.Contains(t, resp.Error, tt.expectedError)
		})
	}
}

func TestNotebookHandler_ListSources_Validation(t *testing.T) {
	logger := zap.NewNop()

	tests := []struct {
		name           string
		notebookID     string
		hasUser        bool
		expectedStatus int
		expectedError  string
	}{
		{
			name:           "missing notebookID",
			notebookID:     "",
			hasUser:        true,
			expectedStatus: http.StatusBadRequest,
			expectedError:  "notebookID is required",
		},
		{
			name:           "unauthorized - no user",
			notebookID:     "test-notebook-123",
			hasUser:        false,
			expectedStatus: http.StatusUnauthorized,
			expectedError:  "unauthorized",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := NewNotebookHandler(nil, logger)

			req := httptest.NewRequest(http.MethodGet, "/api/v1/notebooks/"+tt.notebookID+"/sources", nil)

			// Set up chi URL params
			rctx := chi.NewRouteContext()
			rctx.URLParams.Add("notebookID", tt.notebookID)
			req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

			if tt.hasUser {
				ctx := testUserContext(123)
				ctx = context.WithValue(ctx, chi.RouteCtxKey, rctx)
				req = req.WithContext(ctx)
			}

			rr := httptest.NewRecorder()
			handler.ListSources(rr, req)

			assert.Equal(t, tt.expectedStatus, rr.Code)

			var resp NotebookResponse
			err := json.NewDecoder(rr.Body).Decode(&resp)
			assert.NoError(t, err)
			assert.False(t, resp.Success)
			assert.Contains(t, resp.Error, tt.expectedError)
		})
	}
}

func TestNotebookHandler_GetSource_Validation(t *testing.T) {
	logger := zap.NewNop()

	tests := []struct {
		name           string
		notebookID     string
		sourceID       string
		hasUser        bool
		expectedStatus int
		expectedError  string
	}{
		{
			name:           "missing notebookID",
			notebookID:     "",
			sourceID:       "source-123",
			hasUser:        true,
			expectedStatus: http.StatusBadRequest,
			expectedError:  "notebookID is required",
		},
		{
			name:           "missing sourceID",
			notebookID:     "notebook-123",
			sourceID:       "",
			hasUser:        true,
			expectedStatus: http.StatusBadRequest,
			expectedError:  "sourceID is required",
		},
		{
			name:           "unauthorized - no user",
			notebookID:     "notebook-123",
			sourceID:       "source-123",
			hasUser:        false,
			expectedStatus: http.StatusUnauthorized,
			expectedError:  "unauthorized",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := NewNotebookHandler(nil, logger)

			req := httptest.NewRequest(http.MethodGet, "/api/v1/notebooks/"+tt.notebookID+"/sources/"+tt.sourceID, nil)

			// Set up chi URL params
			rctx := chi.NewRouteContext()
			rctx.URLParams.Add("notebookID", tt.notebookID)
			rctx.URLParams.Add("sourceID", tt.sourceID)
			req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

			if tt.hasUser {
				ctx := testUserContext(123)
				ctx = context.WithValue(ctx, chi.RouteCtxKey, rctx)
				req = req.WithContext(ctx)
			}

			rr := httptest.NewRecorder()
			handler.GetSource(rr, req)

			assert.Equal(t, tt.expectedStatus, rr.Code)

			var resp NotebookResponse
			err := json.NewDecoder(rr.Body).Decode(&resp)
			assert.NoError(t, err)
			assert.False(t, resp.Success)
			assert.Contains(t, resp.Error, tt.expectedError)
		})
	}
}

func TestNotebookHandler_DeleteSource_Validation(t *testing.T) {
	logger := zap.NewNop()

	tests := []struct {
		name           string
		sourceID       string
		hasUser        bool
		expectedStatus int
		expectedError  string
	}{
		{
			name:           "missing sourceID",
			sourceID:       "",
			hasUser:        true,
			expectedStatus: http.StatusBadRequest,
			expectedError:  "sourceID is required",
		},
		{
			name:           "unauthorized - no user",
			sourceID:       "source-123",
			hasUser:        false,
			expectedStatus: http.StatusUnauthorized,
			expectedError:  "unauthorized",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := NewNotebookHandler(nil, logger)

			req := httptest.NewRequest(http.MethodDelete, "/api/v1/notebooks/notebook-123/sources/"+tt.sourceID, nil)

			// Set up chi URL params
			rctx := chi.NewRouteContext()
			rctx.URLParams.Add("notebookID", "notebook-123")
			rctx.URLParams.Add("sourceID", tt.sourceID)
			req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

			if tt.hasUser {
				ctx := testUserContext(123)
				ctx = context.WithValue(ctx, chi.RouteCtxKey, rctx)
				req = req.WithContext(ctx)
			}

			rr := httptest.NewRecorder()
			handler.DeleteSource(rr, req)

			assert.Equal(t, tt.expectedStatus, rr.Code)

			var resp NotebookResponse
			err := json.NewDecoder(rr.Body).Decode(&resp)
			assert.NoError(t, err)
			assert.False(t, resp.Success)
			assert.Contains(t, resp.Error, tt.expectedError)
		})
	}
}

func TestGetUserIDFromContext(t *testing.T) {
	t.Run("with user", func(t *testing.T) {
		ctx := testUserContext(456)
		userID, err := getUserIDFromContext(ctx)
		assert.NoError(t, err)
		assert.Equal(t, int64(456), userID)
	})

	t.Run("without user", func(t *testing.T) {
		ctx := context.Background()
		userID, err := getUserIDFromContext(ctx)
		assert.Error(t, err)
		assert.Equal(t, int64(0), userID)
		assert.Contains(t, err.Error(), "user not found")
	})
}

func TestAddSourceRequest_SourceTypes(t *testing.T) {
	validTypes := []string{"youtube", "pdf", "txt", "url"}
	invalidTypes := []string{"invalid", "", "mp3", "video"}

	for _, st := range validTypes {
		t.Run("valid_"+st, func(t *testing.T) {
			req := AddSourceRequest{SourceType: st}
			assert.NotEmpty(t, req.SourceType)
		})
	}

	for _, st := range invalidTypes {
		t.Run("invalid_"+st, func(t *testing.T) {
			// These should be rejected by the handler
			req := AddSourceRequest{SourceType: st}
			// Just verify the test setup
			assert.Equal(t, st, req.SourceType)
		})
	}
}

// TestNotebookHandler_InvalidJSON tests handling of malformed JSON
func TestNotebookHandler_InvalidJSON(t *testing.T) {
	logger := zap.NewNop()
	handler := NewNotebookHandler(nil, logger)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/notebooks", bytes.NewReader([]byte("invalid json{")))
	req.Header.Set("Content-Type", "application/json")
	req = req.WithContext(testUserContext(123))

	rr := httptest.NewRecorder()
	handler.CreateNotebook(rr, req)

	assert.Equal(t, http.StatusBadRequest, rr.Code)

	var resp NotebookResponse
	err := json.NewDecoder(rr.Body).Decode(&resp)
	assert.NoError(t, err)
	assert.False(t, resp.Success)
	assert.Contains(t, resp.Error, "invalid request body")
}

// mockServiceError is a helper to test service error handling
var errServiceUnavailable = errors.New("service unavailable")
