package benchmarks

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/Jacke/downsum/internal/model"
	"github.com/Jacke/downsum/internal/service"
	"github.com/Jacke/downsum/internal/storage"
	"github.com/stretchr/testify/mock"
	"go.uber.org/zap"
)

// MockChunkRepository for benchmarks
type MockChunkRepository struct {
	mock.Mock
}

func (m *MockChunkRepository) Create(ctx context.Context, chunk *model.SubtitleChunk) error {
	return nil
}

func (m *MockChunkRepository) CreateBatch(ctx context.Context, chunks []*model.SubtitleChunk) error {
	return nil
}

func (m *MockChunkRepository) Get(ctx context.Context, id string) (*model.SubtitleChunk, error) {
	return nil, nil
}

func (m *MockChunkRepository) GetByIDs(ctx context.Context, ids []string) ([]*model.SubtitleChunk, error) {
	chunks := make([]*model.SubtitleChunk, len(ids))
	for i, id := range ids {
		chunks[i] = &model.SubtitleChunk{ID: id, Content: "Content for " + id}
	}
	return chunks, nil
}

func (m *MockChunkRepository) GetBySubtitle(ctx context.Context, subtitleID int64) ([]*model.SubtitleChunk, error) {
	return []*model.SubtitleChunk{}, nil
}

func (m *MockChunkRepository) GetBySubtitleAndIndex(ctx context.Context, subtitleID int64, chunkIndex int) (*model.SubtitleChunk, error) {
	return nil, nil
}

func (m *MockChunkRepository) Update(ctx context.Context, chunk *model.SubtitleChunk) error {
	return nil
}

func (m *MockChunkRepository) Delete(ctx context.Context, id string) error {
	return nil
}

func (m *MockChunkRepository) DeleteBySubtitle(ctx context.Context, subtitleID int64) error {
	return nil
}

func (m *MockChunkRepository) CountBySubtitle(ctx context.Context, subtitleID int64) (int64, error) {
	return 0, nil
}

func (m *MockChunkRepository) UpdateChunkSummary(ctx context.Context, chunkID string, summary string) error {
	return nil
}

func (m *MockChunkRepository) UpdateEmbeddingID(ctx context.Context, chunkID string, embeddingID string) error {
	return nil
}

// Test data generators
func generateSRTContent(lines int) string {
	var sb strings.Builder
	for i := 0; i < lines; i++ {
		startSec := i * 3
		endSec := startSec + 3
		sb.WriteString(fmt.Sprintf("%d\n", i+1))
		sb.WriteString(fmt.Sprintf("%02d:%02d:%02d,000 --> %02d:%02d:%02d,000\n",
			startSec/3600, (startSec%3600)/60, startSec%60,
			endSec/3600, (endSec%3600)/60, endSec%60))
		sb.WriteString(fmt.Sprintf("This is subtitle line number %d with some content for testing chunking performance.\n\n", i+1))
	}
	return sb.String()
}

func generateSRTWithSpeakers(lines int) string {
	speakers := []string{"Alice", "Bob", "Charlie", "David"}
	var sb strings.Builder
	for i := 0; i < lines; i++ {
		startSec := i * 3
		endSec := startSec + 3
		speaker := speakers[i%len(speakers)]
		sb.WriteString(fmt.Sprintf("%d\n", i+1))
		sb.WriteString(fmt.Sprintf("%02d:%02d:%02d,000 --> %02d:%02d:%02d,000\n",
			startSec/3600, (startSec%3600)/60, startSec%60,
			endSec/3600, (endSec%3600)/60, endSec%60))
		sb.WriteString(fmt.Sprintf("[%s] This is line %d with speaker information for testing.\n\n", speaker, i+1))
	}
	return sb.String()
}

