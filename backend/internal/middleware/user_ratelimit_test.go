package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"go.uber.org/zap"
)

func TestUserRateLimitState_CheckAndIncrement(t *testing.T) {
	state := NewUserRateLimitState("user-123", TierFree)

	limits := RateLimitConfig{
		PerSecond:       2,
		PerMinute:       10,
		PerHour:         100,
		PerDay:          1000,
		BurstMultiplier: 1.5,
	}

	// First request should be allowed
	allowed, _, info := state.CheckAndIncrement(limits)
	if !allowed {
		t.Error("first request should be allowed")
	}

	if info.Remaining[WindowMinute] != 9 {
		t.Errorf("expected 9 remaining, got %d", info.Remaining[WindowMinute])
	}

	// Second request should be allowed
	allowed, _, info = state.CheckAndIncrement(limits)
	if !allowed {
		t.Error("second request should be allowed")
	}

	if info.Remaining[WindowMinute] != 8 {
		t.Errorf("expected 8 remaining, got %d", info.Remaining[WindowMinute])
	}
}

func TestUserRateLimitState_ExceedsLimit(t *testing.T) {
	state := NewUserRateLimitState("user-123", TierFree)

	limits := RateLimitConfig{
		PerSecond:       0, // Disable per-second
		PerMinute:       3,
		PerHour:         100,
		PerDay:          1000,
		BurstMultiplier: 1.0, // No burst
	}

	// Use up all requests
	for i := 0; i < 3; i++ {
		allowed, _, _ := state.CheckAndIncrement(limits)
		if !allowed {
			t.Errorf("request %d should be allowed", i+1)
		}
	}

	// Next request should be rejected
	allowed, retryAfter, _ := state.CheckAndIncrement(limits)
	if allowed {
		t.Error("4th request should be rejected")
	}

	if retryAfter < time.Second {
		t.Errorf("retry after should be at least 1s, got %v", retryAfter)
	}
}

func TestUserRateLimitState_BurstMultiplier(t *testing.T) {
	state := NewUserRateLimitState("user-123", TierFree)

	limits := RateLimitConfig{
		PerSecond:       0,
		PerMinute:       10,
		PerHour:         100,
		PerDay:          1000,
		BurstMultiplier: 2.0, // 2x burst allows 20 requests
	}

	// Should allow up to 20 requests (10 * 2.0 burst)
	for i := 0; i < 20; i++ {
		allowed, _, _ := state.CheckAndIncrement(limits)
		if !allowed {
			t.Errorf("request %d should be allowed with burst", i+1)
		}
	}

	// 21st request should be rejected
	allowed, _, _ := state.CheckAndIncrement(limits)
	if allowed {
		t.Error("21st request should be rejected (exceeds burst)")
	}
}

func TestUserRateLimitState_WindowReset(t *testing.T) {
	state := NewUserRateLimitState("user-123", TierFree)

	limits := RateLimitConfig{
		PerSecond:       0,
		PerMinute:       2,
		PerHour:         100,
		PerDay:          1000,
		BurstMultiplier: 1.0,
	}

	// Use up all requests
	state.CheckAndIncrement(limits)
	state.CheckAndIncrement(limits)

	// Manually expire the minute window
	state.mu.Lock()
	if counter, exists := state.Windows[WindowMinute]; exists {
		counter.WindowEnd = time.Now().Add(-1 * time.Second)
	}
	state.mu.Unlock()

	// Next request should be allowed (window reset)
	allowed, _, _ := state.CheckAndIncrement(limits)
	if !allowed {
		t.Error("request should be allowed after window reset")
	}
}

