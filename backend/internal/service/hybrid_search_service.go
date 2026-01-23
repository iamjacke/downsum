package service

import (
	"context"
	"sort"
	"sync"

	"github.com/Jacke/downsum/internal/model"
	"github.com/Jacke/downsum/internal/repository"
	"github.com/Jacke/downsum/internal/storage"
	"go.uber.org/zap"
)

// HybridSearchConfig holds configuration for hybrid search
type HybridSearchConfig struct {
	Enabled        bool
	RRFConstant    int     // Reciprocal Rank Fusion constant k (default: 60)
	SemanticWeight float64 // Weight for semantic search results (0.0-1.0)
	BM25Weight     float64 // Weight for BM25 results (0.0-1.0)
	TopKInitial    int     // Number of candidates to retrieve from each source
	TopKFinal      int     // Number of final results after fusion
}

// DefaultHybridSearchConfig returns sensible defaults
func DefaultHybridSearchConfig() HybridSearchConfig {
	return HybridSearchConfig{
		Enabled:        true,
		RRFConstant:    60,
		SemanticWeight: 0.5,
		BM25Weight:     0.5,
		TopKInitial:    50,
		TopKFinal:      20,
	}
}

// HybridSearchResult represents a result from hybrid search
type HybridSearchResult struct {
	ChunkID        string
	Content        string
	Context        string // Contextual enrichment (if available)
	Score          float64
	SemanticScore  float64
	BM25Score      float64
	SemanticRank   int
	BM25Rank       int
	StartTime      string
	EndTime        string
	Speaker        string
	Metadata       map[string]interface{}
}

// HybridSearchService combines semantic and lexical search
type HybridSearchService struct {
	embeddingService *EmbeddingService
	vectorStore      storage.VectorStore
	bm25Stores       map[int64]*storage.BM25Store // Per-subtitle BM25 indexes
	chunkRepo        repository.ChunkRepository
	logger           *zap.Logger
	config           HybridSearchConfig
	mu               sync.RWMutex
}

// NewHybridSearchService creates a new hybrid search service
func NewHybridSearchService(
	embeddingService *EmbeddingService,
	vectorStore storage.VectorStore,
	chunkRepo repository.ChunkRepository,
	logger *zap.Logger,
	config HybridSearchConfig,
) *HybridSearchService {
	return &HybridSearchService{
		embeddingService: embeddingService,
		vectorStore:      vectorStore,
		bm25Stores:       make(map[int64]*storage.BM25Store),
		chunkRepo:        chunkRepo,
		logger:           logger,
		config:           config,
	}
}

// IndexSubtitle indexes all chunks of a subtitle for hybrid search
func (s *HybridSearchService) IndexSubtitle(ctx context.Context, subtitleID int64) error {
	s.logger.Info("indexing subtitle for hybrid search", zap.Int64("subtitle_id", subtitleID))

	// Get all chunks
	chunks, err := s.chunkRepo.GetBySubtitle(ctx, subtitleID)
	if err != nil {
		return err
	}

	if len(chunks) == 0 {
		s.logger.Warn("no chunks found for subtitle", zap.Int64("subtitle_id", subtitleID))
		return nil
	}

	// Create BM25 index for this subtitle
	bm25Store := storage.NewBM25Store(storage.DefaultBM25Config(), s.logger)

	for _, chunk := range chunks {
		// Get enriched content (context + original if available)
		content := chunk.Content
		if chunk.ChunkSummary != "" {
			content = chunk.ChunkSummary + " " + chunk.Content
		}

		// Index in BM25
		doc := storage.BM25Document{
			ID:      chunk.ID,
			Content: content,
			Metadata: map[string]interface{}{
				"subtitle_id": subtitleID,
				"chunk_index": chunk.ChunkIndex,
				"start_time":  chunk.StartTime,
				"end_time":    chunk.EndTime,
				"speaker":     chunk.Speaker,
			},
		}
		if err := bm25Store.Index(doc); err != nil {
			s.logger.Warn("failed to index chunk in BM25", zap.String("chunk_id", chunk.ID), zap.Error(err))
		}
	}

	// Store BM25 index
	s.mu.Lock()
	s.bm25Stores[subtitleID] = bm25Store
	s.mu.Unlock()

	s.logger.Info("subtitle indexed for hybrid search",
		zap.Int64("subtitle_id", subtitleID),
		zap.Int("chunk_count", len(chunks)),
	)

	return nil
}

