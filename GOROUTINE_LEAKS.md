# Goroutine Leak Analysis

**Date:** 2026-01-29  
**Status:** ✅ ALL FIXED

---

## Summary

| Location | Severity | Status | Fix Commit |
|----------|----------|--------|------------|
| `storage/cache.go:49` | HIGH | ✅ Fixed | Added ctx/cancel + Stop() |
| `middleware/logging.go:80` | MEDIUM | ✅ Fixed | LoggingMiddlewareInstance with Stop() |
| `middleware/ratelimit.go:58` | MEDIUM | ✅ Fixed | Added ctx/cancel + Stop() |
| `service/status_service.go:203` | LOW | ✅ Fixed | Now started in initServices() |
| `worker/pool.go:333` | LOW | 🟢 Safe | Already had stop mechanism |

---

## 1. LRUCache Cleanup Goroutine (HIGH) 🔴

**File:** `backend/internal/storage/cache.go:49,168-175`

```go
func NewLRUCache(capacity int, maxSize int64) *LRUCache {
    cache := &LRUCache{...}
    go cache.startCleanup() // ← Started in constructor
    return cache
}

func (c *LRUCache) startCleanup() {
    ticker := time.NewTicker(time.Minute)
    defer ticker.Stop()
    for range ticker.C {  // ← Infinite loop, NO stop mechanism
        c.cleanup()
    }
}
```

**Problem:**
- Goroutine started in constructor
- Infinite `for range ticker.C` loop
- NO stop channel or context cancellation
- Leaks every time `NewLRUCache()` is called
- On hot reloads during development, accumulates goroutines

**Impact:**
- 1 goroutine per cache instance
- Cache instances created per storage initialization
- During development with air: leaks on every reload

**Fix:**
```go
type LRUCache struct {
    // ... existing fields ...
    ctx    context.Context
    cancel context.CancelFunc
}

func NewLRUCache(capacity int, maxSize int64) *LRUCache {
    ctx, cancel := context.WithCancel(context.Background())
    cache := &LRUCache{
        // ... existing fields ...
        ctx:    ctx,
        cancel: cancel,
    }
    go cache.startCleanup()
    return cache
}

func (c *LRUCache) startCleanup() {
    ticker := time.NewTicker(time.Minute)
    defer ticker.Stop()
    for {
        select {
        case <-c.ctx.Done():
            return
        case <-ticker.C:
            c.cleanup()
        }
    }
}

func (c *LRUCache) Stop() {
    if c.cancel != nil {
        c.cancel()
    }
}
```

---

## 2. LoggingMiddleware Stats Goroutine (MEDIUM) 🔴

**File:** `backend/internal/middleware/logging.go:80-99`

```go
func LoggingMiddleware(logger *zap.Logger) func(http.Handler) http.Handler {
    // ... metrics maps ...
    
    // Периодический вывод статистики
    go func() {  // ← Started when middleware created
        ticker := time.NewTicker(5 * time.Minute)
        defer ticker.Stop()
        for range ticker.C {  // ← Infinite loop, NO stop mechanism
            // ... log stats ...
        }
    }()
    // ...
}
```

**Problem:**
- Goroutine starts when `LoggingMiddleware()` is called
- Runs for lifetime of middleware
- NO stop mechanism
- Middleware created once per app startup, but still leaks on reloads

**Impact:**
- 1 goroutine per server instance
- Survives hot reloads if middleware is recreated

**Fix:**
```go
type loggingMiddleware struct {
    logger *zap.Logger
    ctx    context.Context
    cancel context.CancelFunc
    // ... metrics fields ...
}

func LoggingMiddleware(logger *zap.Logger) func(http.Handler) http.Handler {
    ctx, cancel := context.WithCancel(context.Background())
    lm := &loggingMiddleware{
        logger: logger,
        ctx:    ctx,
        cancel: cancel,
        // ...
    }
    
    go lm.statsReporter()
    
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            // ... existing logic ...
        })
    }
}

func (lm *loggingMiddleware) statsReporter() {
    ticker := time.NewTicker(5 * time.Minute)
    defer ticker.Stop()
    for {
        select {
        case <-lm.ctx.Done():
            return
        case <-ticker.C:
            // ... log stats ...
        }
    }
}

// Add to App.Shutdown() or create middleware cleanup
```

