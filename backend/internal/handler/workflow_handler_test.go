package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Jacke/downsum/internal/model"
	"github.com/Jacke/downsum/internal/workflow"
	"github.com/Jacke/downsum/internal/workflow/source"
	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.uber.org/zap"
)

// MockWorkflowManager is a mock implementation of workflow.Manager
type MockWorkflowManager struct {
	mock.Mock
}

func (m *MockWorkflowManager) ProcessYouTube(ctx context.Context, req workflow.ProcessYouTubeRequest) (string, error) {
	args := m.Called(ctx, req)
	return args.String(0), args.Error(1)
}

func (m *MockWorkflowManager) ProcessPDF(ctx context.Context, req workflow.ProcessPDFRequest) (string, error) {
	args := m.Called(ctx, req)
	return args.String(0), args.Error(1)
}

func (m *MockWorkflowManager) ProcessURL(ctx context.Context, req workflow.ProcessURLRequest) (string, error) {
	args := m.Called(ctx, req)
	return args.String(0), args.Error(1)
}

func (m *MockWorkflowManager) AddToNotebook(ctx context.Context, req workflow.AddToNotebookRequest) (string, error) {
	args := m.Called(ctx, req)
	return args.String(0), args.Error(1)
}

func (m *MockWorkflowManager) GetWorkflowStatus(ctx context.Context, instanceID string) (*workflow.WorkflowStatus, error) {
	args := m.Called(ctx, instanceID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}

	return args.Get(0).(*workflow.WorkflowStatus), args.Error(1)
}

func (m *MockWorkflowManager) GetWorkflowResult(ctx context.Context, instanceID string, timeout time.Duration) (interface{}, error) {
	args := m.Called(ctx, instanceID, timeout)
	return args.Get(0), args.Error(1)
}

func (m *MockWorkflowManager) CancelWorkflow(ctx context.Context, instanceID string) error {
	args := m.Called(ctx, instanceID)
	return args.Error(0)
}

// MockNotebookService is a mock implementation of service.NotebookService
type MockNotebookService struct {
	mock.Mock
}

func (m *MockNotebookService) GetNotebook(ctx context.Context, notebookID, userID string) (*model.Notebook, error) {
	args := m.Called(ctx, notebookID, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}

	return args.Get(0).(*model.Notebook), args.Error(1)
}

func (m *MockNotebookService) AddSource(ctx context.Context, input interface{}) (*model.NotebookSource, error) {
	args := m.Called(ctx, input)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}

	return args.Get(0).(*model.NotebookSource), args.Error(1)
}