// Search performs hybrid search combining semantic and lexical search
func (s *HybridSearchService) Search(
	ctx context.Context,
	query string,
	subtitleID int64,
	topK int,
) ([]*HybridSearchResult, error) {
	if topK <= 0 {
		topK = s.config.TopKFinal
	}

	s.logger.Debug("performing hybrid search",
		zap.String("query", query),
		zap.Int64("subtitle_id", subtitleID),
		zap.Int("top_k", topK),
	)

	var semanticResults []storage.SearchResult
	var bm25Results []storage.BM25SearchResult
	var wg sync.WaitGroup
	var semanticErr, bm25Err error

	// Perform semantic search (if embedding service and vector store available)
	if s.embeddingService != nil && s.vectorStore != nil {
		wg.Add(1)
		go func() {
			defer wg.Done()
			semanticResults, semanticErr = s.semanticSearch(ctx, query, subtitleID)
		}()
	}

	// Perform BM25 search (if index exists for this subtitle)
	s.mu.RLock()
	bm25Store, hasBM25 := s.bm25Stores[subtitleID]
	s.mu.RUnlock()

	if hasBM25 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			filter := map[string]interface{}{"subtitle_id": subtitleID}
			bm25Results = bm25Store.SearchWithFilter(query, s.config.TopKInitial, filter)
		}()
	}

	wg.Wait()

	// Log any errors but continue with available results
	if semanticErr != nil {
		s.logger.Warn("semantic search failed", zap.Error(semanticErr))
	}
	if bm25Err != nil {
		s.logger.Warn("BM25 search failed", zap.Error(bm25Err))
	}

	// Apply Reciprocal Rank Fusion
	fusedResults := s.reciprocalRankFusion(semanticResults, bm25Results, topK)

	// Enrich results with chunk data
	return s.enrichResults(ctx, fusedResults)
}

// semanticSearch performs vector similarity search
func (s *HybridSearchService) semanticSearch(
	ctx context.Context,
	query string,
	subtitleID int64,
) ([]storage.SearchResult, error) {
	// Generate query embedding
	queryEmbedding, err := s.embeddingService.GenerateEmbedding(ctx, query)
	if err != nil {
		return nil, err
	}

	// Search in vector store
	filter := map[string]interface{}{
		"subtitle_id": subtitleID,
	}

	return s.vectorStore.Search(ctx, queryEmbedding, s.config.TopKInitial, filter)
}

// reciprocalRankFusion combines results from multiple sources using RRF
func (s *HybridSearchService) reciprocalRankFusion(
	semanticResults []storage.SearchResult,
	bm25Results []storage.BM25SearchResult,
	topK int,
) []*HybridSearchResult {
	k := float64(s.config.RRFConstant)

	// Map to store combined scores
	scores := make(map[string]*HybridSearchResult)

	// Process semantic search results
	for rank, result := range semanticResults {
		// RRF score contribution: weight / (k + rank)
		rrfScore := s.config.SemanticWeight / (k + float64(rank+1))

		if existing, ok := scores[result.ID]; ok {
			existing.Score += rrfScore
			existing.SemanticScore = float64(result.Score)
			existing.SemanticRank = rank + 1
		} else {
			scores[result.ID] = &HybridSearchResult{
				ChunkID:       result.ID,
				Score:         rrfScore,
				SemanticScore: float64(result.Score),
				SemanticRank:  rank + 1,
				BM25Rank:      -1, // Not found in BM25
				Metadata:      result.Metadata,
			}
		}
	}

	// Process BM25 results
	for rank, result := range bm25Results {
		rrfScore := s.config.BM25Weight / (k + float64(rank+1))

		if existing, ok := scores[result.ID]; ok {
			existing.Score += rrfScore
			existing.BM25Score = result.Score
			existing.BM25Rank = rank + 1
		} else {
			scores[result.ID] = &HybridSearchResult{
				ChunkID:      result.ID,
				Score:        rrfScore,
				BM25Score:    result.Score,
				BM25Rank:     rank + 1,
				SemanticRank: -1, // Not found in semantic search
				Metadata:     result.Metadata,
			}
		}
	}

	// Convert to slice and sort by score
	results := make([]*HybridSearchResult, 0, len(scores))
	for _, result := range scores {
		results = append(results, result)
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].Score > results[j].Score
	})

	// Return top K
	if topK > len(results) {
		topK = len(results)
	}

	return results[:topK]
}

