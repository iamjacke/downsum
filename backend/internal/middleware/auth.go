package middleware

import (
	"context"
	"net/http"
	"os"

	"github.com/Jacke/downsum/internal/model"
	"github.com/Jacke/downsum/internal/utils"
	"go.uber.org/zap"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

var jwtSecret = os.Getenv("JWT_SECRET")

// UserContextKey is the key used to store user in context
type UserContextKey string

const (
	UserContextKeyValue UserContextKey = "user"
)

// RBACChecker interface for checking permissions
type RBACChecker interface {
	HasPermission(ctx context.Context, userID int64, permission string) (bool, error)
	HasAnyPermission(ctx context.Context, userID int64, permissions []string) (bool, error)
	HasAllPermissions(ctx context.Context, userID int64, permissions []string) (bool, error)
}

// AuthConfig holds the configuration for authentication
type AuthConfig struct {
	GoogleClientID     string
	GoogleClientSecret string
	RedirectURL        string
	Logger             *zap.Logger
	UserService        model.UserService
	RBACChecker        RBACChecker
}

// NewAuthConfig creates a new AuthConfig
func NewAuthConfig(clientID, clientSecret, redirectURL string, logger *zap.Logger, userService model.UserService) *AuthConfig {
	return &AuthConfig{
		GoogleClientID:     clientID,
		GoogleClientSecret: clientSecret,
		RedirectURL:        redirectURL,
		Logger:             logger,
		UserService:        userService,
	}
}

// SetRBACChecker sets the RBAC checker for permission-based middleware
func (c *AuthConfig) SetRBACChecker(checker RBACChecker) {
	c.RBACChecker = checker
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
			"https://www.googleapis.com/auth/youtube", // Full YouTube access
		},
		Endpoint: google.Endpoint,
	}
}

// AuthMiddleware creates a new authentication middleware
func (c *AuthConfig) AuthMiddleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			c.Logger.Warn("AuthMiddleware: called", zap.String("path", r.URL.Path))
			// Получаем access_token из cookie
			accessCookie, err := r.Cookie("access_token")
			if err != nil || accessCookie.Value == "" {
				c.Logger.Warn("AuthMiddleware: No access_token cookie, returning 401")
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}
			claims, err := utils.ValidateToken(accessCookie.Value, jwtSecret)
			if err != nil {
				c.Logger.Warn("AuthMiddleware: Invalid JWT", zap.Error(err))
				http.Error(w, "Invalid token", http.StatusUnauthorized)
				return
			}
			user, err := c.UserService.GetUserByID(claims.UserID)
			if err != nil || user == nil {
				c.Logger.Warn("AuthMiddleware: User not found", zap.Error(err))
				http.Error(w, "User not found", http.StatusUnauthorized)
				return
			}
			ctx := context.WithValue(r.Context(), UserContextKeyValue, user)
			c.Logger.Warn("AuthMiddleware: set user in context, calling next", zap.Any("user", user))
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// OptionalAuth creates a middleware that populates user context if authenticated
// but allows unauthenticated requests to proceed (for guest access)
func (c *AuthConfig) OptionalAuth() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Try to get access_token from cookie
			accessCookie, err := r.Cookie("access_token")
			if err != nil || accessCookie.Value == "" {
				// No token - proceed as guest
				c.Logger.Debug("OptionalAuth: No access_token cookie, proceeding as guest")
				next.ServeHTTP(w, r)
				return
			}

			// Validate token
			claims, err := utils.ValidateToken(accessCookie.Value, jwtSecret)
			if err != nil {
				// Invalid token - proceed as guest
				c.Logger.Debug("OptionalAuth: Invalid JWT, proceeding as guest", zap.Error(err))
				next.ServeHTTP(w, r)
				return
			}

			// Get user from database
			user, err := c.UserService.GetUserByID(claims.UserID)
			if err != nil || user == nil {
				// User not found - proceed as guest
				c.Logger.Debug("OptionalAuth: User not found, proceeding as guest", zap.Error(err))
				next.ServeHTTP(w, r)
				return
			}

			// User authenticated - add to context
			ctx := context.WithValue(r.Context(), UserContextKeyValue, user)
			c.Logger.Debug("OptionalAuth: User authenticated", zap.Int64("userID", user.ID))
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// GetUserFromContext gets the user from context
func GetUserFromContext(ctx context.Context) *model.User {
	user, ok := ctx.Value(UserContextKeyValue).(*model.User)
	if !ok {
		zap.L().Warn("GetUserFromContext: no user in context")
		return nil
	}
	zap.L().Warn("GetUserFromContext: user found", zap.Any("user", user))
	return user
}

