package app

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/Jacke/downsub/internal/service"
	"github.com/Jacke/downsub/internal/worker"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/nicksnyder/go-i18n/v2/i18n"
	"go.uber.org/zap"
)

// App represents the main application structure
type App struct {
	logger          *zap.Logger
	subtitleService *service.SubtitleService
	stateManager    *service.SubtitleStateManager
	pool            *worker.Pool
	i18nBundle      *i18n.Bundle
	summaryService  *service.SummaryService
}

// NewApp creates a new App instance
func NewApp(
	logger *zap.Logger,
	subtitleService *service.SubtitleService,
	stateManager *service.SubtitleStateManager,
	pool *worker.Pool,
	i18nBundle *i18n.Bundle,
	summaryService *service.SummaryService,
) *App {
	return &App{
		logger:          logger,
		subtitleService: subtitleService,
		stateManager:    stateManager,
		pool:            pool,
		i18nBundle:      i18nBundle,
		summaryService:  summaryService,
	}
}

// SetupRouter configures and returns the application router
func (a *App) SetupRouter() http.Handler {
	r := chi.NewRouter()

	// Add middleware
	r.Use(middleware.Recoverer)
	r.Use(middleware.Logger)
	r.Use(a.recoveryMiddleware)
	r.Use(a.validationMiddleware)

	// Register routes
	r.Post("/api/fetch", a.fetchHandler)
	r.Get("/api/status/{id}", a.statusHandler)
	r.Get("/api/summary/{id}", a.summaryHandler)

	return r
}

// recoveryMiddleware handles panics and returns 500 errors
func (a *App) recoveryMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				a.logger.Error("Recovered from panic",
					zap.Any("error", err),
					zap.String("path", r.URL.Path),
				)
				http.Error(w, "Internal server error", http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// validationMiddleware validates incoming requests
func (a *App) validationMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/fetch" && r.Method == "POST" {
			var req struct {
				VideoID string `json:"video_id"`
			}
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				a.logger.Error("Validation error",
					zap.Error(err),
					zap.String("path", r.URL.Path),
				)
				http.Error(w, "Invalid request", http.StatusBadRequest)
				return
			}
			if req.VideoID == "" {
				http.Error(w, "Video ID is required", http.StatusBadRequest)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// fetchHandler handles subtitle fetch requests
func (a *App) fetchHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		VideoID string `json:"video_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	// Submit task to worker pool
	task := worker.NewFetchTask(req.VideoID)

	if err := a.pool.SubmitTask(task); err != nil {
		http.Error(w, "Failed to submit task", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"message": "Task submitted successfully",
		"id":      task.ID,
	})
}

// statusHandler handles status check requests
func (a *App) statusHandler(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	state := a.stateManager.GetState(id)
	if state.State == service.StateUnknown {
		http.Error(w, "Task not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(state)
}

// summaryHandler handles summary requests
func (a *App) summaryHandler(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	idInt, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		http.Error(w, "Invalid ID format", http.StatusBadRequest)
		return
	}

	summary, err := a.summaryService.GetSummary(r.Context(), idInt)
	if err != nil {
		http.Error(w, "Failed to get summary", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(summary)
}
