package handler

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/Jacke/downsum/config"
	"github.com/Jacke/downsum/internal/middleware"
	"github.com/Jacke/downsum/internal/model"
	"github.com/Jacke/downsum/internal/service"
	"github.com/Jacke/downsum/internal/utils"
	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
	"golang.org/x/oauth2"
)

const (
	// AccessTokenDuration is the duration of an access token
	AccessTokenDuration = 15 * time.Minute

	// RefreshTokenDuration is the duration of a refresh token
	RefreshTokenDuration = 7 * 24 * time.Hour

	// CookieNameAccess is the name of the access token cookie
	CookieNameAccess = "access_token"

	// CookieNameRefresh is the name of the refresh token cookie
	CookieNameRefresh = "refresh_token"
)

// SubtitleRepositoryPort defines the interface for subtitle statistics
type SubtitleRepositoryPort interface {
	GetUserStats(ctx context.Context, userID int64) (*model.UserStats, error)
}

// AuthHandler handles authentication related requests
type AuthHandler struct {
	authConfig          *middleware.AuthConfig
	logger              *zap.Logger
	userSettingsService model.UserSettingsService
	subtitleRepo        SubtitleRepositoryPort
	jwtSecret           string
	refreshTokenSecret  string
	youtubeTokenService *service.YouTubeTokenService
}

// NewAuthHandler creates a new AuthHandler
func NewAuthHandler(authConfig *middleware.AuthConfig, logger *zap.Logger, userSettingsService model.UserSettingsService, subtitleRepo SubtitleRepositoryPort, jwtSecret string, refreshTokenSecret string, youtubeTokenService *service.YouTubeTokenService) *AuthHandler {
	return &AuthHandler{
		authConfig:          authConfig,
		logger:              logger,
		userSettingsService: userSettingsService,
		subtitleRepo:        subtitleRepo,
		jwtSecret:           jwtSecret,
		refreshTokenSecret:  refreshTokenSecret,
		youtubeTokenService: youtubeTokenService,
	}
}

// Login initiates the OAuth2 flow.
// @Summary Initiate OAuth2 login
// @Description Initiates the OAuth2 flow and returns Google OAuth URL
// @Tags auth
// @Accept json
// @Produce json
// @Param redirect query bool false "Whether to redirect directly to Google"
// @Success 200 {object} model.LoginResponse
// @Failure 500 {object} model.ErrorResponse
// @Router /auth/login [get]
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	url := h.authConfig.GoogleOAuthConfig().AuthCodeURL("state", oauth2.AccessTypeOffline)

	// If redirect param is true, perform a direct 302 redirect.
	// This is more reliable for web and extension tab opening.
	if r.URL.Query().Get("redirect") == "true" {
		h.logger.Info("Performing direct OAuth redirect", zap.String("url", url))
		http.Redirect(w, r, url, http.StatusTemporaryRedirect)

		return
	}

	response := model.LoginResponse{URL: url}
	h.logger.Info("Generated Google OAuth URL (JSON)", zap.String("url", url))

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(response); err != nil {
		h.logger.Error("Failed to encode login response", zap.Error(err))
		http.Error(w, "Internal server error", http.StatusInternalServerError)

		return
	}
}

// createAuthCookie creates an HTTP cookie with standard security settings
func createAuthCookie(name, value string, maxAge time.Duration) *http.Cookie {
	isSecure := !config.IsDevelopment()

	return &http.Cookie{
		Name:     name,
		Value:    value,
		Path:     "/",
		HttpOnly: true,
		Secure:   isSecure,
		SameSite: http.SameSiteStrictMode,
		MaxAge:   int(maxAge.Seconds()),
	}
}

// setAuthCookies sets access and refresh tokens as HttpOnly Secure cookies
func setAuthCookies(w http.ResponseWriter, accessToken, refreshToken string) {
	http.SetCookie(w, createAuthCookie(CookieNameAccess, accessToken, AccessTokenDuration))
	http.SetCookie(w, createAuthCookie(CookieNameRefresh, refreshToken, RefreshTokenDuration))
}

// clearAuthCookies clears authentication cookies by setting them to expire immediately
func clearAuthCookies(w http.ResponseWriter) {
	isSecure := !config.IsDevelopment()
	clearCookie := func(name string) {
		http.SetCookie(w, &http.Cookie{
			Name:     name,
			Value:    "",
			Path:     "/",
			HttpOnly: true,
			Secure:   isSecure,
			SameSite: http.SameSiteStrictMode,
			MaxAge:   -1,
		})
	}
	clearCookie(CookieNameAccess)
	clearCookie(CookieNameRefresh)
}

