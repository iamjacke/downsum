package middleware

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/Jacke/downsub/config"
	"github.com/Jacke/downsub/internal/models"
	"go.uber.org/zap"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

// UserContextKey is the key used to store user in context
type UserContextKey string

const (
	UserContextKeyValue UserContextKey = "user"
)

// AuthConfig holds the configuration for authentication
type AuthConfig struct {
	GoogleClientID     string
	GoogleClientSecret string
	RedirectURL        string
	Logger             *zap.Logger
	UserService        models.UserService
}

// NewAuthConfig creates a new AuthConfig
func NewAuthConfig(clientID, clientSecret, redirectURL string, logger *zap.Logger, userService models.UserService) *AuthConfig {
	return &AuthConfig{
		GoogleClientID:     clientID,
		GoogleClientSecret: clientSecret,
		RedirectURL:        redirectURL,
		Logger:             logger,
		UserService:        userService,
	}
}

// GoogleOAuthConfig returns the OAuth2 config for Google
func (c *AuthConfig) GoogleOAuthConfig() *oauth2.Config {
	return &oauth2.Config{
		ClientID:     c.GoogleClientID,
		ClientSecret: c.GoogleClientSecret,
		RedirectURL:  c.RedirectURL,
		Scopes: []string{
			"https://www.googleapis.com/auth/userinfo.email",
			"https://www.googleapis.com/auth/userinfo.profile",
		},
		Endpoint: google.Endpoint,
	}
}

// AuthMiddleware creates a new authentication middleware
func (c *AuthConfig) AuthMiddleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if config.IsDevelopment() {
				// DEV mode: always inject admin user
				user := &models.User{
					ID:    1,
					Email: "iamjacke@gmail.com",
					Name:  "Jacke Dev",
					Role:  "admin",
				}
				ctx := context.WithValue(r.Context(), UserContextKeyValue, user)
				next.ServeHTTP(w, r.WithContext(ctx))
				return
			}
			// Get token from Authorization header
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}

			// Check if it's a Bearer token
			parts := strings.Split(authHeader, " ")
			if len(parts) != 2 || parts[0] != "Bearer" {
				http.Error(w, "Invalid authorization header", http.StatusUnauthorized)
				return
			}

			token := parts[1]

			// Verify token with Google
			client := c.GoogleOAuthConfig().Client(context.Background(), &oauth2.Token{AccessToken: token})
			resp, err := client.Get("https://www.googleapis.com/oauth2/v2/userinfo")
			if err != nil {
				c.Logger.Error("Failed to get user info", zap.Error(err))
				http.Error(w, "Invalid token", http.StatusUnauthorized)
				return
			}
			defer resp.Body.Close()

			if resp.StatusCode != http.StatusOK {
				http.Error(w, "Invalid token", http.StatusUnauthorized)
				return
			}

			// Parse user info
			var userInfo struct {
				ID            string `json:"id"`
				Email         string `json:"email"`
				VerifiedEmail bool   `json:"verified_email"`
				Name          string `json:"name"`
				Picture       string `json:"picture"`
			}

			if err := json.NewDecoder(resp.Body).Decode(&userInfo); err != nil {
				c.Logger.Error("Failed to decode user info", zap.Error(err))
				http.Error(w, "Invalid user info", http.StatusUnauthorized)
				return
			}

			// Get or create user
			user, err := c.UserService.GetOrCreateUser(
				userInfo.Email,
				userInfo.Name,
				userInfo.Picture,
				userInfo.ID,
			)
			if err != nil {
				c.Logger.Error("Failed to get or create user", zap.Error(err))
				http.Error(w, "Internal server error", http.StatusInternalServerError)
				return
			}

			// Add user to context
			ctx := context.WithValue(r.Context(), UserContextKeyValue, user)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// GetUserFromContext gets the user from context
func GetUserFromContext(ctx context.Context) *models.User {
	if user, ok := ctx.Value(UserContextKeyValue).(*models.User); ok {
		return user
	}
	return nil
}

// RequireAuth creates a middleware that requires authentication
func (c *AuthConfig) RequireAuth() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			user := GetUserFromContext(r.Context())
			if user == nil {
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// RequireAdmin creates a middleware that requires admin role
func (c *AuthConfig) RequireAdmin() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			user := GetUserFromContext(r.Context())
			if user == nil || user.Role != "admin" {
				http.Error(w, "Forbidden", http.StatusForbidden)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
