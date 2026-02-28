package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/Jacke/downsum/internal/config"
	"github.com/Jacke/downsum/internal/llm"
	"github.com/Jacke/downsum/internal/metrics"
	"github.com/Jacke/downsum/internal/model"
	"github.com/Jacke/downsum/internal/reranker"
	"github.com/Jacke/downsum/internal/repository"
	"github.com/Jacke/downsum/internal/retrieval"
	"github.com/Jacke/downsum/internal/storage"
	"github.com/Jacke/downsum/pkg/citation"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

// RAGSummaryService handles RAG-enhanced summary generation
type RAGSummaryService struct {
	embeddingService *EmbeddingService
	chunkingService  *RAGChunkingService
	vectorStore      storage.VectorStore
	hybridSearch     *HybridSearchService // For BM25 fallback
	subtitleRepo     repository.SubtitleRepository
	summaryRepo      repository.SummaryRepository
	chunkRepo        repository.ChunkRepository
	storage          storage.Storage
	providerFactory  *ProviderFactory
	llmRouter        *llm.Router // Optional: when set, used instead of providerFactory for generation
	tokenCounter     *TokenCounter
	apiUsageLogger   *APIUsageLogger
	logger           *zap.Logger
	ragConfig        config.RAGConfig
	aiConfig         config.AIConfig

	// Hierarchical RAG pipeline (optional, set via SetHierarchicalPipeline).
	hierRetriever *retrieval.HierarchicalRetriever
	hierReranker  reranker.Reranker
	hierBudget    *retrieval.BudgetManager
	citationRes   *citation.Resolver
}

// ─── Vector-store adapter ──────────────────────────────────────────────────────

// qdrantVectorSearchAdapter adapts storage.VectorStore to the retrieval.VectorSearcher interface.
type qdrantVectorSearchAdapter struct {
	store storage.VectorStore
}

func (a *qdrantVectorSearchAdapter) Search(ctx context.Context, query []float32, topK int, filter map[string]any) ([]retrieval.VectorSearchResult, error) {
	results, err := a.store.Search(ctx, query, topK, filter)
	if err != nil {
		return nil, err
	}

	out := make([]retrieval.VectorSearchResult, len(results))

	for i, r := range results {
		out[i] = retrieval.VectorSearchResult{
			ID:       r.ID,
			Score:    r.Score,
			Metadata: r.Metadata,
		}
	}

	return out, nil
}

// SearchWithShouldFilter bridges storage.VectorStore.SearchWithShouldFilter to
// the retrieval.VectorSearcher interface.
func (a *qdrantVectorSearchAdapter) SearchWithShouldFilter(ctx context.Context, query []float32, topK int,
	baseFilter map[string]any, shouldKey string, shouldValues []string) ([]retrieval.VectorSearchResult, error) {
	// storage.VectorStore uses map[string]interface{} — convert from map[string]any
	// (both are the same underlying type in Go 1.18+, but explicit conversion keeps
	// the call unambiguous across package boundaries).
	baseFilterIface := make(map[string]interface{}, len(baseFilter))
	for k, v := range baseFilter {
		baseFilterIface[k] = v
	}

	results, err := a.store.SearchWithShouldFilter(ctx, query, topK, baseFilterIface, shouldKey, shouldValues)
	if err != nil {
		return nil, err
	}

	out := make([]retrieval.VectorSearchResult, len(results))
	for i, r := range results {
		md := make(map[string]any, len(r.Metadata))
		for k, v := range r.Metadata {
			md[k] = v
		}

		out[i] = retrieval.VectorSearchResult{
			ID:       r.ID,
			Score:    r.Score,
			Metadata: md,
		}
	}

	return out, nil
}

// NewQdrantVectorSearchAdapter wraps a storage.VectorStore as a retrieval.VectorSearcher.
func NewQdrantVectorSearchAdapter(store storage.VectorStore) retrieval.VectorSearcher {
	return &qdrantVectorSearchAdapter{store: store}
}

// ─── Citation fetcher adapter ──────────────────────────────────────────────────

// chunkCitationFetcher adapts repository types to the citation.Fetcher interface.
type chunkCitationFetcher struct {
	chunkRepo    repository.ChunkRepository
	subtitleRepo repository.SubtitleRepository
}

func (f *chunkCitationFetcher) GetChunksByIDs(ctx context.Context, ids []string) ([]citation.Chunk, error) {
	chunks, err := f.chunkRepo.GetByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}

	out := make([]citation.Chunk, len(chunks))

	for i, ch := range chunks {
		out[i] = citation.Chunk{
			ID:       ch.ID,
			SourceID: fmt.Sprintf("%d", ch.SubtitleID),
			Content:  ch.Content,
		}
	}

	return out, nil
}

func (f *chunkCitationFetcher) GetSourceTitle(ctx context.Context, sourceID string) (string, error) {
	var id int64

	fmt.Sscanf(sourceID, "%d", &id) //nolint:errcheck

	sub, err := f.subtitleRepo.GetByID(ctx, id)
	if err != nil {
		return sourceID, nil // graceful fallback
	}

	if sub.Title != "" {
		return sub.Title, nil
	}

	return sub.VideoID, nil
}

// NewChunkCitationFetcher creates a citation.Fetcher backed by repository types.
func NewChunkCitationFetcher(chunkRepo repository.ChunkRepository, subtitleRepo repository.SubtitleRepository) citation.Fetcher {
	return &chunkCitationFetcher{chunkRepo: chunkRepo, subtitleRepo: subtitleRepo}
}

// NewRAGSummaryService creates a new RAG summary service.
//
//nolint:gocritic // ragConfig/aiConfig are large structs; changing signatures is out of scope
func NewRAGSummaryService(
	embeddingService *EmbeddingService,
	chunkingService *RAGChunkingService,
	vectorStore storage.VectorStore,
	subtitleRepo repository.SubtitleRepository,
	summaryRepo repository.SummaryRepository,
	chunkRepo repository.ChunkRepository,
	storage storage.Storage,
	providerFactory *ProviderFactory,
	tokenCounter *TokenCounter,
	apiUsageLogger *APIUsageLogger,
	logger *zap.Logger,
	ragConfig config.RAGConfig,
	aiConfig config.AIConfig,
) *RAGSummaryService {
	return &RAGSummaryService{
		embeddingService: embeddingService,
		chunkingService:  chunkingService,
		vectorStore:      vectorStore,
		subtitleRepo:     subtitleRepo,
		summaryRepo:      summaryRepo,
		chunkRepo:        chunkRepo,
		storage:          storage,
		providerFactory:  providerFactory,
		tokenCounter:     tokenCounter,
		apiUsageLogger:   apiUsageLogger,
		logger:           logger,
		ragConfig:        ragConfig,
		aiConfig:         aiConfig,
	}
}

// SetHybridSearchService sets the hybrid search service for BM25 fallback
func (s *RAGSummaryService) SetHybridSearchService(hybridSearch *HybridSearchService) {
	s.hybridSearch = hybridSearch
}

// SetLLMRouter sets an optional LLM router that, when present, replaces the
// ProviderFactory for generation tasks.  This enables direct Claude / Gemini
// access without going through OpenRouter.
func (s *RAGSummaryService) SetLLMRouter(r *llm.Router) {
	s.llmRouter = r
}

// SetHierarchicalPipeline wires the full hierarchical RAG pipeline components.
// Once set, GenerateDeepSummaryV2 uses them instead of the flat vector search.
func (s *RAGSummaryService) SetHierarchicalPipeline(
	ret *retrieval.HierarchicalRetriever,
	rer reranker.Reranker,
	budget *retrieval.BudgetManager,
	cit *citation.Resolver,
) {
	s.hierRetriever = ret
	s.hierReranker = rer
	s.hierBudget = budget
	s.citationRes = cit
}

// HasHierarchicalPipeline returns true when the hierarchical retriever and
// reranker are both configured, so callers can decide between V1 and V2.
func (s *RAGSummaryService) HasHierarchicalPipeline() bool {
	return s.hierRetriever != nil && s.hierReranker != nil
}

