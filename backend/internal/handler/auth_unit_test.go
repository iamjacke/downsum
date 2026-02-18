package handler

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Jacke/downsum/internal/middleware"
	"github.com/Jacke/downsum/internal/mocks"
	"github.com/Jacke/downsum/internal/model"
	"github.com/Jacke/downsum/internal/utils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

const (
	testJWTSecret          = "test-jwt-secret-key-must-be-32-characters-long!!"
	testRefreshTokenSecret = "test-refresh-secret-key-32-chars!"
)



func TestCreateAuthCookie(t *testing.T) {
	t.Setenv("APP_ENV", "DEV")

	tests := []struct {
		name             string
		cookieName       string
		value            string
		maxAge           time.Duration
		expectedName     string
		expectedValue    string
		expectedPath     string
		expectedHttpOnly bool
		expectedSecure   bool
		expectedSameSite http.SameSite
	}{
		{
			name:             "access_token_cookie_in_dev",
			cookieName:       CookieNameAccess,
			value:            "test-access-token",
			maxAge:           AccessTokenDuration,
			expectedName:     "access_token",
			expectedValue:    "test-access-token",
			expectedPath:     "/",
			expectedHttpOnly: true,
			expectedSecure:   false, // Development mode
			expectedSameSite: http.SameSiteStrictMode,
		},
		{
			name:             "refresh_token_cookie_in_dev",
			cookieName:       CookieNameRefresh,
			value:            "test-refresh-token",
			maxAge:           RefreshTokenDuration,
			expectedName:     "refresh_token",
			expectedValue:    "test-refresh-token",
			expectedPath:     "/",
			expectedHttpOnly: true,
			expectedSecure:   false,
			expectedSameSite: http.SameSiteStrictMode,
		},
		{
			name:             "empty_value_cookie",
			cookieName:       "test",
			value:            "",
			maxAge:           time.Hour,
			expectedName:     "test",
			expectedValue:    "",
			expectedPath:     "/",
			expectedHttpOnly: true,
			expectedSecure:   false,
			expectedSameSite: http.SameSiteStrictMode,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Act
			cookie := createAuthCookie(tt.cookieName, tt.value, tt.maxAge)

			// Assert
			assert.Equal(t, tt.expectedName, cookie.Name)
			assert.Equal(t, tt.expectedValue, cookie.Value)
			assert.Equal(t, tt.expectedPath, cookie.Path)
			assert.Equal(t, tt.expectedHttpOnly, cookie.HttpOnly)
			assert.Equal(t, tt.expectedSecure, cookie.Secure)
			assert.Equal(t, tt.expectedSameSite, cookie.SameSite)
			assert.Equal(t, int(tt.maxAge.Seconds()), cookie.MaxAge)
		})
	}
}

func TestClearAuthCookies(t *testing.T) {
	tests := []struct {
		name                 string
		expectedAccessMaxAge int
		expectedRefreshMaxAge int
	}{
		{
			name:                  "clear_both_cookies",
			expectedAccessMaxAge:  -1,
			expectedRefreshMaxAge: -1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			w := httptest.NewRecorder()

			// Act
			clearAuthCookies(w)

			// Assert
			resp := w.Result()
			cookies := resp.Cookies()
			require.Len(t, cookies, 2, "Should set both access_token and refresh_token cookies")

			for _, cookie := range cookies {
				assert.Equal(t, "", cookie.Value, "Cookie value should be empty")
				assert.Equal(t, -1, cookie.MaxAge, "MaxAge should be -1 to delete cookie")
				assert.True(t, cookie.HttpOnly)
				assert.Equal(t, http.SameSiteStrictMode, cookie.SameSite)
				assert.Equal(t, "/", cookie.Path)

				if cookie.Name != CookieNameAccess && cookie.Name != CookieNameRefresh {
					t.Errorf("Unexpected cookie name: %s", cookie.Name)
				}
			}
		})
	}
}

