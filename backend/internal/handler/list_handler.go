package handler

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Jacke/downsub/internal/config"
	"github.com/Jacke/downsub/internal/model"
	"github.com/Jacke/downsub/internal/repository"
	"github.com/Jacke/downsub/internal/service"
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

	response := make([]model.SubtitleInfo, len(subtitles))
	for i, sub := range subtitles {
		// Get current status from StatusService
		status := h.statusSvc.GetSubtitleStatus(sub.VideoID)

		// Get files for this subtitle
		files := scanSubtitleFiles(filepath.Join(h.config.Storage.Path, sub.VideoID))

		// Parse AddedAt string to time.Time
		addedAt, _ := time.Parse(time.RFC3339, sub.AddedAt)

		// Check if summary exists
		var summary string
		for _, file := range files {
			if file == "summary_common.txt" {
				summary = file
				break
			}
		}

		info := model.SubtitleInfo{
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

// RegisterRoutes registers the list routes
func (h *ListHandler) RegisterRoutes(r chi.Router) {
	r.Route("/list", func(r chi.Router) {
		r.Get("/", h.Handle)
	})
}