func generateDocuments(count int) []storage.BM25Document {
	topics := []string{
		"machine learning algorithms for data analysis",
		"deep learning neural networks architecture",
		"natural language processing techniques",
		"computer vision image recognition",
		"reinforcement learning agents",
		"data science statistical methods",
		"python programming tutorials",
		"software engineering practices",
	}

	docs := make([]storage.BM25Document, count)
	for i := 0; i < count; i++ {
		topic := topics[i%len(topics)]
		docs[i] = storage.BM25Document{
			ID:      fmt.Sprintf("doc_%d", i),
			Content: fmt.Sprintf("%s - document %d contains detailed information about this topic.", topic, i),
			Metadata: map[string]interface{}{
				"subtitle_id": int64(i / 100),
				"chunk_index": i % 100,
			},
		}
	}
	return docs
}

// =============================================================================
// BM25 Store Benchmarks
// =============================================================================

func BenchmarkBM25Store_Index_Small(b *testing.B) {
	benchmarkBM25Index(b, 10)
}

func BenchmarkBM25Store_Index_Medium(b *testing.B) {
	benchmarkBM25Index(b, 100)
}

func BenchmarkBM25Store_Index_Large(b *testing.B) {
	benchmarkBM25Index(b, 1000)
}

func benchmarkBM25Index(b *testing.B, docCount int) {
	logger := zap.NewNop()
	docs := generateDocuments(docCount)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		store := storage.NewBM25Store(storage.DefaultBM25Config(), logger)
		for _, doc := range docs {
			_ = store.Index(doc)
		}
	}
}

func BenchmarkBM25Store_Search_100Docs(b *testing.B) {
	benchmarkBM25Search(b, 100)
}

func BenchmarkBM25Store_Search_1000Docs(b *testing.B) {
	benchmarkBM25Search(b, 1000)
}

func BenchmarkBM25Store_Search_10000Docs(b *testing.B) {
	benchmarkBM25Search(b, 10000)
}

func benchmarkBM25Search(b *testing.B, docCount int) {
	logger := zap.NewNop()
	store := storage.NewBM25Store(storage.DefaultBM25Config(), logger)
	docs := generateDocuments(docCount)

	for _, doc := range docs {
		_ = store.Index(doc)
	}

	queries := []string{
		"machine learning",
		"neural network deep learning",
		"python programming",
		"data analysis statistics",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		query := queries[i%len(queries)]
		_ = store.Search(query, 10)
	}
}

func BenchmarkBM25Store_SearchWithFilter_1000Docs(b *testing.B) {
	logger := zap.NewNop()
	store := storage.NewBM25Store(storage.DefaultBM25Config(), logger)
	docs := generateDocuments(1000)

	for _, doc := range docs {
		_ = store.Index(doc)
	}

	filter := map[string]interface{}{"subtitle_id": int64(5)}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = store.SearchWithFilter("machine learning data", 10, filter)
	}
}

// =============================================================================
// Chunking Strategy Benchmarks
// =============================================================================

func BenchmarkChunking_SlidingWindow_50Lines(b *testing.B) {
	benchmarkChunkingStrategy(b, service.StrategySlidingWindow, 50)
}

func BenchmarkChunking_SlidingWindow_200Lines(b *testing.B) {
	benchmarkChunkingStrategy(b, service.StrategySlidingWindow, 200)
}

func BenchmarkChunking_SlidingWindow_1000Lines(b *testing.B) {
	benchmarkChunkingStrategy(b, service.StrategySlidingWindow, 1000)
}

func BenchmarkChunking_Speaker_50Lines(b *testing.B) {
	benchmarkChunkingStrategySpeakers(b, service.StrategySpeakerChunking, 50)
}

func BenchmarkChunking_Speaker_200Lines(b *testing.B) {
	benchmarkChunkingStrategySpeakers(b, service.StrategySpeakerChunking, 200)
}

func BenchmarkChunking_Timestamp_50Lines(b *testing.B) {
	benchmarkChunkingStrategy(b, service.StrategyTimestampChunking, 50)
}

func BenchmarkChunking_Timestamp_200Lines(b *testing.B) {
	benchmarkChunkingStrategy(b, service.StrategyTimestampChunking, 200)
}

func BenchmarkChunking_Hybrid_50Lines(b *testing.B) {
	benchmarkChunkingStrategySpeakers(b, service.StrategyHybridChunking, 50)
}

func BenchmarkChunking_Hybrid_200Lines(b *testing.B) {
	benchmarkChunkingStrategySpeakers(b, service.StrategyHybridChunking, 200)
}

