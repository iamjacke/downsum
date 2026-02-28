package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/Jacke/downsum/internal/model"
	"github.com/Jacke/downsum/internal/service"
	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
)

// StatusServiceInterface defines the interface for status service
type StatusServiceInterface interface {
	GetSubtitleStatus(videoID string) *model.SubtitleProcessingStatus
	GetSummaryStatus(subtitleID int64) *model.SummaryStatus
	UpdateSubtitleStatus(videoID string, status string, progress uint8, errorMsg string)
	UpdateSummaryStatus(subtitleID int64, status string, progress uint8, errorMsg string)
}

// StatusHandler handles HTTP requests for status information
type StatusHandler struct {
	statusSvc *service.StatusService
	logger    *zap.Logger
}

// NewStatusHandler creates a new StatusHandler
func NewStatusHandler(statusSvc *service.StatusService, logger *zap.Logger) *StatusHandler {
	return &StatusHandler{
		statusSvc: statusSvc,
		logger:    logger,
	}
}

// RegisterRoutes registers the status routes
func (h *StatusHandler) RegisterRoutes(r chi.Router) {
	r.Route("/status", func(r chi.Router) {
		r.Get("/subtitle/{videoID}", h.Handle)
		r.Get("/summary/{subtitleID}", h.GetSummaryStatus)
	})
}

// Handle returns the current subtitle processing status for a video.
// @Summary Get subtitle status
// @Description Get the current status of subtitle processing
// @Tags status
// @Accept json
// @Produce json
// @Param videoId path string true "Video ID"
// @Success 200 {object} model.StatusResponse
// @Failure 400 {object} model.ErrorResponse
// @Failure 404 {object} model.ErrorResponse
// @Failure 500 {object} model.ErrorResponse
// @Security BearerAuth
// @Router /status/{videoId} [get]
func (h *StatusHandler) Handle(w http.ResponseWriter, r *http.Request) {
	videoID := chi.URLParam(r, "videoID")
	if videoID == "" {
		http.Error(w, "Missing video ID", http.StatusBadRequest)
		return
	}

	status := h.statusSvc.GetSubtitleStatus(videoID)
	response := model.StatusResponse{
		State:     string(status.Type),
		Progress:  float64(status.Progress),
		Error:     status.Error,
		ErrorType: extractErrorType(status.Error),
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(response)
}

// extractErrorType parses the error type code from a YouTubeError message.
// Input format: "youtube error [no_captions]: ..."
// Returns the bracketed code, e.g. "no_captions", or "" if not a YouTube error.
func extractErrorType(errMsg string) string {
	start := strings.Index(errMsg, "[")

	end := strings.Index(errMsg, "]")
	if start >= 0 && end > start {
		return errMsg[start+1 : end]
	}

	return ""
}

// GetSummaryStatus handles GET /api/status/summary/{subtitleID}
func (h *StatusHandler) GetSummaryStatus(w http.ResponseWriter, r *http.Request) {
	subtitleIDStr := chi.URLParam(r, "subtitleID")

	subtitleID, err := strconv.ParseInt(subtitleIDStr, 10, 64)
	if err != nil {
		http.Error(w, "Invalid subtitle ID", http.StatusBadRequest)
		return
	}

	status := h.statusSvc.GetSummaryStatus(subtitleID)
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
