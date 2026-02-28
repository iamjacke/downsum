package middleware

import (
	"context"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

// RateLimiterConfig holds the configuration for rate limiting
type RateLimiterConfig struct {
	RequestsPerSecond float64
	BurstSize         int
	IPBased           bool
	PathBased         bool
	CleanupInterval   time.Duration
}

// DefaultRateLimiterConfig returns a default rate limiter configuration
func DefaultRateLimiterConfig() *RateLimiterConfig {
	return &RateLimiterConfig{
		RequestsPerSecond: 10.0,
		BurstSize:         20,
		IPBased:           true,
		PathBased:         true,
		CleanupInterval:   1 * time.Hour,
	}
}

// customLimiter wraps rate.Limiter with last access time
type customLimiter struct {
	limiter    *rate.Limiter
	lastAccess time.Time
}

// RateLimiter implements rate limiting with DDoS protection
type RateLimiter struct {
	config        *RateLimiterConfig
	limiters      map[string]*customLimiter
	mu            sync.RWMutex
	cleanupTicker *time.Ticker
	ctx           context.Context
	cancel        context.CancelFunc
}

// NewRateLimiter creates a new rate limiter with the given configuration
func NewRateLimiter(config *RateLimiterConfig) *RateLimiter {
	if config == nil {
		config = DefaultRateLimiterConfig()
	}

	ctx, cancel := context.WithCancel(context.Background())
	rl := &RateLimiter{
		config:        config,
		limiters:      make(map[string]*customLimiter),
		cleanupTicker: time.NewTicker(config.CleanupInterval),
		ctx:           ctx,
		cancel:        cancel,
	}

	// Start cleanup goroutine
	go rl.cleanup()

	return rl
}

// cleanup removes old rate limiters periodically
func (rl *RateLimiter) cleanup() {
	for {
		select {
		case <-rl.ctx.Done():
			return
		case <-rl.cleanupTicker.C:
			rl.mu.Lock()
			for key, limiter := range rl.limiters {
				if time.Since(limiter.lastAccess) > rl.config.CleanupInterval {
					delete(rl.limiters, key)
				}
			}
			rl.mu.Unlock()
		}
	}
}

// Stop gracefully stops the rate limiter cleanup goroutine.
// It should be called when the rate limiter is no longer needed to prevent goroutine leaks.
func (rl *RateLimiter) Stop() {
	if rl.cancel != nil {
		rl.cancel()
	}

	if rl.cleanupTicker != nil {
		rl.cleanupTicker.Stop()
	}
}

// getLimiter returns or creates a rate limiter for the given key
func (rl *RateLimiter) getLimiter(key string) *customLimiter {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	limiter, exists := rl.limiters[key]
	if !exists {
		limiter = &customLimiter{
			limiter:    rate.NewLimiter(rate.Limit(rl.config.RequestsPerSecond), rl.config.BurstSize),
			lastAccess: time.Now(),
		}
		rl.limiters[key] = limiter
	}

	limiter.lastAccess = time.Now()

	return limiter
}

// RateLimitMiddleware creates a new rate limiting middleware
func RateLimitMiddleware(config *RateLimiterConfig) func(http.Handler) http.Handler {
	limiter := NewRateLimiter(config)
	return RateLimitMiddlewareWithInstance(limiter)
}

// extractClientIP extracts the real client IP from request headers or RemoteAddr.
// It handles X-Forwarded-For, X-Real-IP headers and strips port from RemoteAddr.
func extractClientIP(r *http.Request) string {
	// Check X-Forwarded-For header (may contain multiple IPs: client, proxy1, proxy2)
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		// Take the first IP (original client)
		if idx := strings.Index(xff, ","); idx != -1 {
			return strings.TrimSpace(xff[:idx])
		}

		return strings.TrimSpace(xff)
	}

	// Check X-Real-IP header (set by some proxies like nginx)
	if xri := r.Header.Get("X-Real-IP"); xri != "" {
		return strings.TrimSpace(xri)
	}

	// Fall back to RemoteAddr, stripping the port
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		// RemoteAddr might not have port (e.g., Unix socket)
		return r.RemoteAddr
	}

	return host
}

// RateLimitMiddlewareWithInstance creates a rate limiting middleware using an existing RateLimiter instance.
// This allows the RateLimiter to be managed externally (e.g., for proper shutdown).
func RateLimitMiddlewareWithInstance(limiter *RateLimiter) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var key string

			// Extract real client IP (handles proxies, strips port)
			clientIP := extractClientIP(r)

			// Create key based on configuration (use limiter's config)
			switch {
			case limiter.config.IPBased && limiter.config.PathBased:
				key = clientIP + ":" + r.URL.Path
			case limiter.config.IPBased:
				key = clientIP
			case limiter.config.PathBased:
				key = r.URL.Path
			default:
				key = "global"
			}

			// Check rate limit
			if !limiter.getLimiter(key).limiter.Allow() {
				w.Header().Set("X-RateLimit-Limit", "10")
				w.Header().Set("X-RateLimit-Remaining", "0")
				w.Header().Set("X-RateLimit-Reset", time.Now().Add(time.Second).Format(time.RFC3339))
				http.Error(w, "Too many requests", http.StatusTooManyRequests)

				return
			}

			// Add rate limit headers
			w.Header().Set("X-RateLimit-Limit", "10")
			w.Header().Set("X-RateLimit-Remaining", "9")
			w.Header().Set("X-RateLimit-Reset", time.Now().Add(time.Second).Format(time.RFC3339))

			next.ServeHTTP(w, r)
		})
	}
}
