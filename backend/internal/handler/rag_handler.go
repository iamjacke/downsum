package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/Jacke/downsum/internal/model"
	"github.com/Jacke/downsum/internal/service"
	"github.com/Jacke/downsum/internal/worker"
	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
)

// RAGHandler handles RAG-related HTTP requests
type RAGHandler struct {
	ragSvc *service.RAGSummaryService
	pool   *worker.Pool
	logger *zap.Logger
}

// NewRAGHandler creates a new RAGHandler instance
func NewRAGHandler(ragSvc *service.RAGSummaryService, pool *worker.Pool, logger *zap.Logger) *RAGHandler {
	return &RAGHandler{
		ragSvc: ragSvc,
		pool:   pool,
		logger: logger,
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
		json.NewEncoder(w).Encode(map[string]interface{}{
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
	json.NewEncoder(w).Encode(map[string]interface{}{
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
		json.NewEncoder(w).Encode(map[string]interface{}{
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
	json.NewEncoder(w).Encode(resp)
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
	json.NewEncoder(w).Encode(resp)
}

// GenerateDeepSummary generates a focused deep summary using RAG retrieval
// @Summary Generate deep summary
// @Description Generates a focused summary based on user requirements using RAG retrieval
// @Tags rag
// @Accept json
// @Produce json
// @Param request body model.DeepSummaryRequest true "Deep summary request"
// @Success 200 {object} model.DeepSummaryResponse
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

	resp, err := h.ragSvc.GenerateDeepSummary(r.Context(), &req)
	if err != nil {
		h.logger.Error("failed to generate deep summary", zap.Int64("subtitleID", req.SubtitleID), zap.Error(err))
		writeJSONError(w, "Failed to generate deep summary: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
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
	json.NewEncoder(w).Encode(citations)
}

// Helper functions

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
	json.NewEncoder(w).Encode(model.ErrorResponse{
		Error: message,
	})
}
