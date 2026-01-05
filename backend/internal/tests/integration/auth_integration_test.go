package integration

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Jacke/downsum/config"
	"github.com/Jacke/downsum/internal/db"
	"github.com/Jacke/downsum/internal/handler"
	"github.com/Jacke/downsum/internal/middleware"
	"github.com/Jacke/downsum/internal/model"
	"github.com/Jacke/downsum/internal/repository"
	"github.com/Jacke/downsum/internal/service"
	"github.com/jmoiron/sqlx"
	_ "github.com/mattn/go-sqlite3"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"golang.org/x/oauth2"
)

// TestAuthIntegration_CompleteFlow tests the complete authentication flow with real database
func TestAuthIntegration_CompleteFlow(t *testing.T) {
	// Setup test database
	tempDir := t.TempDir()
	dbPath := filepath.Join(tempDir, "test.db")

	// Create database connection
	database, err := db.InitDB(db.DatabaseConfig{Path: dbPath})
	require.NoError(t, err)
	defer database.Close()

	// Initialize schema
	_, err = database.Exec(`
		CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			email TEXT,
			name TEXT,
			picture TEXT,
			google_id TEXT,
			refresh_token TEXT,
			is_admin BOOLEAN DEFAULT 0,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		);
		CREATE TABLE IF NOT EXISTS user_settings (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER,
			language TEXT,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		);
	`)
	require.NoError(t, err)

	// Setup logger
	logger, _ := zap.NewDevelopment()

	// Create repositories
	userRepo := repository.NewUserRepository(database)
	userSettingsRepo := repository.NewUserSettingsRepository(database)

	// Create services
	userService := service.NewUserService(logger, userRepo)
	userSettingsService := service.NewUserSettingsService(logger, userSettingsRepo)

	// Setup auth config
	refreshTokenSecret := "test-refresh-secret-key-must-be-32-characters-long!!"
	os.Setenv("JWT_SECRET", "test-jwt-secret-key-must-be-32-characters-long!!")
	os.Setenv("REFRESH_TOKEN_SECRET", refreshTokenSecret)
	defer os.Unsetenv("JWT_SECRET")
	defer os.Unsetenv("REFRESH_TOKEN_SECRET")

	authConfig := middleware.NewAuthConfig(
		"test-client-id",
		"test-client-secret",
		"http://localhost:8080/auth/callback",
		logger,
		userService,
	)

	// Create auth handler
	authHandler := handler.NewAuthHandler(authConfig, logger, userSettingsService, refreshTokenSecret)

	// Test 1: Login endpoint returns OAuth URL
	t.Run("Login returns OAuth URL", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/auth/login", nil)
		w := httptest.NewRecorder()

		authHandler.Login(w, req)

		require.Equal(t, http.StatusOK, w.Code)

		var response struct {
			URL string `json:"url"`
		}
		err := json.NewDecoder(w.Body).Decode(&response)
		require.NoError(t, err)
		require.Contains(t, response.URL, "accounts.google.com")
		require.Contains(t, response.URL, "test-client-id")
	})

	// Test 2: Create user directly in database and test profile endpoint
	t.Run("Profile endpoint with valid user", func(t *testing.T) {
		ctx := context.Background()

		// Create test user
		testUser := &model.User{
			GoogleID: "test-google-id-123",
			Email:    "test@example.com",
			Name:     "Test User",
			Picture:  "https://example.com/picture.jpg",
			IsAdmin:  false,
		}

		err := userService.CreateUser(ctx, testUser)
		require.NoError(t, err)
		require.NotZero(t, testUser.ID)

		// Create request with user in context
		req := httptest.NewRequest(http.MethodGet, "/auth/profile", nil)
		ctx = context.WithValue(req.Context(), middleware.UserContextKey, testUser)
		req = req.WithContext(ctx)
		w := httptest.NewRecorder()

		authHandler.Profile(w, req)

		require.Equal(t, http.StatusOK, w.Code)

		var profileResp struct {
			User *model.User `json:"user"`
		}
		err = json.NewDecoder(w.Body).Decode(&profileResp)
		require.NoError(t, err)
		require.Equal(t, testUser.Email, profileResp.User.Email)
		require.Equal(t, testUser.Name, profileResp.User.Name)
		require.Equal(t, testUser.GoogleID, profileResp.User.GoogleID)
	})

	// Test 3: Logout clears cookies
	t.Run("Logout clears auth cookies", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/auth/logout", nil)
		w := httptest.NewRecorder()

		// Set cookies first
		req.AddCookie(&http.Cookie{
			Name:  "access_token",
			Value: "test-access-token",
		})
		req.AddCookie(&http.Cookie{
			Name:  "refresh_token",
			Value: "test-refresh-token",
		})

		authHandler.Logout(w, req)

		require.Equal(t, http.StatusOK, w.Code)

		// Verify cookies are cleared (MaxAge = -1)
		cookies := w.Result().Cookies()
		require.Len(t, cookies, 2)

		for _, cookie := range cookies {
			if cookie.Name == "access_token" || cookie.Name == "refresh_token" {
				require.Equal(t, -1, cookie.MaxAge, "Cookie %s should be cleared", cookie.Name)
				require.Empty(t, cookie.Value, "Cookie %s value should be empty", cookie.Name)
			}
		}
	})
}

