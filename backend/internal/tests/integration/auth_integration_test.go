//go:build integration

package integration

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Jacke/downsum/internal/handler"
	"github.com/Jacke/downsum/internal/middleware"
	"github.com/Jacke/downsum/internal/model"
	"github.com/Jacke/downsum/internal/repository"
	"github.com/Jacke/downsum/internal/service"
	"github.com/Jacke/downsum/internal/utils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestIntegrationAuth_UserCreationFlow tests the complete user creation flow
func TestIntegrationAuth_UserCreationFlow(t *testing.T) {
	// Arrange
	testDB := SetupTestDB(t)
	logger := TestLogger(t)
	userRepo := repository.NewUserRepository(testDB.DB)
	userService := service.NewUserService(logger, userRepo)

	// Act - Create user through service
	user, err := userService.GetOrCreateUser(
		"newuser@example.com",
		"New User",
		"https://example.com/pic.jpg",
		"google-123",
	)

	// Assert
	require.NoError(t, err)
	require.NotNil(t, user)
	assert.NotZero(t, user.ID)
	assert.Equal(t, "newuser@example.com", user.Email)
	assert.Equal(t, "New User", user.Name)

	// Verify user exists in database
	userID := AssertUserExists(t, testDB.DB, "newuser@example.com")
	assert.Equal(t, user.ID, userID)
}

// TestIntegrationAuth_GetOrCreateUser_ExistingUser tests getting an existing user
func TestIntegrationAuth_GetOrCreateUser_ExistingUser(t *testing.T) {
	// Arrange
	testDB := SetupTestDB(t)
	logger := TestLogger(t)
	userRepo := repository.NewUserRepository(testDB.DB)
	userService := service.NewUserService(logger, userRepo)

	// Create initial user
	existingUserID := SeedTestUser(t, testDB.DB, "existing@example.com", "Existing User")

	// Act - Get or create with same email
	user, err := userService.GetOrCreateUser(
		"existing@example.com",
		"Updated Name",
		"https://example.com/newpic.jpg",
		"google-456",
	)

	// Assert - Should return existing user with updated info
	require.NoError(t, err)
	require.NotNil(t, user)
	assert.Equal(t, existingUserID, user.ID, "Should return same user ID")
	assert.Equal(t, "Updated Name", user.Name, "Name should be updated")
}

// TestIntegrationAuth_JWTTokenGeneration tests JWT token generation and validation
func TestIntegrationAuth_JWTTokenGeneration(t *testing.T) {
	// Arrange
	testDB := SetupTestDB(t)

	userID := SeedTestUser(t, testDB.DB, "jwt@example.com", "JWT User")
	jwtSecret := "test-jwt-secret-key-32-characters!!"

	// Act - Generate access token
	accessToken, err := utils.GenerateAccessToken(jwtSecret, userID, "jwt@example.com")
	require.NoError(t, err)
	require.NotEmpty(t, accessToken)

	// Assert - Validate token
	claims, err := utils.ValidateToken(accessToken, jwtSecret)
	require.NoError(t, err)
	require.NotNil(t, claims)
	assert.Equal(t, userID, claims.UserID)
	assert.Equal(t, "jwt@example.com", claims.Email)
}

// TestIntegrationAuth_RefreshTokenFlow tests refresh token storage and retrieval
func TestIntegrationAuth_RefreshTokenFlow(t *testing.T) {
	// Arrange
	testDB := SetupTestDB(t)
	logger := TestLogger(t)
	userRepo := repository.NewUserRepository(testDB.DB)
	userService := service.NewUserService(logger, userRepo)

	userID := SeedTestUser(t, testDB.DB, "refresh@example.com", "Refresh User")
	refreshSecret := "test-refresh-secret-32-characters!"

	// Act - Generate and store refresh token
	refreshToken, err := utils.GenerateRefreshToken(refreshSecret, userID, "refresh@example.com")
	require.NoError(t, err)

	err = userService.SetRefreshToken(userID, refreshToken)
	require.NoError(t, err)

	// Assert - Retrieve and validate refresh token
	storedToken, err := userService.GetRefreshToken(userID)
	require.NoError(t, err)
	assert.Equal(t, refreshToken, storedToken)

	// Validate token
	claims, err := utils.ValidateToken(storedToken, refreshSecret)
	require.NoError(t, err)
	assert.Equal(t, userID, claims.UserID)
}