func TestUserRateLimiter_DifferentTiers(t *testing.T) {
	logger := zap.NewNop()

	limits := DefaultOperationLimits()
	cfg := UserRateLimiterConfig{
		Limits: limits,
		GetUserID: func(r *http.Request) string {
			return r.Header.Get("X-User-ID")
		},
		GetUserTier: func(r *http.Request) UserTier {
			return UserTier(r.Header.Get("X-User-Tier"))
		},
	}

	rl := NewUserRateLimiter(cfg, logger)
	defer rl.Stop()

	// Test Free tier
	freeReq := httptest.NewRequest("GET", "/", nil)
	freeReq.Header.Set("X-User-ID", "free-user")
	freeReq.Header.Set("X-User-Tier", string(TierFree))

	allowed, _, info := rl.CheckLimit(freeReq, "api")
	if !allowed {
		t.Error("free tier first request should be allowed")
	}

	if info.Limits[WindowMinute] != 30 {
		t.Errorf("free tier minute limit should be 30, got %d", info.Limits[WindowMinute])
	}

	// Test Pro tier
	proReq := httptest.NewRequest("GET", "/", nil)
	proReq.Header.Set("X-User-ID", "pro-user")
	proReq.Header.Set("X-User-Tier", string(TierPro))

	allowed, _, info = rl.CheckLimit(proReq, "api")
	if !allowed {
		t.Error("pro tier first request should be allowed")
	}

	if info.Limits[WindowMinute] != 300 {
		t.Errorf("pro tier minute limit should be 300, got %d", info.Limits[WindowMinute])
	}
}

func TestUserRateLimiter_DifferentOperations(t *testing.T) {
	logger := zap.NewNop()

	limits := DefaultOperationLimits()
	cfg := UserRateLimiterConfig{
		Limits: limits,
		GetUserID: func(r *http.Request) string {
			// Use different user IDs to test each operation independently
			return r.Header.Get("X-User-ID")
		},
		GetUserTier: func(_ *http.Request) UserTier {
			return TierFree
		},
	}

	rl := NewUserRateLimiter(cfg, logger)
	defer rl.Stop()

	// Test API limits with user1
	apiReq := httptest.NewRequest("GET", "/", nil)
	apiReq.Header.Set("X-User-ID", "user-api")

	_, _, apiInfo := rl.CheckLimit(apiReq, "api")
	if apiInfo.Limits[WindowDay] != 1000 {
		t.Errorf("free API daily limit should be 1000, got %d", apiInfo.Limits[WindowDay])
	}

	// Test AI generation limits with user2 (independent state)
	aiReq := httptest.NewRequest("GET", "/", nil)
	aiReq.Header.Set("X-User-ID", "user-ai")

	_, _, aiInfo := rl.CheckLimit(aiReq, "ai_generation")
	if aiInfo.Limits[WindowDay] != 50 {
		t.Errorf("free AI daily limit should be 50, got %d", aiInfo.Limits[WindowDay])
	}

	// Test deep summary limits with user3 (independent state)
	deepReq := httptest.NewRequest("GET", "/", nil)
	deepReq.Header.Set("X-User-ID", "user-deep")

	_, _, deepInfo := rl.CheckLimit(deepReq, "deep_summary")
	if deepInfo.Limits[WindowDay] != 20 {
		t.Errorf("free deep summary daily limit should be 20, got %d", deepInfo.Limits[WindowDay])
	}
}

func TestUserRateLimiter_SharedCountersAcrossOperations(t *testing.T) {
	// Test that counters are shared per-user across operations
	// This prevents abuse by switching between operation types
	logger := zap.NewNop()

	limits := OperationLimits{
		API: TierLimits{
			Free: RateLimitConfig{PerSecond: 5, PerMinute: 10, PerHour: 100, PerDay: 1000, BurstMultiplier: 1.0},
		},
		AIGeneration: TierLimits{
			Free: RateLimitConfig{PerSecond: 2, PerMinute: 5, PerHour: 50, PerDay: 100, BurstMultiplier: 1.0},
		},
	}

	cfg := UserRateLimiterConfig{
		Limits: limits,
		GetUserID: func(_ *http.Request) string {
			return "shared-user"
		},
		GetUserTier: func(_ *http.Request) UserTier {
			return TierFree
		},
	}

	rl := NewUserRateLimiter(cfg, logger)
	defer rl.Stop()

	req := httptest.NewRequest("GET", "/", nil)

	// Make API calls (limit: 5/second)
	for i := 0; i < 3; i++ {
		allowed, _, _ := rl.CheckLimit(req, "api")
		if !allowed {
			t.Errorf("API call %d should be allowed", i+1)
		}
	}

	// Counter is now at 3
	// AI generation per-second limit is 2, so it should be rate limited
	allowed, _, info := rl.CheckLimit(req, "ai_generation")
	if allowed {
		t.Error("AI generation should be rate limited (counter > ai per-second limit)")
	}

	// But we can still see the correct limits in info
	if info.Limits[WindowSecond] != 2 {
		t.Errorf("AI per-second limit should be 2, got %d", info.Limits[WindowSecond])
	}
}