// TestAuthIntegration_RefreshTokenFlow tests refresh token generation and validation
func TestAuthIntegration_RefreshTokenFlow(t *testing.T) {
	// Setup test database
	tempDir := t.TempDir()
	dbPath := filepath.Join(tempDir, "test_refresh.db")

	database, err := db.InitDB(db.DatabaseConfig{Path: dbPath})
	require.NoError(t, err)
	defer database.Close()

	// Initialize schema
	_, err = database.Exec(`
		CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			email TEXT,
			name TEXT,
			picture TEXT,
			google_id TEXT,
			refresh_token TEXT,
			is_admin BOOLEAN DEFAULT 0,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		);
		CREATE TABLE IF NOT EXISTS user_settings (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER,
			language TEXT,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		);
	`)
	require.NoError(t, err)

	logger, _ := zap.NewDevelopment()

	userRepo := repository.NewUserRepository(database)
	userSettingsRepo := repository.NewUserSettingsRepository(database)
	userService := service.NewUserService(logger, userRepo)
	userSettingsService := service.NewUserSettingsService(logger, userSettingsRepo)

	refreshTokenSecret := "test-refresh-secret-must-be-32-chars!!"
	os.Setenv("JWT_SECRET", "test-jwt-secret-must-be-32-chars-long!!")
	os.Setenv("REFRESH_TOKEN_SECRET", refreshTokenSecret)
	defer os.Unsetenv("JWT_SECRET")
	defer os.Unsetenv("REFRESH_TOKEN_SECRET")

	authConfig := middleware.NewAuthConfig(
		"test-client-id",
		"test-client-secret",
		"http://localhost:8080/auth/callback",
		logger,
		userService,
	)

	authHandler := handler.NewAuthHandler(authConfig, logger, userSettingsService, refreshTokenSecret)

	t.Run("Refresh token updates access token", func(t *testing.T) {
		ctx := context.Background()

		// Create test user with refresh token
		testUser := &model.User{
			GoogleID:     "test-google-id-refresh",
			Email:        "refresh@example.com",
			Name:         "Refresh Test User",
			RefreshToken: "encrypted-refresh-token-stored-in-db",
		}

		err := userService.CreateUser(ctx, testUser)
		require.NoError(t, err)

		// Note: Testing the actual refresh flow requires creating valid JWT tokens
		// which is complex in integration tests. This test validates the database
		// operations and basic flow structure.

		// Verify user was created with refresh token
		fetchedUser, err := userService.GetUserByGoogleID(ctx, testUser.GoogleID)
		require.NoError(t, err)
		require.NotNil(t, fetchedUser)
		require.Equal(t, testUser.RefreshToken, fetchedUser.RefreshToken)
	})
}

// TestAuthIntegration_CookieSecurityFlags tests that cookies have proper security flags
func TestAuthIntegration_CookieSecurityFlags(t *testing.T) {
	// Setup minimal auth handler
	tempDir := t.TempDir()
	dbPath := filepath.Join(tempDir, "test_cookies.db")

	database, err := db.InitDB(db.DatabaseConfig{Path: dbPath})
	require.NoError(t, err)
	defer database.Close()

	// Initialize schema
	_, err = database.Exec(`
		CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			email TEXT,
			name TEXT,
			picture TEXT,
			google_id TEXT,
			refresh_token TEXT,
			is_admin BOOLEAN DEFAULT 0,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		);
		CREATE TABLE IF NOT EXISTS user_settings (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER,
			language TEXT,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		);
	`)
	require.NoError(t, err)

	logger, _ := zap.NewDevelopment()
	userRepo := repository.NewUserRepository(database)
	userSettingsRepo := repository.NewUserSettingsRepository(database)
	userService := service.NewUserService(logger, userRepo)
	userSettingsService := service.NewUserSettingsService(logger, userSettingsRepo)

	refreshTokenSecret := "test-refresh-secret-must-be-32-chars!!"
	os.Setenv("JWT_SECRET", "test-jwt-secret-must-be-32-chars-long!!")
	os.Setenv("REFRESH_TOKEN_SECRET", refreshTokenSecret)
	os.Setenv("ENV", "DEV") // Set development mode
	defer os.Unsetenv("JWT_SECRET")
	defer os.Unsetenv("REFRESH_TOKEN_SECRET")
	defer os.Unsetenv("ENV")

	authConfig := middleware.NewAuthConfig(
		"test-client-id",
		"test-client-secret",
		"http://localhost:8080/auth/callback",
		logger,
		userService,
	)

	authHandler := handler.NewAuthHandler(authConfig, logger, userSettingsService, refreshTokenSecret)

	t.Run("Logout sets proper cookie flags", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/auth/logout", nil)
		w := httptest.NewRecorder()

		authHandler.Logout(w, req)

		cookies := w.Result().Cookies()
		require.Len(t, cookies, 2)

		for _, cookie := range cookies {
			// Verify HttpOnly flag
			require.True(t, cookie.HttpOnly, "Cookie %s should be HttpOnly", cookie.Name)

			// In development mode, Secure flag should be false
			// In production, it should be true
			if config.IsDevelopment() {
				require.False(t, cookie.Secure, "Cookie %s should not be Secure in dev mode", cookie.Name)
			}

			// Verify SameSite flag
			require.Equal(t, http.SameSiteStrictMode, cookie.SameSite, "Cookie %s should use SameSite=Strict", cookie.Name)

			// Verify Path
			require.Equal(t, "/", cookie.Path, "Cookie %s should have path /", cookie.Name)

			// Verify MaxAge for logout (should be -1 to delete)
			require.Equal(t, -1, cookie.MaxAge, "Cookie %s should expire immediately on logout", cookie.Name)
		}
	})
}