// TestIntegrationAuth_RefreshTokenUpdate tests updating refresh tokens
func TestIntegrationAuth_RefreshTokenUpdate(t *testing.T) {
	// Arrange
	testDB := SetupTestDB(t)
	logger := TestLogger(t)
	userRepo := repository.NewUserRepository(testDB.DB)
	userService := service.NewUserService(logger, userRepo)

	userID := SeedTestUser(t, testDB.DB, "update@example.com", "Update User")
	refreshSecret := "test-refresh-secret-32-characters!"

	// Set initial token
	token1, _ := utils.GenerateRefreshToken(refreshSecret, userID, "update@example.com")
	err := userService.SetRefreshToken(userID, token1)
	require.NoError(t, err)

	// Act - Update refresh token
	time.Sleep(time.Second) // Ensure different timestamp
	token2, _ := utils.GenerateRefreshToken(refreshSecret, userID, "update@example.com")
	err = userService.SetRefreshToken(userID, token2)
	require.NoError(t, err)

	// Assert - Should have new token
	storedToken, err := userService.GetRefreshToken(userID)
	require.NoError(t, err)
	assert.Equal(t, token2, storedToken)
	assert.NotEqual(t, token1, storedToken)
}

// TestIntegrationAuth_LoginHandler tests the login handler
func TestIntegrationAuth_LoginHandler(t *testing.T) {
	// Arrange
	testDB := SetupTestDB(t)
	cfg := NewTestConfig(t)
	logger := TestLogger(t)

	userRepo := repository.NewUserRepository(testDB.DB)
	userService := service.NewUserService(logger, userRepo)
	userSettingsRepo := repository.NewUserSettingsRepository(testDB.DB)
	userSettingsService := service.NewUserSettingsService(logger, userSettingsRepo)
	authConfig := middleware.NewAuthConfig(
		cfg.Google.ClientID,
		cfg.Google.ClientSecret,
		cfg.Google.RedirectURL,
		logger,
		userService,
	)

	authHandler := handler.NewAuthHandler(authConfig, logger, userSettingsService, nil, cfg.Auth.SecretKey, cfg.Auth.RefreshSecret, nil)

	// Act
	req := httptest.NewRequest(http.MethodGet, "/auth/login", nil)
	w := httptest.NewRecorder()

	authHandler.Login(w, req)

	// Assert
	assert.Equal(t, http.StatusOK, w.Code)

	var response model.LoginResponse
	err := json.NewDecoder(w.Body).Decode(&response)
	require.NoError(t, err)
	assert.Contains(t, response.URL, "accounts.google.com")
	assert.Contains(t, response.URL, cfg.Google.ClientID)
}

// TestIntegrationAuth_RefreshEndpoint tests the refresh token endpoint
func TestIntegrationAuth_RefreshEndpoint(t *testing.T) {
	// Arrange
	testDB := SetupTestDB(t)
	cfg := NewTestConfig(t)
	logger := TestLogger(t)

	userRepo := repository.NewUserRepository(testDB.DB)
	userService := service.NewUserService(logger, userRepo)
	userSettingsRepo := repository.NewUserSettingsRepository(testDB.DB)
	userSettingsService := service.NewUserSettingsService(logger, userSettingsRepo)

	// Create test user
	userID := SeedTestUser(t, testDB.DB, "refresh-endpoint@example.com", "Refresh User")

	// Generate initial refresh token
	refreshToken, err := utils.GenerateRefreshToken(cfg.Auth.RefreshSecret, userID, "refresh-endpoint@example.com")
	require.NoError(t, err)
	err = userService.SetRefreshToken(userID, refreshToken)
	require.NoError(t, err)

	authConfig := middleware.NewAuthConfig(
		cfg.Google.ClientID,
		cfg.Google.ClientSecret,
		cfg.Google.RedirectURL,
		logger,
		userService,
	)

	authHandler := handler.NewAuthHandler(authConfig, logger, userSettingsService, nil, cfg.Auth.SecretKey, cfg.Auth.RefreshSecret, nil)

	// Act
	req := httptest.NewRequest(http.MethodPost, "/auth/refresh", nil)
	req.AddCookie(&http.Cookie{
		Name:  handler.CookieNameRefresh,
		Value: refreshToken,
	})
	w := httptest.NewRecorder()

	authHandler.Refresh(w, req)

	// Assert
	assert.Equal(t, http.StatusOK, w.Code)

	// Check that new cookies were set
	cookies := w.Result().Cookies()
	var accessCookie, refreshCookie *http.Cookie
	for _, cookie := range cookies {
		if cookie.Name == handler.CookieNameAccess {
			accessCookie = cookie
		}
		if cookie.Name == handler.CookieNameRefresh {
			refreshCookie = cookie
		}
	}

	require.NotNil(t, accessCookie, "Access token cookie should be set")
	require.NotNil(t, refreshCookie, "Refresh token cookie should be set")
	assert.NotEmpty(t, accessCookie.Value)
	assert.NotEmpty(t, refreshCookie.Value)
	assert.True(t, accessCookie.HttpOnly)
	assert.True(t, refreshCookie.HttpOnly)
}

