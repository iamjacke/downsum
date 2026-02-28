package e2e

import (
	"context"
	"testing"

	"github.com/Jacke/downsum/internal/model"
	"github.com/Jacke/downsum/internal/service"
	ragStorage "github.com/Jacke/downsum/internal/storage"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

// TestRAGPipeline_ChunkingAndIndexing tests the RAG chunking and BM25 indexing flow
func TestRAGPipeline_ChunkingAndIndexing(t *testing.T) {
	// Skip if integration tests are disabled
	if testing.Short() {
		t.Skip("Skipping RAG pipeline test in short mode")
	}

	ctx := context.Background()
	logger := zap.NewNop()

	// Create mock chunk repository
	mockChunkRepo := new(MockChunkRepository)

	// Initialize services
	tokenCounter, err := service.NewTokenCounter()
	require.NoError(t, err)

	ragChunkingSvc := service.NewRAGChunkingService(tokenCounter, mockChunkRepo, logger)
	require.NotNil(t, ragChunkingSvc)

	// Test data
	testContent := `This is the first part of the video where we discuss machine learning.
	The speaker talks about neural networks and deep learning concepts.
	[00:01:00] Now we move on to practical examples.
	Let me show you how to implement a simple neural network.
	[00:02:00] Here we define the layers and activation functions.
	The model uses ReLU activation and softmax output.
	[00:03:00] Training the model requires careful hyperparameter tuning.
	We'll use Adam optimizer with a learning rate of 0.001.`

	subtitleID := int64(123)

	// Mock expectations - ChunkSubtitle calls DeleteBySubtitle then CreateBatch
	mockChunkRepo.On("DeleteBySubtitle", ctx, subtitleID).Return(nil)
	mockChunkRepo.On("CreateBatch", ctx, mock.AnythingOfType("[]*model.SubtitleChunk")).Return(nil)

	// Test chunking with default options
	opts := model.ChunkOptions{
		ChunkSize:    500,
		ChunkOverlap: 100,
	}
	chunks, err := ragChunkingSvc.ChunkSubtitle(ctx, subtitleID, testContent, opts)
	require.NoError(t, err)
	assert.NotEmpty(t, chunks, "Should produce chunks")

	for i, chunk := range chunks {
		assert.NotEmpty(t, chunk.Content, "Chunk %d should have content", i)
		assert.Greater(t, chunk.TokenCount, 0, "Chunk %d should have positive token count", i)
		assert.Equal(t, subtitleID, chunk.SubtitleID, "Chunk %d should reference correct subtitle", i)
	}

	// Verify mock expectations
	mockChunkRepo.AssertExpectations(t)
}

// TestRAGPipeline_HybridSearch tests the hybrid search functionality
func TestRAGPipeline_HybridSearch(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping RAG hybrid search test in short mode")
	}

	ctx := context.Background()
	logger := zap.NewNop()

	// Create mock chunk repository
	mockChunkRepo := new(MockChunkRepository)

	// Initialize hybrid search service (without embedding service for BM25-only test)
	hybridConfig := service.DefaultHybridSearchConfig()
	hybridSvc := service.NewHybridSearchService(
		nil, // No embedding service
		nil, // No vector store
		mockChunkRepo,
		logger,
		hybridConfig,
	)
	require.NotNil(t, hybridSvc)

	subtitleID := int64(456)

	// Test chunks for indexing
	testChunks := []*model.SubtitleChunk{
		{ID: "chunk1", SubtitleID: subtitleID, ChunkIndex: 0, Content: "Machine learning is fascinating", StartTime: "00:00:01", EndTime: "00:00:05"},
		{ID: "chunk2", SubtitleID: subtitleID, ChunkIndex: 1, Content: "Deep learning neural networks", StartTime: "00:00:06", EndTime: "00:00:10"},
		{ID: "chunk3", SubtitleID: subtitleID, ChunkIndex: 2, Content: "Natural language processing", StartTime: "00:00:11", EndTime: "00:00:15"},
	}

	// Mock expectations for indexing
	mockChunkRepo.On("GetBySubtitle", ctx, subtitleID).Return(testChunks, nil)
	mockChunkRepo.On("GetByIDs", ctx, mock.AnythingOfType("[]string")).Return(testChunks[:2], nil)

	// Index the subtitle
	err := hybridSvc.IndexSubtitle(ctx, subtitleID)
	require.NoError(t, err)

	// Verify it's indexed
	indexed := hybridSvc.GetIndexedSubtitles()
	assert.Contains(t, indexed, subtitleID, "Subtitle should be indexed")

	// Test BM25-only search
	results, err := hybridSvc.BM25OnlySearch(ctx, "machine learning", subtitleID, 5)
	require.NoError(t, err)
	assert.NotEmpty(t, results, "Should find results for 'machine learning'")
	assert.Equal(t, "chunk1", results[0].ChunkID, "First result should be most relevant")

	// Verify mock expectations
	mockChunkRepo.AssertExpectations(t)
}

// TestRAGPipeline_ReciprocalRankFusion tests the RRF algorithm
func TestRAGPipeline_ReciprocalRankFusion(t *testing.T) {
	logger := zap.NewNop()

	hybridConfig := service.DefaultHybridSearchConfig()
	hybridSvc := service.NewHybridSearchService(nil, nil, nil, logger, hybridConfig)

	// Test data: semantic and BM25 results
	semanticResults := []ragStorage.SearchResult{
		{ID: "doc1", Score: 0.95},
		{ID: "doc2", Score: 0.85},
		{ID: "doc3", Score: 0.75},
	}

	bm25Results := []ragStorage.BM25SearchResult{
		{ID: "doc2", Score: 10.5}, // doc2 is top BM25
		{ID: "doc1", Score: 8.2},  // doc1 is second BM25
		{ID: "doc4", Score: 5.0},  // doc4 only in BM25
	}

	// Here we just verify the service exists and config is correct
	// The actual RRF algorithm is tested in hybrid_search_service_test.go
	assert.Equal(t, 60, hybridConfig.RRFConstant)
	assert.Equal(t, 0.5, hybridConfig.SemanticWeight)
	assert.Equal(t, 0.5, hybridConfig.BM25Weight)

	_ = semanticResults
	_ = bm25Results
	_ = hybridSvc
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
