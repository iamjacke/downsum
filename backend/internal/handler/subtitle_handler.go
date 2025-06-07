package handler

import (
	"encoding/json"
	"net/http"

	"github.com/Jacke/downsub/internal/service"
	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
)

// SubtitleHandler handles HTTP requests for subtitles
type SubtitleHandler struct {
	subtitleService service.SubtitleServiceInterface
	logger          *zap.Logger
}

// NewSubtitleHandler creates a new SubtitleHandler instance
func NewSubtitleHandler(subtitleService service.SubtitleServiceInterface, logger *zap.Logger) *SubtitleHandler {
	return &SubtitleHandler{
		subtitleService: subtitleService,
		logger:          logger,
	}
}

// RegisterRoutes registers the subtitle routes
func (h *SubtitleHandler) RegisterRoutes(r chi.Router) {
	r.Route("/api/subtitles", func(r chi.Router) {
		r.Get("/{videoID}", h.GetSubtitle)
		r.Get("/", h.ListSubtitles)
		r.Delete("/{videoID}", h.DeleteSubtitle)
	})
}

// GetSubtitle handles GET /api/subtitles/{videoID}
func (h *SubtitleHandler) GetSubtitle(w http.ResponseWriter, r *http.Request) {
	videoID := chi.URLParam(r, "videoID")
	if videoID == "" {
		http.Error(w, "Video ID is required", http.StatusBadRequest)
		return
	}

	subtitle, err := h.subtitleService.GetSubtitle(r.Context(), videoID)
	if err != nil {
		h.logger.Error("failed to get subtitle",
			zap.String("video_id", videoID),
			zap.Error(err))
		http.Error(w, "Failed to get subtitle", http.StatusInternalServerError)
		return
	}

	if subtitle == nil {
		http.Error(w, "Subtitle not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(subtitle); err != nil {
		h.logger.Error("failed to encode subtitle",
			zap.String("video_id", videoID),
			zap.Error(err))
		http.Error(w, "Failed to encode subtitle", http.StatusInternalServerError)
		return
	}
}

// ListSubtitles handles GET /api/subtitles
func (h *SubtitleHandler) ListSubtitles(w http.ResponseWriter, r *http.Request) {
	subtitles, err := h.subtitleService.GetSubtitles(r.Context())
	if err != nil {
		h.logger.Error("failed to list subtitles", zap.Error(err))
		http.Error(w, "Failed to list subtitles", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(subtitles); err != nil {
		h.logger.Error("failed to encode subtitles", zap.Error(err))
		http.Error(w, "Failed to encode subtitles", http.StatusInternalServerError)
		return
	}
}

// DeleteSubtitle handles DELETE /api/subtitles/{videoID}
func (h *SubtitleHandler) DeleteSubtitle(w http.ResponseWriter, r *http.Request) {
	videoID := chi.URLParam(r, "videoID")
	if videoID == "" {
		http.Error(w, "Video ID is required", http.StatusBadRequest)
		return
	}

	if err := h.subtitleService.DeleteSubtitle(r.Context(), videoID); err != nil {
		h.logger.Error("failed to delete subtitle",
			zap.String("video_id", videoID),
			zap.Error(err))
		http.Error(w, "Failed to delete subtitle", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