---

## 3. RateLimiter Cleanup Goroutine (MEDIUM) 🔴

**File:** `backend/internal/middleware/ratelimit.go:45-74`

```go
func NewRateLimiter(config *RateLimiterConfig) *RateLimiter {
    rl := &RateLimiter{
        config:        config,
        limiters:      make(map[string]*customLimiter),
        cleanupTicker: time.NewTicker(config.CleanupInterval),
    }
    go rl.cleanup()  // ← Started here
    return rl
}

func (rl *RateLimiter) cleanup() {
    for range rl.cleanupTicker.C {  // ← Infinite loop
        // ... cleanup old limiters ...
    }
}
```

**Problem:**
- Ticker created and stored in struct
- Goroutine started in constructor
- NO `Stop()` method to stop the ticker
- Goroutine leaks when RateLimiter is discarded

**Impact:**
- 1 goroutine per rate limiter instance
- Rate limiter created per middleware use
- Leaks on every server restart/reload

**Fix:**
```go
func (rl *RateLimiter) Stop() {
    if rl.cleanupTicker != nil {
        rl.cleanupTicker.Stop()
    }
}
```

And call it during shutdown, or use context:
```go
type RateLimiter struct {
    config *RateLimiterConfig
    limiters map[string]*customLimiter
    mu sync.RWMutex
    cleanupTicker *time.Ticker
    ctx context.Context
    cancel context.CancelFunc
}

func NewRateLimiter(config *RateLimiterConfig) *RateLimiter {
    ctx, cancel := context.WithCancel(context.Background())
    rl := &RateLimiter{
        config: config,
        limiters: make(map[string]*customLimiter),
        cleanupTicker: time.NewTicker(config.CleanupInterval),
        ctx: ctx,
        cancel: cancel,
    }
    go rl.cleanup()
    return rl
}

func (rl *RateLimiter) cleanup() {
    for {
        select {
        case <-rl.ctx.Done():
            return
        case <-rl.cleanupTicker.C:
            // ... cleanup ...
        }
    }
}

func (rl *RateLimiter) Stop() {
    rl.cancel()
    rl.cleanupTicker.Stop()
}
```

---

## 4. StatusService Cleanup (LOW) 🟡

**File:** `backend/internal/service/status_service.go:203-231`

```go
func (s *StatusService) CleanupOldStatuses(ctx context.Context, maxAge time.Duration) {
    ticker := time.NewTicker(1 * time.Hour)
    defer ticker.Stop()
    for {
        select {
        case <-ctx.Done():  // ← Has context support!
            return
        case <-ticker.C:
            // ... cleanup ...
        }
    }
}
```

**Status:** Method exists but **NEVER CALLED**

```bash
$ grep -r "CleanupOldStatuses(" backend/
# Only the definition, no calls found
```

**Problem:**
- Properly designed with context support
- But no one starts this goroutine
- Status maps grow unbounded (memory leak, not goroutine leak)

**Fix:** Start the cleanup in app initialization:
```go
// In backend/internal/app/app.go initServices():
func (app *App) initServices(cfg *config.Config) {
    // ... existing code ...
    app.statusSvc = service.NewStatusService(app.logger, app.storageSvc)
    
    // Start cleanup goroutine
    go app.statusSvc.CleanupOldStatuses(context.Background(), 24*time.Hour)
}
```

---

## 5. Worker Pool Heal Goroutine (SAFE) 🟢

**File:** `backend/internal/worker/pool.go:333-349`

```go
func (p *Pool) maybeScheduleHeal(task *Task, failure *TaskFailure) bool {
    // ... validation ...
    go func() {
        timer := time.NewTimer(delay)
        defer timer.Stop()
        select {
        case <-p.stop:       // ← Checks stop channel
            return
        case <-p.ctx.Done(): // ← Checks context
            return
        case <-timer.C:
            if err := p.SubmitTask(healTask); err != nil {
                // ... error handling ...
            }
        }
    }()
}
```

**Status:** ✅ SAFE

