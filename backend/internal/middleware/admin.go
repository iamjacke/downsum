package middleware

import (
	"net/http"
	"os"

	"go.uber.org/zap"
)

// AdminAuthConfig holds configuration for admin authentication
type AdminAuthConfig struct {
	Username string
	Password string
	Logger   *zap.Logger
	// DisableInProduction prevents admin endpoints from being accessible in production
	// when credentials are not explicitly configured
	DisableInProduction bool
}

// NewAdminAuthConfig creates admin auth config from environment variables
// Returns error if credentials are not set and DisableInProduction is true
func NewAdminAuthConfig(logger *zap.Logger) *AdminAuthConfig {
	return &AdminAuthConfig{
		Username:            os.Getenv("ADMIN_USERNAME"),
		Password:            os.Getenv("ADMIN_PASSWORD"),
		Logger:              logger,
		DisableInProduction: os.Getenv("APP_ENV") == "production" || os.Getenv("APP_ENV") == "PROD",
	}
}

// IsConfigured returns true if admin credentials are explicitly configured
func (c *AdminAuthConfig) IsConfigured() bool {
	return c.Username != "" && c.Password != ""
}

// AdminAuthMiddleware creates middleware for basic HTTP authentication of admin endpoints
// SECURITY: Requires ADMIN_USERNAME and ADMIN_PASSWORD environment variables.
// In production, admin endpoints are disabled if credentials are not set.
func AdminAuthMiddleware(next http.Handler) http.Handler {
	config := NewAdminAuthConfig(nil)
	return AdminAuthMiddlewareWithConfig(config)(next)
}

// AdminAuthMiddlewareWithConfig creates middleware with explicit configuration
func AdminAuthMiddlewareWithConfig(config *AdminAuthConfig) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Security check: if not configured and in production, deny access
			if !config.IsConfigured() {
				if config.DisableInProduction {
					if config.Logger != nil {
						config.Logger.Warn("Admin access denied: credentials not configured in production",
							zap.String("remote_addr", r.RemoteAddr),
							zap.String("path", r.URL.Path),
						)
					}
					http.Error(w, "Admin access disabled", http.StatusForbidden)
					return
				}
				// In development without credentials, log warning but allow with env check
				if config.Logger != nil {
					config.Logger.Warn("Admin credentials not configured - admin endpoints require ADMIN_USERNAME and ADMIN_PASSWORD",
						zap.String("remote_addr", r.RemoteAddr),
					)
				}
				http.Error(w, "Admin credentials not configured", http.StatusForbidden)
				return
			}

			u, p, ok := r.BasicAuth()
			if !ok || u != config.Username || p != config.Password {
				if config.Logger != nil {
					config.Logger.Warn("Failed admin authentication attempt",
						zap.String("remote_addr", r.RemoteAddr),
						zap.String("path", r.URL.Path),
						zap.Bool("credentials_provided", ok),
					)
				}
				w.Header().Set("WWW-Authenticate", `Basic realm="Admin Area"`)
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
