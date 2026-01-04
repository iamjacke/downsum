package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"path/filepath"

	"github.com/Jacke/downsum/internal/config"
	apperrors "github.com/Jacke/downsum/internal/errors"
	"github.com/Jacke/downsum/internal/model"
	"github.com/Jacke/downsum/internal/repository"
	"github.com/Jacke/downsum/internal/service"
	"github.com/Jacke/downsum/internal/worker"
	"github.com/Jacke/downsum/pkg/utils"
	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
)

// SubtitleHandler handles HTTP requests for subtitles
type SubtitleHandler struct {
	repo       repository.SubtitleRepository
	statusSvc  *service.StatusService
	subSvc     *service.SubtitleService
	contentSvc *service.SubtitleContentService
	config     *config.Config
	logger     *zap.Logger
	pool       *worker.Pool
}

// NewSubtitleHandler creates a new SubtitleHandler instance
func NewSubtitleHandler(repo repository.SubtitleRepository, statusSvc *service.StatusService, subSvc *service.SubtitleService, contentSvc *service.SubtitleContentService, cfg *config.Config, logger *zap.Logger, pool *worker.Pool) *SubtitleHandler {
	return &SubtitleHandler{
		repo:       repo,
		statusSvc:  statusSvc,
		subSvc:     subSvc,
		contentSvc: contentSvc,
		config:     cfg,
		logger:     logger,
		pool:       pool,
	}
}

// RegisterRoutes registers the subtitle routes
func (h *SubtitleHandler) RegisterRoutes(r chi.Router) {
	r.Route("/subtitles", func(r chi.Router) {
		r.Get("/{videoID}", h.GetSubtitle)
		r.Get("/", h.ListSubtitles)
		r.Delete("/{videoID}", h.DeleteSubtitle)
	})

	// Public routes
	r.Get("/view/{videoID}/{filename}", h.ViewHandler)
	r.Get("/view/{videoID}/summary", h.ViewSummaryHandler)
}

