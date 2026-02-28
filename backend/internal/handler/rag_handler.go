package handler

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/Jacke/downsum/internal/model"
	"github.com/Jacke/downsum/internal/repository"
	"github.com/Jacke/downsum/internal/service"
	"github.com/Jacke/downsum/internal/worker"
	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
)

// RAGHandler handles RAG-related HTTP requests
type RAGHandler struct {
	ragSvc       *service.RAGSummaryService
	hybridSearch *service.HybridSearchService
	chunkRepo    repository.ChunkRepository
	pool         *worker.Pool
	logger       *zap.Logger
}

// NewRAGHandler creates a new RAGHandler instance
func NewRAGHandler(
	ragSvc *service.RAGSummaryService,
	hybridSearch *service.HybridSearchService,
	chunkRepo repository.ChunkRepository,
	pool *worker.Pool,
	logger *zap.Logger,
) *RAGHandler {
	return &RAGHandler{
		ragSvc:       ragSvc,
		hybridSearch: hybridSearch,
		chunkRepo:    chunkRepo,
		pool:         pool,
		logger:       logger,
	}
}

// RegisterRoutes registers the RAG routes
func (h *RAGHandler) RegisterRoutes(r chi.Router) {
	r.Route("/rag", func(r chi.Router) {
		// RAG processing
		r.Post("/process/{subtitleID}", h.ProcessForRAG)

		// Base summary (comprehensive, cached)
		r.Post("/summaries/base", h.GenerateBaseSummary)
		r.Get("/summaries/base/{subtitleID}", h.GetBaseSummary)

		// Deep summary (user-focused, RAG-enhanced)
		r.Post("/summaries/deep", h.GenerateDeepSummary)

		// Citations
		r.Get("/summaries/{id}/citations", h.GetSummaryCitations)

		// Hybrid Search
		r.Post("/search", h.Search)

		// Subtitle chunks
		r.Get("/subtitles/{subtitleID}/chunks", h.GetChunks)
		r.Post("/subtitles/{subtitleID}/index", h.IndexSubtitle)
	})
}

// ProcessForRAG processes a subtitle for RAG (chunk + embed + store in vector DB)
// @Summary Process subtitle for RAG
// @Description Chunks the subtitle, generates embeddings, and stores them in the vector database
// @Tags rag
// @Accept json
// @Produce json
// @Param subtitleID path int true "Subtitle ID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} model.ErrorResponse
// @Failure 500 {object} model.ErrorResponse
// @Router /rag/process/{subtitleID} [post]
func (h *RAGHandler) ProcessForRAG(w http.ResponseWriter, r *http.Request) {
	subtitleIDStr := chi.URLParam(r, "subtitleID")

	subtitleID, err := strconv.ParseInt(subtitleIDStr, 10, 64)
	if err != nil {
		h.logger.Error("invalid subtitle ID", zap.String("subtitleID", subtitleIDStr), zap.Error(err))
		writeJSONError(w, "Invalid subtitle ID", http.StatusBadRequest)

		return
	}

	// Check if async processing is requested
	async := r.URL.Query().Get("async") == "true"

	if async && h.pool != nil {
		// Queue the task
		task := worker.NewRAGProcessTask(subtitleID, "")
		if err := h.pool.SubmitTask(task); err != nil {
			h.logger.Error("failed to submit RAG task", zap.Int64("subtitleID", subtitleID), zap.Error(err))
			writeJSONError(w, "Failed to queue RAG processing", http.StatusInternalServerError)

			return
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"status":      "queued",
			"subtitle_id": subtitleID,
			"task_id":     task.ID,
		})

		return
	}

	// Synchronous processing
	if err := h.ragSvc.ProcessSubtitleForRAG(r.Context(), subtitleID); err != nil {
		h.logger.Error("failed to process subtitle for RAG", zap.Int64("subtitleID", subtitleID), zap.Error(err))
		writeJSONError(w, "Failed to process subtitle for RAG: "+err.Error(), http.StatusInternalServerError)

		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"status":      "completed",
		"subtitle_id": subtitleID,
	})
}

