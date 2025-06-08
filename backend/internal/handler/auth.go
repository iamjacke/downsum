package handler

import (
	"encoding/json"
	"net/http"

	"github.com/Jacke/downsum/internal/middleware"
	"github.com/Jacke/downsum/internal/model"
	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
	"golang.org/x/oauth2"
)

// AuthHandler handles authentication related requests
type AuthHandler struct {
	authConfig          *middleware.AuthConfig
	logger              *zap.Logger
	userSettingsService model.UserSettingsService
}

// NewAuthHandler creates a new AuthHandler
func NewAuthHandler(authConfig *middleware.AuthConfig, logger *zap.Logger, userSettingsService model.UserSettingsService) *AuthHandler {
	return &AuthHandler{
		authConfig:          authConfig,
		logger:              logger,
		userSettingsService: userSettingsService,
	}
}

// LoginResponse represents the response for login
type LoginResponse struct {
	URL string `json:"url"`
}

// Login initiates the OAuth2 flow
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	url := h.authConfig.GoogleOAuthConfig().AuthCodeURL("state", oauth2.AccessTypeOffline)
	response := LoginResponse{URL: url}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		h.logger.Error("Failed to encode login response", zap.Error(err))
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
}

// Callback handles the OAuth2 callback
func (h *AuthHandler) Callback(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Query().Get("code")
	if code == "" {
		http.Error(w, "Code not found", http.StatusBadRequest)
		return
	}

	token, err := h.authConfig.GoogleOAuthConfig().Exchange(r.Context(), code)
	if err != nil {
		h.logger.Error("Failed to exchange code for token", zap.Error(err))
		http.Error(w, "Failed to exchange code for token", http.StatusInternalServerError)
		return
	}

	// Get user info
	client := h.authConfig.GoogleOAuthConfig().Client(r.Context(), token)
	resp, err := client.Get("https://www.googleapis.com/oauth2/v2/userinfo")
	if err != nil {
		h.logger.Error("Failed to get user info", zap.Error(err))
		http.Error(w, "Failed to get user info", http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()

	var userInfo struct {
		ID            string `json:"id"`
		Email         string `json:"email"`
		VerifiedEmail bool   `json:"verified_email"`
		Name          string `json:"name"`
		Picture       string `json:"picture"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&userInfo); err != nil {
		h.logger.Error("Failed to decode user info", zap.Error(err))
		http.Error(w, "Failed to decode user info", http.StatusInternalServerError)
		return
	}

	// Get or create user
	user, err := h.authConfig.UserService.GetOrCreateUser(
		userInfo.Email,
		userInfo.Name,
		userInfo.Picture,
		userInfo.ID,
	)
	if err != nil {
		h.logger.Error("Failed to get or create user", zap.Error(err))
		http.Error(w, "Failed to get or create user", http.StatusInternalServerError)
		return
	}

	// Return token and user info
	response := struct {
		Token string      `json:"token"`
		User  interface{} `json:"user"`
	}{
		Token: token.AccessToken,
		User:  user,
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		h.logger.Error("Failed to encode callback response", zap.Error(err))
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
}

// Profile returns the current user's profile and settings
func (h *AuthHandler) Profile(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Получаем настройки пользователя
	settings, err := h.userSettingsService.GetSettings(r.Context(), user.ID)
	if err != nil {
		h.logger.Error("Failed to get user settings", zap.Error(err))
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	response := struct {
		User     interface{} `json:"user"`
		Settings interface{} `json:"settings"`
	}{
		User:     user,
		Settings: settings,
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		h.logger.Error("Failed to encode profile response", zap.Error(err))
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
}

// RegisterRoutes registers the auth routes
func (h *AuthHandler) RegisterRoutes(r chi.Router) {
	r.Route("/auth", func(r chi.Router) {
		r.Get("/login", h.Login)
		r.Get("/callback", h.Callback)
		r.With(h.authConfig.RequireAuth()).Get("/profile", h.Profile)
	})
}
