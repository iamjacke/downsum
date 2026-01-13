package handler

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/Jacke/downsum/internal/config"
	"github.com/Jacke/downsum/internal/model"
	"github.com/Jacke/downsum/internal/repository"
	"github.com/Jacke/downsum/internal/service"
	"github.com/Jacke/downsum/pkg/utils"
	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
)

type ListHandler struct {
	repo      repository.SubtitleRepository
	statusSvc *service.StatusService
	config    *config.Config
	logger    *zap.Logger
}

func NewListHandler(repo repository.SubtitleRepository, statusSvc *service.StatusService, cfg *config.Config, logger *zap.Logger) *ListHandler {
	return &ListHandler{
		repo:      repo,
		statusSvc: statusSvc,
		config:    cfg,
		logger:    logger,
	}
}

// @Summary Get list of subtitles
// @Description Get a list of all subtitles with their status
// @Tags subtitles
// @Accept json
// @Produce json
// @Success 200 {array} model.SubtitleInfo
// @Failure 400 {object} model.ErrorResponse
// @Failure 500 {object} model.ErrorResponse
// @Security BearerAuth
// @Router /list [get]
func (h *ListHandler) Handle(w http.ResponseWriter, r *http.Request) {
	h.logger.Info("Handling list request")

	subtitles, err := h.repo.GetSubtitles(r.Context())
	if err != nil {
		h.logger.Error("Failed to fetch subtitles",
			zap.Error(err),
		)
		http.Error(w, "Failed to fetch subtitles", http.StatusInternalServerError)
		return
	}

	h.logger.Info("Fetched subtitles from DB",
		zap.Int("count", len(subtitles)),
	)

	w.Header().Set("X-Total-Count", strconv.Itoa(len(subtitles)))

	response := make([]model.SubtitleInfo, len(subtitles))
	for i, sub := range subtitles {
		// Get current status from StatusService
		status := h.statusSvc.GetSubtitleStatus(sub.VideoID)

		// Get files for this subtitle
		files := scanSubtitleFiles(filepath.Join(h.config.Storage.Path, sub.VideoID))

		addedAt := parseAddedAt(sub.AddedAt, sub.CreatedAt)

		// Check if summary exists
		var summary string
		for _, file := range files {
			if file == "summary_common.txt" {
				summary = file
				break
			}
		}

		info := model.SubtitleInfo{
			ID:        sub.ID,
			VideoID:   sub.VideoID,
			Title:     sub.Title,
			Files:     files,
			AddedAt:   addedAt,
			Author:    sub.Author,
			AuthorURL: sub.AuthorURL,
			URL:       sub.URL,
			Thumbnail: sub.Thumbnail,
			Status: &model.SubtitleStatus{
				State:    string(status.Type),
				Progress: int(status.Progress),
			},
			Summary: summary,
		}
		response[i] = info
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func scanSubtitleFiles(dir string) []string {
	var files []string
	_ = filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if !info.IsDir() {
			name := info.Name()
			// Include all subtitle files and summary files
			if strings.HasSuffix(strings.ToLower(name), ".srt") ||
				strings.HasSuffix(strings.ToLower(name), ".txt") ||
				name == "summarize_common.txt" {
				files = append(files, name)
			}
		}
		return nil
	})
	return files
}