This goroutine has proper stop mechanisms:
- Listens to `p.stop` channel
- Listens to `p.ctx.Done()`
- Returns early if pool is shutting down

---

## Recommendations

### Immediate (P1)
1. **Fix LRUCache** - Add context cancellation to `startCleanup()`
2. **Fix RateLimiter** - Add `Stop()` method

### Short-term (P2)
3. **Fix LoggingMiddleware** - Add context support for stats goroutine
4. **Start StatusService cleanup** - Call `CleanupOldStatuses()` in app init

### Long-term (P3)
5. Add centralized lifecycle management for background goroutines
6. Consider using `github.com/oklog/run` or similar for group management

---

## Testing for Leaks

```go
// Add to integration tests
import "go.uber.org/goleak"

func TestMain(m *testing.M) {
    goleak.VerifyTestMain(m)
}

func TestNoGoroutineLeaks(t *testing.T) {
    before := runtime.NumGoroutine()
    
    // Run your test
    cache := storage.NewLRUCache(100, 1024*1024)
    // ... use cache ...
    cache.Stop() // After fix
    
    time.Sleep(100 * time.Millisecond) // Let goroutines exit
    
    after := runtime.NumGoroutine()
    if after > before {
        t.Errorf("Goroutine leak: %d > %d", after, before)
    }
}
```

---

## Fixes Applied ✅

### 1. LRUCache (`storage/cache.go`)
```go
type LRUCache struct {
    // ... existing fields ...
    ctx    context.Context
    cancel context.CancelFunc
}

func NewLRUCache(capacity int, maxSize int64) *LRUCache {
    ctx, cancel := context.WithCancel(context.Background())
    cache := &LRUCache{
        // ...
        ctx:    ctx,
        cancel: cancel,
    }
    go cache.startCleanup()
    return cache
}

func (c *LRUCache) startCleanup() {
    ticker := time.NewTicker(time.Minute)
    defer ticker.Stop()
    for {
        select {
        case <-c.ctx.Done():
            return
        case <-ticker.C:
            c.cleanup()
        }
    }
}

func (c *LRUCache) Stop() {
    if c.cancel != nil {
        c.cancel()
    }
}
```

### 2. RateLimiter (`middleware/ratelimit.go`)
```go
type RateLimiter struct {
    // ... existing fields ...
    ctx    context.Context
    cancel context.CancelFunc
}

func NewRateLimiter(config *RateLimiterConfig) *RateLimiter {
    ctx, cancel := context.WithCancel(context.Background())
    rl := &RateLimiter{
        // ...
        ctx:    ctx,
        cancel: cancel,
    }
    go rl.cleanup()
    return rl
}

func (rl *RateLimiter) Stop() {
    if rl.cancel != nil {
        rl.cancel()
    }
    if rl.cleanupTicker != nil {
        rl.cleanupTicker.Stop()
    }
}
```

### 3. LoggingMiddleware (`middleware/logging.go`)
```go
type LoggingMiddlewareInstance struct {
    ctx             context.Context
    cancel          context.CancelFunc
    requestCount    map[string]int64
    requestDuration map[string]time.Duration
    mu              sync.RWMutex
    logger          *zap.Logger
}

func (l *LoggingMiddlewareInstance) Stop() {
    if l.cancel != nil {
        l.cancel()
    }
}
```

### 4. StatusService Cleanup (`app/app.go`)
```go
func (app *App) initServices(cfg *config.Config) {
    app.statusSvc = service.NewStatusService(app.logger, app.storageSvc)
    
    // Start status cleanup goroutine
    app.statusCleanupCtx, app.statusCleanupCancel = context.WithCancel(context.Background())
    go app.statusSvc.CleanupOldStatuses(app.statusCleanupCtx, 24*time.Hour)
}
```

### 5. Shutdown Cleanup (`app/app.go`)
```go
func (app *App) Shutdown() error {
    // ... existing shutdown code ...
    
    if app.statusCleanupCancel != nil {
        app.statusCleanupCancel()
    }
    if app.rateLimiter != nil {
        app.rateLimiter.Stop()
    }
    if app.loggingMiddleware != nil {
        app.loggingMiddleware.Stop()
    }
    // ...
}
```
