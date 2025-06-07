package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Jacke/downsub/internal/model"
	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.uber.org/zap"
)

// MockStatusService is a mock implementation of StatusService
type MockStatusService struct {
	mock.Mock
}

func (m *MockStatusService) GetSubtitleStatus(videoID string) *model.SubtitleProgress {
	args := m.Called(videoID)
	if args.Get(0) == nil {
		return nil
	}
	return args.Get(0).(*model.SubtitleProgress)
}

func (m *MockStatusService) GetSummaryStatus(subtitleID int64) *model.SummaryProgress {
	args := m.Called(subtitleID)
	if args.Get(0) == nil {
		return nil
	}
	return args.Get(0).(*model.SummaryProgress)
}

func (m *MockStatusService) UpdateSubtitleStatus(videoID string, status string, progress uint8, errorMsg string) {
	m.Called(videoID, status, progress, errorMsg)
}

func (m *MockStatusService) UpdateSummaryStatus(subtitleID int64, status string, progress uint8, errorMsg string) {
	m.Called(subtitleID, status, progress, errorMsg)
}

func TestGetSubtitleStatus(t *testing.T) {
	// Setup
	logger, _ := zap.NewDevelopment()
	mockService := new(MockStatusService)
	handler := NewStatusHandler(mockService, logger)

	// Test cases
	tests := []struct {
		name           string
		videoID        string
		mockStatus     *model.SubtitleProgress
		expectedStatus int
	}{
		{
			name:    "successful get",
			videoID: "test1",
			mockStatus: &model.SubtitleProgress{
				BaseStatus: model.BaseStatus{
					Type:      model.StatusTypeCompleted,
					Progress:  100,
					UpdatedAt: time.Now(),
				},
				VideoID: "test1",
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "not found",
			videoID:        "nonexistent",
			mockStatus:     nil,
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "missing video ID",
			videoID:        "",
			mockStatus:     nil,
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup mock
			mockService.On("GetSubtitleStatus", tt.videoID).Return(tt.mockStatus)

			// Create request
			req := httptest.NewRequest("GET", "/api/status/subtitle/"+tt.videoID, nil)
			rctx := chi.NewRouteContext()
			rctx.URLParams.Add("videoID", tt.videoID)
			req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
			w := httptest.NewRecorder()

			// Call handler
			handler.GetSubtitleStatus(w, req)

			// Assertions
			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.mockStatus != nil {
				var response model.SubtitleProgress
				err := json.NewDecoder(w.Body).Decode(&response)
				assert.NoError(t, err)
				assert.Equal(t, tt.mockStatus, &response)
			}
		})
	}
}

func TestGetSummaryStatus(t *testing.T) {
	// Setup
	logger, _ := zap.NewDevelopment()
	mockService := new(MockStatusService)
	handler := NewStatusHandler(mockService, logger)

	// Test cases
	tests := []struct {
		name           string
		subtitleID     string
		mockStatus     *model.SummaryProgress
		expectedStatus int
	}{
		{
			name:       "successful get",
			subtitleID: "1",
			mockStatus: &model.SummaryProgress{
				BaseStatus: model.BaseStatus{
					Type:      model.StatusTypeCompleted,
					Progress:  100,
					UpdatedAt: time.Now(),
				},
				SubtitleID: 1,
				Language:   "en",
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "not found",
			subtitleID:     "999",
			mockStatus:     nil,
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "invalid subtitle ID",
			subtitleID:     "invalid",
			mockStatus:     nil,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "missing subtitle ID",
			subtitleID:     "",
			mockStatus:     nil,
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup mock
			if tt.subtitleID != "invalid" && tt.subtitleID != "" {
				subtitleID := int64(1)
				if tt.subtitleID == "999" {
					subtitleID = 999
				}
				mockService.On("GetSummaryStatus", subtitleID).Return(tt.mockStatus)
			}

			// Create request
			req := httptest.NewRequest("GET", "/api/status/summary/"+tt.subtitleID, nil)
			rctx := chi.NewRouteContext()
			rctx.URLParams.Add("subtitleID", tt.subtitleID)
			req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
			w := httptest.NewRecorder()

			// Call handler
			handler.GetSummaryStatus(w, req)

			// Assertions
			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.mockStatus != nil {
				var response model.SummaryProgress
				err := json.NewDecoder(w.Body).Decode(&response)
				assert.NoError(t, err)
				assert.Equal(t, tt.mockStatus, &response)
			}
		})
	}
}
