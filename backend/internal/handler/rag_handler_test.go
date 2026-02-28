package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Jacke/downsum/internal/model"
	"github.com/Jacke/downsum/internal/worker"
	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

// MockRAGSummaryService implements the RAGSummaryService interface for testing
type MockRAGSummaryService struct {
	mock.Mock
}

func (m *MockRAGSummaryService) ProcessSubtitleForRAG(ctx context.Context, subtitleID int64) error {
	args := m.Called(ctx, subtitleID)
	return args.Error(0)
}

func (m *MockRAGSummaryService) GenerateBaseSummary(ctx context.Context, req *model.BaseSummaryRequest) (*model.BaseSummaryResponse, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}

	return args.Get(0).(*model.BaseSummaryResponse), args.Error(1)
}

func (m *MockRAGSummaryService) GenerateDeepSummary(ctx context.Context, req *model.DeepSummaryRequest) (*model.DeepSummaryResponse, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}

	return args.Get(0).(*model.DeepSummaryResponse), args.Error(1)
}

func (m *MockRAGSummaryService) GetSummaryCitations(ctx context.Context, summaryID string) ([]model.Citation, error) {
	args := m.Called(ctx, summaryID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}

	return args.Get(0).([]model.Citation), args.Error(1)
}

// Helper to create a test router with the handler
func setupRAGTestRouter(mockSvc *MockRAGSummaryService) *chi.Mux {
	logger := zap.NewNop()

	// Create a minimal handler that wraps the mock
	handler := &testRAGHandler{
		mockSvc: mockSvc,
		logger:  logger,
	}

	r := chi.NewRouter()
	r.Route("/rag", func(r chi.Router) {
		r.Post("/process/{subtitleID}", handler.ProcessForRAG)
		r.Post("/summaries/base", handler.GenerateBaseSummary)
		r.Get("/summaries/base/{subtitleID}", handler.GetBaseSummary)
		r.Post("/summaries/deep", handler.GenerateDeepSummary)
		r.Get("/summaries/{id}/citations", handler.GetSummaryCitations)
	})

	return r
}

// testRAGHandler wraps the mock service for testing
type testRAGHandler struct {
	mockSvc *MockRAGSummaryService
	logger  *zap.Logger
}

func (h *testRAGHandler) ProcessForRAG(w http.ResponseWriter, r *http.Request) {
	subtitleIDStr := chi.URLParam(r, "subtitleID")

	var subtitleID int64

	_, _ = fmt.Sscanf(subtitleIDStr, "%d", &subtitleID)

	if subtitleID <= 0 {
		writeJSONError(w, "Invalid subtitle ID", http.StatusBadRequest)
		return
	}

	if err := h.mockSvc.ProcessSubtitleForRAG(r.Context(), subtitleID); err != nil {
		writeJSONError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"status":      "completed",
		"subtitle_id": subtitleID,
	})
}

