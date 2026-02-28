package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/Jacke/downsum/internal/middleware"
	"github.com/Jacke/downsum/internal/service"
	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
)

// PlaylistHandler handles YouTube playlist-related requests
type PlaylistHandler struct {
	playlistSvc     *service.PlaylistService
	youtubeTokenSvc *service.YouTubeTokenService
	logger          *zap.Logger
}

// NewPlaylistHandler creates a new PlaylistHandler
func NewPlaylistHandler(playlistSvc *service.PlaylistService, youtubeTokenSvc *service.YouTubeTokenService, logger *zap.Logger) *PlaylistHandler {
	return &PlaylistHandler{
		playlistSvc:     playlistSvc,
		youtubeTokenSvc: youtubeTokenSvc,
		logger:          logger,
	}
}

// YouTubeStatusResponse represents YouTube connection status
type YouTubeStatusResponse struct {
	Connected bool   `json:"connected"`
	Message   string `json:"message,omitempty"`
}

// Status checks if the user has connected their YouTube account.
// @Summary Get YouTube connection status
// @Description Check if user has connected their YouTube account
// @Tags youtube
// @Accept json
// @Produce json
// @Success 200 {object} YouTubeStatusResponse
// @Failure 401 {object} model.ErrorResponse
// @Router /youtube/status [get]
// @Security BearerAuth
func (h *PlaylistHandler) Status(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	connected := h.playlistSvc.HasYouTubeAccess(r.Context(), user.ID)

	response := YouTubeStatusResponse{
		Connected: connected,
	}
	if !connected {
		response.Message = "YouTube account not connected. Please re-login to grant YouTube access."
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(response)
}

// GetPlaylists retrieves all playlists for the authenticated user.
// @Summary Get user's YouTube playlists
// @Description Retrieves all playlists for the authenticated user
// @Tags youtube
// @Accept json
// @Produce json
// @Param page_token query string false "Page token for pagination"
// @Param max_results query int false "Maximum results per page (default 25, max 50)"
// @Success 200 {object} service.PlaylistsResponse
// @Failure 401 {object} model.ErrorResponse
// @Failure 403 {object} model.ErrorResponse "YouTube not connected"
// @Failure 500 {object} model.ErrorResponse
// @Router /youtube/playlists [get]
// @Security BearerAuth
func (h *PlaylistHandler) GetPlaylists(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Check YouTube access
	if !h.playlistSvc.HasYouTubeAccess(r.Context(), user.ID) {
		h.logger.Warn("User attempted to access playlists without YouTube connection",
			zap.Int64("userID", user.ID))
		http.Error(w, "YouTube account not connected. Please re-login to grant YouTube access.", http.StatusForbidden)

		return
	}

	pageToken := r.URL.Query().Get("page_token")
	maxResults := int64(25)

	if maxStr := r.URL.Query().Get("max_results"); maxStr != "" {
		if parsed, err := strconv.ParseInt(maxStr, 10, 64); err == nil && parsed > 0 {
			maxResults = parsed
		}
	}

	playlists, err := h.playlistSvc.GetUserPlaylists(r.Context(), user.ID, pageToken, maxResults)
	if err != nil {
		h.logger.Error("Failed to get user playlists",
			zap.Error(err),
			zap.Int64("userID", user.ID))
		http.Error(w, "Failed to get playlists", http.StatusInternalServerError)

		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(playlists)
}

// GetPlaylistItems retrieves videos from a specific playlist.
// @Summary Get playlist items
// @Description Retrieves videos from a specific playlist
// @Tags youtube
// @Accept json
// @Produce json
// @Param id path string true "Playlist ID"
// @Param page_token query string false "Page token for pagination"
// @Param max_results query int false "Maximum results per page (default 20, max 50)"
// @Success 200 {object} service.PlaylistItemsResponse
// @Failure 401 {object} model.ErrorResponse
// @Failure 403 {object} model.ErrorResponse "YouTube not connected"
// @Failure 500 {object} model.ErrorResponse
// @Router /youtube/playlists/{id}/items [get]
// @Security BearerAuth
func (h *PlaylistHandler) GetPlaylistItems(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	if !h.playlistSvc.HasYouTubeAccess(r.Context(), user.ID) {
		http.Error(w, "YouTube account not connected", http.StatusForbidden)
		return
	}

	playlistID := chi.URLParam(r, "id")
	if playlistID == "" {
		http.Error(w, "Playlist ID is required", http.StatusBadRequest)
		return
	}

	pageToken := r.URL.Query().Get("page_token")
	maxResults := int64(20)

	if maxStr := r.URL.Query().Get("max_results"); maxStr != "" {
		if parsed, err := strconv.ParseInt(maxStr, 10, 64); err == nil && parsed > 0 {
			maxResults = parsed
		}
	}

	items, err := h.playlistSvc.GetPlaylistItems(r.Context(), user.ID, playlistID, pageToken, maxResults)
	if err != nil {
		h.logger.Error("Failed to get playlist items",
			zap.Error(err),
			zap.Int64("userID", user.ID),
			zap.String("playlistID", playlistID))
		http.Error(w, "Failed to get playlist items", http.StatusInternalServerError)

		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(items)
}

// GetWatchLater retrieves videos from the user's Watch Later playlist.
// @Summary Get Watch Later playlist
// @Description Retrieves videos from user's Watch Later playlist
// @Tags youtube
// @Accept json
// @Produce json
// @Param max_results query int false "Maximum results (default 20, max 50)"
// @Success 200 {object} service.PlaylistItemsResponse
// @Failure 401 {object} model.ErrorResponse
// @Failure 403 {object} model.ErrorResponse "YouTube not connected"
// @Failure 500 {object} model.ErrorResponse
// @Router /youtube/watch-later [get]
// @Security BearerAuth
func (h *PlaylistHandler) GetWatchLater(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	if !h.playlistSvc.HasYouTubeAccess(r.Context(), user.ID) {
		http.Error(w, "YouTube account not connected. Please re-login to grant YouTube access.", http.StatusForbidden)
		return
	}

	maxResults := int64(20)

	if maxStr := r.URL.Query().Get("max_results"); maxStr != "" {
		if parsed, err := strconv.ParseInt(maxStr, 10, 64); err == nil && parsed > 0 {
			maxResults = parsed
		}
	}

	items, err := h.playlistSvc.GetWatchLater(r.Context(), user.ID, maxResults)
	if err != nil {
		h.logger.Error("Failed to get Watch Later playlist",
			zap.Error(err),
			zap.Int64("userID", user.ID))
		http.Error(w, "Failed to get Watch Later playlist: "+err.Error(), http.StatusInternalServerError)

		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(items)
}

// GetLikedVideos retrieves the user's liked videos.
// @Summary Get Liked Videos playlist
// @Description Retrieves user's liked videos
// @Tags youtube
// @Accept json
// @Produce json
// @Param page_token query string false "Page token for pagination"
// @Param max_results query int false "Maximum results (default 20, max 50)"
// @Success 200 {object} service.PlaylistItemsResponse
// @Failure 401 {object} model.ErrorResponse
// @Failure 403 {object} model.ErrorResponse "YouTube not connected"
// @Failure 500 {object} model.ErrorResponse
// @Router /youtube/liked [get]
// @Security BearerAuth
func (h *PlaylistHandler) GetLikedVideos(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	if !h.playlistSvc.HasYouTubeAccess(r.Context(), user.ID) {
		http.Error(w, "YouTube account not connected", http.StatusForbidden)
		return
	}

	pageToken := r.URL.Query().Get("page_token")
	maxResults := int64(20)

	if maxStr := r.URL.Query().Get("max_results"); maxStr != "" {
		if parsed, err := strconv.ParseInt(maxStr, 10, 64); err == nil && parsed > 0 {
			maxResults = parsed
		}
	}

	items, err := h.playlistSvc.GetLikedVideos(r.Context(), user.ID, pageToken, maxResults)
	if err != nil {
		h.logger.Error("Failed to get Liked Videos",
			zap.Error(err),
			zap.Int64("userID", user.ID))
		http.Error(w, "Failed to get Liked Videos", http.StatusInternalServerError)

		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(items)
}

// RegisterRoutes registers YouTube playlist routes
func (h *PlaylistHandler) RegisterRoutes(r chi.Router) {
	r.Route("/youtube", func(r chi.Router) {
		r.Get("/status", h.Status)
		r.Get("/playlists", h.GetPlaylists)
		r.Get("/playlists/{id}/items", h.GetPlaylistItems)
		r.Get("/watch-later", h.GetWatchLater)
		r.Get("/liked", h.GetLikedVideos)
	})
}
