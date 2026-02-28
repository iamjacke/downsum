package middleware

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"sync"
	"time"

	"go.uber.org/zap"
)

// userContextKey is an unexported type for context keys in this package.
type userContextKey string

const (
	// userIDContextKey is the context key for user ID.
	userIDContextKey userContextKey = "user_id"
	// userTierContextKey is the context key for user tier.
	userTierContextKey userContextKey = "user_tier"
)

// UserTier represents the subscription tier of a user
type UserTier string

const (
	// TierFree represents the free subscription tier.
	TierFree       UserTier = "free"
	// TierBasic represents the basic subscription tier.
	TierBasic      UserTier = "basic"
	// TierPro represents the professional subscription tier.
	TierPro        UserTier = "pro"
	// TierEnterprise represents the enterprise subscription tier.
	TierEnterprise UserTier = "enterprise"
)

// TimeWindow represents a rate limiting time window
type TimeWindow string

const (
	// WindowSecond represents a one-second rate limiting window.
	WindowSecond TimeWindow = "second"
	// WindowMinute represents a one-minute rate limiting window.
	WindowMinute TimeWindow = "minute"
	// WindowHour represents a one-hour rate limiting window.
	WindowHour   TimeWindow = "hour"
	// WindowDay represents a one-day rate limiting window.
	WindowDay    TimeWindow = "day"
)

// Duration returns the duration for a time window
func (w TimeWindow) Duration() time.Duration {
	switch w {
	case WindowSecond:
		return time.Second
	case WindowMinute:
		return time.Minute
	case WindowHour:
		return time.Hour
	case WindowDay:
		return 24 * time.Hour
	default:
		return time.Minute
	}
}

// RateLimitConfig defines rate limits for a specific operation
type RateLimitConfig struct {
	// Requests per window
	PerSecond int `json:"per_second" yaml:"per_second"`
	PerMinute int `json:"per_minute" yaml:"per_minute"`
	PerHour   int `json:"per_hour" yaml:"per_hour"`
	PerDay    int `json:"per_day" yaml:"per_day"`
	// Burst allows temporary spikes above the rate
	BurstMultiplier float64 `json:"burst_multiplier" yaml:"burst_multiplier"`
}

// TierLimits defines rate limits for different user tiers
type TierLimits struct {
	Free       RateLimitConfig `json:"free" yaml:"free"`
	Basic      RateLimitConfig `json:"basic" yaml:"basic"`
	Pro        RateLimitConfig `json:"pro" yaml:"pro"`
	Enterprise RateLimitConfig `json:"enterprise" yaml:"enterprise"`
}

// OperationLimits defines limits for different API operations
type OperationLimits struct {
	// General API limits
	API TierLimits `json:"api" yaml:"api"`
	// AI generation limits (more restrictive due to cost)
	AIGeneration TierLimits `json:"ai_generation" yaml:"ai_generation"`
	// Subtitle fetch limits
	SubtitleFetch TierLimits `json:"subtitle_fetch" yaml:"subtitle_fetch"`
	// Deep summary limits (expensive operation)
	DeepSummary TierLimits `json:"deep_summary" yaml:"deep_summary"`
	// Streaming requests
	Streaming TierLimits `json:"streaming" yaml:"streaming"`
}