// Callback handles the OAuth2 callback from Google and authenticates the user.
// @Summary OAuth2 callback
// @Description Handles the OAuth2 callback from Google and authenticates the user
// @Tags auth
// @Accept json
// @Produce json
// @Param code query string true "Authorization code from Google OAuth"
// @Success 200 {object} map[string]interface{} "User information"
// @Failure 400 {object} model.ErrorResponse
// @Failure 500 {object} model.ErrorResponse
// @Router /auth/callback [get]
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

	// Generate access and refresh tokens
	accessToken, err := utils.GenerateAccessToken(h.jwtSecret, user.ID, user.Email)
	if err != nil {
		h.logger.Error("Failed to generate access token", zap.Error(err))
		http.Error(w, "Failed to generate access token", http.StatusInternalServerError)

		return
	}

	refreshToken, err := utils.GenerateRefreshToken(h.refreshTokenSecret, user.ID, user.Email)
	if err != nil {
		h.logger.Error("Failed to generate refresh token", zap.Error(err))
		http.Error(w, "Failed to generate refresh token", http.StatusInternalServerError)

		return
	}
	// Save refresh token to database (encrypted in repository)
	if err := h.authConfig.UserService.SetRefreshToken(user.ID, refreshToken); err != nil {
		h.logger.Error("Failed to save refresh token", zap.Error(err))
		http.Error(w, "Failed to save refresh token", http.StatusInternalServerError)

		return
	}

	// Save YouTube OAuth token if service is configured
	if h.youtubeTokenService != nil && token != nil {
		scopes := strings.Join(h.authConfig.GoogleOAuthConfig().Scopes, " ")
		if err := h.youtubeTokenService.SaveToken(r.Context(), user.ID, token, scopes); err != nil {
			h.logger.Error("Failed to save YouTube token", zap.Error(err))
			// Don't return error - YouTube token is optional
		} else {
			h.logger.Info("YouTube token saved successfully", zap.Int64("userID", user.ID))
		}
	}

	// Set cookies
	setAuthCookies(w, accessToken, refreshToken)

	// Redirect to frontend with success indicator
	frontendURL := config.AppConfig.Server.FrontendURL
	if frontendURL != "" {
		http.Redirect(w, r, frontendURL+"?auth=success", http.StatusTemporaryRedirect)
		return
	}

	// Fallback to JSON response if no frontend URL configured
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"user": user,
		"tokens": map[string]string{
			"access_token":  accessToken,
			"refresh_token": refreshToken,
		},
	})
}

// Refresh refreshes the access token using the refresh token from cookies.
// @Summary Refresh access token
// @Description Refreshes the access token using the refresh token from cookies
// @Tags auth
// @Accept json
// @Produce json
// @Success 200 "Token refreshed successfully"
// @Failure 401 {object} model.ErrorResponse
// @Failure 500 {object} model.ErrorResponse
// @Router /auth/refresh [post]
func (h *AuthHandler) Refresh(w http.ResponseWriter, r *http.Request) {
	refreshCookie, err := r.Cookie(CookieNameRefresh)
	if err != nil || refreshCookie.Value == "" {
		http.Error(w, "No refresh token", http.StatusUnauthorized)
		return
	}

	claims, err := utils.ValidateToken(refreshCookie.Value, h.refreshTokenSecret)
	if err != nil {
		http.Error(w, "Invalid refresh token", http.StatusUnauthorized)
		return
	}

	user, err := h.authConfig.UserService.GetUserByID(claims.UserID)
	if err != nil || user == nil {
		http.Error(w, "User not found", http.StatusUnauthorized)
		return
	}

	// Generate new tokens before the CAS so the atomic swap either fully succeeds or
	// leaves the DB unchanged — no partial state possible.
	accessToken, err := utils.GenerateAccessToken(h.jwtSecret, user.ID, user.Email)
	if err != nil {
		http.Error(w, "Failed to generate access token", http.StatusInternalServerError)
		return
	}

	newRefreshToken, err := utils.GenerateRefreshToken(h.refreshTokenSecret, user.ID, user.Email)
	if err != nil {
		http.Error(w, "Failed to generate refresh token", http.StatusInternalServerError)
		return
	}

	// Atomic compare-and-swap: only rotates token if the stored value still matches
	// the cookie. Concurrent requests with the same token will lose the race and get 401.
	swapped, err := h.authConfig.UserService.CompareAndSwapRefreshToken(user.ID, refreshCookie.Value, newRefreshToken)
	if err != nil {
		h.logger.Error("Failed to rotate refresh token", zap.Int64("user_id", user.ID), zap.Error(err))
		http.Error(w, "Failed to save refresh token", http.StatusInternalServerError)

		return
	}

	if !swapped {
		h.logger.Warn("Refresh token already rotated (concurrent request)",
			zap.Int64("user_id", user.ID))
		http.Error(w, "Refresh token mismatch", http.StatusUnauthorized)

		return
	}

	setAuthCookies(w, accessToken, newRefreshToken)
	w.WriteHeader(http.StatusOK)
}