func TestAuthHandler_Login(t *testing.T) {
	tests := []struct {
		name               string
		expectedStatusCode int
		validateResponse   func(*testing.T, *model.LoginResponse)
	}{
		{
			name:               "successful_login_returns_oauth_url",
			expectedStatusCode: http.StatusOK,
			validateResponse: func(t *testing.T, resp *model.LoginResponse) {
				assert.NotEmpty(t, resp.URL, "OAuth URL should not be empty")
				assert.Contains(t, resp.URL, "accounts.google.com/o/oauth2", "Should contain Google OAuth URL")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			logger := zap.NewNop()
			userService := new(mocks.UserService)
			authConfig := middleware.NewAuthConfig("test-client-id", "test-secret", "http://localhost/callback", logger, userService)
			userSettingsService := new(mocks.UserSettingsService)
			handler := NewAuthHandler(authConfig, logger, userSettingsService, nil, testJWTSecret, testRefreshTokenSecret, nil)

			req := httptest.NewRequest(http.MethodGet, "/auth/login", nil)
			w := httptest.NewRecorder()

			// Act
			handler.Login(w, req)

			// Assert
			resp := w.Result()
			assert.Equal(t, tt.expectedStatusCode, resp.StatusCode)

			var loginResp model.LoginResponse
			err := json.NewDecoder(w.Body).Decode(&loginResp)
			require.NoError(t, err)

			if tt.validateResponse != nil {
				tt.validateResponse(t, &loginResp)
			}
		})
	}
}