// GenerateDeepSummaryV2 uses the full hierarchical RAG pipeline:
//
//	query → HierarchicalRetriever → AdaptiveReranker → LLM → citations
//
// Falls back to GenerateDeepSummary when the pipeline components are not wired.
func (s *RAGSummaryService) GenerateDeepSummaryV2(ctx context.Context, req *model.DeepSummaryRequest) (*model.DeepSummaryResponse, error) {
	if s.hierRetriever == nil || s.hierReranker == nil {
		s.logger.Debug("hierarchical pipeline not configured, falling back to GenerateDeepSummary")
		return s.GenerateDeepSummary(ctx, req)
	}

	startTime := time.Now()

	s.logger.Info("generating deep summary v2 (hierarchical)",
		zap.Int64("subtitle_id", req.SubtitleID),
		zap.String("query", req.CustomQuery),
	)

	query := s.buildSearchQuery(req)
	if query == "" {
		query = "key points"
	}

	// Build a filter scoped to this subtitle.
	sourceFilter := map[string]any{
		"subtitle_id": req.SubtitleID,
	}

	// ── L1 → L2 → L3 hierarchical retrieval ────────────────────────────────
	hierChunks, err := s.hierRetriever.Retrieve(ctx, query, sourceFilter)
	if err != nil {
		s.logger.Warn("hierarchical retrieval failed, falling back to v1",
			zap.Error(err), zap.Int64("subtitle_id", req.SubtitleID))

		return s.GenerateDeepSummary(ctx, req)
	}

	if len(hierChunks) == 0 {
		s.logger.Debug("hierarchical retrieval returned no results, falling back to v1",
			zap.Int64("subtitle_id", req.SubtitleID))

		return s.GenerateDeepSummary(ctx, req)
	}

	// ── Adaptive re-ranking ─────────────────────────────────────────────────
	docs := make([]reranker.Document, len(hierChunks))
	for i, rc := range hierChunks {
		docs[i] = reranker.Document{
			ID:      rc.Chunk.ID,
			Content: rc.Chunk.Content,
			Score:   rc.Score,
		}
	}

	topK := s.ragConfig.Retrieval.TopK
	if topK <= 0 {
		topK = 10
	}

	ranked, err := s.hierReranker.Rerank(ctx, query, docs, topK)
	if err != nil {
		s.logger.Warn("reranking failed, falling back to top-K from retrieval",
			zap.Error(err))
		// Build ranked manually from hierChunks.
		n := topK
		if n > len(hierChunks) {
			n = len(hierChunks)
		}

		ranked = make([]reranker.RankedDocument, n)

		for i := range ranked {
			ranked[i] = reranker.RankedDocument{
				Document:    docs[i],
				RerankScore: docs[i].Score,
				Rank:        i + 1,
			}
		}
	}

	// ── Build context string ────────────────────────────────────────────────
	var sb strings.Builder

	for _, rd := range ranked {
		if rd.Content != "" {
			sb.WriteString(rd.Content)
			sb.WriteString("\n\n---\n\n")
		}
	}

	contextText := strings.TrimSuffix(sb.String(), "\n\n---\n\n")

	// ── LLM generation ─────────────────────────────────────────────────────
	language := req.Language
	if language == "" {
		language = "en"
	}

	prompt := buildDeepSummaryPrompt(contextText, req.CustomQuery, req.FocusAreas, req.ToneStyle, req.MaxLength, language)

	provider, err := s.getProvider(req.Provider)
	if err != nil {
		return nil, fmt.Errorf("v2: get provider: %w", err)
	}

	modelName := req.Model
	if modelName == "" {
		modelName = s.aiConfig.Summarization.DefaultModel
	}

	temperature := req.Temperature
	if temperature == 0 {
		temperature = s.aiConfig.Summarization.Temperature
	}

	maxTokens := req.MaxTokens
	if maxTokens == 0 {
		maxTokens = s.aiConfig.Summarization.MaxTokens
	}

	completionReq := &CompletionRequest{
		Model: modelName,
		Messages: []Message{
			{Role: "system", Content: "You are an expert analyst. Provide focused, detailed summaries based on the user's requirements."},
			{Role: "user", Content: prompt},
		},
		Temperature: temperature,
		MaxTokens:   maxTokens,
	}

	resp, err := provider.GenerateCompletion(ctx, completionReq)
	if err != nil {
		return nil, fmt.Errorf("v2: generate completion: %w", err)
	}

	// ── Citation resolution ─────────────────────────────────────────────────
	chunkIDs := make([]string, len(ranked))

	scores := make(map[string]float64, len(ranked))

	for i, rd := range ranked {
		chunkIDs[i] = rd.ID
		scores[rd.ID] = rd.RerankScore
	}

	var citations []model.Citation

	if s.citationRes != nil {
		pkgCits, citErr := s.citationRes.Resolve(ctx, chunkIDs, scores)
		if citErr != nil {
			s.logger.Warn("citation resolution failed", zap.Error(citErr))
		} else {
			citations = make([]model.Citation, len(pkgCits))
			for i, c := range pkgCits {
				citations[i] = model.Citation{
					ChunkID:        c.ChunkID,
					TextPreview:    c.Snippet,
					RelevanceScore: float32(c.Score),
				}
			}
		}
	}

	summaryID := uuid.NewString()
	processingTime := int(time.Since(startTime).Milliseconds())

	metrics.RAGProcessingDuration.WithLabelValues("deep_summary_v2", "success").Observe(time.Since(startTime).Seconds())
	metrics.RAGOperations.WithLabelValues("deep_summary_v2", "success").Inc()

	s.logger.Info("deep summary v2 generated",
		zap.Int64("subtitle_id", req.SubtitleID),
		zap.Int("chunks_retrieved", len(hierChunks)),
		zap.Int("chunks_reranked", len(ranked)),
	)

	return &model.DeepSummaryResponse{
		ID:         summaryID,
		SubtitleID: req.SubtitleID,
		Tier:       "deep",
		Status:     "completed",
		Content:    resp.Content,
		Citations:  citations,
		Metadata: &model.SummaryMetadata{
			TokenCount:      resp.InputTokens + resp.OutputTokens,
			Model:           modelName,
			Provider:        provider.GetProviderName(),
			ChunksRetrieved: len(ranked),
			ProcessingTimeMs: processingTime,
			GeneratedAt:     time.Now().Format(time.RFC3339),
		},
	}, nil
}

// ProcessSubtitleForRAG processes a subtitle for RAG: chunks it, generates embeddings, and stores in vector DB
func (s *RAGSummaryService) ProcessSubtitleForRAG(ctx context.Context, subtitleID int64) error {
	startTime := time.Now()

	s.logger.Info("starting RAG processing for subtitle", zap.Int64("subtitle_id", subtitleID))

	// Get subtitle
	subtitle, err := s.subtitleRepo.GetByID(ctx, subtitleID)
	if err != nil {
		return fmt.Errorf("failed to get subtitle: %w", err)
	}

	// Update RAG status to processing
	if err := s.subtitleRepo.UpdateRAGStatus(ctx, subtitleID, string(model.RAGStatusProcessing)); err != nil {
		s.logger.Warn("failed to update RAG status", zap.Error(err))
	}

	// Load subtitle content from storage
	subtitlePath := filepath.Join(subtitle.VideoID, "subtitle.txt")

	contentBytes, err := s.storage.Get(ctx, subtitlePath)
	if err != nil {
		s.updateRAGStatusFailed(ctx, subtitleID, err)
		return fmt.Errorf("failed to load subtitle content: %w", err)
	}

	content := string(contentBytes)

	// Create chunk options from config
	opts := model.ChunkOptions{
		Strategy:           s.ragConfig.Chunking.Strategy,
		ChunkSize:          s.ragConfig.Chunking.ChunkSize,
		ChunkOverlap:       s.ragConfig.Chunking.ChunkOverlap,
		PreserveTimestamps: s.ragConfig.Chunking.PreserveTimestamps,
		PreserveSpeakers:   s.ragConfig.Chunking.PreserveSpeakers,
	}

	// Chunk the subtitle
	chunks, err := s.chunkingService.ChunkSubtitle(ctx, subtitleID, content, opts)
	if err != nil {
		s.updateRAGStatusFailed(ctx, subtitleID, err)
		return fmt.Errorf("failed to chunk subtitle: %w", err)
	}

	s.logger.Info("subtitle chunked", zap.Int64("subtitle_id", subtitleID), zap.Int("chunk_count", len(chunks)))

	// Generate embeddings for all chunks
	if s.embeddingService != nil && s.vectorStore != nil {
		if err := s.embedAndStoreChunks(ctx, subtitleID, chunks); err != nil {
			s.updateRAGStatusFailed(ctx, subtitleID, err)
			return fmt.Errorf("failed to embed chunks: %w", err)
		}
	}

	// Update RAG status to completed
	if err := s.subtitleRepo.UpdateRAGStatus(ctx, subtitleID, string(model.RAGStatusCompleted)); err != nil {
		s.logger.Warn("failed to update RAG status", zap.Error(err))
	}

	if err := s.subtitleRepo.UpdateChunksCount(ctx, subtitleID, int64(len(chunks))); err != nil {
		s.logger.Warn("failed to update chunks count", zap.Error(err))
	}

	// Record metrics
	duration := time.Since(startTime).Seconds()
	metrics.RAGProcessingDuration.WithLabelValues("full_process", "success").Observe(duration)
	metrics.RAGOperations.WithLabelValues("full_process", "success").Inc()
	metrics.ChunksPerSubtitle.Observe(float64(len(chunks)))

	s.logger.Info("RAG processing completed",
		zap.Int64("subtitle_id", subtitleID),
		zap.Int("chunks_processed", len(chunks)),
		zap.Float64("duration_seconds", duration),
	)

	return nil
}