// @Summary Get subtitle content
// @Description Get the content of a specific subtitle file
// @Tags subtitles
// @Accept json
// @Produce json
// @Param videoId path string true "Video ID"
// @Param filename path string true "Subtitle filename"
// @Success 200 {object} model.SubtitleContent
// @Failure 400 {object} model.ErrorResponse
// @Failure 404 {object} model.ErrorResponse
// @Failure 500 {object} model.ErrorResponse
// @Security BearerAuth
// @Router /subtitle/{videoId}/{filename} [get]
func (h *SubtitleHandler) Handle(w http.ResponseWriter, r *http.Request) {
	videoID := chi.URLParam(r, "videoID")
	format := chi.URLParam(r, "filename")

	if videoID == "" || format == "" {
		http.Error(w, "Missing video ID or format", http.StatusBadRequest)
		return
	}

	filename := fmt.Sprintf("subtitle.%s", format)

	h.logger.Info("Getting subtitle content",
		zap.String("videoID", videoID),
		zap.String("format", format),
		zap.String("filename", filename),
	)

	path := filepath.Join(videoID, filename)
	content, err := h.contentSvc.GetSubtitleContent(r.Context(), videoID, filename)
	if err != nil {
		h.logger.Error("Failed to get subtitle content",
			zap.Error(err),
			zap.String("videoID", videoID),
			zap.String("format", format),
			zap.String("filename", filename),
			zap.String("path", path),
		)
		statusCode := apperrors.GetHTTPStatusCode(err)
		http.Error(w, http.StatusText(statusCode), statusCode)
		return
	}

	response := model.SubtitleContent{
		Content: string(content),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// GetSubtitle handles GET /api/subtitles/{videoID}
func (h *SubtitleHandler) GetSubtitle(w http.ResponseWriter, r *http.Request) {
	videoID := chi.URLParam(r, "videoID")
	if videoID == "" {
		http.Error(w, "Missing video ID", http.StatusBadRequest)
		return
	}

	subtitle, err := h.subSvc.GetSubtitle(r.Context(), videoID)
	if err != nil {
		h.logger.Error("failed to get subtitle",
			zap.String("video_id", videoID),
			zap.Error(err),
		)
		statusCode := apperrors.GetHTTPStatusCode(err)
		http.Error(w, http.StatusText(statusCode), statusCode)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(subtitle)
}

// ListSubtitles handles GET /api/subtitles
func (h *SubtitleHandler) ListSubtitles(w http.ResponseWriter, r *http.Request) {
	subtitles, err := h.subSvc.GetSubtitles(r.Context())
	if err != nil {
		h.logger.Error("failed to list subtitles", zap.Error(err))
		http.Error(w, "Failed to list subtitles", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(subtitles)
}

// DeleteSubtitle handles DELETE /api/subtitles/{videoID}
func (h *SubtitleHandler) DeleteSubtitle(w http.ResponseWriter, r *http.Request) {
	videoID := chi.URLParam(r, "videoID")
	if videoID == "" {
		http.Error(w, "Missing video ID", http.StatusBadRequest)
		return
	}

	if err := h.subSvc.DeleteSubtitle(r.Context(), videoID); err != nil {
		h.logger.Error("failed to delete subtitle",
			zap.String("video_id", videoID),
			zap.Error(err),
		)
		http.Error(w, "Failed to delete subtitle", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// FetchHandler handles GET /api/v1/fetch/{url}
// @Summary Fetch subtitle from YouTube URL with optional auto-summary control
// @Description Downloads subtitles from YouTube and optionally generates AI summary based on user settings or request parameters
// @Tags subtitles
// @Accept json
// @Produce json
// @Param url path string true "YouTube video URL (URL-encoded)"
// @Param template_id query int false "Template ID for auto-generated summary (overrides user preference)"
// @Param language query string false "Language for summary (e.g., 'en', 'ru') (overrides user preference)"
// @Param skip_summary query boolean false "Skip automatic summary generation (true/false)"
// @Success 200 {object} model.SubtitleMetadata "Subtitle metadata with download status"
// @Failure 400 {object} model.ErrorResponse "Invalid URL or parameters"
// @Failure 500 {object} model.ErrorResponse "Internal server error"
// @Router /fetch/{url} [get]
func (h *SubtitleHandler) FetchHandler(w http.ResponseWriter, r *http.Request) {
	encodedURL := chi.URLParam(r, "url")
	if encodedURL == "" {
		http.Error(w, "Missing URL", http.StatusBadRequest)
		return
	}

	// Decode URL
	url, err := url.QueryUnescape(encodedURL)
	if err != nil {
		h.logger.Error("Failed to decode URL",
			zap.String("encodedURL", encodedURL),
			zap.Error(err),
		)
		http.Error(w, "Invalid URL encoding", http.StatusBadRequest)
		return
	}

	// Get video ID from URL
	videoID, err := utils.ExtractVideoID(url)
	if err != nil {
		http.Error(w, "Invalid YouTube URL", http.StatusBadRequest)
		return
	}

	// Get metadata from YouTube API
	metadata, err := h.subSvc.FetchAndSaveMetadata(r.Context(), videoID)
	if err != nil {
		h.logger.Error("Failed to get metadata",
			zap.String("videoID", videoID),
			zap.Error(err),
		)
		http.Error(w, "Failed to get metadata", http.StatusInternalServerError)
		return
	}

	// Parse optional query parameters for auto-summary control
	var templateID *int64
	var language *string
	skipSummary := false

	if templateIDStr := r.URL.Query().Get("template_id"); templateIDStr != "" {
		var tid int64
		if _, err := fmt.Sscanf(templateIDStr, "%d", &tid); err == nil && tid > 0 {
			templateID = &tid
		}
	}

	if lang := r.URL.Query().Get("language"); lang != "" {
		language = &lang
	}

	if skipSummaryStr := r.URL.Query().Get("skip_summary"); skipSummaryStr == "true" || skipSummaryStr == "1" {
		skipSummary = true
	}

	// Submit task to worker pool in parallel
	go func() {
		task := worker.NewFetchTaskWithOptions(videoID, templateID, language, skipSummary)
		if err := h.pool.SubmitTask(task); err != nil {
			h.logger.Error("Failed to submit task",
				zap.String("videoID", videoID),
				zap.Error(err),
			)
		}
	}()

	// Add status to metadata
	metadata.Status = &model.SubtitleStatus{
		State:    "downloading",
		Progress: 0,
	}

	// Return metadata
	utils.RespondJSON(w, http.StatusOK, metadata)
}

// MetadataHandler handles GET /api/v1/metadata/{videoID}
func (h *SubtitleHandler) MetadataHandler(w http.ResponseWriter, r *http.Request) {
	videoID := chi.URLParam(r, "videoID")
	if videoID == "" {
		http.Error(w, "Missing video ID", http.StatusBadRequest)
		return
	}

	metadata, err := h.subSvc.GetSubtitleMetadata(r.Context(), videoID)
	if err != nil {
		h.logger.Error("Failed to get metadata",
			zap.String("videoID", videoID),
			zap.Error(err),
		)
		http.Error(w, "Failed to get metadata", http.StatusInternalServerError)
		return
	}

	utils.RespondJSON(w, http.StatusOK, metadata)
}

// ViewSummaryHandler handles GET /api/v1/view/{videoID}/summary
// @Summary View summary content
// @Description Get the content of a summary file
// @Tags subtitles
// @Accept json
// @Produce json
// @Param videoID path string true "Video ID"
// @Success 200 {object} map[string]string
// @Failure 400 {object} model.ErrorResponse
// @Failure 404 {object} model.ErrorResponse
// @Failure 500 {object} model.ErrorResponse
// @Router /view/{videoID}/summary [get]
func (h *SubtitleHandler) ViewSummaryHandler(w http.ResponseWriter, r *http.Request) {
	videoID := chi.URLParam(r, "videoID")
	if videoID == "" {
		http.Error(w, "Missing video ID", http.StatusBadRequest)
		return
	}

	content, err := h.contentSvc.GetSubtitleContent(r.Context(), videoID, "summary_common.txt")
	if err != nil {
		h.logger.Error("failed to get summary content",
			zap.String("video_id", videoID),
			zap.Error(err))
		statusCode := apperrors.GetHTTPStatusCode(err)
		http.Error(w, http.StatusText(statusCode), statusCode)
		return
	}

	response := map[string]string{
		"summary": string(content),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// ViewHandler handles GET /api/v1/view/{videoID}/{filename}
// @Summary View subtitle content
// @Description Get the content of a subtitle file
// @Tags subtitles
// @Accept json
// @Produce text/plain
// @Param videoID path string true "Video ID"
// @Param filename path string true "Subtitle filename"
// @Success 200 {string} string
// @Failure 400 {object} model.ErrorResponse
// @Failure 404 {object} model.ErrorResponse
// @Failure 500 {object} model.ErrorResponse
// @Router /view/{videoID}/{filename} [get]
func (h *SubtitleHandler) ViewHandler(w http.ResponseWriter, r *http.Request) {
	videoID := chi.URLParam(r, "videoID")
	format := chi.URLParam(r, "filename")

	if videoID == "" || format == "" {
		http.Error(w, "Missing video ID or filename", http.StatusBadRequest)
		return
	}

	filename := fmt.Sprintf("subtitle.%s", format)

	if absPath, ok := h.contentSvc.GetAbsolutePath(videoID, filename); ok {
		http.ServeFile(w, r, absPath)
		return
	}

	// Fallback: старое поведение (на случай если storage не локальный)
	content, err := h.contentSvc.GetSubtitleContent(r.Context(), videoID, filename)
	if err != nil {
		h.logger.Error("failed to get content",
			zap.String("video_id", videoID),
			zap.String("filename", filename),
			zap.Error(err))
		statusCode := apperrors.GetHTTPStatusCode(err)
		http.Error(w, http.StatusText(statusCode), statusCode)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write(content)
}