// DefaultOperationLimits returns sensible defaults aligned with OpenRouter limits
func DefaultOperationLimits() OperationLimits {
	return OperationLimits{
		API: TierLimits{
			Free:       RateLimitConfig{PerSecond: 2, PerMinute: 30, PerHour: 300, PerDay: 1000, BurstMultiplier: 1.5},
			Basic:      RateLimitConfig{PerSecond: 5, PerMinute: 100, PerHour: 1000, PerDay: 5000, BurstMultiplier: 2.0},
			Pro:        RateLimitConfig{PerSecond: 10, PerMinute: 300, PerHour: 3000, PerDay: 20000, BurstMultiplier: 2.0},
			Enterprise: RateLimitConfig{PerSecond: 50, PerMinute: 1000, PerHour: 10000, PerDay: 100000, BurstMultiplier: 3.0},
		},
		// AI generation aligned with OpenRouter: 20 RPM for free, higher for paid
		AIGeneration: TierLimits{
			Free:       RateLimitConfig{PerSecond: 1, PerMinute: 10, PerHour: 50, PerDay: 50, BurstMultiplier: 1.2},
			Basic:      RateLimitConfig{PerSecond: 1, PerMinute: 20, PerHour: 200, PerDay: 1000, BurstMultiplier: 1.5},
			Pro:        RateLimitConfig{PerSecond: 2, PerMinute: 60, PerHour: 500, PerDay: 5000, BurstMultiplier: 2.0},
			Enterprise: RateLimitConfig{PerSecond: 5, PerMinute: 200, PerHour: 2000, PerDay: 20000, BurstMultiplier: 2.0},
		},
		SubtitleFetch: TierLimits{
			Free:       RateLimitConfig{PerSecond: 1, PerMinute: 5, PerHour: 20, PerDay: 50, BurstMultiplier: 1.5},
			Basic:      RateLimitConfig{PerSecond: 2, PerMinute: 20, PerHour: 100, PerDay: 500, BurstMultiplier: 2.0},
			Pro:        RateLimitConfig{PerSecond: 5, PerMinute: 50, PerHour: 300, PerDay: 2000, BurstMultiplier: 2.0},
			Enterprise: RateLimitConfig{PerSecond: 10, PerMinute: 100, PerHour: 1000, PerDay: 10000, BurstMultiplier: 2.0},
		},
		DeepSummary: TierLimits{
			Free:       RateLimitConfig{PerSecond: 0, PerMinute: 2, PerHour: 10, PerDay: 20, BurstMultiplier: 1.0},
			Basic:      RateLimitConfig{PerSecond: 1, PerMinute: 5, PerHour: 30, PerDay: 100, BurstMultiplier: 1.5},
			Pro:        RateLimitConfig{PerSecond: 1, PerMinute: 15, PerHour: 100, PerDay: 500, BurstMultiplier: 2.0},
			Enterprise: RateLimitConfig{PerSecond: 2, PerMinute: 30, PerHour: 300, PerDay: 2000, BurstMultiplier: 2.0},
		},
		Streaming: TierLimits{
			Free:       RateLimitConfig{PerSecond: 1, PerMinute: 5, PerHour: 20, PerDay: 50, BurstMultiplier: 1.0},
			Basic:      RateLimitConfig{PerSecond: 2, PerMinute: 10, PerHour: 60, PerDay: 200, BurstMultiplier: 1.5},
			Pro:        RateLimitConfig{PerSecond: 3, PerMinute: 30, PerHour: 200, PerDay: 1000, BurstMultiplier: 2.0},
			Enterprise: RateLimitConfig{PerSecond: 5, PerMinute: 60, PerHour: 500, PerDay: 5000, BurstMultiplier: 2.0},
		},
	}
}

// GetLimitsForTier returns the rate limit config for a specific tier
func (t TierLimits) GetLimitsForTier(tier UserTier) RateLimitConfig {
	switch tier {
	case TierBasic:
		return t.Basic
	case TierPro:
		return t.Pro
	case TierEnterprise:
		return t.Enterprise
	default:
		return t.Free
	}
}

// WindowCounter tracks request counts within a time window
type WindowCounter struct {
	Count     int64
	WindowEnd time.Time
}

// UserRateLimitState tracks all rate limit windows for a user
type UserRateLimitState struct {
	UserID     string
	Tier       UserTier
	Windows    map[TimeWindow]*WindowCounter
	LastAccess time.Time
	mu         sync.Mutex
}

// NewUserRateLimitState creates a new rate limit state for a user
func NewUserRateLimitState(userID string, tier UserTier) *UserRateLimitState {
	return &UserRateLimitState{
		UserID:     userID,
		Tier:       tier,
		Windows:    make(map[TimeWindow]*WindowCounter),
		LastAccess: time.Now(),
	}
}

