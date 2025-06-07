package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/Jacke/downsub/internal/service"
	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
)

// SummaryHandler handles summary-related HTTP requests
type SummaryHandler struct {
	summaryService service.SummaryServiceInterface
	logger         *zap.Logger
}

// NewSummaryHandler creates a new SummaryHandler instance
func NewSummaryHandler(summaryService service.SummaryServiceInterface, logger *zap.Logger) *SummaryHandler {
	return &SummaryHandler{
		summaryService: summaryService,
		logger:         logger,
	}
}

// RegisterRoutes registers the summary routes
func (h *SummaryHandler) RegisterRoutes(r chi.Router) {
	r.Route("/api/summaries", func(r chi.Router) {
		r.Get("/{id}", h.GetSummary)
		r.Get("/subtitle/{subtitleID}", h.ListSummaries)
		r.Delete("/{id}", h.DeleteSummary)
		r.Post("/{id}/regenerate", h.RegenerateSummary)
	})
}

// GetSummary handles GET /api/summaries/{id}
func (h *SummaryHandler) GetSummary(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "Invalid summary ID", http.StatusBadRequest)
		return
	}

	summary, err := h.summaryService.GetSummary(r.Context(), id)
	if err != nil {
		h.logger.Error("failed to get summary",
			zap.Int64("id", id),
			zap.Error(err))
		http.Error(w, "Failed to get summary", http.StatusInternalServerError)
		return
	}

	if summary == nil {
		http.Error(w, "Summary not found", http.StatusNotFound)
		return
	}

	// Ensure no NULL values in the response
	if summary.Error == "" {
		summary.Error = "" // Ensure empty string instead of NULL
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(summary); err != nil {
		h.logger.Error("failed to encode summary",
			zap.Int64("id", id),
			zap.Error(err))
		http.Error(w, "Failed to encode summary", http.StatusInternalServerError)
		return
	}
}

// ListSummaries handles GET /api/summaries/subtitle/{subtitleID}
func (h *SummaryHandler) ListSummaries(w http.ResponseWriter, r *http.Request) {
	subtitleIDStr := chi.URLParam(r, "subtitleID")
	subtitleID, err := strconv.ParseInt(subtitleIDStr, 10, 64)
	if err != nil {
		http.Error(w, "Invalid subtitle ID", http.StatusBadRequest)
		return
	}

	summaries, err := h.summaryService.ListSummariesBySubtitle(r.Context(), subtitleID)
	if err != nil {
		h.logger.Error("failed to list summaries",
			zap.Int64("subtitle_id", subtitleID),
			zap.Error(err))
		http.Error(w, "Failed to list summaries", http.StatusInternalServerError)
		return
	}

	// Ensure no NULL values in the response
	for _, summary := range summaries {
		if summary.Error == "" {
			summary.Error = "" // Ensure empty string instead of NULL
		}
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(summaries); err != nil {
		h.logger.Error("failed to encode summaries",
			zap.Int64("subtitle_id", subtitleID),
			zap.Error(err))
		http.Error(w, "Failed to encode summaries", http.StatusInternalServerError)
		return
	}
}

// DeleteSummary handles DELETE /api/summaries/{id}
func (h *SummaryHandler) DeleteSummary(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "Invalid summary ID", http.StatusBadRequest)
		return
	}

	if err := h.summaryService.DeleteSummary(r.Context(), id); err != nil {
		h.logger.Error("failed to delete summary",
			zap.Int64("id", id),
			zap.Error(err))
		http.Error(w, "Failed to delete summary", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// RegenerateSummary handles POST /api/summaries/{id}/regenerate
func (h *SummaryHandler) RegenerateSummary(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "Invalid summary ID", http.StatusBadRequest)
		return
	}

	summary, err := h.summaryService.RegenerateSummary(r.Context(), id)
	if err != nil {
		h.logger.Error("failed to regenerate summary",
			zap.Int64("id", id),
			zap.Error(err))
		http.Error(w, "Failed to regenerate summary: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(summary); err != nil {
		h.logger.Error("failed to encode summary",
			zap.Int64("id", id),
			zap.Error(err))
		http.Error(w, "Failed to encode summary", http.StatusInternalServerError)
		return
	}
}