// RequireAuth creates a middleware that requires authentication
func (c *AuthConfig) RequireAuth() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			user := GetUserFromContext(r.Context())
			zap.L().Warn("RequireAuth: called", zap.Any("user", user))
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

// RequirePermission creates a middleware that requires a specific permission
func (c *AuthConfig) RequirePermission(permission string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			user := GetUserFromContext(r.Context())
			if user == nil {
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}

			if c.RBACChecker == nil {
				c.Logger.Error("RBACChecker not configured, falling back to admin check")
				if user.Role != "admin" {
					http.Error(w, "Forbidden", http.StatusForbidden)
					return
				}
				next.ServeHTTP(w, r)
				return
			}

			hasPermission, err := c.RBACChecker.HasPermission(r.Context(), user.ID, permission)
			if err != nil {
				c.Logger.Error("Failed to check permission", zap.Error(err), zap.String("permission", permission))
				http.Error(w, "Internal server error", http.StatusInternalServerError)
				return
			}

			if !hasPermission {
				c.Logger.Debug("Permission denied", zap.Int64("userID", user.ID), zap.String("permission", permission))
				http.Error(w, "Forbidden", http.StatusForbidden)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// RequireAnyPermission creates a middleware that requires at least one of the specified permissions
func (c *AuthConfig) RequireAnyPermission(permissions ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			user := GetUserFromContext(r.Context())
			if user == nil {
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}

			if c.RBACChecker == nil {
				c.Logger.Error("RBACChecker not configured, falling back to admin check")
				if user.Role != "admin" {
					http.Error(w, "Forbidden", http.StatusForbidden)
					return
				}
				next.ServeHTTP(w, r)
				return
			}

			hasPermission, err := c.RBACChecker.HasAnyPermission(r.Context(), user.ID, permissions)
			if err != nil {
				c.Logger.Error("Failed to check permissions", zap.Error(err))
				http.Error(w, "Internal server error", http.StatusInternalServerError)
				return
			}

			if !hasPermission {
				c.Logger.Debug("Permission denied", zap.Int64("userID", user.ID), zap.Strings("permissions", permissions))
				http.Error(w, "Forbidden", http.StatusForbidden)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// RequireAllPermissions creates a middleware that requires all of the specified permissions
func (c *AuthConfig) RequireAllPermissions(permissions ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			user := GetUserFromContext(r.Context())
			if user == nil {
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}

			if c.RBACChecker == nil {
				c.Logger.Error("RBACChecker not configured, falling back to admin check")
				if user.Role != "admin" {
					http.Error(w, "Forbidden", http.StatusForbidden)
					return
				}
				next.ServeHTTP(w, r)
				return
			}

			hasPermissions, err := c.RBACChecker.HasAllPermissions(r.Context(), user.ID, permissions)
			if err != nil {
				c.Logger.Error("Failed to check permissions", zap.Error(err))
				http.Error(w, "Internal server error", http.StatusInternalServerError)
				return
			}

			if !hasPermissions {
				c.Logger.Debug("Permission denied", zap.Int64("userID", user.ID), zap.Strings("permissions", permissions))
				http.Error(w, "Forbidden", http.StatusForbidden)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