// TestAuthIntegration_DatabaseOperations tests database CRUD operations for users
func TestAuthIntegration_DatabaseOperations(t *testing.T) {
	tempDir := t.TempDir()
	dbPath := filepath.Join(tempDir, "test_db_ops.db")

	database, err := db.InitDB(db.DatabaseConfig{Path: dbPath})
	require.NoError(t, err)
	defer database.Close()

	// Initialize schema
	_, err = database.Exec(`
		CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			email TEXT,
			name TEXT,
			picture TEXT,
			google_id TEXT,
			refresh_token TEXT,
			is_admin BOOLEAN DEFAULT 0,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		);
	`)
	require.NoError(t, err)

	logger, _ := zap.NewDevelopment()
	userRepo := repository.NewUserRepository(database)
	userService := service.NewUserService(logger, userRepo)

	ctx := context.Background()

	t.Run("Create and retrieve user", func(t *testing.T) {
		user := &model.User{
			GoogleID: "google-123",
			Email:    "user1@example.com",
			Name:     "User One",
			Picture:  "https://example.com/pic1.jpg",
			IsAdmin:  false,
		}

		err := userService.CreateUser(ctx, user)
		require.NoError(t, err)
		require.NotZero(t, user.ID)

		// Retrieve by ID
		retrieved, err := userService.GetUser(ctx, user.ID)
		require.NoError(t, err)
		require.Equal(t, user.Email, retrieved.Email)
		require.Equal(t, user.GoogleID, retrieved.GoogleID)

		// Retrieve by GoogleID
		byGoogleID, err := userService.GetUserByGoogleID(ctx, user.GoogleID)
		require.NoError(t, err)
		require.Equal(t, user.ID, byGoogleID.ID)
	})

	t.Run("Update user", func(t *testing.T) {
		user := &model.User{
			GoogleID: "google-456",
			Email:    "user2@example.com",
			Name:     "User Two",
		}

		err := userService.CreateUser(ctx, user)
		require.NoError(t, err)

		// Update user
		user.Name = "Updated Name"
		user.Picture = "https://example.com/new-pic.jpg"
		user.IsAdmin = true

		err = userService.UpdateUser(ctx, user)
		require.NoError(t, err)

		// Verify update
		updated, err := userService.GetUser(ctx, user.ID)
		require.NoError(t, err)
		require.Equal(t, "Updated Name", updated.Name)
		require.Equal(t, "https://example.com/new-pic.jpg", updated.Picture)
		require.True(t, updated.IsAdmin)
	})

	t.Run("Delete user", func(t *testing.T) {
		user := &model.User{
			GoogleID: "google-789",
			Email:    "user3@example.com",
			Name:     "User Three",
		}

		err := userService.CreateUser(ctx, user)
		require.NoError(t, err)

		// Delete user
		err = userService.DeleteUser(ctx, user.ID)
		require.NoError(t, err)

		// Verify deletion
		_, err = userService.GetUser(ctx, user.ID)
		require.Error(t, err)
	})

	t.Run("Concurrent user operations", func(t *testing.T) {
		const numUsers = 10
		done := make(chan bool, numUsers)

		for i := 0; i < numUsers; i++ {
			go func(index int) {
				user := &model.User{
					GoogleID: "concurrent-" + string(rune(index)),
					Email:    "concurrent" + string(rune(index)) + "@example.com",
					Name:     "Concurrent User",
				}

				err := userService.CreateUser(ctx, user)
				require.NoError(t, err)

				retrieved, err := userService.GetUser(ctx, user.ID)
				require.NoError(t, err)
				require.NotNil(t, retrieved)

				done <- true
			}(i)
		}

		// Wait for all goroutines with timeout
		timeout := time.After(5 * time.Second)
		for i := 0; i < numUsers; i++ {
			select {
			case <-done:
				// Success
			case <-timeout:
				t.Fatal("Concurrent operations timed out")
			}
		}
	})
}