func TestUserRateLimiter_Middleware(t *testing.T) {
	logger := zap.NewNop()

	limits := OperationLimits{
		API: TierLimits{
			Free: RateLimitConfig{
				PerSecond:       0,
				PerMinute:       2,
				PerHour:         100,
				PerDay:          1000,
				BurstMultiplier: 1.0,
			},
		},
	}

	cfg := UserRateLimiterConfig{
		Limits: limits,
		GetUserID: func(_ *http.Request) string {
			return "test-user"
		},
		GetUserTier: func(_ *http.Request) UserTier {
			return TierFree
		},
	}

	rl := NewUserRateLimiter(cfg, logger)
	defer rl.Stop()

	handler := rl.Middleware("api")(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	// First two requests should succeed
	for i := 0; i < 2; i++ {
		req := httptest.NewRequest("GET", "/", nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Errorf("request %d should succeed, got %d", i+1, rec.Code)
		}
	}

	// Third request should be rate limited
	req := httptest.NewRequest("GET", "/", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusTooManyRequests {
		t.Errorf("request 3 should be rate limited, got %d", rec.Code)
	}

	// Check headers
	if rec.Header().Get("Retry-After") == "" {
		t.Error("Retry-After header should be set")
	}

	if rec.Header().Get("X-RateLimit-Remaining") != "0" {
		t.Errorf("X-RateLimit-Remaining should be 0, got %s", rec.Header().Get("X-RateLimit-Remaining"))
	}
}

func TestUserRateLimiter_ConcurrentAccess(t *testing.T) {
	logger := zap.NewNop()

	limits := OperationLimits{
		API: TierLimits{
			Free: RateLimitConfig{
				PerSecond:       100,
				PerMinute:       1000,
				PerHour:         10000,
				PerDay:          100000,
				BurstMultiplier: 1.0,
			},
		},
	}

	cfg := UserRateLimiterConfig{
		Limits: limits,
		GetUserID: func(_ *http.Request) string {
			return "test-user"
		},
		GetUserTier: func(_ *http.Request) UserTier {
			return TierFree
		},
	}

	rl := NewUserRateLimiter(cfg, logger)
	defer rl.Stop()

	var wg sync.WaitGroup

	numGoroutines := 100
	requestsPerGoroutine := 10

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			for j := 0; j < requestsPerGoroutine; j++ {
				req := httptest.NewRequest("GET", "/", nil)
				rl.CheckLimit(req, "api")
			}
		}()
	}

	wg.Wait()

	// Verify state is consistent
	stats := rl.GetUserStats("test-user")
	if stats == nil {
		t.Error("user stats should exist")
	}
}

func TestUserRateLimiter_Cleanup(t *testing.T) {
	logger := zap.NewNop()

	limits := DefaultOperationLimits()
	cfg := UserRateLimiterConfig{
		Limits:          limits,
		CleanupInterval: 100 * time.Millisecond,
		GetUserID: func(r *http.Request) string {
			return r.Header.Get("X-User-ID")
		},
		GetUserTier: func(_ *http.Request) UserTier {
			return TierFree
		},
	}

	rl := NewUserRateLimiter(cfg, logger)
	defer rl.Stop()

	// Create a user state
	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set("X-User-ID", "temp-user")
	rl.CheckLimit(req, "api")

	// Verify state exists
	if rl.GetUserStats("temp-user") == nil {
		t.Error("user state should exist")
	}

	// Manually set last access to old time
	rl.mu.Lock()
	if state, exists := rl.states["temp-user"]; exists {
		state.LastAccess = time.Now().Add(-2 * time.Hour)
	}
	rl.mu.Unlock()

	// Wait for cleanup
	time.Sleep(200 * time.Millisecond)

	// State should be cleaned up
	if rl.GetUserStats("temp-user") != nil {
		t.Error("user state should be cleaned up")
	}
}