// CheckAndIncrement checks if request is allowed and increments counters
func (s *UserRateLimitState) CheckAndIncrement(limits RateLimitConfig) (allowed bool, retryAfter time.Duration, info *RateLimitInfo) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	s.LastAccess = now

	info = &RateLimitInfo{
		Limits:    make(map[TimeWindow]int),
		Remaining: make(map[TimeWindow]int),
		Reset:     make(map[TimeWindow]time.Time),
	}

	// Check each time window
	windowChecks := []struct {
		window TimeWindow
		limit  int
	}{
		{WindowSecond, limits.PerSecond},
		{WindowMinute, limits.PerMinute},
		{WindowHour, limits.PerHour},
		{WindowDay, limits.PerDay},
	}

	// Calculate burst allowance
	burstMultiplier := limits.BurstMultiplier
	if burstMultiplier < 1.0 {
		burstMultiplier = 1.0
	}

	// First pass: populate all limits info (before any early returns)
	for _, check := range windowChecks {
		if check.limit == 0 {
			continue // Skip disabled windows
		}

		counter := s.getOrCreateWindow(check.window, now)

		info.Limits[check.window] = check.limit
		info.Remaining[check.window] = check.limit - int(counter.Count)
		info.Reset[check.window] = counter.WindowEnd

		if info.Remaining[check.window] < 0 {
			info.Remaining[check.window] = 0
		}
	}

	// Second pass: check limits and potentially return early
	for _, check := range windowChecks {
		if check.limit == 0 {
			continue
		}

		counter := s.getOrCreateWindow(check.window, now)
		burstLimit := int(float64(check.limit) * burstMultiplier)

		// Check if over limit (considering burst)
		if counter.Count >= int64(burstLimit) {
			retryAfter = time.Until(counter.WindowEnd)
			if retryAfter < time.Second {
				retryAfter = time.Second
			}

			return false, retryAfter, info
		}
	}

	// All checks passed, increment counters
	for _, check := range windowChecks {
		if check.limit == 0 {
			continue
		}

		counter := s.getOrCreateWindow(check.window, now)
		counter.Count++

		info.Remaining[check.window] = check.limit - int(counter.Count)
		if info.Remaining[check.window] < 0 {
			info.Remaining[check.window] = 0
		}
	}

	return true, 0, info
}

// getOrCreateWindow gets or creates a window counter, resetting if expired
func (s *UserRateLimitState) getOrCreateWindow(window TimeWindow, now time.Time) *WindowCounter {
	counter, exists := s.Windows[window]
	if !exists || now.After(counter.WindowEnd) {
		// Create new window
		counter = &WindowCounter{
			Count:     0,
			WindowEnd: now.Add(window.Duration()),
		}
		s.Windows[window] = counter
	}

	return counter
}

// RateLimitInfo contains rate limit information for headers
type RateLimitInfo struct {
	Limits    map[TimeWindow]int
	Remaining map[TimeWindow]int
	Reset     map[TimeWindow]time.Time
}

// UserRateLimiter provides per-user rate limiting with multiple time windows
type UserRateLimiter struct {
	limits        OperationLimits
	states        map[string]*UserRateLimitState
	mu            sync.RWMutex
	logger        *zap.Logger
	cleanupTicker *time.Ticker
	ctx           context.Context
	cancel        context.CancelFunc

	// Function to get user ID from request
	getUserID func(r *http.Request) string
	// Function to get user tier from request
	getUserTier func(r *http.Request) UserTier
}

// UserRateLimiterConfig configures the user rate limiter
type UserRateLimiterConfig struct {
	Limits          OperationLimits
	CleanupInterval time.Duration
	GetUserID       func(r *http.Request) string
	GetUserTier     func(r *http.Request) UserTier
}

// NewUserRateLimiter creates a new per-user rate limiter
func NewUserRateLimiter(cfg UserRateLimiterConfig, logger *zap.Logger) *UserRateLimiter {
	ctx, cancel := context.WithCancel(context.Background())

	cleanupInterval := cfg.CleanupInterval
	if cleanupInterval == 0 {
		cleanupInterval = 10 * time.Minute
	}

	getUserID := cfg.GetUserID
	if getUserID == nil {
		getUserID = defaultGetUserID
	}

	getUserTier := cfg.GetUserTier
	if getUserTier == nil {
		getUserTier = defaultGetUserTier
	}

	rl := &UserRateLimiter{
		limits:        cfg.Limits,
		states:        make(map[string]*UserRateLimitState),
		logger:        logger,
		cleanupTicker: time.NewTicker(cleanupInterval),
		ctx:           ctx,
		cancel:        cancel,
		getUserID:     getUserID,
		getUserTier:   getUserTier,
	}

	go rl.cleanup()

	return rl
}

