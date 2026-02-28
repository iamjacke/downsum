package service

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

// AIProviderMock is a mock implementation of AIProvider for reranking tests
type AIProviderMock struct {
	mock.Mock
}

func (m *AIProviderMock) GenerateCompletion(ctx context.Context, req *CompletionRequest) (*CompletionResponse, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}

	return args.Get(0).(*CompletionResponse), args.Error(1)
}

func (m *AIProviderMock) GetModelInfo(modelName string) (*ModelInfo, error) {
	args := m.Called(modelName)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}

	return args.Get(0).(*ModelInfo), args.Error(1)
}

func (m *AIProviderMock) GetProviderName() string {
	args := m.Called()
	return args.String(0)
}

// MockProviderFactory is a mock implementation of ProviderFactory
type MockProviderFactory struct {
	mock.Mock
}

func (m *MockProviderFactory) GetProvider(name string) (AIProvider, error) {
	args := m.Called(name)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}

	return args.Get(0).(AIProvider), args.Error(1)
}

func (m *MockProviderFactory) GetDefaultProvider() (AIProvider, error) {
	args := m.Called()
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}

	return args.Get(0).(AIProvider), args.Error(1)
}

func TestDefaultRerankingConfig(t *testing.T) {
	config := DefaultRerankingConfig()

	assert.True(t, config.Enabled)
	assert.Equal(t, RerankingMethodLLM, config.Method)
	assert.Equal(t, "gpt-4-turbo", config.Model)
	assert.Equal(t, 10, config.TopK)
	assert.Equal(t, 0.0, config.MinScore)
	assert.Equal(t, 20, config.BatchSize)
	assert.Equal(t, 3, config.MaxRetries)
	assert.Equal(t, time.Second, config.RetryDelay)
}

func newTestRerankingService(method RerankingMethod) (*RerankingService, *MockProviderFactory, *AIProviderMock) { //nolint:unparam
	logger := zap.NewNop()
	mockFactory := new(MockProviderFactory)
	mockProvider := new(AIProviderMock)

	config := DefaultRerankingConfig()
	config.Method = method

	service := &RerankingService{
		providerFactory: nil, // Will be set via factory mock
		logger:          logger,
		config:          config,
	}

	return service, mockFactory, mockProvider
}

func TestRerankingService_Rerank_Disabled(t *testing.T) {
	service, _, _ := newTestRerankingService(RerankingMethodNone)
	service.config.Enabled = false

	candidates := []*RerankCandidate{
		{ID: "doc1", Content: "First document", OrigScore: 0.9},
		{ID: "doc2", Content: "Second document", OrigScore: 0.8},
	}

	ctx := context.Background()
	result, err := service.Rerank(ctx, "query", candidates)

	require.NoError(t, err)
	assert.Equal(t, RerankingMethodNone, result.Method)
	assert.Len(t, result.Candidates, 2)
	assert.Equal(t, "doc1", result.Candidates[0].ID)
}

func TestRerankingService_Rerank_MethodNone(t *testing.T) {
	service, _, _ := newTestRerankingService(RerankingMethodNone)

	candidates := []*RerankCandidate{
		{ID: "doc1", Content: "First document", OrigScore: 0.9},
		{ID: "doc2", Content: "Second document", OrigScore: 0.8},
	}

	ctx := context.Background()
	result, err := service.Rerank(ctx, "query", candidates)

	require.NoError(t, err)
	assert.Equal(t, RerankingMethodNone, result.Method)
	assert.Len(t, result.Candidates, 2)
}

func TestRerankingService_Rerank_EmptyCandidates(t *testing.T) {
	service, _, _ := newTestRerankingService(RerankingMethodLLM)

	ctx := context.Background()
	result, err := service.Rerank(ctx, "query", []*RerankCandidate{})

	require.NoError(t, err)
	assert.Empty(t, result.Candidates)
}

func TestRerankingService_Rerank_CrossEncoder(t *testing.T) {
	service, _, _ := newTestRerankingService(RerankingMethodCrossEncoder)

	candidates := []*RerankCandidate{
		{ID: "doc1", Content: "Machine learning algorithms", OrigScore: 0.7},
		{ID: "doc2", Content: "Python programming language", OrigScore: 0.9},
		{ID: "doc3", Content: "Machine learning with Python", OrigScore: 0.5},
	}

	ctx := context.Background()
	result, err := service.Rerank(ctx, "machine learning", candidates)

	require.NoError(t, err)
	assert.Len(t, result.Candidates, 3)
	assert.Equal(t, RerankingMethodCrossEncoder, result.Method)

	// Verify scores are assigned
	for _, c := range result.Candidates {
		assert.GreaterOrEqual(t, c.RerankScore, 0.0)
	}

	// Verify sorted by rerank score
	for i := 1; i < len(result.Candidates); i++ {
		assert.GreaterOrEqual(t, result.Candidates[i-1].RerankScore, result.Candidates[i].RerankScore)
	}
}

