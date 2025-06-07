package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/Jacke/downsub/internal/model"
	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
)

// StatusServiceInterface defines the interface for status service
type StatusServiceInterface interface {
	GetSubtitleStatus(videoID string) *model.SubtitleProgress
	GetSummaryStatus(subtitleID int64) *model.SummaryProgress
	UpdateSubtitleStatus(videoID string, status string, progress uint8, errorMsg string)
	UpdateSummaryStatus(subtitleID int64, status string, progress uint8, errorMsg string)
}

// StatusHandler handles HTTP requests for status information
type StatusHandler struct {
	statusService StatusServiceInterface
	logger        *zap.Logger
}

// NewStatusHandler creates a new StatusHandler
func NewStatusHandler(statusService StatusServiceInterface, logger *zap.Logger) *StatusHandler {
	return &StatusHandler{
		statusService: statusService,
		logger:        logger,
	}
}

// RegisterRoutes registers the status routes
func (h *StatusHandler) RegisterRoutes(r chi.Router) {
	r.Route("/api/status", func(r chi.Router) {
		r.Get("/subtitle/{videoID}", h.GetSubtitleStatus)
		r.Get("/summary/{subtitleID}", h.GetSummaryStatus)
	})
}

// GetSubtitleStatus handles GET /api/status/subtitle/{videoID}
func (h *StatusHandler) GetSubtitleStatus(w http.ResponseWriter, r *http.Request) {
	videoID := chi.URLParam(r, "videoID")
	if videoID == "" {
		http.Error(w, "Video ID is required", http.StatusBadRequest)
		return
	}

	status := h.statusService.GetSubtitleStatus(videoID)
	if status == nil {
		http.Error(w, "Status not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(status); err != nil {
		h.logger.Error("failed to encode subtitle status",
			zap.String("video_id", videoID),
			zap.Error(err))
		http.Error(w, "Failed to encode status", http.StatusInternalServerError)
		return
	}
}

// GetSummaryStatus handles GET /api/status/summary/{subtitleID}
func (h *StatusHandler) GetSummaryStatus(w http.ResponseWriter, r *http.Request) {
	subtitleIDStr := chi.URLParam(r, "subtitleID")
	subtitleID, err := strconv.ParseInt(subtitleIDStr, 10, 64)
	if err != nil {
		http.Error(w, "Invalid subtitle ID", http.StatusBadRequest)
		return
	}

	status := h.statusService.GetSummaryStatus(subtitleID)
	if status == nil {
		http.Error(w, "Status not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(status); err != nil {
		h.logger.Error("failed to encode summary status",
			zap.Int64("subtitle_id", subtitleID),
			zap.Error(err))
		http.Error(w, "Failed to encode status", http.StatusInternalServerError)
		return
	}
}
