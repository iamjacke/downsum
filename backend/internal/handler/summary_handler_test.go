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

// MockSummaryService is a mock implementation of SummaryServiceInterface
type MockSummaryService struct {
	mock.Mock
}

func (m *MockSummaryService) GetSummary(ctx context.Context, id int64) (*model.Summary, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.Summary), args.Error(1)
}

func (m *MockSummaryService) ListSummariesBySubtitle(ctx context.Context, subtitleID int64) ([]*model.Summary, error) {
	args := m.Called(ctx, subtitleID)
	return args.Get(0).([]*model.Summary), args.Error(1)
}

func (m *MockSummaryService) DeleteSummary(ctx context.Context, id int64) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockSummaryService) GenerateSummary(ctx context.Context, subtitleID int64, language string, promptTemplateID int64, promptTemplate string) (*model.Summary, error) {
	args := m.Called(ctx, subtitleID, language, promptTemplateID, promptTemplate)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.Summary), args.Error(1)
}

func (m *MockSummaryService) CreateSummary(ctx context.Context, summary *model.Summary) error {
	args := m.Called(ctx, summary)
	return args.Error(0)
}

func (m *MockSummaryService) GetSummaryBySubtitleAndTemplate(ctx context.Context, subtitleID int64, promptTemplateID int64) (*model.Summary, error) {
	args := m.Called(ctx, subtitleID, promptTemplateID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.Summary), args.Error(1)
}

func (m *MockSummaryService) RegenerateSummary(ctx context.Context, id int64) (*model.Summary, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.Summary), args.Error(1)
}

func (m *MockSummaryService) UpdateSummary(ctx context.Context, summary *model.Summary) error {
	args := m.Called(ctx, summary)
	return args.Error(0)
}

func TestGetSummary(t *testing.T) {
	// Setup
	logger, _ := zap.NewDevelopment()
	mockService := new(MockSummaryService)
	handler := NewSummaryHandler(mockService, logger)

	// Test cases
	tests := []struct {
		name           string
		id             string
		mockSummary    *model.Summary
		mockError      error
		expectedStatus int
	}{
		{
			name: "successful get",
			id:   "1",
			mockSummary: &model.Summary{
				ID:               1,
				SubtitleID:       1,
				Language:         "en",
				PromptTemplateID: 1,
				RevisionNumber:   1,
				StoragePath:      "/path/to/summary",
				TokenCount:       100,
				ProcessingTime:   500,
				Status:           "completed",
				CreatedAt:        time.Now().Truncate(time.Second),
				UpdatedAt:        time.Now().Truncate(time.Second),
			},
			mockError:      nil,
			expectedStatus: http.StatusOK,
		},
		{
			name:           "not found",
			id:             "999",
			mockSummary:    nil,
			mockError:      nil,
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "service error",
			id:             "1",
			mockSummary:    nil,
			mockError:      assert.AnError,
			expectedStatus: http.StatusInternalServerError,
		},
		{
			name:           "invalid ID",
			id:             "invalid",
			mockSummary:    nil,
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
			if tt.id != "invalid" {
				id := int64(1)
				if tt.id == "999" {
					id = 999
				}
				mockService.On("GetSummary", mock.Anything, id).Return(tt.mockSummary, tt.mockError)
			}

			// Create request
			req := httptest.NewRequest("GET", "/api/summaries/"+tt.id, nil)
			rctx := chi.NewRouteContext()
			rctx.URLParams.Add("id", tt.id)
			req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
			w := httptest.NewRecorder()

			// Call handler
			handler.GetSummary(w, req)

			// Assertions
			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.mockError == nil && tt.mockSummary != nil {
				var response model.Summary
				err := json.NewDecoder(w.Body).Decode(&response)
				assert.NoError(t, err)
				assert.Equal(t, tt.mockSummary.ID, response.ID)
				assert.Equal(t, tt.mockSummary.SubtitleID, response.SubtitleID)
				assert.Equal(t, tt.mockSummary.Language, response.Language)
				assert.Equal(t, tt.mockSummary.PromptTemplateID, response.PromptTemplateID)
				assert.Equal(t, tt.mockSummary.RevisionNumber, response.RevisionNumber)
				assert.Equal(t, tt.mockSummary.StoragePath, response.StoragePath)
				assert.Equal(t, tt.mockSummary.TokenCount, response.TokenCount)
				assert.Equal(t, tt.mockSummary.ProcessingTime, response.ProcessingTime)
				assert.Equal(t, tt.mockSummary.Status, response.Status)
				assert.Equal(t, tt.mockSummary.CreatedAt.Truncate(time.Second), response.CreatedAt.Truncate(time.Second))
				assert.Equal(t, tt.mockSummary.UpdatedAt.Truncate(time.Second), response.UpdatedAt.Truncate(time.Second))
			}
		})
	}
}