// enrichResults fetches chunk data and enriches search results
func (s *HybridSearchService) enrichResults(
	ctx context.Context,
	results []*HybridSearchResult,
) ([]*HybridSearchResult, error) {
	if len(results) == 0 {
		return results, nil
	}

	// Get chunk IDs
	chunkIDs := make([]string, len(results))
	for i, r := range results {
		chunkIDs[i] = r.ChunkID
	}

	// Fetch chunks from database
	chunks, err := s.chunkRepo.GetByIDs(ctx, chunkIDs)
	if err != nil {
		s.logger.Warn("failed to fetch chunks", zap.Error(err))
		return results, nil
	}

	// Create chunk map
	chunkMap := make(map[string]*model.SubtitleChunk)
	for _, chunk := range chunks {
		chunkMap[chunk.ID] = chunk
	}

	// Enrich results
	for _, result := range results {
		if chunk, ok := chunkMap[result.ChunkID]; ok {
			result.Content = chunk.Content
			result.Context = chunk.ChunkSummary
			result.StartTime = chunk.StartTime
			result.EndTime = chunk.EndTime
			result.Speaker = chunk.Speaker
		}
	}

	return results, nil
}

// RemoveSubtitleIndex removes the BM25 index for a subtitle
func (s *HybridSearchService) RemoveSubtitleIndex(subtitleID int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.bm25Stores, subtitleID)
}

// GetIndexedSubtitles returns a list of subtitle IDs that have BM25 indexes
func (s *HybridSearchService) GetIndexedSubtitles() []int64 {
	s.mu.RLock()
	defer s.mu.RUnlock()

	ids := make([]int64, 0, len(s.bm25Stores))
	for id := range s.bm25Stores {
		ids = append(ids, id)
	}
	return ids
}

// SemanticOnlySearch performs only semantic search (for comparison/fallback)
func (s *HybridSearchService) SemanticOnlySearch(
	ctx context.Context,
	query string,
	subtitleID int64,
	topK int,
) ([]*HybridSearchResult, error) {
	if s.embeddingService == nil || s.vectorStore == nil {
		return []*HybridSearchResult{}, nil
	}

	semanticResults, err := s.semanticSearch(ctx, query, subtitleID)
	if err != nil {
		return nil, err
	}

	results := make([]*HybridSearchResult, 0, len(semanticResults))
	for rank, r := range semanticResults {
		results = append(results, &HybridSearchResult{
			ChunkID:       r.ID,
			Score:         float64(r.Score),
			SemanticScore: float64(r.Score),
			SemanticRank:  rank + 1,
			BM25Rank:      -1,
			Metadata:      r.Metadata,
		})
	}

	if topK > 0 && topK < len(results) {
		results = results[:topK]
	}

	return s.enrichResults(ctx, results)
}

// BM25OnlySearch performs only BM25 search (for comparison/fallback)
func (s *HybridSearchService) BM25OnlySearch(
	ctx context.Context,
	query string,
	subtitleID int64,
	topK int,
) ([]*HybridSearchResult, error) {
	s.mu.RLock()
	bm25Store, hasBM25 := s.bm25Stores[subtitleID]
	s.mu.RUnlock()

	if !hasBM25 {
		return []*HybridSearchResult{}, nil
	}

	filter := map[string]interface{}{"subtitle_id": subtitleID}
	bm25Results := bm25Store.SearchWithFilter(query, topK, filter)

	results := make([]*HybridSearchResult, 0, len(bm25Results))
	for rank, r := range bm25Results {
		results = append(results, &HybridSearchResult{
			ChunkID:      r.ID,
			Score:        r.Score,
			BM25Score:    r.Score,
			BM25Rank:     rank + 1,
			SemanticRank: -1,
			Metadata:     r.Metadata,
		})
	}

	return s.enrichResults(ctx, results)
}
