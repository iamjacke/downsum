package handler

import (
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"os"

	"github.com/Jacke/downsum/config"
	"github.com/Jacke/downsum/internal/middleware"
	"github.com/Jacke/downsum/internal/model"
	"github.com/Jacke/downsum/internal/utils"
	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
	"golang.org/x/oauth2"
)

var jwtSecret = os.Getenv("JWT_SECRET")
var refreshTokenSecret = os.Getenv("REFRESH_TOKEN_SECRET")

func getRefreshTokenKey() []byte {
	secret := os.Getenv("REFRESH_TOKEN_SECRET")
	if secret == "" {
		secret = "default-refresh-token-secret-key-at-least-32-chars-long"
	}
	hash := sha256.Sum256([]byte(secret))
	return hash[:] // Возвращаем первые 32 байта для AES-256
}

// AuthHandler handles authentication related requests
type AuthHandler struct {
	authConfig          *middleware.AuthConfig
	logger              *zap.Logger
	userSettingsService model.UserSettingsService
	refreshTokenSecret  string
}

// NewAuthHandler creates a new AuthHandler
func NewAuthHandler(authConfig *middleware.AuthConfig, logger *zap.Logger, userSettingsService model.UserSettingsService, refreshTokenSecret string) *AuthHandler {
	return &AuthHandler{
		authConfig:          authConfig,
		logger:              logger,
		userSettingsService: userSettingsService,
		refreshTokenSecret:  refreshTokenSecret,
	}
}

// @Summary Initiate OAuth2 login
// @Description Initiates the OAuth2 flow and returns Google OAuth URL
// @Tags auth
// @Accept json
// @Produce json
// @Success 200 {object} model.LoginResponse
// @Failure 500 {object} model.ErrorResponse
// @Router /auth/login [get]
// Login initiates the OAuth2 flow
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	url := h.authConfig.GoogleOAuthConfig().AuthCodeURL("state", oauth2.AccessTypeOffline)
	response := model.LoginResponse{URL: url}
	h.logger.Info("Generated Google OAuth URL", zap.String("url", url))

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		h.logger.Error("Failed to encode login response", zap.Error(err))
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
}

// setAuthCookies устанавливает access и refresh токены в HttpOnly Secure Cookie
func setAuthCookies(w http.ResponseWriter, accessToken, refreshToken string) {
	// В development используем Secure: false, в production - true
	isSecure := !config.IsDevelopment()

	cookieAccess := &http.Cookie{
		Name:     "access_token",
		Value:    accessToken,
		Path:     "/",
		HttpOnly: true,
		Secure:   isSecure,
		SameSite: http.SameSiteStrictMode,
		MaxAge:   15 * 60, // 15 минут
	}
	cookieRefresh := &http.Cookie{
		Name:     "refresh_token",
		Value:    refreshToken,
		Path:     "/",
		HttpOnly: true,
		Secure:   isSecure,
		SameSite: http.SameSiteStrictMode,
		MaxAge:   7 * 24 * 60 * 60, // 7 дней
	}
	http.SetCookie(w, cookieAccess)
	http.SetCookie(w, cookieRefresh)
}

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

	// Генерируем access и refresh токены
	accessToken, err := utils.GenerateAccessToken(jwtSecret, user.ID, user.Email)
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
	// Сохраняем refresh токен в базе (шифруется в репозитории)
	if err := h.authConfig.UserService.SetRefreshToken(user.ID, refreshToken); err != nil {
		h.logger.Error("Failed to save refresh token", zap.Error(err))
		http.Error(w, "Failed to save refresh token", http.StatusInternalServerError)
		return
	}
	// Устанавливаем куки
	setAuthCookies(w, accessToken, refreshToken)

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"user": user,
		"tokens": map[string]string{
			"access_token":  accessToken,
			"refresh_token": refreshToken,
		},
	})
}

// @Summary Refresh access token
// @Description Refreshes the access token using the refresh token from cookies
// @Tags auth
// @Accept json
// @Produce json
// @Success 200 "Token refreshed successfully"
// @Failure 401 {object} model.ErrorResponse
// @Failure 500 {object} model.ErrorResponse
// @Router /auth/refresh [post]
// Refresh endpoint
func (h *AuthHandler) Refresh(w http.ResponseWriter, r *http.Request) {
	refreshCookie, err := r.Cookie("refresh_token")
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
	stored, err := h.authConfig.UserService.GetRefreshToken(user.ID)
	if err != nil || stored == "" {
		h.logger.Error("Failed to get stored refresh token", zap.Error(err))
		http.Error(w, "Refresh token mismatch", http.StatusUnauthorized)
		return
	}

	if stored != refreshCookie.Value {
		h.logger.Error("Refresh token mismatch",
			zap.Int64("user_id", user.ID))
		http.Error(w, "Refresh token mismatch", http.StatusUnauthorized)
		return
	}
	// Генерируем новые токены
	accessToken, err := utils.GenerateAccessToken(jwtSecret, user.ID, user.Email)
	if err != nil {
		http.Error(w, "Failed to generate access token", http.StatusInternalServerError)
		return
	}
	newRefreshToken, err := utils.GenerateRefreshToken(h.refreshTokenSecret, user.ID, user.Email)
	if err != nil {
		http.Error(w, "Failed to generate refresh token", http.StatusInternalServerError)
		return
	}
	if err := h.authConfig.UserService.SetRefreshToken(user.ID, newRefreshToken); err != nil {
		http.Error(w, "Failed to save refresh token", http.StatusInternalServerError)
		return
	}
	setAuthCookies(w, accessToken, newRefreshToken)
	w.WriteHeader(http.StatusOK)
}

// @Summary Logout user
// @Description Logs out the user by clearing authentication cookies
// @Tags auth
// @Accept json
// @Produce json
// @Success 200 "Logged out successfully"
// @Router /auth/logout [post]
// Logout endpoint
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	// В development используем Secure: false, в production - true
	isSecure := !config.IsDevelopment()

	cookieAccess := &http.Cookie{
		Name:     "access_token",
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   isSecure,
		SameSite: http.SameSiteStrictMode,
		MaxAge:   -1,
	}
	cookieRefresh := &http.Cookie{
		Name:     "refresh_token",
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   isSecure,
		SameSite: http.SameSiteStrictMode,
		MaxAge:   -1,
	}
	http.SetCookie(w, cookieAccess)
	http.SetCookie(w, cookieRefresh)
	w.WriteHeader(http.StatusOK)
}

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
		if errors.Is(err, sql.ErrNoRows) {
			settings = nil // Нет настроек — это не ошибка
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