// embedAndStoreChunks generates embeddings and stores them in the vector database
func (s *RAGSummaryService) embedAndStoreChunks(ctx context.Context, subtitleID int64, chunks []*model.SubtitleChunk) error {
	if len(chunks) == 0 {
		return nil
	}

	// Extract texts for embedding
	texts := make([]string, len(chunks))
	for i, chunk := range chunks {
		texts[i] = chunk.Content
	}

	// Generate embeddings in batch
	embeddings, err := s.embeddingService.GenerateEmbeddings(ctx, texts)
	if err != nil {
		return fmt.Errorf("failed to generate embeddings: %w", err)
	}

	// Prepare vector items for storage
	vectorItems := make([]storage.VectorItem, len(chunks))
	for i, chunk := range chunks {
		vectorItems[i] = storage.VectorItem{
			ID:     chunk.ID,
			Vector: embeddings[i],
			Metadata: map[string]interface{}{
				"subtitle_id":     subtitleID,
				"chunk_index":     chunk.ChunkIndex,
				"start_time":      chunk.StartTime,
				"end_time":        chunk.EndTime,
				"speaker":         chunk.Speaker,
				"content_preview": truncateString(chunk.Content, 200),
				"level":           3,
				"content":         chunk.Content,
			},
		}

		// Update chunk with embedding ID
		chunk.EmbeddingID = chunk.ID
		if err := s.chunkRepo.UpdateEmbeddingID(ctx, chunk.ID, chunk.ID); err != nil {
			s.logger.Warn("failed to update chunk embedding ID", zap.Error(err))
		}
	}

	// Split vector items into batches
	workerCount := 5
	if workerCount > len(vectorItems) {
		workerCount = len(vectorItems)
	}

	if workerCount == 0 {
		workerCount = 1
	}

	batchSize := (len(vectorItems) + workerCount - 1) / workerCount

	done := make(chan error, workerCount)
	batches := make([][]storage.VectorItem, 0, workerCount)

	// Create batches
	for i := 0; i < len(vectorItems); i += batchSize {
		end := i + batchSize
		if end > len(vectorItems) {
			end = len(vectorItems)
		}

		batches = append(batches, vectorItems[i:end])
	}

	for _, batch := range batches {
		go func(b []storage.VectorItem) {
			err := s.vectorStore.BatchUpsert(ctx, b)
			done <- err
		}(batch)
	}

	var errs []error

	for range batches {
		if err := <-done; err != nil {
			errs = append(errs, err)
		}
	}

	if len(errs) > 0 {
		return fmt.Errorf("failed to store embeddings: %w", errors.Join(errs...))
	}

	s.logger.Info("embeddings stored in vector database",
		zap.Int64("subtitle_id", subtitleID),
		zap.Int("count", len(vectorItems)),
	)

	return nil
}

// GenerateBaseSummary generates a comprehensive base summary for a subtitle
func (s *RAGSummaryService) GenerateBaseSummary(ctx context.Context, req *model.BaseSummaryRequest) (*model.BaseSummaryResponse, error) {
	startTime := time.Now()

	s.logger.Info("generating base summary",
		zap.Int64("subtitle_id", req.SubtitleID),
		zap.String("language", req.Language),
	)

	// Check for cached summary (if not forcing refresh)
	if !req.ForceRefresh {
		cached, err := s.getCachedBaseSummary(ctx, req.SubtitleID, req.Language)
		if err == nil && cached != nil {
			metrics.SummaryCacheHits.WithLabelValues("base").Inc()
			s.logger.Info("returning cached base summary", zap.Int64("subtitle_id", req.SubtitleID))

			return cached, nil
		}

		metrics.SummaryCacheMisses.WithLabelValues("base").Inc()
	}

	// Get subtitle
	subtitle, err := s.subtitleRepo.GetByID(ctx, req.SubtitleID)
	if err != nil {
		return nil, fmt.Errorf("failed to get subtitle: %w", err)
	}

	// Get all chunks for this subtitle
	chunks, err := s.chunkRepo.GetBySubtitle(ctx, req.SubtitleID)
	if err != nil {
		return nil, fmt.Errorf("failed to get chunks: %w", err)
	}

	// If no chunks exist, process the subtitle first
	if len(chunks) == 0 {
		if err := s.ProcessSubtitleForRAG(ctx, req.SubtitleID); err != nil {
			return nil, fmt.Errorf("failed to process subtitle for RAG: %w", err)
		}

		chunks, err = s.chunkRepo.GetBySubtitle(ctx, req.SubtitleID)
		if err != nil {
			return nil, fmt.Errorf("failed to get chunks after processing: %w", err)
		}
	}

	// Get AI provider
	provider, err := s.getProvider(req.Provider)
	if err != nil {
		return nil, fmt.Errorf("failed to get AI provider: %w", err)
	}

	// Get model name
	modelName := req.Model
	if modelName == "" {
		modelName = s.aiConfig.Summarization.DefaultModel
	}

	// Set default language
	language := req.Language
	if language == "" {
		language = "en"
	}

	// Combine all chunk content
	var contentBuilder strings.Builder

	for _, chunk := range chunks {
		if contentBuilder.Len() > 0 {
			contentBuilder.WriteString("\n\n")
		}

		if chunk.StartTime != "" {
			fmt.Fprintf(&contentBuilder, "[%s] ", chunk.StartTime)
		}

		contentBuilder.WriteString(chunk.Content)
	}

	fullContent := contentBuilder.String()

	// Generate base summary using structured prompt
	prompt := s.buildBaseSummaryPrompt(fullContent, language)

	completionReq := &CompletionRequest{
		Model: modelName,
		Messages: []Message{
			{Role: "system", Content: "You are an expert summarizer. Always respond with valid JSON matching the requested schema."},
			{Role: "user", Content: prompt},
		},
		Temperature: s.aiConfig.Summarization.Temperature,
		MaxTokens:   s.aiConfig.Summarization.MaxTokens,
	}

	resp, err := provider.GenerateCompletion(ctx, completionReq)
	if err != nil {
		return nil, fmt.Errorf("failed to generate summary: %w", err)
	}

	// Parse the structured response
	baseSummaryData, err := s.parseBaseSummaryResponse(resp.Content)
	if err != nil {
		s.logger.Warn("failed to parse structured response, using raw content",
			zap.Error(err),
			zap.String("response", truncateString(resp.Content, 500)),
		)
		// Create minimal structured response from raw content
		baseSummaryData = &model.BaseSummaryData{
			Overview:    resp.Content,
			ContentType: "unknown",
			Language:    language,
		}
	}

	baseSummaryData.Language = language

	// Create summary record
	summaryID := uuid.NewString()
	processingTime := int(time.Since(startTime).Milliseconds())

	// Store the summary
	summaryJSON, err := json.Marshal(baseSummaryData)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal summary data: %w", err)
	}

	storagePath := filepath.Join(subtitle.VideoID, "summaries", fmt.Sprintf("base_%s.json", summaryID))
	if err := s.storage.Put(ctx, storagePath, summaryJSON); err != nil {
		return nil, fmt.Errorf("failed to store summary: %w", err)
	}

	// Create summary record in database
	summary := &model.Summary{
		ID:             summaryID,
		SubtitleID:     req.SubtitleID,
		Language:       language,
		Provider:       provider.GetProviderName(),
		Model:          modelName,
		StoragePath:    storagePath,
		TokenCount:     int32(resp.InputTokens + resp.OutputTokens),
		ProcessingTime: int32(processingTime),
		Status:         "completed",
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	if err := s.summaryRepo.Create(ctx, summary); err != nil {
		s.logger.Warn("failed to store summary record", zap.Error(err))
	}

	// Build response
	response := &model.BaseSummaryResponse{
		ID:         summaryID,
		SubtitleID: req.SubtitleID,
		Tier:       "base",
		Status:     "completed",
		Data:       baseSummaryData,
		Metadata: &model.SummaryMetadata{
			TokenCount:       resp.InputTokens + resp.OutputTokens,
			Cost:             s.calculateCost(resp.InputTokens, resp.OutputTokens, modelName, provider.GetProviderName()),
			Model:            modelName,
			Provider:         provider.GetProviderName(),
			ChunksProcessed:  len(chunks),
			TotalChunks:      len(chunks),
			ProcessingTimeMs: processingTime,
			GeneratedAt:      time.Now().Format(time.RFC3339),
		},
	}

	// Record metrics
	totalTokens := resp.InputTokens + resp.OutputTokens
	cost := s.calculateCost(resp.InputTokens, resp.OutputTokens, modelName, provider.GetProviderName())

	metrics.RAGProcessingDuration.WithLabelValues("base_summary", "success").Observe(time.Since(startTime).Seconds())
	metrics.RAGOperations.WithLabelValues("base_summary", "success").Inc()
	metrics.SummaryTokens.WithLabelValues("base", provider.GetProviderName()).Observe(float64(totalTokens))
	metrics.SummaryCost.WithLabelValues("base", provider.GetProviderName()).Observe(cost)

	s.logger.Info("base summary generated",
		zap.Int64("subtitle_id", req.SubtitleID),
		zap.String("summary_id", summaryID),
		zap.Int("token_count", totalTokens),
	)

	return response, nil
}