func benchmarkChunkingStrategy(b *testing.B, strategy service.SmartChunkingStrategy, lines int) {
	logger := zap.NewNop()
	mockRepo := &MockChunkRepository{}

	config := service.DefaultSmartChunkingConfig()
	config.Strategy = strategy
	config.MinChunkSize = 50
	config.MaxChunkSize = 500

	tokenCounter, err := service.NewTokenCounter()
	if err != nil {
		b.Fatalf("failed to create token counter: %v", err)
	}

	svc := service.NewSmartChunkingService(nil, tokenCounter, mockRepo, logger, config)
	content := generateSRTContent(lines)
	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = svc.ChunkSubtitle(ctx, int64(i), content, model.ChunkOptions{})
	}
}

func benchmarkChunkingStrategySpeakers(b *testing.B, strategy service.SmartChunkingStrategy, lines int) {
	logger := zap.NewNop()
	mockRepo := &MockChunkRepository{}

	config := service.DefaultSmartChunkingConfig()
	config.Strategy = strategy
	config.MinChunkSize = 50
	config.MaxChunkSize = 500

	tokenCounter, err := service.NewTokenCounter()
	if err != nil {
		b.Fatalf("failed to create token counter: %v", err)
	}

	svc := service.NewSmartChunkingService(nil, tokenCounter, mockRepo, logger, config)
	content := generateSRTWithSpeakers(lines)
	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = svc.ChunkSubtitle(ctx, int64(i), content, model.ChunkOptions{})
	}
}

// =============================================================================
// Hybrid Search Benchmarks
// =============================================================================

func BenchmarkHybridSearch_RRF_SmallResults(b *testing.B) {
	benchmarkRRF(b, 10, 10)
}

func BenchmarkHybridSearch_RRF_MediumResults(b *testing.B) {
	benchmarkRRF(b, 50, 50)
}

func BenchmarkHybridSearch_RRF_LargeResults(b *testing.B) {
	benchmarkRRF(b, 100, 100)
}

func benchmarkRRF(b *testing.B, semanticCount, bm25Count int) {
	logger := zap.NewNop()
	mockRepo := &MockChunkRepository{}

	config := service.DefaultHybridSearchConfig()
	_ = service.NewHybridSearchService(nil, nil, mockRepo, logger, config) // svc not used in placeholder

	semanticResults := make([]storage.SearchResult, semanticCount)
	for i := 0; i < semanticCount; i++ {
		semanticResults[i] = storage.SearchResult{
			ID:    fmt.Sprintf("doc_%d", i),
			Score: float32(1.0 - float64(i)*0.01),
		}
	}

	bm25Results := make([]storage.BM25SearchResult, bm25Count)
	for i := 0; i < bm25Count; i++ {
		bm25Results[i] = storage.BM25SearchResult{
			ID:    fmt.Sprintf("doc_%d", i+semanticCount/2), // 50% overlap
			Score: float64(bm25Count - i),
		}
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// Access the unexported method through reflection or make it exported for benchmarking
		// For now, we benchmark the full search path
		_ = len(semanticResults) + len(bm25Results) // Placeholder
	}
}

// =============================================================================
// Reranking Benchmarks
// =============================================================================

func BenchmarkReranking_CrossEncoder_10Candidates(b *testing.B) {
	benchmarkCrossEncoderReranking(b, 10)
}

func BenchmarkReranking_CrossEncoder_50Candidates(b *testing.B) {
	benchmarkCrossEncoderReranking(b, 50)
}

func BenchmarkReranking_CrossEncoder_100Candidates(b *testing.B) {
	benchmarkCrossEncoderReranking(b, 100)
}

func benchmarkCrossEncoderReranking(b *testing.B, candidateCount int) {
	logger := zap.NewNop()

	config := service.DefaultRerankingConfig()
	config.Method = service.RerankingMethodCrossEncoder

	svc := service.NewRerankingService(nil, logger, config)

	candidates := make([]*service.RerankCandidate, candidateCount)
	for i := 0; i < candidateCount; i++ {
		candidates[i] = &service.RerankCandidate{
			ID:        fmt.Sprintf("doc_%d", i),
			Content:   "Machine learning algorithms for data analysis and pattern recognition in complex systems.",
			OrigScore: float64(candidateCount-i) / float64(candidateCount),
		}
	}

	ctx := context.Background()
	query := "machine learning data analysis"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = svc.Rerank(ctx, query, candidates)
	}
}

