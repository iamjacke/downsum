package handler

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi"
	"github.com/your-project/logger"
	"github.com/your-project/service"

	"github.com/your-project/logger"
)

type SubtitleHandler struct {
	contentSvc *service.SubtitleService
	logger     *logger.Logger
}

// ViewSummaryHandler handles GET /api/v1/view/{videoID}/summary
// @Summary Get summary content
// @Description Get the summary content for a video
// @Tags subtitles
// @Accept json
// @Produce json
// @Param videoId path string true "Video ID"
// @Success 200 {object} map[string]string
// @Failure 400 {object} model.ErrorResponse
// @Failure 404 {object} model.ErrorResponse
// @Failure 500 {object} model.ErrorResponse
// @Router /view/{videoId}/summary [get]
func (h *SubtitleHandler) ViewSummaryHandler(w http.ResponseWriter, r *http.Request) {
	videoID := chi.URLParam(r, "videoID")
	if videoID == "" {
		h.logger.Error("Missing videoID in request")
		http.Error(w, "Missing video ID", http.StatusBadRequest)
		return
	}

	filename := "summary_common.txt"
	content, err := h.contentSvc.GetSubtitleContent(r.Context(), videoID, filename)
	if err != nil {
		h.logger.Error("Failed to get summary content",
			zap.Error(err),
			zap.String("videoID", videoID),
			zap.String("filename", filename),
		)
		http.Error(w, "Summary not found", http.StatusNotFound)
		return
	}

	response := map[string]string{"summary": string(content)}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