// GenerateDeepSummary generates a focused summary using RAG retrieval
func (s *RAGSummaryService) GenerateDeepSummary(ctx context.Context, req *model.DeepSummaryRequest) (*model.DeepSummaryResponse, error) {
	startTime := time.Now()

	s.logger.Info("generating deep summary",
		zap.Int64("subtitle_id", req.SubtitleID),
		zap.Strings("focus_areas", req.FocusAreas),
		zap.String("custom_query", req.CustomQuery),
	)

	// Check for cached or in-flight deep summary (unless force refresh)
	if !req.ForceRefresh {
		// First check for completed summaries
		cached, err := s.getCachedDeepSummary(ctx, req)
		if err == nil && cached != nil {
			metrics.SummaryCacheHits.WithLabelValues("deep").Inc()
			s.logger.Info("returning cached deep summary",
				zap.Int64("subtitle_id", req.SubtitleID),
				zap.String("summary_id", cached.ID),
			)

			return cached, nil
		}

		// Check for in-flight summaries (pending/processing) with matching params
		inFlight, err := s.getInFlightDeepSummary(ctx, req)
		if err == nil && inFlight != nil {
			s.logger.Info("returning in-flight deep summary",
				zap.Int64("subtitle_id", req.SubtitleID),
				zap.String("summary_id", inFlight.ID),
				zap.String("status", inFlight.Status),
			)

			return inFlight, nil
		}

		metrics.SummaryCacheMisses.WithLabelValues("deep").Inc()
	}

	// Get subtitle
	subtitle, err := s.subtitleRepo.GetByID(ctx, req.SubtitleID)
	if err != nil {
		return nil, fmt.Errorf("failed to get subtitle: %w", err)
	}

	// Get or generate base summary first
	var baseSummaryData *model.BaseSummaryData
	if req.BaseSummaryID != "" {
		baseSummaryData, err = s.getBaseSummaryData(ctx, subtitle.VideoID, req.BaseSummaryID)
		if err != nil {
			s.logger.Warn("failed to load base summary, generating new one", zap.Error(err))
		}
	}

	if baseSummaryData == nil {
		// Generate base summary first
		baseResp, err := s.GenerateBaseSummary(ctx, &model.BaseSummaryRequest{
			SubtitleID: req.SubtitleID,
			Language:   req.Language,
			Provider:   req.Provider,
			Model:      req.Model,
		})
		if err != nil {
			return nil, fmt.Errorf("failed to generate base summary: %w", err)
		}

		baseSummaryData = baseResp.Data
		req.BaseSummaryID = baseResp.ID
	}

	// Retrieve relevant chunks using RAG
	relevantChunks, err := s.retrieveRelevantChunks(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve relevant chunks: %w", err)
	}

	// Get AI provider
	provider, err := s.getProvider(req.Provider)
	if err != nil {
		return nil, fmt.Errorf("failed to get AI provider: %w", err)
	}

	// Get model name
	modelName := req.Model
	if modelName == "" {
		modelName = s.aiConfig.Summarization.DefaultModel
	}

	// Set default language
	language := req.Language
	if language == "" {
		language = "en"
	}

	// Build deep summary prompt
	prompt := s.buildDeepSummaryPrompt(baseSummaryData, relevantChunks, req, language)

	temperature := req.Temperature
	if temperature == 0 {
		temperature = s.aiConfig.Summarization.Temperature
	}

	maxTokens := req.MaxTokens
	if maxTokens == 0 {
		maxTokens = s.aiConfig.Summarization.MaxTokens
	}

	completionReq := &CompletionRequest{
		Model: modelName,
		Messages: []Message{
			{Role: "system", Content: "You are an expert analyst. Provide focused, detailed summaries based on the user's requirements. Always cite specific timestamps when referencing content."},
			{Role: "user", Content: prompt},
		},
		Temperature: temperature,
		MaxTokens:   maxTokens,
	}

	resp, err := provider.GenerateCompletion(ctx, completionReq)
	if err != nil {
		return nil, fmt.Errorf("failed to generate deep summary: %w", err)
	}

	// Parse the response
	deepSummaryData, err := s.parseDeepSummaryResponse(resp.Content)
	if err != nil {
		s.logger.Warn("failed to parse structured response",
			zap.Error(err),
		)

		deepSummaryData = &model.DeepSummaryData{
			Overview:      resp.Content,
			CustomContent: resp.Content,
		}
	}

	// Build citations from relevant chunks
	citations := make([]model.Citation, len(relevantChunks))
	for i, result := range relevantChunks {
		citations[i] = model.Citation{
			ChunkID:        result.Chunk.ID,
			StartTime:      result.Chunk.StartTime,
			EndTime:        result.Chunk.EndTime,
			TextPreview:    truncateString(result.Chunk.Content, 200),
			RelevanceScore: result.RelevanceScore,
		}
	}

	// Create summary record
	summaryID := uuid.NewString()
	processingTime := int(time.Since(startTime).Milliseconds())

	// Build response
	response := &model.DeepSummaryResponse{
		ID:            summaryID,
		SubtitleID:    req.SubtitleID,
		BaseSummaryID: req.BaseSummaryID,
		Tier:          "deep",
		Status:        "completed",
		Content:       resp.Content,
		Sections:      deepSummaryData,
		Citations:     citations,
		Metadata: &model.SummaryMetadata{
			TokenCount:       resp.InputTokens + resp.OutputTokens,
			Cost:             s.calculateCost(resp.InputTokens, resp.OutputTokens, modelName, provider.GetProviderName()),
			Model:            modelName,
			Provider:         provider.GetProviderName(),
			ChunksRetrieved:  len(relevantChunks),
			ProcessingTimeMs: processingTime,
			GeneratedAt:      time.Now().Format(time.RFC3339),
		},
	}

	// Store the deep summary for caching
	storagePath := filepath.Join(subtitle.VideoID, "summaries", fmt.Sprintf("deep_%s.json", summaryID))
	summaryData, _ := json.Marshal(deepSummaryData)

	if err := s.storage.Put(ctx, storagePath, summaryData); err != nil {
		s.logger.Warn("failed to store deep summary", zap.Error(err))
	}

	// Store params for cache matching
	if err := s.storeSummaryParams(ctx, subtitle.VideoID, summaryID, req); err != nil {
		s.logger.Warn("failed to store summary params", zap.Error(err))
	}

	// Store citations
	if err := s.storeCitations(ctx, subtitle.VideoID, summaryID, citations); err != nil {
		s.logger.Warn("failed to store citations", zap.Error(err))
	}

	// Save to database for tracking
	summary := &model.Summary{
		ID:             summaryID,
		SubtitleID:     req.SubtitleID,
		Language:       language,
		Provider:       provider.GetProviderName(),
		Model:          modelName,
		StoragePath:    storagePath,
		Status:         "completed",
		TokenCount:     int32(resp.InputTokens + resp.OutputTokens),
		Cost:           s.calculateCost(resp.InputTokens, resp.OutputTokens, modelName, provider.GetProviderName()),
		ProcessingTime: int32(processingTime),
	}
	if err := s.summaryRepo.Create(ctx, summary); err != nil {
		s.logger.Warn("failed to save summary to database", zap.Error(err))
	}

	// Record metrics
	deepTokens := resp.InputTokens + resp.OutputTokens
	deepCost := s.calculateCost(resp.InputTokens, resp.OutputTokens, modelName, provider.GetProviderName())

	metrics.RAGProcessingDuration.WithLabelValues("deep_summary", "success").Observe(time.Since(startTime).Seconds())
	metrics.RAGOperations.WithLabelValues("deep_summary", "success").Inc()
	metrics.SummaryTokens.WithLabelValues("deep", provider.GetProviderName()).Observe(float64(deepTokens))
	metrics.SummaryCost.WithLabelValues("deep", provider.GetProviderName()).Observe(deepCost)
	metrics.VectorSearchResults.Observe(float64(len(relevantChunks)))

	s.logger.Info("deep summary generated",
		zap.Int64("subtitle_id", req.SubtitleID),
		zap.String("summary_id", summaryID),
		zap.Int("chunks_retrieved", len(relevantChunks)),
	)

	return response, nil
}

