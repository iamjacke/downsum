package service

import (
	"context"
	"testing"

	"github.com/Jacke/downsum/internal/model"
	"github.com/Jacke/downsum/internal/storage"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

// VectorStoreMock is a mock implementation of VectorStore for hybrid search tests
type VectorStoreMock struct {
	mock.Mock
}

func (m *VectorStoreMock) Initialize(ctx context.Context) error {
	args := m.Called(ctx)
	return args.Error(0)
}

func (m *VectorStoreMock) Upsert(ctx context.Context, item storage.VectorItem) error {
	args := m.Called(ctx, item)
	return args.Error(0)
}

func (m *VectorStoreMock) BatchUpsert(ctx context.Context, items []storage.VectorItem) error {
	args := m.Called(ctx, items)
	return args.Error(0)
}

func (m *VectorStoreMock) Delete(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *VectorStoreMock) DeleteByFilter(ctx context.Context, filter map[string]interface{}) error {
	args := m.Called(ctx, filter)
	return args.Error(0)
}

func (m *VectorStoreMock) Search(ctx context.Context, query []float32, topK int, filter map[string]interface{}) ([]storage.SearchResult, error) {
	args := m.Called(ctx, query, topK, filter)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}

	return args.Get(0).([]storage.SearchResult), args.Error(1)
}

func (m *VectorStoreMock) SearchWithShouldFilter(ctx context.Context, query []float32, topK int,
	baseFilter map[string]interface{}, shouldKey string, shouldValues []string) ([]storage.SearchResult, error) {
	args := m.Called(ctx, query, topK, baseFilter, shouldKey, shouldValues)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}

	return args.Get(0).([]storage.SearchResult), args.Error(1)
}

func (m *VectorStoreMock) Get(ctx context.Context, id string) (*storage.VectorItem, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}

	return args.Get(0).(*storage.VectorItem), args.Error(1)
}

func (m *VectorStoreMock) Close() error {
	args := m.Called()
	return args.Error(0)
}

// EmbeddingServiceMock is a mock implementation of EmbeddingService for hybrid search tests
type EmbeddingServiceMock struct {
	mock.Mock
}

func (m *EmbeddingServiceMock) GenerateEmbedding(ctx context.Context, text string) ([]float32, error) {
	args := m.Called(ctx, text)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}

	return args.Get(0).([]float32), args.Error(1)
}

func (m *EmbeddingServiceMock) GenerateEmbeddings(ctx context.Context, texts []string) ([][]float32, error) {
	args := m.Called(ctx, texts)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}

	return args.Get(0).([][]float32), args.Error(1)
}

func TestDefaultHybridSearchConfig(t *testing.T) {
	config := DefaultHybridSearchConfig()

	assert.True(t, config.Enabled)
	assert.Equal(t, 60, config.RRFConstant)
	assert.Equal(t, 0.5, config.SemanticWeight)
	assert.Equal(t, 0.5, config.BM25Weight)
	assert.Equal(t, 50, config.TopKInitial)
	assert.Equal(t, 20, config.TopKFinal)
}

func newTestHybridSearchService() (*HybridSearchService, *VectorStoreMock, *EmbeddingServiceMock, *MockChunkRepository) { //nolint:unparam
	logger := zap.NewNop()
	mockVectorStore := new(VectorStoreMock)
	mockEmbeddingService := new(EmbeddingServiceMock)
	mockChunkRepo := new(MockChunkRepository)

	config := DefaultHybridSearchConfig()

	// Create a real embedding service wrapper
	embeddingSvc := &EmbeddingService{}

	service := &HybridSearchService{
		embeddingService: embeddingSvc,
		vectorStore:      mockVectorStore,
		bm25Stores:       make(map[int64]*storage.BM25Store),
		chunkRepo:        mockChunkRepo,
		logger:           logger,
		config:           config,
	}

	return service, mockVectorStore, mockEmbeddingService, mockChunkRepo
}

