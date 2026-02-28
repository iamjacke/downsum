package middleware

import (
	"net/http"
	"os"
	"strings"
	"time"

	"go.uber.org/zap"
)

// CORSMiddlewareConfig holds the configuration for CORS middleware
type CORSMiddlewareConfig struct {
	AllowedOrigins   []string
	AllowedMethods   []string
	AllowedHeaders   []string
	ExposedHeaders   []string
	AllowCredentials bool
	MaxAge           time.Duration
	AllowWildcard    bool
	Logger           *zap.Logger
	BlockedOrigins   []string
	MaxPreflightAge  time.Duration
	EnableLogging    bool
	SkipLocalhost    bool
	// Environment is used to determine security strictness
	Environment string
}

// isProductionEnvironment checks if we're running in production
func isProductionEnvironment() bool {
	env := os.Getenv("APP_ENV")
	return env == "production" || env == "PROD"
}

// DefaultCORSConfig returns a default CORS configuration
// SECURITY: In production, wildcard CORS is disabled by default
func DefaultCORSConfig() *CORSMiddlewareConfig {
	isProd := isProductionEnvironment()

	config := &CORSMiddlewareConfig{
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Origin", "Content-Type", "Accept", "Authorization", "X-Requested-With"},
		ExposedHeaders:   []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           24 * time.Hour,
		BlockedOrigins:   []string{},
		MaxPreflightAge:  24 * time.Hour,
		EnableLogging:    true,
		Environment:      os.Getenv("APP_ENV"),
	}

	if isProd {
		// Production: No wildcards, no localhost bypass
		config.AllowedOrigins = []string{} // Must be explicitly configured
		config.AllowWildcard = false
		config.SkipLocalhost = false
	} else {
		// Development: Allow localhost for convenience
		config.AllowedOrigins = []string{
			"http://localhost:3000",
			"http://localhost:5173",
			"http://localhost:8080",
			"http://127.0.0.1:3000",
			"http://127.0.0.1:5173",
			"http://127.0.0.1:8080",
		}
		config.AllowWildcard = false // Still no wildcard, explicit origins only
		config.SkipLocalhost = true
	}

	return config
}

// ProductionCORSConfig returns a strict CORS configuration for production
func ProductionCORSConfig(allowedOrigins []string, logger *zap.Logger) *CORSMiddlewareConfig {
	if len(allowedOrigins) == 0 {
		if logger != nil {
			logger.Warn("Production CORS configured with no allowed origins - all cross-origin requests will be rejected")
		}
	}

	// Validate no wildcards in production
	for _, origin := range allowedOrigins {
		if origin == "*" {
			if logger != nil {
				logger.Error("SECURITY: Wildcard origin (*) is not allowed in production CORS configuration")
			}
			// Filter out wildcards
			filtered := make([]string, 0, len(allowedOrigins))
			for _, o := range allowedOrigins {
				if o != "*" {
					filtered = append(filtered, o)
				}
			}

			allowedOrigins = filtered

			break
		}
	}

	return &CORSMiddlewareConfig{
		AllowedOrigins:   allowedOrigins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Origin", "Content-Type", "Accept", "Authorization", "X-Requested-With"},
		ExposedHeaders:   []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           24 * time.Hour,
		AllowWildcard:    false, // Never allow wildcard in production
		Logger:           logger,
		BlockedOrigins:   []string{},
		MaxPreflightAge:  24 * time.Hour,
		EnableLogging:    true,
		SkipLocalhost:    false, // Never skip localhost check in production
		Environment:      "production",
	}
}

// isLocalhost checks if the origin is localhost
func isLocalhost(origin string) bool {
	localhostPatterns := []string{
		"http://localhost",
		"http://127.0.0.1",
		"http://[::1]",
	}
	for _, pattern := range localhostPatterns {
		if strings.HasPrefix(origin, pattern) {
			return true
		}
	}

	return false
}

