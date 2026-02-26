//go:build integration
// +build integration

package handler

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/Jacke/downsum/internal/middleware"
	"github.com/Jacke/downsum/internal/model"
	"github.com/Jacke/downsum/internal/repository"
	"github.com/Jacke/downsum/internal/service"
	"github.com/Jacke/downsum/internal/utils"
	"github.com/go-chi/chi/v5"
	"github.com/jmoiron/sqlx"
	_ "github.com/mattn/go-sqlite3"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
)

// Helper struct for intercepting response body

type responseWriterInterceptor struct {
	http.ResponseWriter
	body []byte
}

func (rw *responseWriterInterceptor) Write(b []byte) (int, error) {
	rw.body = append(rw.body, b...)
	return rw.ResponseWriter.Write(b)
}

func TestAuthHandler_GoogleOAuth2_Integration(t *testing.T) {
	clientID := os.Getenv("GOOGLE_CLIENT_ID")
	clientSecret := os.Getenv("GOOGLE_CLIENT_SECRET")
	redirectURL := os.Getenv("GOOGLE_REDIRECT_URL")
	if clientID == "" || clientSecret == "" || redirectURL == "" {
		t.Skip("GOOGLE_CLIENT_ID, GOOGLE_CLIENT_SECRET, GOOGLE_REDIRECT_URL must be set for integration test")
	}

	logg, _ := zap.NewDevelopment()
	zap.ReplaceGlobals(logg)

	db, err := sqlx.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("failed to open db: %v", err)
	}
	defer db.Close()

	// Migration for test database
	_, err = db.Exec(`
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		email TEXT,
		name TEXT,
		picture TEXT,
		google_id TEXT,
		role TEXT,
		created_at DATETIME,
		updated_at DATETIME
	);
	CREATE TABLE IF NOT EXISTS user_settings (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER,
		language TEXT,
		created_at DATETIME,
		updated_at DATETIME
	);
	`)
	if err != nil {
		t.Fatalf("failed to migrate db: %v", err)
	}

	userRepo := repository.NewUserRepository(db)
	userSettingsRepo := repository.NewUserSettingsRepository(db)
	userService := service.NewUserService(logg, userRepo)
	userSettingsService := service.NewUserSettingsService(logg, userSettingsRepo)

	authConfig := middleware.NewAuthConfig(clientID, clientSecret, redirectURL, logg, userService)
	authHandler := NewAuthHandler(authConfig, logg, userSettingsService, nil, os.Getenv("JWT_SECRET"), os.Getenv("REFRESH_TOKEN_SECRET"), nil)

	codeCh := make(chan string, 1)
	tokenCh := make(chan string, 1)
	r := chi.NewRouter()
	// Middleware first!
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			t.Logf("[TEST MIDDLEWARE] path: %s", req.URL.Path)
			if req.URL.Path == "/auth/callback" {
				code := req.URL.Query().Get("code")
				if code != "" {
					select {
					case codeCh <- code:
					default:
					}
				}
				// Intercept response with token
				rw := &responseWriterInterceptor{ResponseWriter: w}
				next.ServeHTTP(rw, req)
				if rw.body != nil {
					var callbackResp struct {
						Token string      `json:"token"`
						User  interface{} `json:"user"`
					}
					_ = json.Unmarshal(rw.body, &callbackResp)
					if callbackResp.Token != "" {
						select {
						case tokenCh <- callbackResp.Token:
						default:
						}
					}
				}
				return
			}
			// For all other paths, always call next without modifying context
			next.ServeHTTP(w, req)
		})
	})
	authHandler.RegisterRoutes(r)

	// Start server on port 8080
	srv := &http.Server{
		Addr:    ":8080",
		Handler: r,
	}

	ln, err := net.Listen("tcp", ":8080")
	if err != nil {
		t.Fatalf("failed to listen on :8080: %v", err)
	}

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		_ = srv.Serve(ln)
	}()
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(ctx)
		wg.Wait()
	}()

	// Get the authorization URL
	loginURL := "http://localhost:8080/auth/login"
	resp, err := http.Get(loginURL)
	if err != nil {
		t.Fatalf("failed to get login url: %v", err)
	}
	defer resp.Body.Close()
	type loginResp struct {
		URL string `json:"url"`
	}
	var lr loginResp
	if err := json.NewDecoder(resp.Body).Decode(&lr); err != nil {
		t.Fatalf("failed to decode login url: %v", err)
	}

	t.Logf("Open in browser: %s", lr.URL)
	t.Logf("Waiting for callback at %s (2 minutes)...", redirectURL)

	// Wait for callback
	timer := time.NewTimer(2 * time.Minute)
	var code, token string
	select {
	case code = <-codeCh:
		t.Logf("Received code: %s", code)
	case <-timer.C:
		t.Fatal("Timeout waiting for callback from Google OAuth2")
	}
	select {
	case token = <-tokenCh:
		t.Logf("Received token: %s", token)
	case <-timer.C:
		t.Fatal("Timeout waiting for token from /auth/callback")
	}

	// Check profile with token
	profileURL := "http://localhost:8080/auth/profile"

	t.Logf("Attempting request to /auth/profile with token: %s", token)
	req, err := http.NewRequest("GET", profileURL, nil)
	if err != nil {
		t.Fatalf("failed to create profile request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	t.Logf("Authorization header: %s", req.Header.Get("Authorization"))
	client := &http.Client{Timeout: 10 * time.Second}
	resp3, err := client.Do(req)
	if err != nil {
		t.Fatalf("profile request failed: %v", err)
	}
	defer resp3.Body.Close()
	respBody, _ := io.ReadAll(resp3.Body)
	t.Logf("/auth/profile response status: %d, body: %s", resp3.StatusCode, string(respBody))
	if resp3.StatusCode != http.StatusOK {
		t.Fatalf("profile status not OK: %d", resp3.StatusCode)
	}

	t.Logf("AuthHandler integration test passed successfully!")
}

func assertCookieFlags(t *testing.T, cookie *http.Cookie, expectMaxAge int) {
	assert.True(t, cookie.HttpOnly)
	assert.True(t, cookie.Secure)
	assert.Equal(t, http.SameSiteStrictMode, cookie.SameSite)
	if expectMaxAge > 0 {
		assert.True(t, cookie.MaxAge > 0)
	} else {
		assert.Equal(t, -1, cookie.MaxAge)
	}
}

func TestAuthHandler_RefreshAndLogout(t *testing.T) {
	// Arrange: create handler with mock service, user, and valid refresh_token
	// Example with minimal mock; a real service can be injected similarly
	jwtSecret := os.Getenv("JWT_SECRET")
	refreshSecret := os.Getenv("REFRESH_TOKEN_SECRET")
	userID := int64(123)
	email := "test@example.com"
	user := &model.User{ID: userID, Email: email}
	refreshToken, _ := utils.GenerateRefreshToken(refreshSecret, userID, email)
	userService := &mockUserService{user: user, refreshToken: refreshToken}
	cfg := middleware.NewAuthConfig("", "", "", nil, userService)
	h := &AuthHandler{authConfig: cfg, logger: nil, userSettingsService: nil, jwtSecret: jwtSecret, refreshTokenSecret: refreshSecret}

	// --- Successful refresh ---
	req := httptest.NewRequest("POST", "/auth/refresh", nil)
	req.AddCookie(&http.Cookie{Name: "refresh_token", Value: refreshToken})
	w := httptest.NewRecorder()
	h.Refresh(w, req)
	resp := w.Result()
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	cookies := resp.Cookies()
	var foundAccess, foundRefresh bool
	for _, c := range cookies {
		if c.Name == "access_token" {
			foundAccess = true
			assertCookieFlags(t, c, 15*60)
		}
		if c.Name == "refresh_token" {
			foundRefresh = true
			assertCookieFlags(t, c, 7*24*60*60)
		}
	}
	assert.True(t, foundAccess)
	assert.True(t, foundRefresh)

	// --- Invalid refresh_token ---
	req2 := httptest.NewRequest("POST", "/auth/refresh", nil)
	req2.AddCookie(&http.Cookie{Name: "refresh_token", Value: "badtoken"})
	w2 := httptest.NewRecorder()
	h.Refresh(w2, req2)
	assert.Equal(t, http.StatusUnauthorized, w2.Result().StatusCode)

	// --- Missing refresh_token ---
	req3 := httptest.NewRequest("POST", "/auth/refresh", nil)
	w3 := httptest.NewRecorder()
	h.Refresh(w3, req3)
	assert.Equal(t, http.StatusUnauthorized, w3.Result().StatusCode)

	// --- Logout ---
	req4 := httptest.NewRequest("POST", "/auth/logout", nil)
	w4 := httptest.NewRecorder()
	h.Logout(w4, req4)
	logoutCookies := w4.Result().Cookies()
	for _, c := range logoutCookies {
		assert.Equal(t, -1, c.MaxAge)
		assert.Equal(t, "", c.Value)
	}

	// --- Verify that refresh_token does not leak into JSON ---
	w5 := httptest.NewRecorder()
	h.Callback(w5, httptest.NewRequest("GET", "/auth/callback?code=stub", nil))
	var respMap map[string]interface{}
	_ = json.NewDecoder(w5.Body).Decode(&respMap)
	_, exists := respMap["refresh_token"]
	assert.False(t, exists)
}

type mockUserService struct {
	user         *model.User
	refreshToken string
}

func (m *mockUserService) GetUserByID(id int64) (*model.User, error) { return m.user, nil }
func (m *mockUserService) GetOrCreateUser(email, name, picture, googleID string) (*model.User, error) {
	return m.user, nil
}
func (m *mockUserService) GetUserByEmail(email string) (*model.User, error) { return m.user, nil }
func (m *mockUserService) UpdateUser(user *model.User) error                { return nil }
func (m *mockUserService) DeleteUser(id int64) error                        { return nil }
func (m *mockUserService) SetRefreshToken(userID int64, token string) error {
	m.refreshToken = token
	return nil
}
func (m *mockUserService) GetRefreshToken(userID int64) (string, error) { return m.refreshToken, nil }
func (m *mockUserService) CompareAndSwapRefreshToken(userID int64, oldToken, newToken string) (bool, error) {
	if m.refreshToken == oldToken {
		m.refreshToken = newToken
		return true, nil
	}
	return false, nil
}

// Command to run only this test:
// GOOGLE_CLIENT_ID=... GOOGLE_CLIENT_SECRET=... GOOGLE_REDIRECT_URL=... go test -v -tags=integration ./internal/handler -run ^TestAuthHandler_GoogleOAuth2_Integration$
