//go:build skiptest
// +build skiptest

// ВРЕМЕННО ОТКЛЮЧЕНО ДЛЯ ИНТЕГРАЦИОННОГО ТЕСТА AUTHHANDLER

package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Jacke/downsum/internal/model"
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
		mockProgress   *model.SubtitleProgress
		mockError      error
		expectedStatus int
	}{
		{
			name:    "successful get",
			videoID: "test1",
			mockProgress: &model.SubtitleProgress{
				BaseStatus: model.BaseStatus{
					Type:      "completed",
					Progress:  100,
					Error:     "",
					UpdatedAt: time.Now().Truncate(time.Second),
				},
				VideoID:    "test1",
				Language:   "",
				Format:     "",
				TokenCount: 0,
			},
			mockError:      nil,
			expectedStatus: http.StatusOK,
		},
		{
			name:           "not found",
			videoID:        "nonexistent",
			mockProgress:   nil,
			mockError:      nil,
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "missing video ID",
			videoID:        "",
			mockProgress:   nil,
			mockError:      nil,
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Reset mock
			mockService.ExpectedCalls = nil
			mockService.Calls = nil

			// Setup mock
			if tt.videoID != "" {
				mockService.On("GetSubtitleStatus", tt.videoID).Return(tt.mockProgress)
			}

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

			if tt.mockError == nil && tt.mockProgress != nil {
				var response model.SubtitleProgress
				err := json.NewDecoder(w.Body).Decode(&response)
				assert.NoError(t, err)
				assert.Equal(t, tt.mockProgress.Type, response.Type)
				assert.Equal(t, tt.mockProgress.Progress, response.Progress)
				assert.Equal(t, tt.mockProgress.Error, response.Error)
				assert.Equal(t, tt.mockProgress.VideoID, response.VideoID)
				assert.Equal(t, tt.mockProgress.Language, response.Language)
				assert.Equal(t, tt.mockProgress.Format, response.Format)
				assert.Equal(t, tt.mockProgress.TokenCount, response.TokenCount)
				assert.Equal(t, tt.mockProgress.UpdatedAt.Truncate(time.Second), response.UpdatedAt.Truncate(time.Second))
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
		mockProgress   *model.SummaryProgress
		mockError      error
		expectedStatus int
	}{
		{
			name:       "successful get",
			subtitleID: "1",
			mockProgress: &model.SummaryProgress{
				BaseStatus: model.BaseStatus{
					Type:      "completed",
					Progress:  100,
					Error:     "",
					UpdatedAt: time.Now().Truncate(time.Second),
				},
				SubtitleID:       1,
				Language:         "en",
				PromptTemplateID: 0,
				RevisionNumber:   0,
				TokenCount:       0,
				ProcessingTime:   0,
			},
			mockError:      nil,
			expectedStatus: http.StatusOK,
		},
		{
			name:           "not found",
			subtitleID:     "999",
			mockProgress:   nil,
			mockError:      nil,
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "invalid subtitle ID",
			subtitleID:     "invalid",
			mockProgress:   nil,
			mockError:      nil,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "missing subtitle ID",
			subtitleID:     "",
			mockProgress:   nil,
			mockError:      nil,
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Reset mock
			mockService.ExpectedCalls = nil
			mockService.Calls = nil

			// Setup mock
			if tt.subtitleID != "" && tt.subtitleID != "invalid" {
				id := int64(1)
				if tt.subtitleID == "999" {
					id = 999
				}
				mockService.On("GetSummaryStatus", id).Return(tt.mockProgress)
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

			if tt.mockError == nil && tt.mockProgress != nil {
				var response model.SummaryProgress
				err := json.NewDecoder(w.Body).Decode(&response)
				assert.NoError(t, err)
				assert.Equal(t, tt.mockProgress.Type, response.Type)
				assert.Equal(t, tt.mockProgress.Progress, response.Progress)
				assert.Equal(t, tt.mockProgress.Error, response.Error)
				assert.Equal(t, tt.mockProgress.SubtitleID, response.SubtitleID)
				assert.Equal(t, tt.mockProgress.Language, response.Language)
				assert.Equal(t, tt.mockProgress.PromptTemplateID, response.PromptTemplateID)
				assert.Equal(t, tt.mockProgress.RevisionNumber, response.RevisionNumber)
				assert.Equal(t, tt.mockProgress.TokenCount, response.TokenCount)
				assert.Equal(t, tt.mockProgress.ProcessingTime, response.ProcessingTime)
				assert.Equal(t, tt.mockProgress.UpdatedAt.Truncate(time.Second), response.UpdatedAt.Truncate(time.Second))
			}
		})
	}
}