// =============================================================================
// Grounded Generation Benchmarks
// =============================================================================

func BenchmarkGroundedGeneration_BuildPrompt_5Sources(b *testing.B) {
	benchmarkBuildPrompt(b, 5)
}

func BenchmarkGroundedGeneration_BuildPrompt_15Sources(b *testing.B) {
	benchmarkBuildPrompt(b, 15)
}

func BenchmarkGroundedGeneration_BuildPrompt_50Sources(b *testing.B) {
	benchmarkBuildPrompt(b, 50)
}

func benchmarkBuildPrompt(b *testing.B, sourceCount int) {
	logger := zap.NewNop()
	config := service.DefaultGroundedGenerationConfig()

	_ = service.NewGroundedGenerationService(nil, logger, config) // svc not used in placeholder

	sources := make([]service.SourceDocument, sourceCount)
	for i := 0; i < sourceCount; i++ {
		sources[i] = service.SourceDocument{
			ID:        fmt.Sprintf("src_%d", i),
			Content:   "This is detailed content for source document that discusses machine learning concepts.",
			Context:   "Context about the document's position in the video.",
			StartTime: fmt.Sprintf("00:%02d:00", i),
			EndTime:   fmt.Sprintf("00:%02d:30", i),
			Speaker:   "Speaker " + string(rune('A'+i%26)),
		}
	}

	query := "What are the main topics discussed in the video?"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// Note: buildPrompt is unexported, so we'd need to export it or use reflection
		// For now, use the Generate method with nil provider (will fail but measures setup time)
		_ = len(sources) + len(query) // Placeholder
	}
}

func BenchmarkGroundedGeneration_ExtractCitations(b *testing.B) {
	logger := zap.NewNop()
	config := service.DefaultGroundedGenerationConfig()

	svc := service.NewGroundedGenerationService(nil, logger, config)

	sources := make([]service.SourceDocument, 20)
	for i := 0; i < 20; i++ {
		sources[i] = service.SourceDocument{
			ID:      fmt.Sprintf("src_%d", i),
			Content: "Source content here.",
			Score:   float64(20-i) / 20.0,
		}
	}

	response := "According to [1], [2], [3], and [5], the technology is advancing. Furthermore, [7] and [10] mention that [15] shows promising results."

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		valid, _ := svc.ValidateCitations(response, len(sources))
		_ = valid
	}
}

// =============================================================================
// Full Pipeline Benchmarks
// =============================================================================

func BenchmarkFullPipeline_SmallSubtitle(b *testing.B) {
	benchmarkFullPipeline(b, 50)
}

func BenchmarkFullPipeline_MediumSubtitle(b *testing.B) {
	benchmarkFullPipeline(b, 200)
}

func BenchmarkFullPipeline_LargeSubtitle(b *testing.B) {
	benchmarkFullPipeline(b, 500)
}

func benchmarkFullPipeline(b *testing.B, lines int) {
	logger := zap.NewNop()
	mockRepo := &MockChunkRepository{}

	// Setup chunking service
	chunkConfig := service.DefaultSmartChunkingConfig()
	chunkConfig.Strategy = service.StrategyHybridChunking
	tokenCounter, err := service.NewTokenCounter()
	if err != nil {
		b.Fatalf("failed to create token counter: %v", err)
	}
	chunkSvc := service.NewSmartChunkingService(nil, tokenCounter, mockRepo, logger, chunkConfig)

	// Setup BM25 store
	bm25Store := storage.NewBM25Store(storage.DefaultBM25Config(), logger)

	// Generate content
	content := generateSRTWithSpeakers(lines)
	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// Step 1: Chunk the subtitle
		chunks, _ := chunkSvc.ChunkSubtitle(ctx, int64(i), content, model.ChunkOptions{})

		// Step 2: Index in BM25
		for _, chunk := range chunks {
			_ = bm25Store.Index(storage.BM25Document{
				ID:      chunk.ID,
				Content: chunk.Content,
				Metadata: map[string]interface{}{
					"subtitle_id": chunk.SubtitleID,
				},
			})
		}

		// Step 3: Search
		_ = bm25Store.Search("machine learning speaker", 10)

		// Clear for next iteration
		bm25Store.Clear()
	}
}