func TestWorkflowHandler_ProcessYouTube(t *testing.T) {
	logger := zap.NewNop()

	// Test manager unavailable (handler checks this first)
	t.Run("manager unavailable", func(t *testing.T) {
		handler := NewWorkflowHandler(nil, logger)

		body, _ := json.Marshal(ProcessYouTubeRequest{})
		req := httptest.NewRequest(http.MethodPost, "/api/v1/workflows/youtube", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")

		rr := httptest.NewRecorder()
		handler.ProcessYouTube(rr, req)

		assert.Equal(t, http.StatusServiceUnavailable, rr.Code)

		var resp WorkflowResponse

		err := json.NewDecoder(rr.Body).Decode(&resp)
		assert.NoError(t, err)
		assert.False(t, resp.Success)
		assert.Contains(t, resp.Error, "Workflow manager not available")
	})

	// Test invalid JSON
	t.Run("invalid JSON", func(t *testing.T) {
		handler := NewWorkflowHandler(nil, logger)

		req := httptest.NewRequest(http.MethodPost, "/api/v1/workflows/youtube", bytes.NewReader([]byte("invalid{")))
		req.Header.Set("Content-Type", "application/json")

		rr := httptest.NewRecorder()
		handler.ProcessYouTube(rr, req)

		// Manager check happens first
		assert.Equal(t, http.StatusServiceUnavailable, rr.Code)
	})
}

func TestWorkflowHandler_ProcessPDF(t *testing.T) {
	logger := zap.NewNop()

	t.Run("manager unavailable", func(t *testing.T) {
		handler := NewWorkflowHandler(nil, logger)

		body, _ := json.Marshal(ProcessPDFRequest{})
		req := httptest.NewRequest(http.MethodPost, "/api/v1/workflows/pdf", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")

		rr := httptest.NewRecorder()
		handler.ProcessPDF(rr, req)

		assert.Equal(t, http.StatusServiceUnavailable, rr.Code)

		var resp WorkflowResponse

		err := json.NewDecoder(rr.Body).Decode(&resp)
		assert.NoError(t, err)
		assert.False(t, resp.Success)
		assert.Contains(t, resp.Error, "Workflow manager not available")
	})
}

func TestWorkflowHandler_ProcessURL(t *testing.T) {
	logger := zap.NewNop()

	t.Run("manager unavailable", func(t *testing.T) {
		handler := NewWorkflowHandler(nil, logger)

		body, _ := json.Marshal(ProcessURLRequest{})
		req := httptest.NewRequest(http.MethodPost, "/api/v1/workflows/url", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")

		rr := httptest.NewRecorder()
		handler.ProcessURL(rr, req)

		assert.Equal(t, http.StatusServiceUnavailable, rr.Code)

		var resp WorkflowResponse

		err := json.NewDecoder(rr.Body).Decode(&resp)
		assert.NoError(t, err)
		assert.False(t, resp.Success)
		assert.Contains(t, resp.Error, "Workflow manager not available")
	})
}

func TestWorkflowHandler_AddToNotebook(t *testing.T) {
	logger := zap.NewNop()

	t.Run("manager unavailable", func(t *testing.T) {
		handler := NewWorkflowHandler(nil, logger)

		body, _ := json.Marshal(AddToNotebookRequest{})
		req := httptest.NewRequest(http.MethodPost, "/api/v1/workflows/notebook/add", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")

		rr := httptest.NewRecorder()
		handler.AddToNotebook(rr, req)

		assert.Equal(t, http.StatusServiceUnavailable, rr.Code)

		var resp WorkflowResponse

		err := json.NewDecoder(rr.Body).Decode(&resp)
		assert.NoError(t, err)
		assert.False(t, resp.Success)
		assert.Contains(t, resp.Error, "Workflow manager not available")
	})
}

func TestWorkflowHandler_GetWorkflowStatus(t *testing.T) {
	logger := zap.NewNop()

	t.Run("manager unavailable", func(t *testing.T) {
		handler := NewWorkflowHandler(nil, logger)

		req := httptest.NewRequest(http.MethodGet, "/api/v1/workflows/test-instance-123", nil)

		// Set up chi URL params
		rctx := chi.NewRouteContext()
		rctx.URLParams.Add("instanceID", "test-instance-123")
		req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

		rr := httptest.NewRecorder()
		handler.GetWorkflowStatus(rr, req)

		assert.Equal(t, http.StatusServiceUnavailable, rr.Code)

		var resp WorkflowResponse

		err := json.NewDecoder(rr.Body).Decode(&resp)
		assert.NoError(t, err)
		assert.False(t, resp.Success)
		assert.Contains(t, resp.Error, "Workflow manager not available")
	})
}

func TestWorkflowHandler_CancelWorkflow(t *testing.T) {
	logger := zap.NewNop()

	t.Run("manager unavailable", func(t *testing.T) {
		handler := NewWorkflowHandler(nil, logger)

		req := httptest.NewRequest(http.MethodPost, "/api/v1/workflows/test-instance-123/cancel", nil)

		// Set up chi URL params
		rctx := chi.NewRouteContext()
		rctx.URLParams.Add("instanceID", "test-instance-123")
		req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

		rr := httptest.NewRecorder()
		handler.CancelWorkflow(rr, req)

		assert.Equal(t, http.StatusServiceUnavailable, rr.Code)

		var resp WorkflowResponse

		err := json.NewDecoder(rr.Body).Decode(&resp)
		assert.NoError(t, err)
		assert.False(t, resp.Success)
		assert.Contains(t, resp.Error, "Workflow manager not available")
	})
}

func TestExtractNotebookIDFromInstanceID(t *testing.T) {
	tests := []struct {
		name       string
		instanceID string
		expected   string
	}{
		{
			name:       "youtube workflow",
			instanceID: "youtube__550e8400-e29b-41d4-a716-446655440000__dQw4w9WgXcQ",
			expected:   "550e8400-e29b-41d4-a716-446655440000",
		},
		{
			name:       "pdf workflow",
			instanceID: "pdf__550e8400-e29b-41d4-a716-446655440000__12345678",
			expected:   "550e8400-e29b-41d4-a716-446655440000",
		},
		{
			name:       "add workflow",
			instanceID: "add__550e8400-e29b-41d4-a716-446655440000__youtube__12345678",
			expected:   "550e8400-e29b-41d4-a716-446655440000",
		},
		{
			name:       "invalid format - single part",
			instanceID: "invalid",
			expected:   "",
		},
		{
			name:       "empty string",
			instanceID: "",
			expected:   "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := extractNotebookIDFromInstanceID(tt.instanceID)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestValidSourceTypes(t *testing.T) {
	// Test that all expected source types are valid
	validTypes := []source.SourceType{
		source.SourceTypeYouTube,
		source.SourceTypePDF,
		source.SourceTypeTXT,
		source.SourceTypeURL,
	}

	for _, st := range validTypes {
		t.Run(string(st), func(t *testing.T) {
			// Verify the source type constant is not empty
			assert.NotEmpty(t, string(st))
		})
	}
}