// retrieveRelevantChunks retrieves chunks relevant to the deep summary request using RAG
// Falls back to BM25 search if vector search fails
func (s *RAGSummaryService) retrieveRelevantChunks(ctx context.Context, req *model.DeepSummaryRequest) ([]*model.ChunkResult, error) {
	// Build search query from request
	query := s.buildSearchQuery(req)

	topK := s.ragConfig.Retrieval.TopK
	if topK <= 0 {
		topK = 10
	}

	// Try vector search first (with BM25 fallback)
	results, err := s.vectorSearchWithFallback(ctx, query, req.SubtitleID, topK)
	if err != nil {
		return nil, err
	}

	// Filter by minimum relevance score
	minScore := s.ragConfig.Retrieval.MinRelevanceScore
	if minScore <= 0 {
		minScore = 0.7
	}

	var filteredResults []*model.ChunkResult

	for _, result := range results {
		if result.RelevanceScore >= float32(minScore) {
			filteredResults = append(filteredResults, result)
		}
	}

	// Sort by relevance score (highest first)
	sort.Slice(filteredResults, func(i, j int) bool {
		return filteredResults[i].RelevanceScore > filteredResults[j].RelevanceScore
	})

	return filteredResults, nil
}

// buildSearchQuery constructs a search query from the request
func (s *RAGSummaryService) buildSearchQuery(req *model.DeepSummaryRequest) string {
	var queryParts []string

	if req.CustomQuery != "" {
		queryParts = append(queryParts, req.CustomQuery)
	}

	for _, focus := range req.FocusAreas {
		switch focus {
		case "key_decisions":
			queryParts = append(queryParts, "decisions conclusions agreements")
		case "action_items":
			queryParts = append(queryParts, "tasks assignments deadlines action items todo")
		case "technical_details":
			queryParts = append(queryParts, "technical implementation code architecture")
		case "timeline":
			queryParts = append(queryParts, "timeline chronology events dates milestones")
		case "speakers":
			queryParts = append(queryParts, "speaker said mentioned stated")
		case "questions_answers":
			queryParts = append(queryParts, "question answer asked responded")
		case "controversies":
			queryParts = append(queryParts, "disagreement debate controversy argument")
		case "recommendations":
			queryParts = append(queryParts, "recommend suggest advice should")
		case "statistics":
			queryParts = append(queryParts, "numbers statistics data percentage metrics")
		case "quotes":
			queryParts = append(queryParts, "quote said mentioned famous important")
		}
	}

	if len(queryParts) == 0 {
		queryParts = append(queryParts, "important key main summary")
	}

	return strings.Join(queryParts, " ")
}

// vectorSearchWithFallback attempts vector search, falling back to BM25 if it fails
func (s *RAGSummaryService) vectorSearchWithFallback(ctx context.Context, query string, subtitleID int64, topK int) ([]*model.ChunkResult, error) {
	// Check if vector search is available
	if s.embeddingService == nil || s.vectorStore == nil {
		s.logger.Debug("vector search unavailable, using BM25 fallback")
		return s.bm25FallbackSearch(ctx, subtitleID, query, topK)
	}

	// Generate embedding for query
	queryEmbedding, err := s.embeddingService.GenerateEmbedding(ctx, query)
	if err != nil {
		s.logger.Warn("embedding generation failed, falling back to BM25",
			zap.Error(err),
			zap.Int64("subtitle_id", subtitleID),
		)

		return s.bm25FallbackSearch(ctx, subtitleID, query, topK)
	}

	// Search vector database
	filter := map[string]any{
		"subtitle_id": subtitleID,
	}

	searchResults, err := s.vectorStore.Search(ctx, queryEmbedding, topK, filter)
	if err != nil {
		s.logger.Warn("vector search failed, falling back to BM25",
			zap.Error(err),
			zap.Int64("subtitle_id", subtitleID),
		)

		return s.bm25FallbackSearch(ctx, subtitleID, query, topK)
	}

	// Get chunk details from database
	chunkIDs := make([]string, len(searchResults))
	scoreMap := make(map[string]float32)

	for i, result := range searchResults {
		chunkIDs[i] = result.ID
		scoreMap[result.ID] = result.Score
	}

	if len(chunkIDs) == 0 {
		return []*model.ChunkResult{}, nil
	}

	chunks, err := s.chunkRepo.GetByIDs(ctx, chunkIDs)
	if err != nil {
		return nil, fmt.Errorf("failed to get chunks: %w", err)
	}

	// Build chunk results with scores
	results := make([]*model.ChunkResult, len(chunks))
	for i, chunk := range chunks {
		results[i] = &model.ChunkResult{
			Chunk:          chunk,
			RelevanceScore: scoreMap[chunk.ID],
		}
	}

	return results, nil
}

// bm25FallbackSearch performs BM25 search when vector search is unavailable
func (s *RAGSummaryService) bm25FallbackSearch(ctx context.Context, subtitleID int64, query string, topK int) ([]*model.ChunkResult, error) {
	if s.hybridSearch == nil {
		// No hybrid search available, fall back to returning all chunks
		s.logger.Warn("no fallback search available, returning all chunks",
			zap.Int64("subtitle_id", subtitleID),
		)

		chunks, err := s.chunkRepo.GetBySubtitle(ctx, subtitleID)
		if err != nil {
			return nil, fmt.Errorf("failed to get chunks: %w", err)
		}

		// Return chunks with default score
		results := make([]*model.ChunkResult, len(chunks))
		for i, chunk := range chunks {
			results[i] = &model.ChunkResult{
				Chunk:          chunk,
				RelevanceScore: 0.5, // Default score for non-ranked chunks
			}
		}

		// Limit to topK
		if topK > 0 && len(results) > topK {
			results = results[:topK]
		}

		return results, nil
	}

	// Use BM25-only search from hybrid search service
	hybridResults, err := s.hybridSearch.BM25OnlySearch(ctx, query, subtitleID, topK)
	if err != nil {
		s.logger.Warn("BM25 search also failed",
			zap.Error(err),
			zap.Int64("subtitle_id", subtitleID),
		)

		return nil, fmt.Errorf("both vector and BM25 search failed: %w", err)
	}

	// Convert HybridSearchResult to ChunkResult
	results := make([]*model.ChunkResult, len(hybridResults))
	for i, hr := range hybridResults {
		// Get full chunk from repo
		chunks, err := s.chunkRepo.GetByIDs(ctx, []string{hr.ChunkID})
		if err != nil || len(chunks) == 0 {
			continue
		}

		results[i] = &model.ChunkResult{
			Chunk:          chunks[0],
			RelevanceScore: float32(hr.Score),
		}
	}

	// Filter out nil results
	var validResults []*model.ChunkResult

	for _, r := range results {
		if r != nil {
			validResults = append(validResults, r)
		}
	}

	s.logger.Info("BM25 fallback search completed",
		zap.Int64("subtitle_id", subtitleID),
		zap.Int("results", len(validResults)),
	)

	return validResults, nil
}

// buildBaseSummaryPrompt creates a prompt for base summary generation
func (s *RAGSummaryService) buildBaseSummaryPrompt(content string, language string) string {
	return fmt.Sprintf(`Analyze the following video transcript and create a comprehensive summary.

TRANSCRIPT:
%s

Create a detailed summary in JSON format with the following structure:
{
    "overview": "2-3 sentence comprehensive overview of the video content",
    "content_type": "tutorial|discussion|interview|lecture|review|podcast|presentation|other",
    "topics": [
        {"name": "Topic Name", "weight": 0.8}
    ],
    "key_points": [
        {"point": "Key insight or argument", "timestamp": "00:05:30"}
    ],
    "decisions": [
        {"decision": "Decision made", "context": "Why it was made", "timestamp": "00:12:45"}
    ],
    "action_items": [
        {"item": "Task to do", "assignee": "Person name", "deadline": "timeframe"}
    ],
    "notable_quotes": [
        {"quote": "Important quote", "speaker": "Speaker Name", "timestamp": "00:08:20"}
    ],
    "sentiment": {
        "overall": "positive|negative|neutral|mixed",
        "confidence": 0.85
    },
    "speakers": [
        {"name": "Speaker Name", "speaking_time_percent": 60}
    ]
}

Rules:
1. Include timestamps whenever they are mentioned in the transcript
2. Identify all key points in order of appearance
3. Extract any decisions or conclusions made
4. Note any action items or assignments
5. Include memorable or important quotes
6. Analyze the overall sentiment of the content
7. Identify speakers if multiple are present
8. Respond in language: %s

Return ONLY the JSON object, no additional text.`, content, language)
}

