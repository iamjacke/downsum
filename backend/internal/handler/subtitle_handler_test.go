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

// MockSubtitleService is a mock implementation of SubtitleServiceInterface
type MockSubtitleService struct {
	mock.Mock
}

func (m *MockSubtitleService) GetSubtitles(ctx context.Context) ([]*model.Subtitle, error) {
	args := m.Called(ctx)
	return args.Get(0).([]*model.Subtitle), args.Error(1)
}

func (m *MockSubtitleService) GetSubtitle(ctx context.Context, videoID string) (*model.Subtitle, error) {
	args := m.Called(ctx, videoID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.Subtitle), args.Error(1)
}

func (m *MockSubtitleService) GetSubtitleByID(ctx context.Context, id string) (*model.Subtitle, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.Subtitle), args.Error(1)
}

func (m *MockSubtitleService) CreateSubtitle(ctx context.Context, subtitle *model.Subtitle) error {
	args := m.Called(ctx, subtitle)
	return args.Error(0)
}

func (m *MockSubtitleService) UpdateSubtitle(ctx context.Context, subtitle *model.Subtitle) error {
	args := m.Called(ctx, subtitle)
	return args.Error(0)
}

func (m *MockSubtitleService) DeleteSubtitle(ctx context.Context, videoID string) error {
	args := m.Called(ctx, videoID)
	return args.Error(0)
}

func (m *MockSubtitleService) HasSubtitles(ctx context.Context, videoID string) bool {
	args := m.Called(ctx, videoID)
	return args.Bool(0)
}

func (m *MockSubtitleService) GetSubtitleWithSummaries(ctx context.Context, id int64) (*model.Subtitle, []*model.Summary, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(*model.Subtitle), args.Get(1).([]*model.Summary), args.Error(2)
}

func TestListSubtitles(t *testing.T) {
	// Setup
	logger, _ := zap.NewDevelopment()
	mockService := new(MockSubtitleService)
	handler := NewSubtitleHandler(mockService, logger)

	// Test cases
	tests := []struct {
		name           string
		mockSubtitles  []*model.Subtitle
		mockError      error
		expectedStatus int
		expectedBody   []*model.Subtitle
	}{
		{
			name: "successful list",
			mockSubtitles: []*model.Subtitle{
				{
					ID:        1,
					VideoID:   "test1",
					Title:     "Test Video 1",
					AddedAt:   time.Now().Format(time.RFC3339),
					CreatedAt: time.Now().Truncate(time.Second),
					UpdatedAt: time.Now().Truncate(time.Second),
				},
				{
					ID:        2,
					VideoID:   "test2",
					Title:     "Test Video 2",
					AddedAt:   time.Now().Format(time.RFC3339),
					CreatedAt: time.Now().Truncate(time.Second),
					UpdatedAt: time.Now().Truncate(time.Second),
				},
			},
			mockError:      nil,
			expectedStatus: http.StatusOK,
		},
		{
			name:           "empty list",
			mockSubtitles:  []*model.Subtitle{},
			mockError:      nil,
			expectedStatus: http.StatusOK,
		},
		{
			name:           "service error",
			mockSubtitles:  nil,
			mockError:      assert.AnError,
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Reset mock
			mockService.ExpectedCalls = nil
			mockService.Calls = nil

			// Setup mock
			mockService.On("GetSubtitles", mock.Anything).Return(tt.mockSubtitles, tt.mockError)

			// Create request
			req := httptest.NewRequest("GET", "/api/subtitles", nil)
			w := httptest.NewRecorder()

			// Call handler
			handler.ListSubtitles(w, req)

			// Assertions
			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.mockError == nil {
				var response []*model.Subtitle
				err := json.NewDecoder(w.Body).Decode(&response)
				assert.NoError(t, err)
				for i, subtitle := range response {
					expected := tt.mockSubtitles[i]
					assert.Equal(t, expected.ID, subtitle.ID)
					assert.Equal(t, expected.VideoID, subtitle.VideoID)
					assert.Equal(t, expected.Title, subtitle.Title)
					assert.Equal(t, expected.AddedAt, subtitle.AddedAt)
					assert.Equal(t, expected.CreatedAt.Truncate(time.Second), subtitle.CreatedAt.Truncate(time.Second))
					assert.Equal(t, expected.UpdatedAt.Truncate(time.Second), subtitle.UpdatedAt.Truncate(time.Second))
				}
			}
		})
	}
}

func TestGetSubtitle(t *testing.T) {
	// Setup
	logger, _ := zap.NewDevelopment()
	mockService := new(MockSubtitleService)
	handler := NewSubtitleHandler(mockService, logger)

	// Test cases
	tests := []struct {
		name           string
		videoID        string
		mockSubtitle   *model.Subtitle
		mockError      error
		expectedStatus int
	}{
		{
			name:    "successful get",
			videoID: "test1",
			mockSubtitle: &model.Subtitle{
				ID:        1,
				VideoID:   "test1",
				Title:     "Test Video",
				AddedAt:   time.Now().Format(time.RFC3339),
				CreatedAt: time.Now().Truncate(time.Second),
				UpdatedAt: time.Now().Truncate(time.Second),
			},
			mockError:      nil,
			expectedStatus: http.StatusOK,
		},
		{
			name:           "not found",
			videoID:        "nonexistent",
			mockSubtitle:   nil,
			mockError:      nil,
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "service error",
			videoID:        "test1",
			mockSubtitle:   nil,
			mockError:      assert.AnError,
			expectedStatus: http.StatusInternalServerError,
		},
		{
			name:           "missing video ID",
			videoID:        "",
			mockSubtitle:   nil,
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
			mockService.On("GetSubtitle", mock.Anything, tt.videoID).Return(tt.mockSubtitle, tt.mockError)

			// Create request
			req := httptest.NewRequest("GET", "/api/subtitles/"+tt.videoID, nil)
			rctx := chi.NewRouteContext()
			rctx.URLParams.Add("videoID", tt.videoID)
			req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
			w := httptest.NewRecorder()

			// Call handler
			handler.GetSubtitle(w, req)

			// Assertions
			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.mockError == nil && tt.mockSubtitle != nil {
				var response model.Subtitle
				err := json.NewDecoder(w.Body).Decode(&response)
				assert.NoError(t, err)
				assert.Equal(t, tt.mockSubtitle.ID, response.ID)
				assert.Equal(t, tt.mockSubtitle.VideoID, response.VideoID)
				assert.Equal(t, tt.mockSubtitle.Title, response.Title)
				assert.Equal(t, tt.mockSubtitle.AddedAt, response.AddedAt)
				assert.Equal(t, tt.mockSubtitle.CreatedAt.Truncate(time.Second), response.CreatedAt.Truncate(time.Second))
				assert.Equal(t, tt.mockSubtitle.UpdatedAt.Truncate(time.Second), response.UpdatedAt.Truncate(time.Second))
			}
		})
	}
}