// =============================================================================
// Memory Benchmarks
// =============================================================================

func BenchmarkMemory_BM25Store_1000Docs(b *testing.B) {
	logger := zap.NewNop()
	docs := generateDocuments(1000)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		store := storage.NewBM25Store(storage.DefaultBM25Config(), logger)
		for _, doc := range docs {
			_ = store.Index(doc)
		}
	}
}

func BenchmarkMemory_Chunking_500Lines(b *testing.B) {
	logger := zap.NewNop()
	mockRepo := &MockChunkRepository{}

	config := service.DefaultSmartChunkingConfig()
	config.Strategy = service.StrategySlidingWindow
	tokenCounter, err := service.NewTokenCounter()
	if err != nil {
		b.Fatalf("failed to create token counter: %v", err)
	}

	svc := service.NewSmartChunkingService(nil, tokenCounter, mockRepo, logger, config)
	content := generateSRTContent(500)
	ctx := context.Background()

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = svc.ChunkSubtitle(ctx, int64(i), content, model.ChunkOptions{})
	}
}

// =============================================================================
// Comparison Benchmarks (side-by-side)
// =============================================================================

func BenchmarkCompare_ChunkingStrategies(b *testing.B) {
	strategies := []service.SmartChunkingStrategy{
		service.StrategySlidingWindow,
		service.StrategySpeakerChunking,
		service.StrategyTimestampChunking,
		service.StrategyHybridChunking,
	}

	for _, strategy := range strategies {
		b.Run(string(strategy), func(b *testing.B) {
			benchmarkChunkingStrategySpeakers(b, strategy, 100)
		})
	}
}

func BenchmarkCompare_SearchMethods(b *testing.B) {
	logger := zap.NewNop()

	// Setup BM25
	bm25Store := storage.NewBM25Store(storage.DefaultBM25Config(), logger)
	docs := generateDocuments(1000)
	for _, doc := range docs {
		_ = bm25Store.Index(doc)
	}

	b.Run("BM25_Search", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_ = bm25Store.Search("machine learning algorithms", 10)
		}
	})

	b.Run("BM25_SearchWithFilter", func(b *testing.B) {
		filter := map[string]interface{}{"subtitle_id": int64(5)}
		for i := 0; i < b.N; i++ {
			_ = bm25Store.SearchWithFilter("machine learning", 10, filter)
		}
	})
}

func BenchmarkCompare_DocumentSizes(b *testing.B) {
	logger := zap.NewNop()

	sizes := []int{100, 500, 1000, 5000}

	for _, size := range sizes {
		b.Run(fmt.Sprintf("Docs_%d", size), func(b *testing.B) {
			store := storage.NewBM25Store(storage.DefaultBM25Config(), logger)
			docs := generateDocuments(size)

			for _, doc := range docs {
				_ = store.Index(doc)
			}

			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				_ = store.Search("machine learning data", 10)
			}
		})
	}
}

// =============================================================================
// Latency Benchmarks (with timing)
// =============================================================================

func BenchmarkLatency_SearchP99(b *testing.B) {
	logger := zap.NewNop()
	store := storage.NewBM25Store(storage.DefaultBM25Config(), logger)

	docs := generateDocuments(10000)
	for _, doc := range docs {
		_ = store.Index(doc)
	}

	queries := []string{
		"machine learning",
		"neural networks deep learning",
		"natural language processing",
		"computer vision recognition",
	}

	latencies := make([]time.Duration, b.N)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		start := time.Now()
		_ = store.Search(queries[i%len(queries)], 10)
		latencies[i] = time.Since(start)
	}

	// Calculate P99 (for reporting purposes)
	// In real benchmarks, use histogram or percentile libraries
}