// GenerateBaseSummary generates a comprehensive base summary for a subtitle
// @Summary Generate base summary
// @Description Generates a comprehensive, structured base summary for a subtitle using RAG
// @Tags rag
// @Accept json
// @Produce json
// @Param request body model.BaseSummaryRequest true "Base summary request"
// @Success 200 {object} model.BaseSummaryResponse
// @Failure 400 {object} model.ErrorResponse
// @Failure 500 {object} model.ErrorResponse
// @Router /rag/summaries/base [post]
func (h *RAGHandler) GenerateBaseSummary(w http.ResponseWriter, r *http.Request) {
	var req model.BaseSummaryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Error("failed to decode request", zap.Error(err))
		writeJSONError(w, "Invalid request body", http.StatusBadRequest)

		return
	}

	if req.SubtitleID <= 0 {
		writeJSONError(w, "subtitle_id is required", http.StatusBadRequest)
		return
	}

	// Check if async processing is requested
	async := r.URL.Query().Get("async") == "true"

	if async && h.pool != nil {
		// Queue the task
		task := worker.NewBaseSummaryTask(req.SubtitleID, req.Language, req.Provider, req.Model)
		if err := h.pool.SubmitTask(task); err != nil {
			h.logger.Error("failed to submit base summary task", zap.Int64("subtitleID", req.SubtitleID), zap.Error(err))
			writeJSONError(w, "Failed to queue base summary generation", http.StatusInternalServerError)

			return
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"status":      "queued",
			"subtitle_id": req.SubtitleID,
			"task_id":     task.ID,
		})

		return
	}

	// Synchronous processing
	resp, err := h.ragSvc.GenerateBaseSummary(r.Context(), &req)
	if err != nil {
		h.logger.Error("failed to generate base summary", zap.Int64("subtitleID", req.SubtitleID), zap.Error(err))
		writeJSONError(w, "Failed to generate base summary: "+err.Error(), http.StatusInternalServerError)

		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}

// GetBaseSummary retrieves an existing base summary for a subtitle
// @Summary Get base summary
// @Description Retrieves the cached base summary for a subtitle if available
// @Tags rag
// @Accept json
// @Produce json
// @Param subtitleID path int true "Subtitle ID"
// @Param language query string false "Language code (default: en)"
// @Success 200 {object} model.BaseSummaryResponse
// @Failure 400 {object} model.ErrorResponse
// @Failure 404 {object} model.ErrorResponse
// @Failure 500 {object} model.ErrorResponse
// @Router /rag/summaries/base/{subtitleID} [get]
func (h *RAGHandler) GetBaseSummary(w http.ResponseWriter, r *http.Request) {
	subtitleIDStr := chi.URLParam(r, "subtitleID")

	subtitleID, err := strconv.ParseInt(subtitleIDStr, 10, 64)
	if err != nil {
		h.logger.Error("invalid subtitle ID", zap.String("subtitleID", subtitleIDStr), zap.Error(err))
		writeJSONError(w, "Invalid subtitle ID", http.StatusBadRequest)

		return
	}

	language := r.URL.Query().Get("language")
	if language == "" {
		language = "en"
	}

	// Try to get cached base summary
	resp, err := h.ragSvc.GenerateBaseSummary(r.Context(), &model.BaseSummaryRequest{
		SubtitleID:   subtitleID,
		Language:     language,
		ForceRefresh: false, // Use cache if available
	})
	if err != nil {
		h.logger.Error("failed to get base summary", zap.Int64("subtitleID", subtitleID), zap.Error(err))
		writeJSONError(w, "Failed to get base summary: "+err.Error(), http.StatusInternalServerError)

		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}

// GenerateDeepSummary generates a focused deep summary using RAG retrieval
// @Summary Generate deep summary
// @Description Generates a focused summary based on user requirements using RAG retrieval
// @Description Use ?async=true to process asynchronously and get a task_id for status tracking
// @Tags rag
// @Accept json
// @Produce json
// @Param async query bool false "Process asynchronously"
// @Param request body model.DeepSummaryRequest true "Deep summary request"
// @Success 200 {object} model.DeepSummaryResponse
// @Success 202 {object} map[string]interface{} "Async response with task_id"
// @Failure 400 {object} model.ErrorResponse
// @Failure 500 {object} model.ErrorResponse
// @Router /rag/summaries/deep [post]
func (h *RAGHandler) GenerateDeepSummary(w http.ResponseWriter, r *http.Request) {
	var req model.DeepSummaryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Error("failed to decode request", zap.Error(err))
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

	// Validate tone style
	if req.ToneStyle != "" && !isValidToneStyle(req.ToneStyle) {
		writeJSONError(w, "Invalid tone style: "+req.ToneStyle, http.StatusBadRequest)
		return
	}

	// Check if async processing is requested
	async := r.URL.Query().Get("async") == "true"

	if async && h.pool != nil {
		// Generate a unique request ID for tracking
		requestID := generateRequestID()

		// Determine focus type from focus areas
		focus := ""
		if len(req.FocusAreas) > 0 {
			focus = req.FocusAreas[0]
		}

		// Queue the task for async processing
		task := worker.NewDeepSummaryTask(
			req.SubtitleID,
			requestID,
			req.CustomQuery,
			focus,
			req.MaxLength,  // Depth
			req.ToneStyle,  // Style
			req.Language,
			5,              // TopK default
			req.Provider,
			req.Model,
			"",             // Callback URL (optional, not exposed in API yet)
		)

		if err := h.pool.SubmitTask(task); err != nil {
			h.logger.Error("failed to submit deep summary task",
				zap.Int64("subtitleID", req.SubtitleID),
				zap.Error(err),
			)
			writeJSONError(w, "Failed to queue deep summary generation", http.StatusInternalServerError)

			return
		}

		h.logger.Info("deep summary task queued",
			zap.Int64("subtitle_id", req.SubtitleID),
			zap.String("request_id", requestID),
			zap.String("task_id", task.ID),
		)

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"status":      "queued",
			"subtitle_id": req.SubtitleID,
			"request_id":  requestID,
			"task_id":     task.ID,
			"message":     "Deep summary generation has been queued. Check task status for completion.",
		})

		return
	}

	// Synchronous processing — prefer V2 (hierarchical) when available
	var (
		resp    *model.DeepSummaryResponse
		svcErr  error
	)
	if h.ragSvc.HasHierarchicalPipeline() {
		resp, svcErr = h.ragSvc.GenerateDeepSummaryV2(r.Context(), &req)
	} else {
		resp, svcErr = h.ragSvc.GenerateDeepSummary(r.Context(), &req)
	}

	if svcErr != nil {
		h.logger.Error("failed to generate deep summary", zap.Int64("subtitleID", req.SubtitleID), zap.Error(svcErr))
		writeJSONError(w, "Failed to generate deep summary: "+svcErr.Error(), http.StatusInternalServerError)

		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}