func TestHybridSearchService_IndexSubtitle(t *testing.T) {
	service, _, _, mockChunkRepo := newTestHybridSearchService()

	chunks := []*model.SubtitleChunk{
		{ID: "chunk1", SubtitleID: 123, Content: "First chunk content", ChunkIndex: 0},
		{ID: "chunk2", SubtitleID: 123, Content: "Second chunk content", ChunkIndex: 1},
		{ID: "chunk3", SubtitleID: 123, Content: "Third chunk content", ChunkIndex: 2},
	}

	mockChunkRepo.On("GetBySubtitle", mock.Anything, int64(123)).Return(chunks, nil)

	ctx := context.Background()
	err := service.IndexSubtitle(ctx, 123)

	require.NoError(t, err)

	// Check that BM25 store was created
	service.mu.RLock()
	_, exists := service.bm25Stores[123]
	service.mu.RUnlock()

	assert.True(t, exists)
	mockChunkRepo.AssertExpectations(t)
}

func TestHybridSearchService_IndexSubtitle_EmptyChunks(t *testing.T) {
	service, _, _, mockChunkRepo := newTestHybridSearchService()

	mockChunkRepo.On("GetBySubtitle", mock.Anything, int64(123)).Return([]*model.SubtitleChunk{}, nil)

	ctx := context.Background()
	err := service.IndexSubtitle(ctx, 123)

	require.NoError(t, err)
	mockChunkRepo.AssertExpectations(t)
}

func TestHybridSearchService_Search_BM25Only(t *testing.T) {
	service, _, _, mockChunkRepo := newTestHybridSearchService()
	service.embeddingService = nil // Disable semantic search
	service.vectorStore = nil

	// Create BM25 index first
	bm25Store := storage.NewBM25Store(storage.DefaultBM25Config(), zap.NewNop())

	docs := []storage.BM25Document{
		{ID: "chunk1", Content: "Machine learning is fascinating", Metadata: map[string]interface{}{"subtitle_id": int64(123)}},
		{ID: "chunk2", Content: "Deep learning neural networks", Metadata: map[string]interface{}{"subtitle_id": int64(123)}},
		{ID: "chunk3", Content: "Natural language processing", Metadata: map[string]interface{}{"subtitle_id": int64(123)}},
	}

	for _, doc := range docs {
		_ = bm25Store.Index(doc)
	}

	service.mu.Lock()
	service.bm25Stores[123] = bm25Store
	service.mu.Unlock()

	// Mock chunk enrichment
	mockChunkRepo.On("GetByIDs", mock.Anything, mock.Anything).Return([]*model.SubtitleChunk{
		{ID: "chunk1", Content: "Machine learning is fascinating", StartTime: "00:00:01", EndTime: "00:00:05"},
		{ID: "chunk2", Content: "Deep learning neural networks", StartTime: "00:00:06", EndTime: "00:00:10"},
	}, nil)

	ctx := context.Background()
	results, err := service.Search(ctx, "machine learning", 123, 10)

	require.NoError(t, err)
	assert.NotEmpty(t, results)

	// First result should be most relevant to "machine learning"
	assert.Equal(t, "chunk1", results[0].ChunkID)
}

func TestHybridSearchService_ReciprocalRankFusion(t *testing.T) {
	service, _, _, _ := newTestHybridSearchService()

	semanticResults := []storage.SearchResult{
		{ID: "doc1", Score: 0.95},
		{ID: "doc2", Score: 0.85},
		{ID: "doc3", Score: 0.75},
	}

	bm25Results := []storage.BM25SearchResult{
		{ID: "doc2", Score: 10.5}, // doc2 is top BM25
		{ID: "doc1", Score: 8.2},  // doc1 is second BM25
		{ID: "doc4", Score: 5.0},  // doc4 only in BM25
	}

	results := service.reciprocalRankFusion(semanticResults, bm25Results, 10)

	assert.NotEmpty(t, results)

	// doc1 and doc2 should be boosted (appear in both)
	topIDs := make(map[string]bool)
	for i := 0; i < 2 && i < len(results); i++ {
		topIDs[results[i].ChunkID] = true
	}

	assert.True(t, topIDs["doc1"] || topIDs["doc2"], "doc1 or doc2 should be in top 2")

	// Verify scores are in descending order
	for i := 1; i < len(results); i++ {
		assert.GreaterOrEqual(t, results[i-1].Score, results[i].Score)
	}
}