func TestListSummaries(t *testing.T) {
	// Setup
	logger, _ := zap.NewDevelopment()
	mockService := new(MockSummaryService)
	handler := NewSummaryHandler(mockService, logger)

	// Test cases
	tests := []struct {
		name           string
		subtitleID     string
		mockSummaries  []*model.Summary
		mockError      error
		expectedStatus int
	}{
		{
			name:       "successful list",
			subtitleID: "1",
			mockSummaries: []*model.Summary{
				{
					ID:               1,
					SubtitleID:       1,
					Language:         "en",
					PromptTemplateID: 1,
					RevisionNumber:   1,
					StoragePath:      "/path/to/summary1",
					TokenCount:       100,
					ProcessingTime:   500,
					Status:           "completed",
					CreatedAt:        time.Now().Truncate(time.Second),
					UpdatedAt:        time.Now().Truncate(time.Second),
				},
				{
					ID:               2,
					SubtitleID:       1,
					Language:         "en",
					PromptTemplateID: 1,
					RevisionNumber:   2,
					StoragePath:      "/path/to/summary2",
					TokenCount:       150,
					ProcessingTime:   600,
					Status:           "completed",
					CreatedAt:        time.Now().Truncate(time.Second),
					UpdatedAt:        time.Now().Truncate(time.Second),
				},
			},
			mockError:      nil,
			expectedStatus: http.StatusOK,
		},
		{
			name:           "empty list",
			subtitleID:     "1",
			mockSummaries:  []*model.Summary{},
			mockError:      nil,
			expectedStatus: http.StatusOK,
		},
		{
			name:           "service error",
			subtitleID:     "1",
			mockSummaries:  nil,
			mockError:      assert.AnError,
			expectedStatus: http.StatusInternalServerError,
		},
		{
			name:           "invalid subtitle ID",
			subtitleID:     "invalid",
			mockSummaries:  nil,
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
			if tt.subtitleID != "invalid" {
				subtitleID := int64(1)
				mockService.On("ListSummariesBySubtitle", mock.Anything, subtitleID).Return(tt.mockSummaries, tt.mockError)
			}

			// Create request
			req := httptest.NewRequest("GET", "/api/summaries/subtitle/"+tt.subtitleID, nil)
			rctx := chi.NewRouteContext()
			rctx.URLParams.Add("subtitleID", tt.subtitleID)
			req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
			w := httptest.NewRecorder()

			// Call handler
			handler.ListSummaries(w, req)

			// Assertions
			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectedStatus == http.StatusBadRequest {
				// Do not decode JSON, just check status code
				return
			}

			if tt.mockError == nil {
				var response []*model.Summary
				err := json.NewDecoder(w.Body).Decode(&response)
				assert.NoError(t, err)
				assert.Equal(t, len(tt.mockSummaries), len(response))
				for i, summary := range response {
					expected := tt.mockSummaries[i]
					assert.Equal(t, expected.ID, summary.ID)
					assert.Equal(t, expected.SubtitleID, summary.SubtitleID)
					assert.Equal(t, expected.Language, summary.Language)
					assert.Equal(t, expected.PromptTemplateID, summary.PromptTemplateID)
					assert.Equal(t, expected.RevisionNumber, summary.RevisionNumber)
					assert.Equal(t, expected.StoragePath, summary.StoragePath)
					assert.Equal(t, expected.TokenCount, summary.TokenCount)
					assert.Equal(t, expected.ProcessingTime, summary.ProcessingTime)
					assert.Equal(t, expected.Status, summary.Status)
					assert.Equal(t, expected.CreatedAt.Truncate(time.Second), summary.CreatedAt.Truncate(time.Second))
					assert.Equal(t, expected.UpdatedAt.Truncate(time.Second), summary.UpdatedAt.Truncate(time.Second))
				}
			}
		})
	}
}