// cleanup removes inactive user states
func (rl *UserRateLimiter) cleanup() {
	for {
		select {
		case <-rl.ctx.Done():
			return
		case <-rl.cleanupTicker.C:
			rl.mu.Lock()

			threshold := time.Now().Add(-1 * time.Hour)
			for userID, state := range rl.states {
				if state.LastAccess.Before(threshold) {
					delete(rl.states, userID)
				}
			}
			rl.mu.Unlock()
		}
	}
}

// Stop gracefully stops the rate limiter
func (rl *UserRateLimiter) Stop() {
	if rl.cancel != nil {
		rl.cancel()
	}

	if rl.cleanupTicker != nil {
		rl.cleanupTicker.Stop()
	}
}

// getState gets or creates the rate limit state for a user
func (rl *UserRateLimiter) getState(userID string, tier UserTier) *UserRateLimitState {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	state, exists := rl.states[userID]
	if !exists {
		state = NewUserRateLimitState(userID, tier)
		rl.states[userID] = state
	} else if state.Tier != tier {
		// Tier changed, update it
		state.Tier = tier
	}

	return state
}

// CheckLimit checks if a request is within rate limits
func (rl *UserRateLimiter) CheckLimit(r *http.Request, operation string) (allowed bool, retryAfter time.Duration, info *RateLimitInfo) {
	userID := rl.getUserID(r)
	tier := rl.getUserTier(r)

	state := rl.getState(userID, tier)

	// Get limits for this operation
	var limits RateLimitConfig

	switch operation {
	case "ai_generation":
		limits = rl.limits.AIGeneration.GetLimitsForTier(tier)
	case "subtitle_fetch":
		limits = rl.limits.SubtitleFetch.GetLimitsForTier(tier)
	case "deep_summary":
		limits = rl.limits.DeepSummary.GetLimitsForTier(tier)
	case "streaming":
		limits = rl.limits.Streaming.GetLimitsForTier(tier)
	default:
		limits = rl.limits.API.GetLimitsForTier(tier)
	}

	allowed, retryAfter, info = state.CheckAndIncrement(limits)

	if !allowed && rl.logger != nil {
		rl.logger.Warn("rate limit exceeded",
			zap.String("user_id", userID),
			zap.String("tier", string(tier)),
			zap.String("operation", operation),
			zap.Duration("retry_after", retryAfter),
		)
	}

	return allowed, retryAfter, info
}

// GetUserStats returns current rate limit stats for a user
func (rl *UserRateLimiter) GetUserStats(userID string) map[string]interface{} {
	rl.mu.RLock()
	state, exists := rl.states[userID]
	rl.mu.RUnlock()

	if !exists {
		return nil
	}

	state.mu.Lock()
	defer state.mu.Unlock()

	stats := map[string]interface{}{
		"user_id":     userID,
		"tier":        state.Tier,
		"last_access": state.LastAccess,
		"windows":     make(map[string]interface{}),
	}

	for window, counter := range state.Windows {
		stats["windows"].(map[string]interface{})[string(window)] = map[string]interface{}{
			"count":      counter.Count,
			"window_end": counter.WindowEnd,
			"remaining":  time.Until(counter.WindowEnd).Seconds(),
		}
	}

	return stats
}