// GetSummaryCitations retrieves citations for a summary
// @Summary Get summary citations
// @Description Retrieves all source citations for a given summary
// @Tags rag
// @Accept json
// @Produce json
// @Param id path string true "Summary ID"
// @Success 200 {object} []model.Citation
// @Failure 400 {object} model.ErrorResponse
// @Failure 404 {object} model.ErrorResponse
// @Failure 500 {object} model.ErrorResponse
// @Router /rag/summaries/{id}/citations [get]
func (h *RAGHandler) GetSummaryCitations(w http.ResponseWriter, r *http.Request) {
	summaryID := chi.URLParam(r, "id")
	if summaryID == "" {
		writeJSONError(w, "Summary ID is required", http.StatusBadRequest)
		return
	}

	citations, err := h.ragSvc.GetSummaryCitations(r.Context(), summaryID)
	if err != nil {
		h.logger.Error("failed to get citations", zap.String("summaryID", summaryID), zap.Error(err))
		writeJSONError(w, "Failed to get citations: "+err.Error(), http.StatusInternalServerError)

		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(citations)
}

// Helper functions

// generateRequestID creates a unique request ID for async task tracking
func generateRequestID() string {
	// Generate a unique request ID using timestamp + random bytes
	timestamp := time.Now().UnixNano()
	randomBytes := make([]byte, 8)
	_, _ = rand.Read(randomBytes)
	timestampBytes := []byte{
		byte(timestamp >> 56),
		byte(timestamp >> 48),
		byte(timestamp >> 40),
		byte(timestamp >> 32),
	}

	return hex.EncodeToString(append(timestampBytes, randomBytes...))
}

func isValidFocusArea(focus string) bool {
	for _, valid := range model.AvailableFocusAreas {
		if focus == valid {
			return true
		}
	}

	return false
}

func isValidToneStyle(tone string) bool {
	for _, valid := range model.AvailableToneStyles {
		if tone == valid {
			return true
		}
	}

	return false
}

func writeJSONError(w http.ResponseWriter, message string, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(model.ErrorResponse{
		Error: message,
	})
}

// SearchRequest represents the request body for hybrid search
type SearchRequest struct {
	SubtitleID int64   `json:"subtitle_id"`
	Query      string  `json:"query"`
	TopK       int     `json:"top_k,omitempty"`
	MinScore   float64 `json:"min_score,omitempty"`
}

// SearchResponse represents the response from hybrid search
type SearchResponse struct {
	Results    []*service.HybridSearchResult `json:"results"`
	TotalFound int                           `json:"total_found"`
	Query      string                        `json:"query"`
}

// ChunksResponse represents the response for getting chunks
type ChunksResponse struct {
	SubtitleID int64                   `json:"subtitle_id"`
	Chunks     []*model.SubtitleChunk  `json:"chunks"`
	TotalCount int                     `json:"total_count"`
}

// Search performs hybrid search combining semantic and BM25 search
// @Summary Hybrid search
// @Description Performs hybrid search combining semantic and lexical (BM25) search
// @Tags rag
// @Accept json
// @Produce json
// @Param request body SearchRequest true "Search request"
// @Success 200 {object} SearchResponse
// @Failure 400 {object} model.ErrorResponse
// @Failure 500 {object} model.ErrorResponse
// @Router /rag/search [post]
func (h *RAGHandler) Search(w http.ResponseWriter, r *http.Request) {
	var req SearchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Error("failed to decode search request", zap.Error(err))
		writeJSONError(w, "Invalid request body", http.StatusBadRequest)

		return
	}

	if req.SubtitleID <= 0 {
		writeJSONError(w, "subtitle_id is required", http.StatusBadRequest)
		return
	}

	if req.Query == "" {
		writeJSONError(w, "query is required", http.StatusBadRequest)
		return
	}

	topK := req.TopK
	if topK <= 0 {
		topK = 10
	}

	// Check if hybrid search service is available
	if h.hybridSearch == nil {
		writeJSONError(w, "Search service not available", http.StatusServiceUnavailable)
		return
	}

	results, err := h.hybridSearch.Search(r.Context(), req.Query, req.SubtitleID, topK)
	if err != nil {
		h.logger.Error("search failed", zap.Int64("subtitle_id", req.SubtitleID), zap.Error(err))
		writeJSONError(w, "Search failed: "+err.Error(), http.StatusInternalServerError)

		return
	}

	// Filter by minimum score if specified
	if req.MinScore > 0 {
		filtered := make([]*service.HybridSearchResult, 0, len(results))
		for _, r := range results {
			if r.Score >= req.MinScore {
				filtered = append(filtered, r)
			}
		}

		results = filtered
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(SearchResponse{
		Results:    results,
		TotalFound: len(results),
		Query:      req.Query,
	})
}

// GetChunks retrieves all chunks for a subtitle
// @Summary Get subtitle chunks
// @Description Retrieves all chunks for a given subtitle
// @Tags rag
// @Accept json
// @Produce json
// @Param subtitleID path int true "Subtitle ID"
// @Success 200 {object} ChunksResponse
// @Failure 400 {object} model.ErrorResponse
// @Failure 500 {object} model.ErrorResponse
// @Router /rag/subtitles/{subtitleID}/chunks [get]
func (h *RAGHandler) GetChunks(w http.ResponseWriter, r *http.Request) {
	subtitleIDStr := chi.URLParam(r, "subtitleID")

	subtitleID, err := strconv.ParseInt(subtitleIDStr, 10, 64)
	if err != nil {
		h.logger.Error("invalid subtitle ID", zap.String("subtitleID", subtitleIDStr), zap.Error(err))
		writeJSONError(w, "Invalid subtitle ID", http.StatusBadRequest)

		return
	}

	if h.chunkRepo == nil {
		writeJSONError(w, "Chunk repository not available", http.StatusServiceUnavailable)
		return
	}

	chunks, err := h.chunkRepo.GetBySubtitle(r.Context(), subtitleID)
	if err != nil {
		h.logger.Error("failed to get chunks", zap.Int64("subtitleID", subtitleID), zap.Error(err))
		writeJSONError(w, "Failed to get chunks: "+err.Error(), http.StatusInternalServerError)

		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(ChunksResponse{
		SubtitleID: subtitleID,
		Chunks:     chunks,
		TotalCount: len(chunks),
	})
}

// IndexSubtitle creates a BM25 index for hybrid search
// @Summary Index subtitle for hybrid search
// @Description Creates a BM25 index for the subtitle to enable hybrid search
// @Tags rag
// @Accept json
// @Produce json
// @Param subtitleID path int true "Subtitle ID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} model.ErrorResponse
// @Failure 500 {object} model.ErrorResponse
// @Router /rag/subtitles/{subtitleID}/index [post]
func (h *RAGHandler) IndexSubtitle(w http.ResponseWriter, r *http.Request) {
	subtitleIDStr := chi.URLParam(r, "subtitleID")

	subtitleID, err := strconv.ParseInt(subtitleIDStr, 10, 64)
	if err != nil {
		h.logger.Error("invalid subtitle ID", zap.String("subtitleID", subtitleIDStr), zap.Error(err))
		writeJSONError(w, "Invalid subtitle ID", http.StatusBadRequest)

		return
	}

	if h.hybridSearch == nil {
		writeJSONError(w, "Hybrid search service not available", http.StatusServiceUnavailable)
		return
	}

	if err := h.hybridSearch.IndexSubtitle(r.Context(), subtitleID); err != nil {
		h.logger.Error("failed to index subtitle", zap.Int64("subtitleID", subtitleID), zap.Error(err))
		writeJSONError(w, "Failed to index subtitle: "+err.Error(), http.StatusInternalServerError)

		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"status":      "indexed",
		"subtitle_id": subtitleID,
	})
}