// buildDeepSummaryPrompt creates a prompt for deep summary generation with RAG context
func (s *RAGSummaryService) buildDeepSummaryPrompt(
	baseSummary *model.BaseSummaryData,
	relevantChunks []*model.ChunkResult,
	req *model.DeepSummaryRequest,
	language string,
) string {
	var builder strings.Builder

	builder.WriteString("You are an expert analyst creating a focused summary based on user requirements.\n\n")

	// Add base summary context
	if baseSummary != nil {
		builder.WriteString("BASE SUMMARY:\n")
		fmt.Fprintf(&builder, "Overview: %s\n", baseSummary.Overview)
		fmt.Fprintf(&builder, "Content Type: %s\n", baseSummary.ContentType)

		if len(baseSummary.Topics) > 0 {
			topics := make([]string, len(baseSummary.Topics))
			for i, t := range baseSummary.Topics {
				topics[i] = t.Name
			}

			fmt.Fprintf(&builder, "Topics: %s\n", strings.Join(topics, ", "))
		}

		builder.WriteString("\n")
	}

	// Add relevant chunks
	builder.WriteString("RELEVANT SEGMENTS (retrieved by relevance):\n")

	for _, result := range relevantChunks {
		chunk := result.Chunk
		if chunk.StartTime != "" && chunk.EndTime != "" {
			fmt.Fprintf(&builder, "[%s - %s] (relevance: %.2f)\n", chunk.StartTime, chunk.EndTime, result.RelevanceScore)
		}

		builder.WriteString(chunk.Content)
		builder.WriteString("\n---\n")
	}

	builder.WriteString("\n")

	// Add user requirements
	if len(req.FocusAreas) > 0 {
		fmt.Fprintf(&builder, "FOCUS AREAS: %s\n", strings.Join(req.FocusAreas, ", "))
	}

	if req.CustomQuery != "" {
		fmt.Fprintf(&builder, "USER QUERY: %s\n", req.CustomQuery)
	}

	if req.ToneStyle != "" {
		fmt.Fprintf(&builder, "TONE STYLE: %s\n", req.ToneStyle)
	}

	fmt.Fprintf(&builder, "LANGUAGE: %s\n\n", language)

	// Build output instructions
	builder.WriteString("Create a detailed summary focusing on the user's requirements.\n")
	builder.WriteString("Include timestamps when citing specific information.\n")

	if req.IncludeTimestamps {
		builder.WriteString("Include all relevant timestamps for key points.\n")
	}

	if req.IncludeActionItems {
		builder.WriteString("Extract all action items with assignees if mentioned.\n")
	}

	if req.IncludeTopics {
		builder.WriteString("List all topics discussed.\n")
	}

	// Format instructions based on max_length
	switch req.MaxLength {
	case "brief":
		builder.WriteString("\nKeep the response brief and concise (3-5 bullet points).\n")
	case "medium":
		builder.WriteString("\nProvide a moderate-length response with key details.\n")
	default: // comprehensive
		builder.WriteString("\nProvide a comprehensive response with all relevant details.\n")
	}

	// Response format based on tone style
	switch req.ToneStyle {
	case "bullet_points":
		builder.WriteString("\nFormat your response as bullet points.\n")
	case "executive":
		builder.WriteString("\nFormat your response as an executive summary.\n")
	case "technical":
		builder.WriteString("\nInclude technical details and specifications.\n")
	}

	return builder.String()
}

// parseBaseSummaryResponse parses the AI response into BaseSummaryData
func (s *RAGSummaryService) parseBaseSummaryResponse(content string) (*model.BaseSummaryData, error) {
	// Try to extract JSON from the response
	content = strings.TrimSpace(content)

	// Remove markdown code blocks if present
	if strings.HasPrefix(content, "```json") {
		content = strings.TrimPrefix(content, "```json")
		content = strings.TrimSuffix(content, "```")
		content = strings.TrimSpace(content)
	} else if strings.HasPrefix(content, "```") {
		content = strings.TrimPrefix(content, "```")
		content = strings.TrimSuffix(content, "```")
		content = strings.TrimSpace(content)
	}

	var data model.BaseSummaryData
	if err := json.Unmarshal([]byte(content), &data); err != nil {
		return nil, fmt.Errorf("failed to parse JSON: %w", err)
	}

	return &data, nil
}

// parseDeepSummaryResponse parses the AI response into DeepSummaryData.
//
//nolint:unparam // error return kept for API consistency; may return errors in future
func (s *RAGSummaryService) parseDeepSummaryResponse(content string) (*model.DeepSummaryData, error) {
	content = strings.TrimSpace(content)

	// Remove markdown code blocks if present
	if jsonContent, found := strings.CutPrefix(content, "```json"); found {
		content = strings.TrimSuffix(jsonContent, "```")
		content = strings.TrimSpace(content)
	} else if jsonContent, found := strings.CutPrefix(content, "```"); found {
		// Also handle plain ``` blocks
		content = strings.TrimSuffix(jsonContent, "```")
		content = strings.TrimSpace(content)
	}

	var data model.DeepSummaryData
	if err := json.Unmarshal([]byte(content), &data); err != nil {
		// Log the error with details for debugging
		contentPreview := content
		if len(contentPreview) > 500 {
			contentPreview = contentPreview[:500] + "..."
		}

		s.logger.Warn("failed to parse deep summary JSON response",
			zap.Error(err),
			zap.String("content_preview", contentPreview),
			zap.Int("content_length", len(content)),
			zap.String("error_position", extractJSONErrorPosition(err)),
		)

		// Try to extract partial data - look for an "overview" field
		overview := extractFieldFromContent(content, "overview")
		if overview == "" {
			overview = extractFieldFromContent(content, "summary")
		}

		if overview == "" {
			// Use first paragraph as overview
			overview = extractFirstParagraph(content)
		}

		// Create a fallback structure with available data
		return &model.DeepSummaryData{
			Overview:      overview,
			CustomContent: content,
		}, nil
	}

	return &data, nil
}

// extractJSONErrorPosition extracts position info from JSON parsing errors
func extractJSONErrorPosition(err error) string {
	if err == nil {
		return ""
	}

	errStr := err.Error()
	// JSON errors often include "offset N" or "character N"
	return errStr
}

// extractFieldFromContent tries to extract a field value from potentially malformed JSON
func extractFieldFromContent(content, fieldName string) string {
	// Look for "fieldName": "value" or "fieldName": "value..."
	patterns := []string{
		fmt.Sprintf(`"%s"\s*:\s*"([^"]+)"`, fieldName),
		fmt.Sprintf(`"%s"\s*:\s*"([^"]*(?:\\.[^"]*)*)"`, fieldName),
	}

	for _, pattern := range patterns {
		re := regexp.MustCompile(pattern)
		matches := re.FindStringSubmatch(content)

		if len(matches) > 1 {
			return matches[1]
		}
	}

	return ""
}

// extractFirstParagraph extracts the first meaningful paragraph from content
func extractFirstParagraph(content string) string {
	// Split by double newlines or single newlines
	paragraphs := strings.Split(content, "\n\n")
	if len(paragraphs) == 1 {
		paragraphs = strings.Split(content, "\n")
	}

	for _, p := range paragraphs {
		p = strings.TrimSpace(p)
		// Skip very short paragraphs or JSON-like content
		if len(p) > 50 && !strings.HasPrefix(p, "{") && !strings.HasPrefix(p, "[") {
			// Limit length
			if len(p) > 500 {
				p = p[:500] + "..."
			}

			return p
		}
	}

	// Fallback to first 500 chars
	if len(content) > 500 {
		return content[:500] + "..."
	}

	return content
}

// getCachedBaseSummary retrieves a cached base summary if available
func (s *RAGSummaryService) getCachedBaseSummary(ctx context.Context, subtitleID int64, language string) (*model.BaseSummaryResponse, error) {
	// Get latest base summary for this subtitle and language
	summaries, err := s.summaryRepo.ListBySubtitle(ctx, subtitleID)
	if err != nil {
		return nil, err
	}

	for _, summary := range summaries {
		if summary.Status == "completed" && summary.Language == language && strings.Contains(summary.StoragePath, "base_") {
			// Load summary data from storage
			data, err := s.storage.Get(ctx, summary.StoragePath)
			if err != nil {
				continue
			}

			var baseSummaryData model.BaseSummaryData
			if err := json.Unmarshal(data, &baseSummaryData); err != nil {
				continue
			}

			return &model.BaseSummaryResponse{
				ID:         summary.ID,
				SubtitleID: summary.SubtitleID,
				Tier:       "base",
				Status:     "completed",
				Data:       &baseSummaryData,
				Metadata: &model.SummaryMetadata{
					TokenCount:       int(summary.TokenCount),
					Cost:             summary.Cost,
					Model:            summary.Model,
					Provider:         summary.Provider,
					ProcessingTimeMs: int(summary.ProcessingTime),
					GeneratedAt:      summary.CreatedAt.Format(time.RFC3339),
				},
			}, nil
		}
	}

	return nil, fmt.Errorf("no cached base summary found")
}