// CORSMiddleware creates a new CORS middleware with the given configuration
func CORSMiddleware(config *CORSMiddlewareConfig) func(http.Handler) http.Handler {
	if config == nil {
		config = DefaultCORSConfig()
	}

	// Security warning for wildcard in production
	isProd := config.Environment == "production" || config.Environment == "PROD" || isProductionEnvironment()
	if isProd && config.AllowWildcard {
		if config.Logger != nil {
			config.Logger.Error("SECURITY WARNING: Wildcard CORS is enabled in production - this is a security risk")
		}
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			origin := r.Header.Get("Origin")

			if origin == "" {
				next.ServeHTTP(w, r)
				return
			}

			// For localhost origins in development only
			if config.SkipLocalhost && !isProd && isLocalhost(origin) {
				if config.EnableLogging && config.Logger != nil {
					config.Logger.Debug("Allowing CORS for localhost (dev mode)",
						zap.String("origin", origin),
						zap.String("method", r.Method),
						zap.String("path", r.URL.Path),
					)
				}
				// Set CORS headers for localhost
				w.Header().Set("Access-Control-Allow-Origin", origin)
				w.Header().Set("Access-Control-Allow-Methods", strings.Join(config.AllowedMethods, ", "))
				w.Header().Set("Access-Control-Allow-Headers", strings.Join(config.AllowedHeaders, ", "))
				w.Header().Set("Access-Control-Expose-Headers", strings.Join(config.ExposedHeaders, ", "))

				if config.AllowCredentials {
					w.Header().Set("Access-Control-Allow-Credentials", "true")
				}
				// Handle preflight
				if r.Method == "OPTIONS" {
					w.WriteHeader(http.StatusOK)
					return
				}

				next.ServeHTTP(w, r)

				return
			}

			// Check if origin is blocked
			for _, blockedOrigin := range config.BlockedOrigins {
				if blockedOrigin == origin {
					if config.EnableLogging && config.Logger != nil {
						config.Logger.Warn("Blocked CORS request",
							zap.String("origin", origin),
							zap.String("method", r.Method),
							zap.String("path", r.URL.Path),
						)
					}

					http.Error(w, "CORS blocked", http.StatusForbidden)

					return
				}
			}

			// Check if origin is allowed
			allowed := strings.HasPrefix(origin, "chrome-extension://")

			// Wildcard only allowed in development
			if !allowed && config.AllowWildcard && !isProd && len(config.AllowedOrigins) == 1 && config.AllowedOrigins[0] == "*" {
				allowed = true
			} else if !allowed {
				for _, allowedOrigin := range config.AllowedOrigins {
					if allowedOrigin == origin {
						allowed = true
						break
					}
				}
			}

			if !allowed {
				if config.EnableLogging && config.Logger != nil {
					config.Logger.Warn("CORS request rejected",
						zap.String("origin", origin),
						zap.String("method", r.Method),
						zap.String("path", r.URL.Path),
					)
				}

				http.Error(w, "CORS not allowed", http.StatusForbidden)

				return
			}

			// Set CORS headers
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Methods", strings.Join(config.AllowedMethods, ", "))
			w.Header().Set("Access-Control-Allow-Headers", strings.Join(config.AllowedHeaders, ", "))
			w.Header().Set("Access-Control-Expose-Headers", strings.Join(config.ExposedHeaders, ", "))
			w.Header().Set("Access-Control-Max-Age", config.MaxAge.String())

			// Add security headers
			w.Header().Set("X-Content-Type-Options", "nosniff")
			w.Header().Set("X-Frame-Options", "DENY")
			w.Header().Set("X-XSS-Protection", "1; mode=block")
			w.Header().Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")

			if config.AllowCredentials {
				w.Header().Set("Access-Control-Allow-Credentials", "true")
			}

			// Handle preflight requests
			if r.Method == "OPTIONS" {
				w.WriteHeader(http.StatusOK)

				if config.EnableLogging && config.Logger != nil {
					config.Logger.Info("CORS preflight request",
						zap.String("origin", origin),
						zap.String("method", r.Method),
						zap.String("path", r.URL.Path),
						zap.Duration("duration", time.Since(start)),
					)
				}

				return
			}

			next.ServeHTTP(w, r)

			if config.EnableLogging && config.Logger != nil {
				config.Logger.Info("CORS request processed",
					zap.String("origin", origin),
					zap.String("method", r.Method),
					zap.String("path", r.URL.Path),
					zap.Duration("duration", time.Since(start)),
				)
			}
		})
	}
}
