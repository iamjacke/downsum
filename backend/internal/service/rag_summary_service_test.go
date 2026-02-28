package service

import (
	"context"
	"testing"

	"github.com/Jacke/downsum/internal/config"
	"github.com/Jacke/downsum/internal/model"
	"github.com/Jacke/downsum/internal/storage"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

// MockVectorStore implements storage.VectorStore for testing
type MockVectorStore struct {
	mock.Mock
}

func (m *MockVectorStore) Initialize(ctx context.Context) error {
	args := m.Called(ctx)
	return args.Error(0)
}

func (m *MockVectorStore) Upsert(ctx context.Context, item storage.VectorItem) error {
	args := m.Called(ctx, item)
	return args.Error(0)
}

func (m *MockVectorStore) BatchUpsert(ctx context.Context, items []storage.VectorItem) error {
	args := m.Called(ctx, items)
	return args.Error(0)
}

func (m *MockVectorStore) Delete(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockVectorStore) DeleteByFilter(ctx context.Context, filter map[string]interface{}) error {
	args := m.Called(ctx, filter)
	return args.Error(0)
}

func (m *MockVectorStore) Search(ctx context.Context, query []float32, topK int, filter map[string]interface{}) ([]storage.SearchResult, error) {
	args := m.Called(ctx, query, topK, filter)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}

	return args.Get(0).([]storage.SearchResult), args.Error(1)
}

func (m *MockVectorStore) SearchWithShouldFilter(ctx context.Context, query []float32, topK int,
	baseFilter map[string]interface{}, shouldKey string, shouldValues []string) ([]storage.SearchResult, error) {
	args := m.Called(ctx, query, topK, baseFilter, shouldKey, shouldValues)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}

	return args.Get(0).([]storage.SearchResult), args.Error(1)
}

func (m *MockVectorStore) Get(ctx context.Context, id string) (*storage.VectorItem, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}

	return args.Get(0).(*storage.VectorItem), args.Error(1)
}

func (m *MockVectorStore) Close() error {
	args := m.Called()
	return args.Error(0)
}

// MockChunkRepository implements repository.ChunkRepository for testing
type MockChunkRepository struct {
	mock.Mock
}

func (m *MockChunkRepository) Create(ctx context.Context, chunk *model.SubtitleChunk) error {
	args := m.Called(ctx, chunk)
	return args.Error(0)
}

func (m *MockChunkRepository) CreateBatch(ctx context.Context, chunks []*model.SubtitleChunk) error {
	args := m.Called(ctx, chunks)
	return args.Error(0)
}

func (m *MockChunkRepository) Get(ctx context.Context, id string) (*model.SubtitleChunk, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}

	return args.Get(0).(*model.SubtitleChunk), args.Error(1)
}

func (m *MockChunkRepository) GetBySubtitle(ctx context.Context, subtitleID int64) ([]*model.SubtitleChunk, error) {
	args := m.Called(ctx, subtitleID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}

	return args.Get(0).([]*model.SubtitleChunk), args.Error(1)
}

func (m *MockChunkRepository) GetBySubtitleAndIndex(ctx context.Context, subtitleID int64, chunkIndex int) (*model.SubtitleChunk, error) {
	args := m.Called(ctx, subtitleID, chunkIndex)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}

	return args.Get(0).(*model.SubtitleChunk), args.Error(1)
}

func (m *MockChunkRepository) GetByIDs(ctx context.Context, ids []string) ([]*model.SubtitleChunk, error) {
	args := m.Called(ctx, ids)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}

	return args.Get(0).([]*model.SubtitleChunk), args.Error(1)
}

func (m *MockChunkRepository) Update(ctx context.Context, chunk *model.SubtitleChunk) error {
	args := m.Called(ctx, chunk)
	return args.Error(0)
}

func (m *MockChunkRepository) UpdateEmbeddingID(ctx context.Context, id string, embeddingID string) error {
	args := m.Called(ctx, id, embeddingID)
	return args.Error(0)
}