func TestOpenRouterLimiter(t *testing.T) {
	logger := zap.NewNop()

	rl := NewOpenRouterLimiter(logger, nil, nil)
	defer rl.Stop()

	// Test free tier limits align with OpenRouter
	req := httptest.NewRequest("GET", "/", nil)
	req = req.WithContext(context.WithValue(req.Context(), userTierContextKey, TierFree))

	_, _, info := rl.CheckLimit(req, "api")

	// OpenRouter free: 50/day, 20/minute
	if info.Limits[WindowDay] != 50 {
		t.Errorf("OpenRouter free daily limit should be 50, got %d", info.Limits[WindowDay])
	}

	if info.Limits[WindowMinute] != 20 {
		t.Errorf("OpenRouter free minute limit should be 20, got %d", info.Limits[WindowMinute])
	}
}

func TestTierLimits_GetLimitsForTier(t *testing.T) {
	tierLimits := TierLimits{
		Free:       RateLimitConfig{PerMinute: 10},
		Basic:      RateLimitConfig{PerMinute: 50},
		Pro:        RateLimitConfig{PerMinute: 200},
		Enterprise: RateLimitConfig{PerMinute: 1000},
	}

	tests := []struct {
		tier     UserTier
		expected int
	}{
		{TierFree, 10},
		{TierBasic, 50},
		{TierPro, 200},
		{TierEnterprise, 1000},
		{UserTier("unknown"), 10}, // Should default to Free
	}

	for _, tt := range tests {
		config := tierLimits.GetLimitsForTier(tt.tier)
		if config.PerMinute != tt.expected {
			t.Errorf("tier %s should have %d per minute, got %d", tt.tier, tt.expected, config.PerMinute)
		}
	}
}

func TestWindowDuration(t *testing.T) {
	tests := []struct {
		window   TimeWindow
		expected time.Duration
	}{
		{WindowSecond, time.Second},
		{WindowMinute, time.Minute},
		{WindowHour, time.Hour},
		{WindowDay, 24 * time.Hour},
		{TimeWindow("unknown"), time.Minute}, // Default
	}

	for _, tt := range tests {
		if tt.window.Duration() != tt.expected {
			t.Errorf("window %s should have duration %v, got %v", tt.window, tt.expected, tt.window.Duration())
		}
	}
}

func TestGetClientIP(t *testing.T) {
	tests := []struct {
		name       string
		headers    map[string]string
		remoteAddr string
		expected   string
	}{
		{
			name:       "X-Forwarded-For single IP",
			headers:    map[string]string{"X-Forwarded-For": "192.168.1.1"},
			remoteAddr: "10.0.0.1:12345",
			expected:   "192.168.1.1",
		},
		{
			name:       "X-Forwarded-For multiple IPs",
			headers:    map[string]string{"X-Forwarded-For": "192.168.1.1, 10.0.0.2, 10.0.0.3"},
			remoteAddr: "10.0.0.1:12345",
			expected:   "192.168.1.1",
		},
		{
			name:       "X-Real-IP",
			headers:    map[string]string{"X-Real-IP": "192.168.1.1"},
			remoteAddr: "10.0.0.1:12345",
			expected:   "192.168.1.1",
		},
		{
			name:       "Fallback to RemoteAddr",
			headers:    map[string]string{},
			remoteAddr: "10.0.0.1:12345",
			expected:   "10.0.0.1:12345",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/", nil)

			req.RemoteAddr = tt.remoteAddr

			for k, v := range tt.headers {
				req.Header.Set(k, v)
			}

			ip := getClientIP(req)
			if ip != tt.expected {
				t.Errorf("expected %s, got %s", tt.expected, ip)
			}
		})
	}
}