func TestRerankingService_Rerank_TopK(t *testing.T) {
	service, _, _ := newTestRerankingService(RerankingMethodCrossEncoder)
	service.config.TopK = 2

	candidates := []*RerankCandidate{
		{ID: "doc1", Content: "First document", OrigScore: 0.9},
		{ID: "doc2", Content: "Second document", OrigScore: 0.8},
		{ID: "doc3", Content: "Third document", OrigScore: 0.7},
		{ID: "doc4", Content: "Fourth document", OrigScore: 0.6},
	}

	ctx := context.Background()
	result, err := service.Rerank(ctx, "document", candidates)

	require.NoError(t, err)
	assert.Len(t, result.Candidates, 2)
}

func TestRerankingService_Rerank_MinScore(t *testing.T) {
	service, _, _ := newTestRerankingService(RerankingMethodCrossEncoder)
	service.config.MinScore = 0.5 // High threshold
	service.config.TopK = 0       // No limit

	// Create candidates where some will have low scores
	candidates := []*RerankCandidate{
		{ID: "doc1", Content: "machine learning algorithms", OrigScore: 0.9},
		{ID: "doc2", Content: "unrelated xyz content", OrigScore: 0.8},
	}

	ctx := context.Background()
	result, err := service.Rerank(ctx, "machine learning algorithms", candidates)

	require.NoError(t, err)

	// Only candidates above min score should remain
	for _, c := range result.Candidates {
		assert.GreaterOrEqual(t, c.RerankScore, service.config.MinScore)
	}
}

func TestRerankingService_RerankWithCrossEncoder(t *testing.T) {
	service, _, _ := newTestRerankingService(RerankingMethodCrossEncoder)

	candidates := []*RerankCandidate{
		{ID: "doc1", Content: "Natural language processing", OrigScore: 0.5},
		{ID: "doc2", Content: "NLP and text analysis", OrigScore: 0.6},
		{ID: "doc3", Content: "Image recognition systems", OrigScore: 0.7},
	}

	ctx := context.Background()
	reranked, err := service.rerankWithCrossEncoder(ctx, "natural language processing NLP", candidates)

	require.NoError(t, err)
	assert.Len(t, reranked, 3)

	// NLP-related docs should score higher
	// doc1 and doc2 should be at top (have matching terms)
	topTwoIDs := []string{reranked[0].ID, reranked[1].ID}
	assert.Contains(t, topTwoIDs, "doc1")
	assert.Contains(t, topTwoIDs, "doc2")
}

func TestRerankingService_RerankWithContext(t *testing.T) {
	service, _, _ := newTestRerankingService(RerankingMethodCrossEncoder)

	candidates := []*RerankCandidate{
		{
			ID:        "doc1",
			Content:   "The model performs well",
			Context:   "This section discusses machine learning model evaluation",
			OrigScore: 0.5,
		},
		{
			ID:        "doc2",
			Content:   "Fashion model walks runway",
			Context:   "This article covers fashion week events",
			OrigScore: 0.6,
		},
	}

	ctx := context.Background()
	reranked, err := service.rerankWithCrossEncoder(ctx, "machine learning model evaluation", candidates)

	require.NoError(t, err)

	// With context, doc1 should rank higher for ML query
	assert.Equal(t, "doc1", reranked[0].ID)
}

func TestConvertHybridResultsToCandidates(t *testing.T) {
	results := []*HybridSearchResult{
		{
			ChunkID:       "chunk1",
			Content:       "Content 1",
			Context:       "Context 1",
			Score:         0.9,
			SemanticScore: 0.85,
			BM25Score:     0.95,
			Metadata:      map[string]interface{}{"key": "value1"},
		},
		{
			ChunkID:       "chunk2",
			Content:       "Content 2",
			Context:       "Context 2",
			Score:         0.8,
			SemanticScore: 0.75,
			BM25Score:     0.85,
			Metadata:      map[string]interface{}{"key": "value2"},
		},
	}

	candidates := ConvertHybridResultsToCandidates(results)

	assert.Len(t, candidates, 2)

	assert.Equal(t, "chunk1", candidates[0].ID)
	assert.Equal(t, "Content 1", candidates[0].Content)
	assert.Equal(t, "Context 1", candidates[0].Context)
	assert.Equal(t, 0.9, candidates[0].OrigScore)

	assert.Equal(t, "chunk2", candidates[1].ID)
	assert.Equal(t, "Content 2", candidates[1].Content)
}

