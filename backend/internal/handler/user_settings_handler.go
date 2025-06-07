package handler

import (
	"encoding/json"
	"net/http"

	"github.com/Jacke/downsub/internal/models"
	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
)

// UserSettingsHandler handles HTTP requests for user settings
type UserSettingsHandler struct {
	userSettingsService models.UserSettingsService
	logger              *zap.Logger
}

// NewUserSettingsHandler creates a new UserSettingsHandler
func NewUserSettingsHandler(userSettingsService models.UserSettingsService, logger *zap.Logger) *UserSettingsHandler {
	return &UserSettingsHandler{
		userSettingsService: userSettingsService,
		logger:              logger,
	}
}

// RegisterRoutes registers the user settings routes
func (h *UserSettingsHandler) RegisterRoutes(r chi.Router) {
	r.Route("/api/user/settings", func(r chi.Router) {
		r.Get("/", h.GetSettings)
		r.Put("/", h.UpdateSettings)
		r.Delete("/", h.DeleteSettings)
	})
}

// GetSettings handles GET /api/user/settings
func (h *UserSettingsHandler) GetSettings(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("user_id").(int64)
	settings, err := h.userSettingsService.GetSettings(r.Context(), userID)
	if err != nil {
		h.logger.Error("failed to get user settings",
			zap.Int64("user_id", userID),
			zap.Error(err))
		http.Error(w, "Failed to get settings", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(settings); err != nil {
		h.logger.Error("failed to encode user settings",
			zap.Int64("user_id", userID),
			zap.Error(err))
		http.Error(w, "Failed to encode settings", http.StatusInternalServerError)
		return
	}
}

// UpdateSettings handles PUT /api/user/settings
func (h *UserSettingsHandler) UpdateSettings(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("user_id").(int64)
	var settings models.UserSettings
	if err := json.NewDecoder(r.Body).Decode(&settings); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	settings.UserID = userID
	if err := h.userSettingsService.UpdateSettings(r.Context(), &settings); err != nil {
		h.logger.Error("failed to update user settings",
			zap.Int64("user_id", userID),
			zap.Error(err))
		http.Error(w, "Failed to update settings", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

// DeleteSettings handles DELETE /api/user/settings
func (h *UserSettingsHandler) DeleteSettings(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("user_id").(int64)
	if err := h.userSettingsService.DeleteSettings(r.Context(), userID); err != nil {
		h.logger.Error("failed to delete user settings",
			zap.Int64("user_id", userID),
			zap.Error(err))
		http.Error(w, "Failed to delete settings", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