func TestHybridSearchService_ReciprocalRankFusion_WeightBalance(t *testing.T) {
	service, _, _, _ := newTestHybridSearchService()

	tests := []struct {
		name           string
		semanticWeight float64
		bm25Weight     float64
	}{
		{"Equal weights", 0.5, 0.5},
		{"Semantic heavy", 0.8, 0.2},
		{"BM25 heavy", 0.2, 0.8},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service.config.SemanticWeight = tt.semanticWeight
			service.config.BM25Weight = tt.bm25Weight

			semanticResults := []storage.SearchResult{
				{ID: "semantic_top", Score: 0.99},
				{ID: "shared", Score: 0.8},
			}

			bm25Results := []storage.BM25SearchResult{
				{ID: "bm25_top", Score: 15.0},
				{ID: "shared", Score: 10.0},
			}

			results := service.reciprocalRankFusion(semanticResults, bm25Results, 10)
			assert.NotEmpty(t, results)

			// Shared document should benefit from both rankings
			sharedFound := false

			for _, r := range results { //nolint:wsl_v5
				if r.ChunkID == "shared" {
					sharedFound = true

					assert.Greater(t, r.SemanticScore, 0.0)
					assert.Greater(t, r.BM25Score, 0.0)

					break
				}
			}

			assert.True(t, sharedFound)
		})
	}
}

func TestHybridSearchService_EnrichResults(t *testing.T) {
	service, _, _, mockChunkRepo := newTestHybridSearchService()

	results := []*HybridSearchResult{
		{ChunkID: "chunk1", Score: 0.9},
		{ChunkID: "chunk2", Score: 0.8},
	}

	mockChunkRepo.On("GetByIDs", mock.Anything, []string{"chunk1", "chunk2"}).Return([]*model.SubtitleChunk{
		{ID: "chunk1", Content: "Content 1", ChunkSummary: "Summary 1", StartTime: "00:00:01", EndTime: "00:00:05", Speaker: "Alice"},
		{ID: "chunk2", Content: "Content 2", ChunkSummary: "Summary 2", StartTime: "00:00:06", EndTime: "00:00:10", Speaker: "Bob"},
	}, nil)

	ctx := context.Background()
	enriched, err := service.enrichResults(ctx, results)

	require.NoError(t, err)
	assert.Len(t, enriched, 2)

	assert.Equal(t, "Content 1", enriched[0].Content)
	assert.Equal(t, "Summary 1", enriched[0].Context)
	assert.Equal(t, "00:00:01", enriched[0].StartTime)
	assert.Equal(t, "Alice", enriched[0].Speaker)

	assert.Equal(t, "Content 2", enriched[1].Content)
	assert.Equal(t, "Bob", enriched[1].Speaker)
}

func TestHybridSearchService_RemoveSubtitleIndex(t *testing.T) {
	service, _, _, _ := newTestHybridSearchService()

	// Add a BM25 store
	bm25Store := storage.NewBM25Store(storage.DefaultBM25Config(), zap.NewNop())

	service.mu.Lock()
	service.bm25Stores[123] = bm25Store
	service.mu.Unlock()

	// Verify it exists
	service.mu.RLock()
	_, exists := service.bm25Stores[123]
	service.mu.RUnlock()
	assert.True(t, exists)

	// Remove it
	service.RemoveSubtitleIndex(123)

	// Verify it's gone
	service.mu.RLock()
	_, exists = service.bm25Stores[123]
	service.mu.RUnlock()
	assert.False(t, exists)
}