func (m *MockChunkRepository) UpdateChunkSummary(ctx context.Context, id string, summary string) error {
	args := m.Called(ctx, id, summary)
	return args.Error(0)
}

func (m *MockChunkRepository) Delete(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockChunkRepository) DeleteBySubtitle(ctx context.Context, subtitleID int64) error {
	args := m.Called(ctx, subtitleID)
	return args.Error(0)
}

func (m *MockChunkRepository) CountBySubtitle(ctx context.Context, subtitleID int64) (int64, error) {
	args := m.Called(ctx, subtitleID)
	return args.Get(0).(int64), args.Error(1)
}

// MockSummaryRepository implements repository.SummaryRepository for testing
type MockSummaryRepository struct {
	mock.Mock
}

func (m *MockSummaryRepository) Create(ctx context.Context, summary *model.Summary) error {
	args := m.Called(ctx, summary)
	return args.Error(0)
}

func (m *MockSummaryRepository) Get(ctx context.Context, id string) (*model.Summary, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}

	return args.Get(0).(*model.Summary), args.Error(1)
}

func (m *MockSummaryRepository) GetBySubtitleAndTemplate(ctx context.Context, subtitleID int64, templateID int64) (*model.Summary, error) {
	args := m.Called(ctx, subtitleID, templateID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}

	return args.Get(0).(*model.Summary), args.Error(1)
}

func (m *MockSummaryRepository) GetLatestBySubtitleTemplateLanguage(ctx context.Context, subtitleID int64, templateID int64, language string) (*model.Summary, error) {
	args := m.Called(ctx, subtitleID, templateID, language)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}

	return args.Get(0).(*model.Summary), args.Error(1)
}

func (m *MockSummaryRepository) ListBySubtitle(ctx context.Context, subtitleID int64) ([]*model.Summary, error) {
	args := m.Called(ctx, subtitleID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}

	return args.Get(0).([]*model.Summary), args.Error(1)
}

func (m *MockSummaryRepository) Update(ctx context.Context, summary *model.Summary) error {
	args := m.Called(ctx, summary)
	return args.Error(0)
}

func (m *MockSummaryRepository) Delete(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockSummaryRepository) GetLatestRevision(ctx context.Context, subtitleID int64, templateID int64) (int32, error) {
	args := m.Called(ctx, subtitleID, templateID)
	return args.Get(0).(int32), args.Error(1)
}

func (m *MockSummaryRepository) MarkStaleSummariesFailed(ctx context.Context, subtitleID int64, templateID int64, excludeID string, reason string) error {
	args := m.Called(ctx, subtitleID, templateID, excludeID, reason)
	return args.Error(0)
}

func TestHashParams(t *testing.T) {
	tests := []struct {
		name     string
		req1     interface{}
		req2     interface{}
		sameHash bool
	}{
		{
			name: "same params produce same hash",
			req1: model.BaseSummaryRequest{
				SubtitleID: 123,
				Language:   "en",
			},
			req2: model.BaseSummaryRequest{
				SubtitleID: 123,
				Language:   "en",
			},
			sameHash: true,
		},
		{
			name: "different subtitle ID produces different hash",
			req1: model.BaseSummaryRequest{
				SubtitleID: 123,
				Language:   "en",
			},
			req2: model.BaseSummaryRequest{
				SubtitleID: 456,
				Language:   "en",
			},
			sameHash: false,
		},
		{
			name: "different language produces different hash",
			req1: model.BaseSummaryRequest{
				SubtitleID: 123,
				Language:   "en",
			},
			req2: model.BaseSummaryRequest{
				SubtitleID: 123,
				Language:   "ru",
			},
			sameHash: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hash1 := HashParams(tt.req1)
			hash2 := HashParams(tt.req2)

			if tt.sameHash {
				assert.Equal(t, hash1, hash2)
			} else {
				assert.NotEqual(t, hash1, hash2)
			}
		})
	}
}