// getBaseSummaryData loads base summary data from storage
func (s *RAGSummaryService) getBaseSummaryData(ctx context.Context, videoID string, summaryID string) (*model.BaseSummaryData, error) {
	storagePath := filepath.Join(videoID, "summaries", fmt.Sprintf("base_%s.json", summaryID))

	data, err := s.storage.Get(ctx, storagePath)
	if err != nil {
		return nil, err
	}

	var baseSummaryData model.BaseSummaryData

	if err := json.Unmarshal(data, &baseSummaryData); err != nil {
		return nil, err
	}

	return &baseSummaryData, nil
}

// getProvider returns the AI provider by name or default.
// When an LLM router is set it takes precedence over the provider factory so
// that callers automatically benefit from direct Claude / Gemini access.
func (s *RAGSummaryService) getProvider(providerName string) (AIProvider, error) {
	if s.llmRouter != nil {
		// Derive tier from provider name: "anthropic" / "claude" → pro.
		tier := "free"

		switch providerName {
		case "anthropic", "claude", "pro":
			tier = "pro"
		case "enterprise":
			tier = "enterprise"
		}

		return newLLMRouterAdapter(s.llmRouter, tier), nil
	}

	if providerName != "" {
		return s.providerFactory.GetProvider(providerName)
	}

	return s.providerFactory.GetDefaultProvider()
}

// calculateCost calculates the cost of API usage
func (s *RAGSummaryService) calculateCost(inputTokens, outputTokens int, modelName, providerName string) float64 {
	var providerConfig config.ProviderConfig

	switch providerName {
	case "openai":
		providerConfig = s.aiConfig.OpenAI
	case "openrouter":
		providerConfig = s.aiConfig.OpenRouter
	default:
		return 0.0
	}

	for _, modelConfig := range providerConfig.Models {
		if modelConfig.Name == modelName {
			return float64(inputTokens)*modelConfig.InputPrice + float64(outputTokens)*modelConfig.OutputPrice
		}
	}

	return 0.0
}

// updateRAGStatusFailed updates the RAG status to failed
func (s *RAGSummaryService) updateRAGStatusFailed(ctx context.Context, subtitleID int64, err error) {
	s.logger.Error("RAG processing failed",
		zap.Int64("subtitle_id", subtitleID),
		zap.Error(err),
	)

	if updateErr := s.subtitleRepo.UpdateRAGStatus(ctx, subtitleID, string(model.RAGStatusFailed)); updateErr != nil {
		s.logger.Warn("failed to update RAG status to failed", zap.Error(updateErr))
	}
}

// GetSummaryCitations returns citations for a summary
func (s *RAGSummaryService) GetSummaryCitations(ctx context.Context, summaryID string) ([]model.Citation, error) {
	// Load summary from database
	summary, err := s.summaryRepo.Get(ctx, summaryID)
	if err != nil {
		return nil, fmt.Errorf("failed to get summary: %w", err)
	}

	// Get chunks for this subtitle
	chunks, err := s.chunkRepo.GetBySubtitle(ctx, summary.SubtitleID)
	if err != nil {
		return nil, fmt.Errorf("failed to get chunks: %w", err)
	}

	// Build citations from chunks
	citations := make([]model.Citation, len(chunks))
	for i, chunk := range chunks {
		citations[i] = model.Citation{
			ChunkID:     chunk.ID,
			StartTime:   chunk.StartTime,
			EndTime:     chunk.EndTime,
			TextPreview: truncateString(chunk.Content, 200),
		}
	}

	return citations, nil
}

// HashParams creates a hash of request parameters for caching
func HashParams(req interface{}) string {
	data, _ := json.Marshal(req)
	hash := sha256.Sum256(data)

	return hex.EncodeToString(hash[:])
}

// getCachedDeepSummary retrieves a cached deep summary if available
func (s *RAGSummaryService) getCachedDeepSummary(ctx context.Context, req *model.DeepSummaryRequest) (*model.DeepSummaryResponse, error) {
	// Generate params hash for cache lookup
	paramsHash := HashParams(req)

	// Get latest deep summary for this subtitle with matching params
	summaries, err := s.summaryRepo.ListBySubtitle(ctx, req.SubtitleID)
	if err != nil {
		return nil, err
	}

	for _, summary := range summaries {
		if summary.Status == "completed" && strings.Contains(summary.StoragePath, "deep_") {
			// Check if params match by looking at the stored params hash
			// For now, check if the summary has matching language and content
			if summary.Language == req.Language {
				// Try to load and verify the params match
				paramsPath := filepath.Join(filepath.Dir(summary.StoragePath), fmt.Sprintf("params_%s.json", summary.ID))

				paramsData, err := s.storage.Get(ctx, paramsPath)
				if err == nil {
					var storedParams model.DeepSummaryRequest
					if err := json.Unmarshal(paramsData, &storedParams); err == nil {
						storedHash := HashParams(storedParams)
						if storedHash == paramsHash {
							// Load summary data from storage
							data, err := s.storage.Get(ctx, summary.StoragePath)
							if err != nil {
								continue
							}

							var deepSummaryData model.DeepSummaryData
							if err := json.Unmarshal(data, &deepSummaryData); err != nil {
								continue
							}

							// Load citations
							citationsPath := filepath.Join(filepath.Dir(summary.StoragePath), fmt.Sprintf("citations_%s.json", summary.ID))

							var citations []model.Citation
							if citationsData, err := s.storage.Get(ctx, citationsPath); err == nil {
								_ = json.Unmarshal(citationsData, &citations)
							}

							return &model.DeepSummaryResponse{
								ID:            summary.ID,
								SubtitleID:    summary.SubtitleID,
								BaseSummaryID: req.BaseSummaryID,
								Tier:          "deep",
								Status:        "completed",
								Sections:      &deepSummaryData,
								Citations:     citations,
								Metadata: &model.SummaryMetadata{
									TokenCount:       int(summary.TokenCount),
									Cost:             summary.Cost,
									Model:            summary.Model,
									Provider:         summary.Provider,
									ProcessingTimeMs: int(summary.ProcessingTime),
									GeneratedAt:      summary.CreatedAt.Format(time.RFC3339),
								},
							}, nil
						}
					}
				}
			}
		}
	}

	return nil, fmt.Errorf("no cached deep summary found")
}

// getInFlightDeepSummary checks for in-flight (pending/processing) deep summaries with matching params
// This prevents duplicate generation when concurrent requests arrive
func (s *RAGSummaryService) getInFlightDeepSummary(ctx context.Context, req *model.DeepSummaryRequest) (*model.DeepSummaryResponse, error) {
	paramsHash := HashParams(req)

	// Get all summaries for this subtitle
	summaries, err := s.summaryRepo.ListBySubtitle(ctx, req.SubtitleID)
	if err != nil {
		return nil, err
	}

	for _, summary := range summaries {
		// Only check pending or processing deep summaries
		if (summary.Status == "pending" || summary.Status == "processing") &&
			strings.Contains(summary.StoragePath, "deep_") {
			if summary.Language != req.Language {
				continue
			}

			// Try to load and verify the params match
			paramsPath := filepath.Join(filepath.Dir(summary.StoragePath), fmt.Sprintf("params_%s.json", summary.ID))

			paramsData, err := s.storage.Get(ctx, paramsPath)
			if err != nil {
				continue
			}

			var storedParams model.DeepSummaryRequest
			if err := json.Unmarshal(paramsData, &storedParams); err != nil {
				continue
			}

			storedHash := HashParams(storedParams)
			if storedHash == paramsHash {
				s.logger.Info("found in-flight deep summary with matching params",
					zap.String("summary_id", summary.ID),
					zap.String("status", summary.Status),
				)

				return &model.DeepSummaryResponse{
					ID:            summary.ID,
					SubtitleID:    summary.SubtitleID,
					BaseSummaryID: req.BaseSummaryID,
					Tier:          "deep",
					Status:        summary.Status, // "pending" or "processing"
					Metadata: &model.SummaryMetadata{
						Model:       summary.Model,
						Provider:    summary.Provider,
						GeneratedAt: summary.CreatedAt.Format(time.RFC3339),
					},
				}, nil
			}
		}
	}

	return nil, fmt.Errorf("no in-flight deep summary found")
}

// storeSummaryParams stores the request parameters for caching purposes
func (s *RAGSummaryService) storeSummaryParams(ctx context.Context, videoID, summaryID string, req interface{}) error {
	paramsPath := filepath.Join(videoID, "summaries", fmt.Sprintf("params_%s.json", summaryID))

	data, err := json.Marshal(req)
	if err != nil {
		return err
	}

	return s.storage.Put(ctx, paramsPath, data)
}

// storeCitations stores the citations for a summary
func (s *RAGSummaryService) storeCitations(ctx context.Context, videoID, summaryID string, citations []model.Citation) error {
	citationsPath := filepath.Join(videoID, "summaries", fmt.Sprintf("citations_%s.json", summaryID))

	data, err := json.Marshal(citations)
	if err != nil {
		return err
	}

	return s.storage.Put(ctx, citationsPath, data)
}