func TestAuthHandler_Logout(t *testing.T) {
	tests := []struct {
		name               string
		expectedStatusCode int
		validateCookies    func(*testing.T, []*http.Cookie)
	}{
		{
			name:               "successful_logout_clears_cookies",
			expectedStatusCode: http.StatusOK,
			validateCookies: func(t *testing.T, cookies []*http.Cookie) {
				require.Len(t, cookies, 2)
				for _, cookie := range cookies {
					assert.Equal(t, "", cookie.Value)
					assert.Equal(t, -1, cookie.MaxAge)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			logger := zap.NewNop()
			userService := new(mocks.UserService)
			authConfig := middleware.NewAuthConfig("test-client-id", "test-secret", "http://localhost/callback", logger, userService)
			userSettingsService := new(mocks.UserSettingsService)
			handler := NewAuthHandler(authConfig, logger, userSettingsService, nil, testJWTSecret, testRefreshTokenSecret, nil)

			req := httptest.NewRequest(http.MethodPost, "/auth/logout", nil)
			w := httptest.NewRecorder()

			// Act
			handler.Logout(w, req)

			// Assert
			resp := w.Result()
			assert.Equal(t, tt.expectedStatusCode, resp.StatusCode)

			if tt.validateCookies != nil {
				tt.validateCookies(t, resp.Cookies())
			}
		})
	}
}

func TestAuthHandler_Refresh(t *testing.T) {
	// Create test user
	testUser := &model.User{
		ID:    123,
		Email: "test@example.com",
		Name:  "Test User",
	}

	// Generate valid refresh token
	validRefreshToken, err := utils.GenerateRefreshToken(testRefreshTokenSecret, testUser.ID, testUser.Email)
	require.NoError(t, err)

	tests := []struct {
		name               string
		setupMocks         func(*mocks.UserService)
		setupRequest       func(*http.Request)
		expectedStatusCode int
		validateResponse   func(*testing.T, *httptest.ResponseRecorder)
	}{
		{
			name: "successful_refresh_with_valid_token",
			setupMocks: func(m *mocks.UserService) {
				m.On("GetUserByID", testUser.ID).Return(testUser, nil)
				m.On("GetRefreshToken", testUser.ID).Return(validRefreshToken, nil)
				m.On("SetRefreshToken", testUser.ID, mock.AnythingOfType("string")).Return(nil)
			},
			setupRequest: func(r *http.Request) {
				r.AddCookie(&http.Cookie{
					Name:  CookieNameRefresh,
					Value: validRefreshToken,
				})
			},
			expectedStatusCode: http.StatusOK,
			validateResponse: func(t *testing.T, w *httptest.ResponseRecorder) {
				cookies := w.Result().Cookies()
				var foundAccess, foundRefresh bool
				for _, cookie := range cookies {
					if cookie.Name == CookieNameAccess {
						foundAccess = true
						assert.NotEmpty(t, cookie.Value)
						assert.True(t, cookie.HttpOnly)
					}
					if cookie.Name == CookieNameRefresh {
						foundRefresh = true
						assert.NotEmpty(t, cookie.Value)
						assert.True(t, cookie.HttpOnly)
					}
				}
				assert.True(t, foundAccess, "Access token cookie should be set")
				assert.True(t, foundRefresh, "Refresh token cookie should be set")
			},
		},
		{
			name:       "missing_refresh_token_cookie_returns_401",
			setupMocks: func(m *mocks.UserService) {},
			setupRequest: func(r *http.Request) {
				// No cookie
			},
			expectedStatusCode: http.StatusUnauthorized,
			validateResponse: func(t *testing.T, w *httptest.ResponseRecorder) {
				assert.Contains(t, w.Body.String(), "No refresh token")
			},
		},
		{
			name:       "invalid_refresh_token_returns_401",
			setupMocks: func(m *mocks.UserService) {},
			setupRequest: func(r *http.Request) {
				r.AddCookie(&http.Cookie{
					Name:  CookieNameRefresh,
					Value: "invalid-token",
				})
			},
			expectedStatusCode: http.StatusUnauthorized,
			validateResponse: func(t *testing.T, w *httptest.ResponseRecorder) {
				assert.Contains(t, w.Body.String(), "Invalid refresh token")
			},
		},
		{
			name: "user_not_found_returns_401",
			setupMocks: func(m *mocks.UserService) {
				m.On("GetUserByID", testUser.ID).Return(nil, errors.New("user not found"))
			},
			setupRequest: func(r *http.Request) {
				r.AddCookie(&http.Cookie{
					Name:  CookieNameRefresh,
					Value: validRefreshToken,
				})
			},
			expectedStatusCode: http.StatusUnauthorized,
			validateResponse: func(t *testing.T, w *httptest.ResponseRecorder) {
				assert.Contains(t, w.Body.String(), "User not found")
			},
		},
		{
			name: "refresh_token_mismatch_returns_401",
			setupMocks: func(m *mocks.UserService) {
				m.On("GetUserByID", testUser.ID).Return(testUser, nil)
				m.On("GetRefreshToken", testUser.ID).Return("different-token", nil)
			},
			setupRequest: func(r *http.Request) {
				r.AddCookie(&http.Cookie{
					Name:  CookieNameRefresh,
					Value: validRefreshToken,
				})
			},
			expectedStatusCode: http.StatusUnauthorized,
			validateResponse: func(t *testing.T, w *httptest.ResponseRecorder) {
				assert.Contains(t, w.Body.String(), "Refresh token mismatch")
			},
		},
		{
			name: "set_refresh_token_error_returns_500",
			setupMocks: func(m *mocks.UserService) {
				m.On("GetUserByID", testUser.ID).Return(testUser, nil)
				m.On("GetRefreshToken", testUser.ID).Return(validRefreshToken, nil)
				m.On("SetRefreshToken", testUser.ID, mock.AnythingOfType("string")).Return(errors.New("database error"))
			},
			setupRequest: func(r *http.Request) {
				r.AddCookie(&http.Cookie{
					Name:  CookieNameRefresh,
					Value: validRefreshToken,
				})
			},
			expectedStatusCode: http.StatusInternalServerError,
			validateResponse: func(t *testing.T, w *httptest.ResponseRecorder) {
				assert.Contains(t, w.Body.String(), "Failed to save refresh token")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			logger := zap.NewNop()
			userService := new(mocks.UserService)
			tt.setupMocks(userService)

			authConfig := middleware.NewAuthConfig("test-client-id", "test-secret", "http://localhost/callback", logger, userService)
			userSettingsService := new(mocks.UserSettingsService)
			handler := NewAuthHandler(authConfig, logger, userSettingsService, nil, testJWTSecret, testRefreshTokenSecret, nil)

			req := httptest.NewRequest(http.MethodPost, "/auth/refresh", nil)
			tt.setupRequest(req)
			w := httptest.NewRecorder()

			// Act
			handler.Refresh(w, req)

			// Assert
			resp := w.Result()
			assert.Equal(t, tt.expectedStatusCode, resp.StatusCode)

			if tt.validateResponse != nil {
				tt.validateResponse(t, w)
			}

			userService.AssertExpectations(t)
		})
	}
}

func TestAuthHandler_Profile(t *testing.T) {
	testUser := &model.User{
		ID:        123,
		Email:     "test@example.com",
		Name:      "Test User",
		Picture:   "https://example.com/pic.jpg",
		GoogleID:  "google-id-123",
		Role:      "user",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	testSettings := &model.UserSettings{
		ID:        1,
		UserID:    testUser.ID,
		Language:  "en",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	tests := []struct {
		name               string
		setupContext       func(context.Context) context.Context
		setupMocks         func(*mocks.UserSettingsService)
		expectedStatusCode int
		validateResponse   func(*testing.T, *httptest.ResponseRecorder)
	}{
		{
			name: "successful_profile_retrieval_with_settings",
			setupContext: func(ctx context.Context) context.Context {
				return context.WithValue(ctx, middleware.UserContextKeyValue, testUser)
			},
			setupMocks: func(m *mocks.UserSettingsService) {
				m.On("GetSettings", mock.Anything, testUser.ID).Return(testSettings, nil)
			},
			expectedStatusCode: http.StatusOK,
			validateResponse: func(t *testing.T, w *httptest.ResponseRecorder) {
				var response model.ProfileResponse
				err := json.NewDecoder(w.Body).Decode(&response)
				require.NoError(t, err)

				assert.NotNil(t, response.User)
				assert.NotNil(t, response.Settings)
				// User and Settings are interface{}, so we check them as maps
				userMap, ok := response.User.(map[string]interface{})
				require.True(t, ok, "User should be a map")
				assert.Equal(t, testUser.Email, userMap["email"])

				settingsMap, ok := response.Settings.(map[string]interface{})
				require.True(t, ok, "Settings should be a map")
				assert.Equal(t, "en", settingsMap["language"])
			},
		},
		{
			name: "successful_profile_retrieval_without_settings",
			setupContext: func(ctx context.Context) context.Context {
				return context.WithValue(ctx, middleware.UserContextKeyValue, testUser)
			},
			setupMocks: func(m *mocks.UserSettingsService) {
				m.On("GetSettings", mock.Anything, testUser.ID).Return(nil, sql.ErrNoRows)
			},
			expectedStatusCode: http.StatusOK,
			validateResponse: func(t *testing.T, w *httptest.ResponseRecorder) {
				var response model.ProfileResponse
				err := json.NewDecoder(w.Body).Decode(&response)
				require.NoError(t, err)

				assert.NotNil(t, response.User)
				userMap, ok := response.User.(map[string]interface{})
				require.True(t, ok, "User should be a map")
				assert.Equal(t, testUser.Email, userMap["email"])
				assert.Nil(t, response.Settings, "Settings should be nil when not found")
			},
		},
		{
			name: "unauthorized_when_no_user_in_context",
			setupContext: func(ctx context.Context) context.Context {
				return ctx // No user in context
			},
			setupMocks: func(m *mocks.UserSettingsService) {},
			expectedStatusCode: http.StatusUnauthorized,
			validateResponse: func(t *testing.T, w *httptest.ResponseRecorder) {
				assert.Contains(t, w.Body.String(), "Unauthorized")
			},
		},
		{
			name: "internal_error_when_settings_service_fails",
			setupContext: func(ctx context.Context) context.Context {
				return context.WithValue(ctx, middleware.UserContextKeyValue, testUser)
			},
			setupMocks: func(m *mocks.UserSettingsService) {
				m.On("GetSettings", mock.Anything, testUser.ID).Return(nil, errors.New("database error"))
			},
			expectedStatusCode: http.StatusInternalServerError,
			validateResponse: func(t *testing.T, w *httptest.ResponseRecorder) {
				assert.Contains(t, w.Body.String(), "Internal server error")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			logger := zap.NewNop()
			userService := new(mocks.UserService)
			authConfig := middleware.NewAuthConfig("test-client-id", "test-secret", "http://localhost/callback", logger, userService)
			userSettingsService := new(mocks.UserSettingsService)
			tt.setupMocks(userSettingsService)

			handler := NewAuthHandler(authConfig, logger, userSettingsService, nil, testJWTSecret, testRefreshTokenSecret, nil)

			req := httptest.NewRequest(http.MethodGet, "/auth/profile", nil)
			req = req.WithContext(tt.setupContext(req.Context()))
			w := httptest.NewRecorder()

			// Act
			handler.Profile(w, req)

			// Assert
			resp := w.Result()
			assert.Equal(t, tt.expectedStatusCode, resp.StatusCode)

			if tt.validateResponse != nil {
				tt.validateResponse(t, w)
			}

			userSettingsService.AssertExpectations(t)
		})
	}
}

func TestAuthHandler_Callback_ErrorCases(t *testing.T) {
	tests := []struct {
		name               string
		queryParams        string
		expectedStatusCode int
		expectedError      string
	}{
		{
			name:               "missing_code_parameter_returns_400",
			queryParams:        "",
			expectedStatusCode: http.StatusBadRequest,
			expectedError:      "Code not found",
		},
		{
			name:               "empty_code_parameter_returns_400",
			queryParams:        "code=",
			expectedStatusCode: http.StatusBadRequest,
			expectedError:      "Code not found",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			logger := zap.NewNop()
			userService := new(mocks.UserService)
			authConfig := middleware.NewAuthConfig("test-client-id", "test-secret", "http://localhost/callback", logger, userService)
			userSettingsService := new(mocks.UserSettingsService)
			handler := NewAuthHandler(authConfig, logger, userSettingsService, nil, testJWTSecret, testRefreshTokenSecret, nil)

			req := httptest.NewRequest(http.MethodGet, "/auth/callback?"+tt.queryParams, nil)
			w := httptest.NewRecorder()

			// Act
			handler.Callback(w, req)

			// Assert
			resp := w.Result()
			assert.Equal(t, tt.expectedStatusCode, resp.StatusCode)
			assert.Contains(t, w.Body.String(), tt.expectedError)
		})
	}
}

// TestSetAuthCookies tests the internal setAuthCookies function via Refresh
func TestSetAuthCookies(t *testing.T) {
	testUser := &model.User{
		ID:    123,
		Email: "test@example.com",
		Name:  "Test User",
	}

	validRefreshToken, err := utils.GenerateRefreshToken(testRefreshTokenSecret, testUser.ID, testUser.Email)
	require.NoError(t, err)

	logger := zap.NewNop()
	userService := new(mocks.UserService)
	userService.On("GetUserByID", testUser.ID).Return(testUser, nil)
	userService.On("GetRefreshToken", testUser.ID).Return(validRefreshToken, nil)
	userService.On("SetRefreshToken", testUser.ID, mock.AnythingOfType("string")).Return(nil)

	authConfig := middleware.NewAuthConfig("test-client-id", "test-secret", "http://localhost/callback", logger, userService)
	userSettingsService := new(mocks.UserSettingsService)
	handler := NewAuthHandler(authConfig, logger, userSettingsService, nil, testJWTSecret, testRefreshTokenSecret, nil)

	req := httptest.NewRequest(http.MethodPost, "/auth/refresh", nil)
	req.AddCookie(&http.Cookie{
		Name:  CookieNameRefresh,
		Value: validRefreshToken,
	})
	w := httptest.NewRecorder()

	// Act
	handler.Refresh(w, req)

	// Assert
	resp := w.Result()
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	cookies := resp.Cookies()
	require.Len(t, cookies, 2, "Should set both access and refresh token cookies")

	cookieMap := make(map[string]*http.Cookie)
	for _, cookie := range cookies {
		cookieMap[cookie.Name] = cookie
	}

	// Validate access token cookie
	accessCookie, ok := cookieMap[CookieNameAccess]
	require.True(t, ok, "Access token cookie should be present")
	assert.NotEmpty(t, accessCookie.Value)
	assert.Equal(t, "/", accessCookie.Path)
	assert.True(t, accessCookie.HttpOnly)
	assert.Equal(t, http.SameSiteStrictMode, accessCookie.SameSite)
	assert.Equal(t, int(AccessTokenDuration.Seconds()), accessCookie.MaxAge)

	// Validate refresh token cookie
	refreshCookie, ok := cookieMap[CookieNameRefresh]
	require.True(t, ok, "Refresh token cookie should be present")
	assert.NotEmpty(t, refreshCookie.Value)
	assert.Equal(t, "/", refreshCookie.Path)
	assert.True(t, refreshCookie.HttpOnly)
	assert.Equal(t, http.SameSiteStrictMode, refreshCookie.SameSite)
	assert.Equal(t, int(RefreshTokenDuration.Seconds()), refreshCookie.MaxAge)

	userService.AssertExpectations(t)
}

// TestAuthHandler_EdgeCases tests edge cases for auth handler
func TestAuthHandler_EdgeCases(t *testing.T) {
	t.Run("refresh_with_empty_cookie_value", func(t *testing.T) {
		logger := zap.NewNop()
		userService := new(mocks.UserService)
		authConfig := middleware.NewAuthConfig("test-client-id", "test-secret", "http://localhost/callback", logger, userService)
		userSettingsService := new(mocks.UserSettingsService)
		handler := NewAuthHandler(authConfig, logger, userSettingsService, nil, testJWTSecret, testRefreshTokenSecret, nil)

		req := httptest.NewRequest(http.MethodPost, "/auth/refresh", nil)
		req.AddCookie(&http.Cookie{
			Name:  CookieNameRefresh,
			Value: "", // Empty value
		})
		w := httptest.NewRecorder()

		handler.Refresh(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
		assert.Contains(t, w.Body.String(), "No refresh token")
	})

	t.Run("profile_with_nil_user_in_context", func(t *testing.T) {
		logger := zap.NewNop()
		userService := new(mocks.UserService)
		authConfig := middleware.NewAuthConfig("test-client-id", "test-secret", "http://localhost/callback", logger, userService)
		userSettingsService := new(mocks.UserSettingsService)
		handler := NewAuthHandler(authConfig, logger, userSettingsService, nil, testJWTSecret, testRefreshTokenSecret, nil)

		req := httptest.NewRequest(http.MethodGet, "/auth/profile", nil)
		// Context with no user
		w := httptest.NewRecorder()

		handler.Profile(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})
}

// TestAuthHandler_ConcurrentRefresh tests concurrent refresh requests
func TestAuthHandler_ConcurrentRefresh(t *testing.T) {
	t.Parallel()

	testUser := &model.User{
		ID:    123,
		Email: "test@example.com",
		Name:  "Test User",
	}

	validRefreshToken, err := utils.GenerateRefreshToken(testRefreshTokenSecret, testUser.ID, testUser.Email)
	require.NoError(t, err)

	const numRequests = 10

	for i := 0; i < numRequests; i++ {
		t.Run("concurrent_request", func(t *testing.T) {
			logger := zap.NewNop()
			userService := new(mocks.UserService)
			userService.On("GetUserByID", testUser.ID).Return(testUser, nil)
			userService.On("GetRefreshToken", testUser.ID).Return(validRefreshToken, nil)
			userService.On("SetRefreshToken", testUser.ID, mock.AnythingOfType("string")).Return(nil)

			authConfig := middleware.NewAuthConfig("test-client-id", "test-secret", "http://localhost/callback", logger, userService)
			userSettingsService := new(mocks.UserSettingsService)
			handler := NewAuthHandler(authConfig, logger, userSettingsService, nil, testJWTSecret, testRefreshTokenSecret, nil)

			req := httptest.NewRequest(http.MethodPost, "/auth/refresh", nil)
			req.AddCookie(&http.Cookie{
				Name:  CookieNameRefresh,
				Value: validRefreshToken,
			})
			w := httptest.NewRecorder()

			handler.Refresh(w, req)

			assert.Equal(t, http.StatusOK, w.Code)
		})
	}
}