func (h *testRAGHandler) GenerateBaseSummary(w http.ResponseWriter, r *http.Request) {
	var req model.BaseSummaryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.SubtitleID <= 0 {
		writeJSONError(w, "subtitle_id is required", http.StatusBadRequest)
		return
	}

	resp, err := h.mockSvc.GenerateBaseSummary(r.Context(), &req)
	if err != nil {
		writeJSONError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}

func (h *testRAGHandler) GetBaseSummary(w http.ResponseWriter, r *http.Request) {
	subtitleIDStr := chi.URLParam(r, "subtitleID")

	var subtitleID int64

	_, _ = fmt.Sscanf(subtitleIDStr, "%d", &subtitleID)

	if subtitleID <= 0 {
		writeJSONError(w, "Invalid subtitle ID", http.StatusBadRequest)
		return
	}

	language := r.URL.Query().Get("language")
	if language == "" {
		language = "en"
	}

	resp, err := h.mockSvc.GenerateBaseSummary(r.Context(), &model.BaseSummaryRequest{
		SubtitleID:   subtitleID,
		Language:     language,
		ForceRefresh: false,
	})
	if err != nil {
		writeJSONError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}

func (h *testRAGHandler) GenerateDeepSummary(w http.ResponseWriter, r *http.Request) {
	var req model.DeepSummaryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.SubtitleID <= 0 {
		writeJSONError(w, "subtitle_id is required", http.StatusBadRequest)
		return
	}

	// Validate focus areas
	for _, focus := range req.FocusAreas {
		if !isValidFocusArea(focus) {
			writeJSONError(w, "Invalid focus area: "+focus, http.StatusBadRequest)
			return
		}
	}

	resp, err := h.mockSvc.GenerateDeepSummary(r.Context(), &req)
	if err != nil {
		writeJSONError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}

func (h *testRAGHandler) GetSummaryCitations(w http.ResponseWriter, r *http.Request) {
	summaryID := chi.URLParam(r, "id")
	if summaryID == "" {
		writeJSONError(w, "Summary ID is required", http.StatusBadRequest)
		return
	}

	citations, err := h.mockSvc.GetSummaryCitations(r.Context(), summaryID)
	if err != nil {
		writeJSONError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(citations)
}

func TestRAGHandler_ProcessForRAG(t *testing.T) {
	tests := []struct {
		name           string
		subtitleID     string
		setupMock      func(*MockRAGSummaryService)
		expectedStatus int
		checkResponse  func(*testing.T, *httptest.ResponseRecorder)
	}{
		{
			name:       "successful processing",
			subtitleID: "123",
			setupMock: func(m *MockRAGSummaryService) {
				m.On("ProcessSubtitleForRAG", mock.Anything, int64(123)).Return(nil)
			},
			expectedStatus: http.StatusOK,
			checkResponse: func(t *testing.T, rr *httptest.ResponseRecorder) {
				var resp map[string]interface{}

				err := json.Unmarshal(rr.Body.Bytes(), &resp)
				require.NoError(t, err)
				assert.Equal(t, "completed", resp["status"])
				assert.Equal(t, float64(123), resp["subtitle_id"])
			},
		},
		{
			name:           "invalid subtitle ID",
			subtitleID:     "invalid",
			setupMock:      func(_ *MockRAGSummaryService) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "zero subtitle ID",
			subtitleID:     "0",
			setupMock:      func(_ *MockRAGSummaryService) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:       "processing error",
			subtitleID: "123",
			setupMock: func(m *MockRAGSummaryService) {
				m.On("ProcessSubtitleForRAG", mock.Anything, int64(123)).
					Return(fmt.Errorf("processing failed"))
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockSvc := new(MockRAGSummaryService)
			tt.setupMock(mockSvc)

			router := setupRAGTestRouter(mockSvc)

			req := httptest.NewRequest("POST", "/rag/process/"+tt.subtitleID, nil)
			rr := httptest.NewRecorder()

			router.ServeHTTP(rr, req)

			assert.Equal(t, tt.expectedStatus, rr.Code)

			if tt.checkResponse != nil {
				tt.checkResponse(t, rr)
			}

			mockSvc.AssertExpectations(t)
		})
	}
}

func TestRAGHandler_GenerateBaseSummary(t *testing.T) {
	tests := []struct {
		name           string
		requestBody    interface{}
		setupMock      func(*MockRAGSummaryService)
		expectedStatus int
		checkResponse  func(*testing.T, *httptest.ResponseRecorder)
	}{
		{
			name: "successful generation",
			requestBody: model.BaseSummaryRequest{
				SubtitleID: 123,
				Language:   "en",
			},
			setupMock: func(m *MockRAGSummaryService) {
				m.On("GenerateBaseSummary", mock.Anything, mock.MatchedBy(func(req *model.BaseSummaryRequest) bool {
					return req.SubtitleID == 123 && req.Language == "en"
				})).Return(&model.BaseSummaryResponse{
					ID:         "summary-123",
					SubtitleID: 123,
					Tier:       "base",
					Status:     "completed",
					Data: &model.BaseSummaryData{
						Overview:    "Test overview",
						ContentType: "tutorial",
					},
				}, nil)
			},
			expectedStatus: http.StatusOK,
			checkResponse: func(t *testing.T, rr *httptest.ResponseRecorder) {
				var resp model.BaseSummaryResponse

				err := json.Unmarshal(rr.Body.Bytes(), &resp)
				require.NoError(t, err)
				assert.Equal(t, "summary-123", resp.ID)
				assert.Equal(t, int64(123), resp.SubtitleID)
				assert.Equal(t, "base", resp.Tier)
				assert.Equal(t, "completed", resp.Status)
				assert.NotNil(t, resp.Data)
				assert.Equal(t, "Test overview", resp.Data.Overview)
			},
		},
		{
			name: "missing subtitle_id",
			requestBody: model.BaseSummaryRequest{
				Language: "en",
			},
			setupMock:      func(_ *MockRAGSummaryService) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "invalid request body",
			requestBody:    "invalid json",
			setupMock:      func(_ *MockRAGSummaryService) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "generation error",
			requestBody: model.BaseSummaryRequest{
				SubtitleID: 123,
			},
			setupMock: func(m *MockRAGSummaryService) {
				m.On("GenerateBaseSummary", mock.Anything, mock.Anything).
					Return(nil, fmt.Errorf("generation failed"))
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockSvc := new(MockRAGSummaryService)
			tt.setupMock(mockSvc)

			router := setupRAGTestRouter(mockSvc)

			var (
				body []byte
				err  error
			)

			switch v := tt.requestBody.(type) { //nolint:wsl_v5
			case string:
				body = []byte(v)
			default:
				body, err = json.Marshal(v)
				require.NoError(t, err)
			}

			req := httptest.NewRequest("POST", "/rag/summaries/base", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")

			rr := httptest.NewRecorder()

			router.ServeHTTP(rr, req)

			assert.Equal(t, tt.expectedStatus, rr.Code)

			if tt.checkResponse != nil {
				tt.checkResponse(t, rr)
			}

			mockSvc.AssertExpectations(t)
		})
	}
}

func TestRAGHandler_GetBaseSummary(t *testing.T) {
	tests := []struct {
		name           string
		subtitleID     string
		language       string
		setupMock      func(*MockRAGSummaryService)
		expectedStatus int
	}{
		{
			name:       "successful retrieval",
			subtitleID: "123",
			language:   "en",
			setupMock: func(m *MockRAGSummaryService) {
				m.On("GenerateBaseSummary", mock.Anything, mock.MatchedBy(func(req *model.BaseSummaryRequest) bool {
					return req.SubtitleID == 123 && req.Language == "en" && !req.ForceRefresh
				})).Return(&model.BaseSummaryResponse{
					ID:         "summary-123",
					SubtitleID: 123,
					Status:     "completed",
				}, nil)
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:       "with custom language",
			subtitleID: "123",
			language:   "ru",
			setupMock: func(m *MockRAGSummaryService) {
				m.On("GenerateBaseSummary", mock.Anything, mock.MatchedBy(func(req *model.BaseSummaryRequest) bool {
					return req.SubtitleID == 123 && req.Language == "ru"
				})).Return(&model.BaseSummaryResponse{
					ID:         "summary-123",
					SubtitleID: 123,
				}, nil)
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "invalid subtitle ID",
			subtitleID:     "invalid",
			setupMock:      func(_ *MockRAGSummaryService) {},
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockSvc := new(MockRAGSummaryService)
			tt.setupMock(mockSvc)

			router := setupRAGTestRouter(mockSvc)

			url := "/rag/summaries/base/" + tt.subtitleID
			if tt.language != "" {
				url += "?language=" + tt.language
			}

			req := httptest.NewRequest("GET", url, nil)
			rr := httptest.NewRecorder()

			router.ServeHTTP(rr, req)

			assert.Equal(t, tt.expectedStatus, rr.Code)
			mockSvc.AssertExpectations(t)
		})
	}
}

func TestRAGHandler_GenerateDeepSummary(t *testing.T) {
	tests := []struct {
		name           string
		requestBody    interface{}
		setupMock      func(*MockRAGSummaryService)
		expectedStatus int
		checkResponse  func(*testing.T, *httptest.ResponseRecorder)
	}{
		{
			name: "successful generation with focus areas",
			requestBody: model.DeepSummaryRequest{
				SubtitleID: 123,
				FocusAreas: []string{"key_decisions", "action_items"},
				Language:   "en",
			},
			setupMock: func(m *MockRAGSummaryService) {
				m.On("GenerateDeepSummary", mock.Anything, mock.MatchedBy(func(req *model.DeepSummaryRequest) bool {
					return req.SubtitleID == 123 && len(req.FocusAreas) == 2
				})).Return(&model.DeepSummaryResponse{
					ID:         "deep-123",
					SubtitleID: 123,
					Tier:       "deep",
					Status:     "completed",
					Content:    "Deep summary content",
				}, nil)
			},
			expectedStatus: http.StatusOK,
			checkResponse: func(t *testing.T, rr *httptest.ResponseRecorder) {
				var resp model.DeepSummaryResponse

				err := json.Unmarshal(rr.Body.Bytes(), &resp)
				require.NoError(t, err)
				assert.Equal(t, "deep-123", resp.ID)
				assert.Equal(t, "deep", resp.Tier)
			},
		},
		{
			name: "with custom query",
			requestBody: model.DeepSummaryRequest{
				SubtitleID:  123,
				CustomQuery: "What are the key takeaways?",
			},
			setupMock: func(m *MockRAGSummaryService) {
				m.On("GenerateDeepSummary", mock.Anything, mock.Anything).
					Return(&model.DeepSummaryResponse{
						ID:     "deep-123",
						Status: "completed",
					}, nil)
			},
			expectedStatus: http.StatusOK,
		},
		{
			name: "invalid focus area",
			requestBody: model.DeepSummaryRequest{
				SubtitleID: 123,
				FocusAreas: []string{"invalid_focus_area"},
			},
			setupMock:      func(_ *MockRAGSummaryService) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "missing subtitle_id",
			requestBody: model.DeepSummaryRequest{
				FocusAreas: []string{"key_decisions"},
			},
			setupMock:      func(_ *MockRAGSummaryService) {},
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockSvc := new(MockRAGSummaryService)
			tt.setupMock(mockSvc)

			router := setupRAGTestRouter(mockSvc)

			body, err := json.Marshal(tt.requestBody)
			require.NoError(t, err)

			req := httptest.NewRequest("POST", "/rag/summaries/deep", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")

			rr := httptest.NewRecorder()

			router.ServeHTTP(rr, req)

			assert.Equal(t, tt.expectedStatus, rr.Code)

			if tt.checkResponse != nil {
				tt.checkResponse(t, rr)
			}

			mockSvc.AssertExpectations(t)
		})
	}
}

func TestRAGHandler_GetSummaryCitations(t *testing.T) {
	tests := []struct {
		name           string
		summaryID      string
		setupMock      func(*MockRAGSummaryService)
		expectedStatus int
		checkResponse  func(*testing.T, *httptest.ResponseRecorder)
	}{
		{
			name:      "successful retrieval",
			summaryID: "summary-123",
			setupMock: func(m *MockRAGSummaryService) {
				m.On("GetSummaryCitations", mock.Anything, "summary-123").Return([]model.Citation{
					{
						ChunkID:        "chunk-1",
						StartTime:      "00:01:00",
						EndTime:        "00:02:00",
						TextPreview:    "First chunk...",
						RelevanceScore: 0.95,
					},
					{
						ChunkID:        "chunk-2",
						StartTime:      "00:03:00",
						EndTime:        "00:04:00",
						TextPreview:    "Second chunk...",
						RelevanceScore: 0.85,
					},
				}, nil)
			},
			expectedStatus: http.StatusOK,
			checkResponse: func(t *testing.T, rr *httptest.ResponseRecorder) {
				var citations []model.Citation

				err := json.Unmarshal(rr.Body.Bytes(), &citations)
				require.NoError(t, err)
				assert.Len(t, citations, 2)
				assert.Equal(t, "chunk-1", citations[0].ChunkID)
				assert.Equal(t, float32(0.95), citations[0].RelevanceScore)
			},
		},
		{
			name:      "empty citations",
			summaryID: "summary-456",
			setupMock: func(m *MockRAGSummaryService) {
				m.On("GetSummaryCitations", mock.Anything, "summary-456").Return([]model.Citation{}, nil)
			},
			expectedStatus: http.StatusOK,
			checkResponse: func(t *testing.T, rr *httptest.ResponseRecorder) {
				var citations []model.Citation

				err := json.Unmarshal(rr.Body.Bytes(), &citations)
				require.NoError(t, err)
				assert.Empty(t, citations)
			},
		},
		{
			name:      "error retrieving citations",
			summaryID: "summary-error",
			setupMock: func(m *MockRAGSummaryService) {
				m.On("GetSummaryCitations", mock.Anything, "summary-error").
					Return(nil, fmt.Errorf("not found"))
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockSvc := new(MockRAGSummaryService)
			tt.setupMock(mockSvc)

			router := setupRAGTestRouter(mockSvc)

			req := httptest.NewRequest("GET", "/rag/summaries/"+tt.summaryID+"/citations", nil)
			rr := httptest.NewRecorder()

			router.ServeHTTP(rr, req)

			assert.Equal(t, tt.expectedStatus, rr.Code)

			if tt.checkResponse != nil {
				tt.checkResponse(t, rr)
			}

			mockSvc.AssertExpectations(t)
		})
	}
}

func TestIsValidFocusArea(t *testing.T) {
	validAreas := []string{
		"key_decisions",
		"action_items",
		"technical_details",
		"timeline",
		"speakers",
		"questions_answers",
		"controversies",
		"recommendations",
		"statistics",
		"quotes",
	}

	for _, area := range validAreas {
		t.Run("valid_"+area, func(t *testing.T) {
			assert.True(t, isValidFocusArea(area))
		})
	}

	invalidAreas := []string{
		"invalid",
		"random",
		"",
		"KEY_DECISIONS", // case sensitive
	}

	for _, area := range invalidAreas {
		t.Run("invalid_"+area, func(t *testing.T) {
			assert.False(t, isValidFocusArea(area))
		})
	}
}

func TestIsValidToneStyle(t *testing.T) {
	validStyles := []string{
		"formal",
		"casual",
		"academic",
		"bullet_points",
		"executive",
		"technical",
	}

	for _, style := range validStyles {
		t.Run("valid_"+style, func(t *testing.T) {
			assert.True(t, isValidToneStyle(style))
		})
	}

	invalidStyles := []string{
		"invalid",
		"random",
		"",
		"FORMAL", // case sensitive
	}

	for _, style := range invalidStyles {
		t.Run("invalid_"+style, func(t *testing.T) {
			assert.False(t, isValidToneStyle(style))
		})
	}
}

func TestWorkerTaskTypes(t *testing.T) {
	// Verify task type constants are defined
	assert.Equal(t, worker.TaskType("rag_process"), worker.TaskTypeRAGProcess)
	assert.Equal(t, worker.TaskType("base_summary"), worker.TaskTypeBaseSummary)
}

func TestNewRAGProcessTask(t *testing.T) {
	task := worker.NewRAGProcessTask(123, "video-id")

	assert.NotEmpty(t, task.ID)
	assert.Equal(t, string(worker.TaskTypeRAGProcess), task.Type)
	assert.Equal(t, worker.PriorityNormal, task.Priority)
	assert.Equal(t, 3, task.MaxRetries)

	payload, ok := task.Data.(worker.RAGProcessPayload)
	require.True(t, ok)
	assert.Equal(t, int64(123), payload.SubtitleID)
	assert.Equal(t, "video-id", payload.VideoID)
}

func TestNewBaseSummaryTask(t *testing.T) {
	task := worker.NewBaseSummaryTask(123, "en", "openai", "gpt-4")

	assert.NotEmpty(t, task.ID)
	assert.Equal(t, string(worker.TaskTypeBaseSummary), task.Type)
	assert.Equal(t, worker.PriorityNormal, task.Priority)
	assert.Equal(t, 3, task.MaxRetries)

	payload, ok := task.Data.(worker.BaseSummaryPayload)
	require.True(t, ok)
	assert.Equal(t, int64(123), payload.SubtitleID)
	assert.Equal(t, "en", payload.Language)
	assert.Equal(t, "openai", payload.Provider)
	assert.Equal(t, "gpt-4", payload.Model)
}