func TestHybridSearchService_GetIndexedSubtitles(t *testing.T) {
	service, _, _, _ := newTestHybridSearchService()

	// Add some BM25 stores
	for _, id := range []int64{100, 200, 300} {
		bm25Store := storage.NewBM25Store(storage.DefaultBM25Config(), zap.NewNop())

		service.mu.Lock()
		service.bm25Stores[id] = bm25Store
		service.mu.Unlock()
	}

	indexed := service.GetIndexedSubtitles()

	assert.Len(t, indexed, 3)
	assert.Contains(t, indexed, int64(100))
	assert.Contains(t, indexed, int64(200))
	assert.Contains(t, indexed, int64(300))
}

func TestHybridSearchService_BM25OnlySearch(t *testing.T) {
	service, _, _, mockChunkRepo := newTestHybridSearchService()

	// Create BM25 index
	bm25Store := storage.NewBM25Store(storage.DefaultBM25Config(), zap.NewNop())

	docs := []storage.BM25Document{
		{ID: "chunk1", Content: "Python programming tutorial", Metadata: map[string]interface{}{"subtitle_id": int64(123)}},
		{ID: "chunk2", Content: "Java enterprise development", Metadata: map[string]interface{}{"subtitle_id": int64(123)}},
	}

	for _, doc := range docs {
		_ = bm25Store.Index(doc)
	}

	service.mu.Lock()
	service.bm25Stores[123] = bm25Store
	service.mu.Unlock()

	mockChunkRepo.On("GetByIDs", mock.Anything, mock.Anything).Return([]*model.SubtitleChunk{
		{ID: "chunk1", Content: "Python programming tutorial"},
	}, nil)

	ctx := context.Background()
	results, err := service.BM25OnlySearch(ctx, "python programming", 123, 5)

	require.NoError(t, err)
	assert.NotEmpty(t, results)
	assert.Equal(t, "chunk1", results[0].ChunkID)
	assert.Equal(t, -1, results[0].SemanticRank)
	assert.Greater(t, results[0].BM25Rank, 0)
}

func TestHybridSearchService_BM25OnlySearch_NoIndex(t *testing.T) {
	service, _, _, _ := newTestHybridSearchService()

	ctx := context.Background()
	results, err := service.BM25OnlySearch(ctx, "query", 999, 5)

	require.NoError(t, err)
	assert.Empty(t, results)
}

// Benchmark tests
func BenchmarkHybridSearchService_ReciprocalRankFusion(b *testing.B) {
	service, _, _, _ := newTestHybridSearchService()

	// Generate test data
	semanticResults := make([]storage.SearchResult, 50)
	bm25Results := make([]storage.BM25SearchResult, 50)

	for i := 0; i < 50; i++ {
		semanticResults[i] = storage.SearchResult{ID: "doc" + string(rune('a'+i%26)), Score: float32(1.0 - float64(i)*0.02)}
		bm25Results[i] = storage.BM25SearchResult{ID: "doc" + string(rune('a'+i%26)), Score: 50.0 - float64(i)}
	}

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		_ = service.reciprocalRankFusion(semanticResults, bm25Results, 20)
	}
}

func BenchmarkHybridSearchService_Search(b *testing.B) {
	service, _, _, mockChunkRepo := newTestHybridSearchService()
	service.embeddingService = nil
	service.vectorStore = nil

	// Create BM25 index with many documents
	bm25Store := storage.NewBM25Store(storage.DefaultBM25Config(), zap.NewNop())

	for i := 0; i < 1000; i++ {
		doc := storage.BM25Document{
			ID:       "chunk" + string(rune(i)),
			Content:  "Machine learning and artificial intelligence content for testing search performance",
			Metadata: map[string]interface{}{"subtitle_id": int64(123)},
		}
		_ = bm25Store.Index(doc)
	}

	service.mu.Lock()
	service.bm25Stores[123] = bm25Store
	service.mu.Unlock()

	mockChunkRepo.On("GetByIDs", mock.Anything, mock.Anything).Return([]*model.SubtitleChunk{}, nil)

	ctx := context.Background()

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		_, _ = service.Search(ctx, "machine learning", 123, 20)
	}
}