func TestConvertCandidatesToHybridResults(t *testing.T) {
	candidates := []*RerankCandidate{
		{
			ID:          "doc1",
			Content:     "Content 1",
			Context:     "Context 1",
			RerankScore: 0.95,
			Metadata:    map[string]interface{}{"key": "value1"},
		},
		{
			ID:          "doc2",
			Content:     "Content 2",
			Context:     "Context 2",
			RerankScore: 0.85,
			Metadata:    map[string]interface{}{"key": "value2"},
		},
	}

	results := ConvertCandidatesToHybridResults(candidates)

	assert.Len(t, results, 2)

	assert.Equal(t, "doc1", results[0].ChunkID)
	assert.Equal(t, "Content 1", results[0].Content)
	assert.Equal(t, "Context 1", results[0].Context)
	assert.Equal(t, 0.95, results[0].Score)

	assert.Equal(t, "doc2", results[1].ChunkID)
}

func TestTokenizeForReranking(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected map[string]int
	}{
		{
			name:  "Basic tokenization",
			input: "hello world hello",
			expected: map[string]int{
				"hello": 2,
				"world": 1,
			},
		},
		{
			name:  "Case insensitive",
			input: "Hello HELLO hello",
			expected: map[string]int{
				"hello": 3,
			},
		},
		{
			name:  "Punctuation removal",
			input: "hello, world! how are you?",
			expected: map[string]int{
				"hello": 1,
				"world": 1,
				"how":   1,
				"are":   1,
				"you":   1,
			},
		},
		{
			name:     "Short words filtered",
			input:    "a an is it",
			expected: map[string]int{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tokenizeForReranking(tt.input)
			for word, count := range tt.expected {
				assert.Equal(t, count, result[word], "word: %s", word)
			}
		})
	}
}

func TestCalculateTermOverlap(t *testing.T) {
	tests := []struct {
		name     string
		query    map[string]int
		doc      map[string]int
		expected float64
	}{
		{
			name:     "Full overlap",
			query:    map[string]int{"hello": 1, "world": 1},
			doc:      map[string]int{"hello": 1, "world": 1},
			expected: 1.0,
		},
		{
			name:     "No overlap",
			query:    map[string]int{"hello": 1},
			doc:      map[string]int{"world": 1},
			expected: 0.0,
		},
		{
			name:     "Partial overlap",
			query:    map[string]int{"hello": 1, "world": 1},
			doc:      map[string]int{"hello": 1, "foo": 1},
			expected: 0.5,
		},
		{
			name:     "Empty query",
			query:    map[string]int{},
			doc:      map[string]int{"hello": 1},
			expected: 0.0,
		},
		{
			name:     "Frequency weighted",
			query:    map[string]int{"hello": 3},
			doc:      map[string]int{"hello": 2},
			expected: 2.0 / 3.0, // min(3,2) / 3
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := calculateTermOverlap(tt.query, tt.doc)
			assert.InDelta(t, tt.expected, result, 0.01)
		})
	}
}

func TestTruncateForPrompt(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		maxLen   int
		expected string
	}{
		{
			name:     "No truncation needed",
			input:    "short text",
			maxLen:   100,
			expected: "short text",
		},
		{
			name:     "Truncation with ellipsis",
			input:    "this is a longer text that needs truncation",
			maxLen:   20,
			expected: "this is a longer tex...",
		},
		{
			name:     "Exact length",
			input:    "exact",
			maxLen:   5,
			expected: "exact",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := truncateForPrompt(tt.input, tt.maxLen)
			if len(tt.input) <= tt.maxLen {
				assert.Equal(t, tt.expected, result)
			} else {
				assert.LessOrEqual(t, len(result), tt.maxLen+3) // +3 for "..."
				assert.True(t, len(result) > tt.maxLen || result == tt.input)
			}
		})
	}
}

// Benchmark tests
func BenchmarkRerankingService_CrossEncoder(b *testing.B) {
	service, _, _ := newTestRerankingService(RerankingMethodCrossEncoder)

	candidates := make([]*RerankCandidate, 50)
	for i := 0; i < 50; i++ {
		candidates[i] = &RerankCandidate{
			ID:        "doc" + string(rune('a'+i%26)),
			Content:   "Machine learning algorithms for data analysis and pattern recognition",
			OrigScore: float64(50-i) / 50.0,
		}
	}

	ctx := context.Background()

	b.ResetTimer()

	for i := 0; i < b.N; i++ { //nolint:wsl_v5
		_, _ = service.rerankWithCrossEncoder(ctx, "machine learning data", candidates)
	}
}

func BenchmarkTokenizeForReranking(b *testing.B) {
	text := "Machine learning is a subset of artificial intelligence that enables systems to learn and improve from experience without being explicitly programmed."

	b.ResetTimer()

	for i := 0; i < b.N; i++ { //nolint:wsl_v5
		_ = tokenizeForReranking(text)
	}
}

func BenchmarkCalculateTermOverlap(b *testing.B) {
	query := tokenizeForReranking("machine learning artificial intelligence data science")
	doc := tokenizeForReranking("this document discusses machine learning and how it relates to artificial intelligence and data analysis in modern software systems")

	b.ResetTimer()

	for i := 0; i < b.N; i++ { //nolint:wsl_v5
		_ = calculateTermOverlap(query, doc)
	}
}