func TestTruncateString(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		maxLen   int
		expected string
	}{
		{
			name:     "string shorter than max",
			input:    "hello",
			maxLen:   10,
			expected: "hello",
		},
		{
			name:     "string equal to max",
			input:    "hello",
			maxLen:   5,
			expected: "hello",
		},
		{
			name:     "string longer than max",
			input:    "hello world",
			maxLen:   5,
			expected: "hello...[truncated]",
		},
		{
			name:     "empty string",
			input:    "",
			maxLen:   5,
			expected: "",
		},
		{
			name:     "max length zero returns original",
			input:    "hello",
			maxLen:   0,
			expected: "hello",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := truncateString(tt.input, tt.maxLen)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestRAGSummaryService_ParseBaseSummaryResponse(t *testing.T) {
	logger := zap.NewNop()

	svc := &RAGSummaryService{
		logger: logger,
	}

	tests := []struct {
		name        string
		input       string
		expectError bool
		checkData   func(*testing.T, *model.BaseSummaryData)
	}{
		{
			name: "valid JSON response",
			input: `{
				"overview": "Test overview",
				"content_type": "tutorial",
				"topics": [{"name": "Testing", "weight": 0.9}],
				"key_points": [{"point": "Key point 1", "timestamp": "00:01:00"}],
				"sentiment": {"overall": "positive", "confidence": 0.85}
			}`,
			expectError: false,
			checkData: func(t *testing.T, data *model.BaseSummaryData) {
				assert.Equal(t, "Test overview", data.Overview)
				assert.Equal(t, "tutorial", data.ContentType)
				assert.Len(t, data.Topics, 1)
				assert.Equal(t, "Testing", data.Topics[0].Name)
				assert.Equal(t, float32(0.9), data.Topics[0].Weight)
			},
		},
		{
			name: "JSON with markdown code block",
			input: "```json\n{\"overview\": \"Test\", \"content_type\": \"discussion\"}\n```",
			expectError: false,
			checkData: func(t *testing.T, data *model.BaseSummaryData) {
				assert.Equal(t, "Test", data.Overview)
				assert.Equal(t, "discussion", data.ContentType)
			},
		},
		{
			name: "JSON with generic code block",
			input: "```\n{\"overview\": \"Test2\", \"content_type\": \"interview\"}\n```",
			expectError: false,
			checkData: func(t *testing.T, data *model.BaseSummaryData) {
				assert.Equal(t, "Test2", data.Overview)
				assert.Equal(t, "interview", data.ContentType)
			},
		},
		{
			name:        "invalid JSON",
			input:       "This is not JSON",
			expectError: true,
		},
		{
			name:        "empty JSON",
			input:       "{}",
			expectError: false,
			checkData: func(t *testing.T, data *model.BaseSummaryData) {
				assert.Empty(t, data.Overview)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, err := svc.parseBaseSummaryResponse(tt.input)

			if tt.expectError {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
				require.NotNil(t, data)

				if tt.checkData != nil {
					tt.checkData(t, data)
				}
			}
		})
	}
}

func TestRAGSummaryService_ParseDeepSummaryResponse(t *testing.T) {
	logger := zap.NewNop()

	svc := &RAGSummaryService{
		logger: logger,
	}

	tests := []struct {
		name      string
		input     string
		checkData func(*testing.T, *model.DeepSummaryData)
	}{
		{
			name: "valid JSON response",
			input: `{
				"overview": "Deep summary overview",
				"key_decisions": ["Decision 1", "Decision 2"],
				"topics": ["Topic A", "Topic B"]
			}`,
			checkData: func(t *testing.T, data *model.DeepSummaryData) {
				assert.Equal(t, "Deep summary overview", data.Overview)
				assert.Len(t, data.KeyDecisions, 2)
				assert.Equal(t, "Decision 1", data.KeyDecisions[0])
				assert.Len(t, data.Topics, 2)
			},
		},
		{
			name:  "plain text response",
			input: "This is a plain text summary without JSON",
			checkData: func(t *testing.T, data *model.DeepSummaryData) {
				// Should fall back to plain text
				assert.Equal(t, "This is a plain text summary without JSON", data.Overview)
				assert.Equal(t, "This is a plain text summary without JSON", data.CustomContent)
			},
		},
		{
			name: "JSON with action items",
			input: `{
				"overview": "Summary with actions",
				"action_items": [
					{"item": "Task 1", "assignee": "John"},
					{"item": "Task 2", "deadline": "Tomorrow"}
				]
			}`,
			checkData: func(t *testing.T, data *model.DeepSummaryData) {
				assert.Equal(t, "Summary with actions", data.Overview)
				assert.Len(t, data.ActionItems, 2)
				assert.Equal(t, "Task 1", data.ActionItems[0].Item)
				assert.Equal(t, "John", data.ActionItems[0].Assignee)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, err := svc.parseDeepSummaryResponse(tt.input)
			require.NoError(t, err) // parseDeepSummaryResponse always returns nil error
			require.NotNil(t, data)

			if tt.checkData != nil {
				tt.checkData(t, data)
			}
		})
	}
}

func TestRAGSummaryService_BuildBaseSummaryPrompt(t *testing.T) {
	logger := zap.NewNop()

	svc := &RAGSummaryService{
		logger: logger,
	}

	content := "This is test content for the video."
	language := "en"

	prompt := svc.buildBaseSummaryPrompt(content, language)

	// Verify prompt contains expected elements
	assert.Contains(t, prompt, "TRANSCRIPT:")
	assert.Contains(t, prompt, content)
	assert.Contains(t, prompt, language)
	assert.Contains(t, prompt, "overview")
	assert.Contains(t, prompt, "content_type")
	assert.Contains(t, prompt, "topics")
	assert.Contains(t, prompt, "key_points")
	assert.Contains(t, prompt, "JSON")
}

func TestRAGSummaryService_BuildDeepSummaryPrompt(t *testing.T) {
	logger := zap.NewNop()

	svc := &RAGSummaryService{
		logger: logger,
	}

	baseSummary := &model.BaseSummaryData{
		Overview:    "This is a test video about programming",
		ContentType: "tutorial",
		Topics: []model.TopicWeight{
			{Name: "Go", Weight: 0.8},
			{Name: "Testing", Weight: 0.6},
		},
	}

	relevantChunks := []*model.ChunkResult{
		{
			Chunk: &model.SubtitleChunk{
				ID:        "chunk-1",
				Content:   "First chunk content",
				StartTime: "00:01:00",
				EndTime:   "00:02:00",
			},
			RelevanceScore: 0.95,
		},
		{
			Chunk: &model.SubtitleChunk{
				ID:        "chunk-2",
				Content:   "Second chunk content",
				StartTime: "00:03:00",
				EndTime:   "00:04:00",
			},
			RelevanceScore: 0.85,
		},
	}

	req := &model.DeepSummaryRequest{
		SubtitleID:         123,
		FocusAreas:         []string{"key_decisions", "action_items"},
		CustomQuery:        "What are the main takeaways?",
		ToneStyle:          "executive",
		IncludeTimestamps:  true,
		IncludeActionItems: true,
		MaxLength:          "comprehensive",
	}

	prompt := svc.buildDeepSummaryPrompt(baseSummary, relevantChunks, req, "en")

	// Verify prompt contains expected elements
	assert.Contains(t, prompt, "BASE SUMMARY:")
	assert.Contains(t, prompt, baseSummary.Overview)
	assert.Contains(t, prompt, "RELEVANT SEGMENTS")
	assert.Contains(t, prompt, "First chunk content")
	assert.Contains(t, prompt, "Second chunk content")
	assert.Contains(t, prompt, "00:01:00")
	assert.Contains(t, prompt, "FOCUS AREAS: key_decisions, action_items")
	assert.Contains(t, prompt, "USER QUERY: What are the main takeaways?")
	assert.Contains(t, prompt, "TONE STYLE: executive")
	assert.Contains(t, prompt, "timestamps")
	assert.Contains(t, prompt, "action items")
	assert.Contains(t, prompt, "comprehensive")
}

func TestRAGSummaryService_CalculateCost(t *testing.T) {
	logger := zap.NewNop()

	aiConfig := config.AIConfig{
		OpenAI: config.ProviderConfig{
			Models: []config.ModelConfig{
				{
					Name:        "gpt-4-turbo",
					InputPrice:  0.00003,
					OutputPrice: 0.00006,
				},
			},
		},
		OpenRouter: config.ProviderConfig{
			Models: []config.ModelConfig{
				{
					Name:        "anthropic/claude-3.5-sonnet",
					InputPrice:  0.000003,
					OutputPrice: 0.000015,
				},
			},
		},
	}

	svc := &RAGSummaryService{
		logger:   logger,
		aiConfig: aiConfig,
	}

	tests := []struct {
		name         string
		inputTokens  int
		outputTokens int
		modelName    string
		providerName string
		expectedCost float64
	}{
		{
			name:         "OpenAI GPT-4 Turbo",
			inputTokens:  1000,
			outputTokens: 500,
			modelName:    "gpt-4-turbo",
			providerName: "openai",
			expectedCost: 1000*0.00003 + 500*0.00006, // 0.03 + 0.03 = 0.06
		},
		{
			name:         "OpenRouter Claude",
			inputTokens:  1000,
			outputTokens: 500,
			modelName:    "anthropic/claude-3.5-sonnet",
			providerName: "openrouter",
			expectedCost: 1000*0.000003 + 500*0.000015, // 0.003 + 0.0075 = 0.0105
		},
		{
			name:         "Unknown provider",
			inputTokens:  1000,
			outputTokens: 500,
			modelName:    "gpt-4",
			providerName: "unknown",
			expectedCost: 0,
		},
		{
			name:         "Unknown model",
			inputTokens:  1000,
			outputTokens: 500,
			modelName:    "unknown-model",
			providerName: "openai",
			expectedCost: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cost := svc.calculateCost(tt.inputTokens, tt.outputTokens, tt.modelName, tt.providerName)
			assert.InDelta(t, tt.expectedCost, cost, 0.0001)
		})
	}
}

func TestModelConstants(t *testing.T) {
	// Test that model constants are defined correctly
	assert.Len(t, model.AvailableFocusAreas, 10)
	assert.Contains(t, model.AvailableFocusAreas, "key_decisions")
	assert.Contains(t, model.AvailableFocusAreas, "action_items")
	assert.Contains(t, model.AvailableFocusAreas, "technical_details")

	assert.Len(t, model.AvailableToneStyles, 6)
	assert.Contains(t, model.AvailableToneStyles, "formal")
	assert.Contains(t, model.AvailableToneStyles, "casual")
	assert.Contains(t, model.AvailableToneStyles, "executive")
}

func TestRAGStatusConstants(t *testing.T) {
	assert.Equal(t, model.RAGStatus("pending"), model.RAGStatusPending)
	assert.Equal(t, model.RAGStatus("processing"), model.RAGStatusProcessing)
	assert.Equal(t, model.RAGStatus("completed"), model.RAGStatusCompleted)
	assert.Equal(t, model.RAGStatus("failed"), model.RAGStatusFailed)
}

func TestTierLevelConstants(t *testing.T) {
	assert.Equal(t, 1, model.TierLevelBase)
	assert.Equal(t, 2, model.TierLevelDetailed)
	assert.Equal(t, 3, model.TierLevelComprehensive)
}