// Logout logs out the user by clearing authentication cookies.
// @Summary Logout user
// @Description Logs out the user by clearing authentication cookies
// @Tags auth
// @Accept json
// @Produce json
// @Success 200 "Logged out successfully"
// @Router /auth/logout [post]
func (h *AuthHandler) Logout(w http.ResponseWriter, _ *http.Request) {
	clearAuthCookies(w)
	w.WriteHeader(http.StatusOK)
}

// Profile returns the current user's profile and settings.
// @Summary Get user profile
// @Description Returns the current user's profile and settings
// @Tags auth
// @Accept json
// @Produce json
// @Success 200 {object} model.ProfileResponse
// @Failure 401 {object} model.ErrorResponse
// @Failure 500 {object} model.ErrorResponse
// @Security BearerAuth
// @Router /auth/profile [get]
func (h *AuthHandler) Profile(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Get user settings
	settings, err := h.userSettingsService.GetSettings(r.Context(), user.ID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			settings = nil // No settings is not an error
		} else {
			h.logger.Error("Failed to get user settings", zap.Error(err))
			http.Error(w, "Internal server error", http.StatusInternalServerError)

			return
		}
	}

	response := model.ProfileResponse{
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

// Me returns the current authenticated user's profile information including activity statistics.
// @Summary Get current user profile with statistics
// @Description Returns the current authenticated user's profile information including activity statistics
// @Tags auth
// @Accept json
// @Produce json
// @Success 200 {object} model.UserProfileResponse
// @Failure 401 {object} model.ErrorResponse
// @Failure 500 {object} model.ErrorResponse
// @Router /me [get]
// @Security BearerAuth
func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Get user statistics
	stats, err := h.subtitleRepo.GetUserStats(r.Context(), user.ID)
	if err != nil {
		h.logger.Error("Failed to get user stats", zap.Error(err), zap.Int64("user_id", user.ID))
		http.Error(w, "Internal server error", http.StatusInternalServerError)

		return
	}

	response := model.UserProfileResponse{
		ID:        user.ID,
		Email:     user.Email,
		Name:      user.Name,
		Picture:   user.Picture,
		Role:      user.Role,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
		Stats:     *stats,
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(response); err != nil {
		h.logger.Error("Failed to encode user profile response", zap.Error(err))
		http.Error(w, "Internal server error", http.StatusInternalServerError)

		return
	}
}

// RegisterRoutes registers the auth routes
func (h *AuthHandler) RegisterRoutes(r chi.Router) {
	r.Route("/auth", func(r chi.Router) {
		r.Get("/login", h.Login)
		r.Get("/callback", h.Callback)
		r.Get("/profile", func(w http.ResponseWriter, r *http.Request) {
			h.authConfig.AuthMiddleware()(h.authConfig.RequireAuth()(http.HandlerFunc(h.Profile))).ServeHTTP(w, r)
		})
		r.Post("/refresh", h.Refresh)
		r.Post("/logout", h.Logout)
	})
}

// RegisterMeRoute registers the /me route (call from main routes)
func (h *AuthHandler) RegisterMeRoute(r chi.Router) {
	r.Get("/me", func(w http.ResponseWriter, r *http.Request) {
		h.authConfig.AuthMiddleware()(h.authConfig.RequireAuth()(http.HandlerFunc(h.Me))).ServeHTTP(w, r)
	})
}
