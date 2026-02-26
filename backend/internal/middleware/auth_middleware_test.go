package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Jacke/downsum/internal/model"
	"github.com/Jacke/downsum/internal/utils"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
)

const testJWTSecretValue = "test-jwt-secret-key-must-be-32-characters-long!!"

func TestAuthMiddleware_JWTFromCookie(t *testing.T) {
	// Arrange: create a valid access_token
	userID := int64(42)
	email := "test@example.com"
	token, err := utils.GenerateAccessToken(testJWTSecretValue, userID, email)
	assert.NoError(t, err)

	logger := zap.NewNop()
	userService := &mockUserService{user: &model.User{ID: userID, Email: email}}
	cfg := &AuthConfig{Logger: logger, UserService: userService, JWTSecret: testJWTSecretValue}
	mw := cfg.AuthMiddleware()

	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u := GetUserFromContext(r.Context())
		assert.NotNil(t, u)
		assert.Equal(t, userID, u.ID)
		w.WriteHeader(http.StatusOK)
	})

	req := httptest.NewRequest("GET", "/protected", nil)
	req.AddCookie(&http.Cookie{Name: "access_token", Value: token})
	w := httptest.NewRecorder()
	mw(h).ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)

	// Check error when token is absent
	req2 := httptest.NewRequest("GET", "/protected", nil)
	w2 := httptest.NewRecorder()
	mw(h).ServeHTTP(w2, req2)
	assert.Equal(t, http.StatusUnauthorized, w2.Code)
}

func TestAuthMiddleware_InvalidJWT(t *testing.T) {
	userID := int64(42)
	email := "test@example.com"
	token, _ := utils.GenerateAccessToken("wrongsecret-must-be-32-chars-long!!", userID, email) // invalid signature
	logger := zap.NewNop()
	userService := &mockUserService{user: &model.User{ID: userID, Email: email}}
	cfg := &AuthConfig{Logger: logger, UserService: userService, JWTSecret: testJWTSecretValue}
	mw := cfg.AuthMiddleware()

	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	req := httptest.NewRequest("GET", "/protected", nil)
	req.AddCookie(&http.Cookie{Name: "access_token", Value: token})
	w := httptest.NewRecorder()
	mw(h).ServeHTTP(w, req)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestAuthMiddleware_UserNotFound(t *testing.T) {
	userID := int64(999)
	email := "nouser@example.com"
	token, _ := utils.GenerateAccessToken(testJWTSecretValue, userID, email)
	logger := zap.NewNop()
	userService := &mockUserService{user: nil}
	cfg := &AuthConfig{Logger: logger, UserService: userService, JWTSecret: testJWTSecretValue}
	mw := cfg.AuthMiddleware()

	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	req := httptest.NewRequest("GET", "/protected", nil)
	req.AddCookie(&http.Cookie{Name: "access_token", Value: token})
	w := httptest.NewRecorder()
	mw(h).ServeHTTP(w, req)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

type mockUserService struct{ user *model.User }

func (m *mockUserService) GetUserByID(id int64) (*model.User, error) { return m.user, nil }
func (m *mockUserService) GetOrCreateUser(email, name, picture, googleID string) (*model.User, error) {
	return m.user, nil
}
func (m *mockUserService) GetUserByEmail(email string) (*model.User, error) { return m.user, nil }
func (m *mockUserService) UpdateUser(user *model.User) error                { return nil }
func (m *mockUserService) DeleteUser(id int64) error                        { return nil }
func (m *mockUserService) SetRefreshToken(userID int64, token string) error { return nil }
func (m *mockUserService) GetRefreshToken(userID int64) (string, error)     { return "", nil }
func (m *mockUserService) CompareAndSwapRefreshToken(userID int64, oldToken, newToken string) (bool, error) {
	return true, nil
}