// Middleware creates HTTP middleware for rate limiting a specific operation
func (rl *UserRateLimiter) Middleware(operation string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			allowed, retryAfter, info := rl.CheckLimit(r, operation)

			// Set rate limit headers
			setRateLimitHeaders(w, info)

			if !allowed {
				w.Header().Set("Retry-After", strconv.Itoa(int(retryAfter.Seconds())))
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusTooManyRequests)
				_ = json.NewEncoder(w).Encode(map[string]interface{}{
					"error":       "rate limit exceeded",
					"retry_after": retryAfter.Seconds(),
					"message":     fmt.Sprintf("Please retry after %v", retryAfter.Round(time.Second)),
				})

				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// setRateLimitHeaders sets standard rate limit headers
func setRateLimitHeaders(w http.ResponseWriter, info *RateLimitInfo) {
	if info == nil {
		return
	}

	// Use minute window for standard headers (most common)
	if limit, ok := info.Limits[WindowMinute]; ok {
		w.Header().Set("X-RateLimit-Limit", strconv.Itoa(limit))
	}

	if remaining, ok := info.Remaining[WindowMinute]; ok {
		w.Header().Set("X-RateLimit-Remaining", strconv.Itoa(remaining))
	}

	if reset, ok := info.Reset[WindowMinute]; ok {
		w.Header().Set("X-RateLimit-Reset", strconv.FormatInt(reset.Unix(), 10))
	}

	// Add detailed headers for each window

	for window, limit := range info.Limits {
		w.Header().Set(fmt.Sprintf("X-RateLimit-%s-Limit", window), strconv.Itoa(limit))
	}

	for window, remaining := range info.Remaining {
		w.Header().Set(fmt.Sprintf("X-RateLimit-%s-Remaining", window), strconv.Itoa(remaining))
	}
}

// Default functions for getting user ID and tier
func defaultGetUserID(r *http.Request) string {
	// Try to get from context (set by auth middleware)
	if userID, ok := r.Context().Value(userIDContextKey).(string); ok && userID != "" {
		return userID
	}
	// Fall back to IP address
	return getClientIP(r)
}

func defaultGetUserTier(r *http.Request) UserTier {
	// Try to get from context (set by auth middleware)
	if tier, ok := r.Context().Value(userTierContextKey).(UserTier); ok {
		return tier
	}

	if tierStr, ok := r.Context().Value(userTierContextKey).(string); ok {
		return UserTier(tierStr)
	}

	return TierFree
}

func getClientIP(r *http.Request) string {
	// Check X-Forwarded-For header (for reverse proxies)
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		// Take the first IP in the list
		for i := 0; i < len(xff); i++ {
			if xff[i] == ',' {
				return xff[:i]
			}
		}

		return xff
	}

	// Check X-Real-IP header
	if xri := r.Header.Get("X-Real-IP"); xri != "" {
		return xri
	}

	// Fall back to RemoteAddr
	return r.RemoteAddr
}

// OpenRouterLimiter provides rate limiting specifically for OpenRouter API calls
type OpenRouterLimiter struct {
	*UserRateLimiter
	freeModelLimits TierLimits
}

// NewOpenRouterLimiter creates a rate limiter aligned with OpenRouter's limits
func NewOpenRouterLimiter(logger *zap.Logger, getUserID func(r *http.Request) string, getUserTier func(r *http.Request) UserTier) *OpenRouterLimiter {
	// OpenRouter limits:
	// Free (no credits): 50 requests/day, 20 requests/minute
	// Free (with $10+ credits): 1000 requests/day, 20 requests/minute
	// Paid: Dynamic based on balance ($1 = 1 RPS, max 500 RPS)
	limits := OperationLimits{
		API: TierLimits{
			// Free without credits
			Free: RateLimitConfig{
				PerSecond:       1,
				PerMinute:       20,
				PerHour:         50,
				PerDay:          50,
				BurstMultiplier: 1.0,
			},
			// With $10+ credits
			Basic: RateLimitConfig{
				PerSecond:       2,
				PerMinute:       20,
				PerHour:         200,
				PerDay:          1000,
				BurstMultiplier: 1.2,
			},
			// Higher paid tiers (dynamic based on balance)
			Pro: RateLimitConfig{
				PerSecond:       10,
				PerMinute:       100,
				PerHour:         1000,
				PerDay:          10000,
				BurstMultiplier: 1.5,
			},
			Enterprise: RateLimitConfig{
				PerSecond:       100,
				PerMinute:       500,
				PerHour:         5000,
				PerDay:          50000,
				BurstMultiplier: 2.0,
			},
		},
	}

	// Copy API limits to other operations as baseline
	limits.AIGeneration = limits.API
	limits.SubtitleFetch = limits.API
	limits.DeepSummary = limits.API
	limits.Streaming = limits.API

	cfg := UserRateLimiterConfig{
		Limits:          limits,
		CleanupInterval: 10 * time.Minute,
		GetUserID:       getUserID,
		GetUserTier:     getUserTier,
	}

	return &OpenRouterLimiter{
		UserRateLimiter: NewUserRateLimiter(cfg, logger),
		freeModelLimits: limits.API,
	}
}