// TestIntegrationAuth_RefreshEndpoint_InvalidToken tests refresh with invalid token
func TestIntegrationAuth_RefreshEndpoint_InvalidToken(t *testing.T) {
	// Arrange
	testDB := SetupTestDB(t)
	cfg := NewTestConfig(t)
	logger := TestLogger(t)

	userRepo := repository.NewUserRepository(testDB.DB)
	userService := service.NewUserService(logger, userRepo)
	userSettingsRepo := repository.NewUserSettingsRepository(testDB.DB)
	userSettingsService := service.NewUserSettingsService(logger, userSettingsRepo)

	authConfig := middleware.NewAuthConfig(
		cfg.Google.ClientID,
		cfg.Google.ClientSecret,
		cfg.Google.RedirectURL,
		logger,
		userService,
	)

	authHandler := handler.NewAuthHandler(authConfig, logger, userSettingsService, nil, cfg.Auth.SecretKey, cfg.Auth.RefreshSecret, nil)

	// Act
	req := httptest.NewRequest(http.MethodPost, "/auth/refresh", nil)
	req.AddCookie(&http.Cookie{
		Name:  handler.CookieNameRefresh,
		Value: "invalid-token",
	})
	w := httptest.NewRecorder()

	authHandler.Refresh(w, req)

	// Assert
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

// TestIntegrationAuth_LogoutEndpoint tests the logout endpoint
func TestIntegrationAuth_LogoutEndpoint(t *testing.T) {
	// Arrange
	testDB := SetupTestDB(t)
	cfg := NewTestConfig(t)
	logger := TestLogger(t)

	userRepo := repository.NewUserRepository(testDB.DB)
	userService := service.NewUserService(logger, userRepo)
	userSettingsRepo := repository.NewUserSettingsRepository(testDB.DB)
	userSettingsService := service.NewUserSettingsService(logger, userSettingsRepo)

	authConfig := middleware.NewAuthConfig(
		cfg.Google.ClientID,
		cfg.Google.ClientSecret,
		cfg.Google.RedirectURL,
		logger,
		userService,
	)

	authHandler := handler.NewAuthHandler(authConfig, logger, userSettingsService, nil, cfg.Auth.SecretKey, cfg.Auth.RefreshSecret, nil)

	// Act
	req := httptest.NewRequest(http.MethodPost, "/auth/logout", nil)
	w := httptest.NewRecorder()

	authHandler.Logout(w, req)

	// Assert
	assert.Equal(t, http.StatusOK, w.Code)

	// Check that cookies were cleared (MaxAge = -1)
	cookies := w.Result().Cookies()
	for _, cookie := range cookies {
		if cookie.Name == handler.CookieNameAccess || cookie.Name == handler.CookieNameRefresh {
			assert.Equal(t, -1, cookie.MaxAge, "Cookie should be cleared")
		}
	}
}

// TestIntegrationAuth_TokenExpiration tests token expiration handling
func TestIntegrationAuth_TokenExpiration(t *testing.T) {
	// Arrange
	// We can't easily create an expired token with the current utils,
	// so this test documents the expected behavior
	t.Skip("Token expiration requires custom token generation - skipped for now")

	// Act - Try to validate expired token
	// _, err := utils.ValidateToken(expiredToken, jwtSecret)

	// Assert
	// require.Error(t, err)
}

// TestIntegrationAuth_ConcurrentTokenGeneration tests concurrent token generation
func TestIntegrationAuth_ConcurrentTokenGeneration(t *testing.T) {
	// Arrange
	testDB := SetupTestDB(t)

	userID := SeedTestUser(t, testDB.DB, "concurrent@example.com", "Concurrent User")
	refreshSecret := "test-refresh-secret-32-characters!"

	// Act - Generate tokens concurrently
	const numGoroutines = 10
	done := make(chan string, numGoroutines)

	for i := 0; i < numGoroutines; i++ {
		go func() {
			token, err := utils.GenerateRefreshToken(refreshSecret, userID, "concurrent@example.com")
			require.NoError(t, err)
			done <- token
		}()
	}

	// Collect all tokens
	tokens := make([]string, 0, numGoroutines)
	for i := 0; i < numGoroutines; i++ {
		tokens = append(tokens, <-done)
	}

	// Assert - All tokens should be valid
	for _, token := range tokens {
		require.NotEmpty(t, token)

		// Validate each token
		claims, err := utils.ValidateToken(token, refreshSecret)
		require.NoError(t, err)
		assert.Equal(t, userID, claims.UserID)
	}
}
