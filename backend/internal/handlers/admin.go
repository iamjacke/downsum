package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/Jacke/downsub/internal/service"
	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
)

// Common errors
var (
	ErrVideoIDRequired   = errors.New("video ID is required")
	ErrSubtitleNotFound  = errors.New("subtitle not found")
	ErrSummaryGeneration = errors.New("failed to generate summary")
)

// Response represents a standard API response
type Response struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

// AdminHandler handles admin-related requests
type AdminHandler struct {
	subtitleService service.SubtitleServiceInterface
	summaryService  service.SummaryServiceInterface
	statusService   *service.StatusService
	logger          *zap.Logger
}

// NewAdminHandler creates a new AdminHandler
func NewAdminHandler(
	subtitleService service.SubtitleServiceInterface,
	summaryService service.SummaryServiceInterface,
	statusService *service.StatusService,
	logger *zap.Logger,
) *AdminHandler {
	return &AdminHandler{
		subtitleService: subtitleService,
		summaryService:  summaryService,
		statusService:   statusService,
		logger:          logger,
	}
}

// AdminPage serves the admin dashboard page
func (h *AdminHandler) AdminPage(w http.ResponseWriter, r *http.Request) {
	// TODO: Implement admin dashboard page
	respondJSON(w, http.StatusOK, Response{
		Success: true,
		Message: "Admin Dashboard",
	})
}

// DownloadSubtitles handles subtitle download requests
func (h *AdminHandler) DownloadSubtitles(w http.ResponseWriter, r *http.Request) {
	videoID := chi.URLParam(r, "videoID")
	if videoID == "" {
		respondJSON(w, http.StatusBadRequest, Response{
			Success: false,
			Error:   ErrVideoIDRequired.Error(),
		})
		return
	}

	// Update status to downloading
	h.statusService.UpdateSubtitleStatus(videoID, "downloading", 0, "")

	// Get subtitle
	subtitle, err := h.subtitleService.GetSubtitle(r.Context(), videoID)
	if err != nil {
		h.logger.Error("Failed to get subtitle",
			zap.String("videoID", videoID),
			zap.Error(err))
		h.statusService.UpdateSubtitleStatus(videoID, "error", 0, err.Error())
		respondJSON(w, http.StatusInternalServerError, Response{
			Success: false,
			Error:   fmt.Sprintf("Failed to get subtitle: %v", err),
		})
		return
	}

	// Update status to completed
	h.statusService.UpdateSubtitleStatus(videoID, "completed", 100, "")

	respondJSON(w, http.StatusOK, Response{
		Success: true,
		Message: "Subtitle download completed",
		Data: map[string]interface{}{
			"videoID":  videoID,
			"subtitle": subtitle,
		},
	})
}

// Summarize handles subtitle summarization requests
func (h *AdminHandler) Summarize(w http.ResponseWriter, r *http.Request) {
	videoID := chi.URLParam(r, "videoID")
	if videoID == "" {
		respondJSON(w, http.StatusBadRequest, Response{
			Success: false,
			Error:   ErrVideoIDRequired.Error(),
		})
		return
	}

	// Update status to summarizing
	h.statusService.UpdateSubtitleStatus(videoID, "summarizing", 0, "")

	// Get subtitle
	subtitle, err := h.subtitleService.GetSubtitle(r.Context(), videoID)
	if err != nil {
		h.logger.Error("Failed to get subtitle",
			zap.String("videoID", videoID),
			zap.Error(err))
		h.statusService.UpdateSubtitleStatus(videoID, "error", 0, err.Error())
		respondJSON(w, http.StatusInternalServerError, Response{
			Success: false,
			Error:   fmt.Sprintf("Failed to get subtitle: %v", err),
		})
		return
	}

	// Generate summary
	summary, err := h.summaryService.GenerateSummary(r.Context(), subtitle.ID, "en", 1, "")
	if err != nil {
		h.logger.Error("Failed to generate summary",
			zap.String("videoID", videoID),
			zap.Error(err))
		h.statusService.UpdateSubtitleStatus(videoID, "error", 0, err.Error())
		respondJSON(w, http.StatusInternalServerError, Response{
			Success: false,
			Error:   fmt.Sprintf("Failed to generate summary: %v", err),
		})
		return
	}

	// Update status to completed
	h.statusService.UpdateSubtitleStatus(videoID, "completed", 100, "")

	respondJSON(w, http.StatusOK, Response{
		Success: true,
		Message: "Subtitle summarization completed",
		Data: map[string]interface{}{
			"videoID": videoID,
			"summary": summary,
		},
	})
}

// GetStatus returns the current status of a video's processing
func (h *AdminHandler) GetStatus(w http.ResponseWriter, r *http.Request) {
	videoID := chi.URLParam(r, "videoID")
	if videoID == "" {
		respondJSON(w, http.StatusBadRequest, Response{
			Success: false,
			Error:   ErrVideoIDRequired.Error(),
		})
		return
	}

	status := h.statusService.GetSubtitleStatus(videoID)
	if status == nil {
		respondJSON(w, http.StatusNotFound, Response{
			Success: false,
			Error:   "Status not found",
		})
		return
	}

	respondJSON(w, http.StatusOK, Response{
		Success: true,
		Data:    status,
	})
}

// respondJSON is a helper function to send JSON responses
func respondJSON(w http.ResponseWriter, status int, response Response) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		// Log the error but don't try to send another response
		// as we've already started writing the response
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
	}
}