// SearchHandler обрабатывает поиск по подстроке в title
func (h *ListHandler) SearchHandler(w http.ResponseWriter, r *http.Request) {
	query := strings.TrimSpace(r.URL.Query().Get("query"))
	if query == "" {
		http.Error(w, "Missing query parameter", http.StatusBadRequest)
		return
	}
	page, limit := parsePageLimit(r)
	offset := (page - 1) * limit
	searchTerm := query
	if videoID, err := utils.ExtractVideoID(query); err == nil && videoID != "" {
		searchTerm = videoID
	}

	results, total, err := h.repo.SearchSubtitles(r.Context(), searchTerm, offset, limit)
	if err != nil {
		h.logger.Error("Failed to search subtitles", zap.Error(err))
		http.Error(w, "Failed to search subtitles", http.StatusInternalServerError)
		return
	}

	// Приводим к единому формату, как в /list
	response := make([]map[string]interface{}, len(results))
	for i, sub := range results {
		status := h.statusSvc.GetSubtitleStatus(sub.VideoID)
		files := scanSubtitleFiles(filepath.Join(h.config.Storage.Path, sub.VideoID))
		addedAt := parseAddedAt(sub.AddedAt, sub.CreatedAt)
		response[i] = map[string]interface{}{
			"id":         sub.ID,
			"videoId":    sub.VideoID,
			"title":      sub.Title,
			"files":      files,
			"added_at":   addedAt,
			"author":     sub.Author,
			"author_url": sub.AuthorURL,
			"url":        sub.URL,
			"thumbnail":  sub.Thumbnail,
			"status": map[string]interface{}{
				"state":    string(status.Type),
				"progress": int(status.Progress),
			},
		}
	}

	resp := map[string]interface{}{
		"results": response,
		"total":   total,
		"page":    page,
		"limit":   limit,
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// HandleWithPagination возвращает список с поддержкой page/limit
func (h *ListHandler) HandleWithPagination(w http.ResponseWriter, r *http.Request) {
	page, limit := parsePageLimit(r)
	offset := (page - 1) * limit

	results, total, err := h.repo.ListSubtitlesPaginated(r.Context(), offset, limit)
	if err != nil {
		h.logger.Error("Failed to fetch subtitles", zap.Error(err))
		http.Error(w, "Failed to fetch subtitles", http.StatusInternalServerError)
		return
	}

	// Приводим к старому формату
	response := make([]map[string]interface{}, len(results))
	for i, sub := range results {
		status := h.statusSvc.GetSubtitleStatus(sub.VideoID)
		files := scanSubtitleFiles(filepath.Join(h.config.Storage.Path, sub.VideoID))
		addedAt := parseAddedAt(sub.AddedAt, sub.CreatedAt)
		response[i] = map[string]interface{}{
			"id":         sub.ID,
			"videoId":    sub.VideoID,
			"title":      sub.Title,
			"files":      files,
			"added_at":   addedAt,
			"author":     sub.Author,
			"author_url": sub.AuthorURL,
			"url":        sub.URL,
			"thumbnail":  sub.Thumbnail,
			"status": map[string]interface{}{
				"state":    string(status.Type),
				"progress": int(status.Progress),
			},
		}
	}

	resp := map[string]interface{}{
		"results": response,
		"total":   total,
		"page":    page,
		"limit":   limit,
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func parsePageLimit(r *http.Request) (int, int) {
	page := 1
	limit := 100
	if p := r.URL.Query().Get("page"); p != "" {
		if v, err := strconv.Atoi(p); err == nil && v > 0 {
			page = v
		}
	}
	if l := r.URL.Query().Get("limit"); l != "" {
		if v, err := strconv.Atoi(l); err == nil && v > 0 && v <= 100 {
			limit = v
		}
	}
	return page, limit
}

func parseAddedAt(value string, fallback time.Time) time.Time {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return fallback
	}

	layouts := []string{
		time.RFC3339,
		time.RFC3339Nano,
		"2006-01-02 15:04:05",
		"2006-01-02 15:04:05Z07:00",
		"2006-01-02 15:04:05-07:00",
	}

	for _, layout := range layouts {
		if parsed, err := time.Parse(layout, trimmed); err == nil {
			return parsed
		}
	}

	return fallback
}

// RegisterRoutes registers the list and search routes
func (h *ListHandler) RegisterRoutes(r chi.Router) {
	r.Route("/list", func(r chi.Router) {
		r.Get("/", h.HandleWithPagination)
	})
	r.Route("/search", func(r chi.Router) {
		r.Get("/", h.SearchHandler)
	})
}

// GetByVideoIDHandler возвращает один объект SubtitleInfo по videoID
func (h *ListHandler) GetByVideoIDHandler(w http.ResponseWriter, r *http.Request) {
	videoID := chi.URLParam(r, "videoID")
	if videoID == "" {
		h.logger.Warn("Missing videoID param")
		http.Error(w, "Missing videoID", http.StatusBadRequest)
		return
	}

	sub, err := h.repo.GetByVideoID(r.Context(), videoID)
	if err != nil {
		h.logger.Error("Failed to fetch subtitle by videoID", zap.Error(err))
		http.Error(w, "Failed to fetch subtitle", http.StatusInternalServerError)
		return
	}
	if sub == nil {
		h.logger.Info("Subtitle not found", zap.String("videoID", videoID))
		http.Error(w, "Subtitle not found", http.StatusNotFound)
		return
	}

	status := h.statusSvc.GetSubtitleStatus(sub.VideoID)
	files := scanSubtitleFiles(filepath.Join(h.config.Storage.Path, sub.VideoID))
	addedAt := parseAddedAt(sub.AddedAt, sub.CreatedAt)
	var summary string
	for _, file := range files {
		if file == "summary_common.txt" {
			summary = file
			break
		}
	}
	info := model.SubtitleInfo{
		ID:        sub.ID,
		VideoID:   sub.VideoID,
		Title:     sub.Title,
		Files:     files,
		AddedAt:   addedAt,
		Author:    sub.Author,
		AuthorURL: sub.AuthorURL,
		URL:       sub.URL,
		Thumbnail: sub.Thumbnail,
		Status: &model.SubtitleStatus{
			State:    string(status.Type),
			Progress: int(status.Progress),
		},
		Summary: summary,
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(info)
}