// ============================================================================
// Streaming Methods for SSE Support
// ============================================================================

// GenerateBaseSummaryStream generates a base summary with streaming output
func (s *RAGSummaryService) GenerateBaseSummaryStream(ctx context.Context, req *model.BaseSummaryRequest, chunks chan<- StreamChunk) error {
	s.logger.Info("generating base summary with streaming",
		zap.Int64("subtitle_id", req.SubtitleID),
		zap.String("language", req.Language),
	)

	// Get subtitle content
	subtitle, err := s.subtitleRepo.GetByID(ctx, req.SubtitleID)
	if err != nil {
		return fmt.Errorf("failed to get subtitle: %w", err)
	}

	// Get subtitle content from storage
	content, err := s.storage.Get(ctx, fmt.Sprintf("%s/subtitle.txt", subtitle.VideoID))
	if err != nil {
		return fmt.Errorf("failed to get subtitle content: %w", err)
	}

	// Build prompt for base summary
	language := req.Language
	if language == "" {
		language = "en"
	}

	prompt := buildBaseSummaryPrompt(string(content), language)

	// Get AI provider (prefer streaming provider)
	provider, err := s.getStreamingProvider(req.Provider, req.Model)
	if err != nil {
		return fmt.Errorf("failed to get AI provider: %w", err)
	}

	// Check if provider supports streaming
	streamingProvider, ok := provider.(StreamingAIProvider)
	if !ok || !streamingProvider.SupportsStreaming() {
		// Fall back to non-streaming and send all at once
		return s.fallbackNonStreaming(ctx, provider, prompt, req.Model, chunks)
	}

	// Build completion request
	modelName := req.Model
	if modelName == "" {
		modelName = s.aiConfig.Summarization.DefaultModel
	}

	completionReq := &CompletionRequest{
		Model: modelName,
		Messages: []Message{
			{Role: "system", Content: "You are a helpful assistant that creates comprehensive video summaries."},
			{Role: "user", Content: prompt},
		},
		Temperature: s.aiConfig.Summarization.Temperature,
		MaxTokens:   s.aiConfig.Summarization.MaxTokens,
	}

	// Generate streaming completion
	return streamingProvider.GenerateCompletionStream(ctx, completionReq, chunks)
}

// GenerateDeepSummaryStream generates a deep summary with streaming output
func (s *RAGSummaryService) GenerateDeepSummaryStream(ctx context.Context, req *model.DeepSummaryRequest, chunks chan<- StreamChunk) error {
	s.logger.Info("generating deep summary with streaming",
		zap.Int64("subtitle_id", req.SubtitleID),
		zap.String("query", req.CustomQuery),
	)

	// Get subtitle
	subtitle, err := s.subtitleRepo.GetByID(ctx, req.SubtitleID)
	if err != nil {
		return fmt.Errorf("failed to get subtitle: %w", err)
	}

	// Retrieve relevant chunks using RAG
	query := req.CustomQuery
	if query == "" && len(req.FocusAreas) > 0 {
		query = "Focus on: " + strings.Join(req.FocusAreas, ", ")
	}

	if query == "" {
		query = "general overview"
	}

	topK := s.ragConfig.Retrieval.TopK
	if topK == 0 {
		topK = 10
	}

	relevantChunks, err := s.vectorSearchWithFallback(ctx, query, req.SubtitleID, topK)
	if err != nil {
		s.logger.Warn("chunk retrieval failed, using full content",
			zap.Error(err),
			zap.Int64("subtitle_id", req.SubtitleID),
		)
	}

	// Build context from retrieved chunks
	var contextParts []string

	for _, chunk := range relevantChunks {
		if chunk.Chunk != nil && chunk.Chunk.Content != "" {
			contextParts = append(contextParts, chunk.Chunk.Content)
		}
	}

	retrievedContext := strings.Join(contextParts, "\n\n")

	// Get full subtitle content as fallback
	if retrievedContext == "" {
		content, err := s.storage.Get(ctx, fmt.Sprintf("%s/subtitle.txt", subtitle.VideoID))
		if err == nil {
			retrievedContext = string(content)
		}
	}

	// Build deep summary prompt
	language := req.Language
	if language == "" {
		language = "en"
	}

	prompt := buildDeepSummaryPrompt(retrievedContext, req.CustomQuery, req.FocusAreas, req.ToneStyle, req.MaxLength, language)

	// Get AI provider (prefer streaming provider)
	provider, err := s.getStreamingProvider(req.Provider, req.Model)
	if err != nil {
		return fmt.Errorf("failed to get AI provider: %w", err)
	}

	// Check if provider supports streaming
	streamingProvider, ok := provider.(StreamingAIProvider)
	if !ok || !streamingProvider.SupportsStreaming() {
		// Fall back to non-streaming and send all at once
		return s.fallbackNonStreaming(ctx, provider, prompt, req.Model, chunks)
	}

	// Build completion request
	modelName := req.Model
	if modelName == "" {
		modelName = s.aiConfig.Summarization.DefaultModel
	}

	completionReq := &CompletionRequest{
		Model: modelName,
		Messages: []Message{
			{Role: "system", Content: "You are a helpful assistant that creates focused, detailed video summaries."},
			{Role: "user", Content: prompt},
		},
		Temperature: req.Temperature,
		MaxTokens:   req.MaxTokens,
	}

	if completionReq.Temperature == 0 {
		completionReq.Temperature = s.aiConfig.Summarization.Temperature
	}

	if completionReq.MaxTokens == 0 {
		completionReq.MaxTokens = s.aiConfig.Summarization.MaxTokens
	}

	// Generate streaming completion
	return streamingProvider.GenerateCompletionStream(ctx, completionReq, chunks)
}

// getStreamingProvider gets an AI provider, preferring streaming-capable ones
func (s *RAGSummaryService) getStreamingProvider(providerName, modelName string) (AIProvider, error) {
	if providerName != "" {
		return s.providerFactory.GetProvider(providerName)
	}

	if modelName != "" {
		return s.providerFactory.GetProviderForModel(modelName)
	}

	return s.providerFactory.GetDefaultProvider()
}

// fallbackNonStreaming handles non-streaming providers by generating the full response
// and sending it as a single chunk
func (s *RAGSummaryService) fallbackNonStreaming(ctx context.Context, provider AIProvider, prompt, modelName string, chunks chan<- StreamChunk) error {
	if modelName == "" {
		modelName = s.aiConfig.Summarization.DefaultModel
	}

	completionReq := &CompletionRequest{
		Model: modelName,
		Messages: []Message{
			{Role: "system", Content: "You are a helpful assistant that creates video summaries."},
			{Role: "user", Content: prompt},
		},
		Temperature: s.aiConfig.Summarization.Temperature,
		MaxTokens:   s.aiConfig.Summarization.MaxTokens,
	}

	resp, err := provider.GenerateCompletion(ctx, completionReq)
	if err != nil {
		chunks <- StreamChunk{Error: err, Done: true}
		return err
	}

	// Send the full content as a single chunk
	chunks <- StreamChunk{
		Content:      resp.Content,
		Done:         true,
		FinishReason: resp.FinishReason,
		InputTokens:  resp.InputTokens,
		OutputTokens: resp.OutputTokens,
	}

	return nil
}

// buildBaseSummaryPrompt constructs the prompt for base summary generation
func buildBaseSummaryPrompt(content, language string) string {
	return fmt.Sprintf(`Create a comprehensive summary of the following video transcript.

Language: %s

Transcript:
%s

Provide a well-structured summary that includes:
1. A brief overview (2-3 sentences)
2. Main topics covered
3. Key points and insights
4. Any action items or recommendations mentioned`, language, content)
}

// buildDeepSummaryPrompt constructs the prompt for deep summary generation
func buildDeepSummaryPrompt(context, query string, focusAreas []string, toneStyle, maxLength, language string) string {
	prompt := fmt.Sprintf(`Create a focused summary based on the following video content.

Language: %s`, language)

	if query != "" {
		prompt += fmt.Sprintf("\n\nUser's question/focus: %s", query)
	}

	if len(focusAreas) > 0 {
		prompt += fmt.Sprintf("\n\nFocus areas: %s", strings.Join(focusAreas, ", "))
	}

	if toneStyle != "" {
		prompt += fmt.Sprintf("\n\nTone/Style: %s", toneStyle)
	}

	lengthGuide := "medium detail"

	switch maxLength {
	case "brief":
		lengthGuide = "concise, 2-3 paragraphs"
	case "comprehensive":
		lengthGuide = "detailed and thorough"
	}

	prompt += fmt.Sprintf("\n\nLength: %s", lengthGuide)

	prompt += fmt.Sprintf(`

Relevant content:
%s

Provide a summary that directly addresses the user's focus and includes relevant details from the content.`, context)

	return prompt
}
