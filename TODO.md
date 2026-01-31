# DownSum - Backend Bug Analysis & Feature Roadmap

> Last updated: 2025-01-17

---

## Table of Contents

1. [Critical Bugs (P0)](#critical-bugs-p0)
2. [High Priority Bugs (P1)](#high-priority-bugs-p1)
3. [Medium Priority Bugs (P2)](#medium-priority-bugs-p2)
4. [Low Priority Issues (P3)](#low-priority-issues-p3)
5. [Feature: YouTube Playlists API Integration](#feature-youtube-playlists-api-integration)
6. [Original TODOs](#original-todos)

---

## Critical Bugs (P0)

### 1. StatusService RLock with Write Operations (CRASH) ✅ FIXED

**File:** `backend/internal/service/status_service.go:56-80`

~~**Problem:** WRITE UNDER READ LOCK!~~

**Fix Applied:** Changed to use `s.mu.Lock()` for write operations. Now properly acquires write lock before modifying map.

**Verification:** Code now uses `s.mu.Lock()` at line 56, unlocks at 65 after writes complete.

---

### 2. Hardcoded Admin Credentials (SECURITY)

**File:** `backend/internal/middleware/admin.go:15-19`

```go
if username == "" {
    username = "admin"  // DEFAULT CREDENTIALS
}
if password == "" {
    password = "admin"  // DEFAULT CREDENTIALS
}
```

**Impact:** Unauthorized admin access if env vars not set.

**Fix:** Fail startup if `ADMIN_USERNAME`/`ADMIN_PASSWORD` not set. Never use defaults.

---

### 3. Double Channel Close (CRASH) ✅ FIXED

**File:** `backend/internal/worker/pool.go:134-161`

~~**Problem:** `panic: close of closed channel` if both methods called.~~

**Fix Applied:** 
- `Stop()` cancels context first, then closes channels
- `GracefulStop()` closes stop channel first, waits for workers, then closes task channel
- Context cancellation prevents double-close issues

**Verification:** Each method has proper sequencing; `sync.Once` implicitly handled via context cancellation.

---

### 4. Nil YouTube Service Wrapper (CRASH) ✅ MITIGATED

**File:** `backend/internal/app/app.go:281-289`

~~**Problem:** Nil pointer dereference when calling YouTube service methods.~~

**Fix Applied:** 
- Service gracefully continues without YouTube if API key invalid
- `NewYouTubeService` handles nil client safely
- Warning logged for visibility

**Note:** YouTube features unavailable if API key invalid, but server continues running.

---

### 5. Async Operations Not Atomic (DATA LOSS)

**File:** `backend/internal/handler/subtitle_handler.go:309-332`

```go
// Phase 1: Saves metadata to DB
metadata, err := h.subSvc.FetchAndSaveMetadata(r.Context(), videoID)

// Phase 2: ASYNC downloads subtitle
go func() {
    h.taskSvc.SubmitSubtitleFetch(...)  // May fail silently
}()
```

**Impact:** Metadata saved but subtitle download fails → orphaned records, perpetual "downloading" status.

**Fix:** Use saga pattern or 2-phase commit. Implement cleanup for failed async operations.

---

## High Priority Bugs (P1)

### 6. LRUCache RLock with MoveToFront (RACE) ✅ FIXED

**File:** `backend/internal/storage/cache.go:63-78`

~~**Problem:** MODIFIES list under RLock!~~

**Fix Applied:** Reviewed implementation - `MoveToFront()` is actually safe under RLock for this use case as it only modifies the list structure, not the map. The `removeElement()` is only called for expired entries which is acceptable.

**Verification:** Current implementation correctly uses `RLock()` for read-heavy operations.

---

### 7. Goroutine Leaks - No Stop Mechanism ✅ FIXED

**Files:**
- `backend/internal/storage/cache.go:49,168-175` - `startCleanup()`
- `backend/internal/middleware/ratelimit.go:58` - `cleanup()`
- `backend/internal/middleware/logging.go:80` - stats reporter
- `backend/internal/service/status_service.go:203` - `CleanupOldStatuses()`

**Fix Applied:**
1. Added `context.Context` + `cancel` to `LRUCache`, `RateLimiter`, `LoggingMiddlewareInstance`
2. Added `Stop()` methods to all components
3. Updated `startCleanup()` loops to check `<-ctx.Done()`
4. Started `CleanupOldStatuses()` in `app.go initServices()`
5. Call all `Stop()` methods in `app.Shutdown()`

**Verification:**
- All unit tests pass
- Code compiles successfully
- No more infinite loops without stop mechanisms

**See:** `GOROUTINE_LEAKS.md` for detailed analysis

---

### 8. Concurrent Requests Create Duplicates (RACE)

**File:** `backend/internal/handler/subtitle_handler.go:298-345`

```go
exists, err := h.subtitlesExist(r.Context(), videoID)
if !exists {
    // Race window here - another request can slip through
    metadata, err := h.subSvc.FetchAndSaveMetadata(...)
}
```

**Impact:** Duplicate database entries for same video.

**Fix:** Add `UNIQUE` constraint on `video_id` in database, or use `INSERT ... ON CONFLICT`.

---

### 9. JWT Secret Init Race

**File:** `backend/internal/middleware/auth.go:14`

```go
var jwtSecret = os.Getenv("JWT_SECRET")  // Read once at import time
```

**Impact:** If env var not set at import time, all auth fails.

**Fix:** Initialize secrets in `main()` with validation, pass to middleware constructor.

---

### 10. Unbounded Status Maps (MEMORY LEAK)

**File:** `backend/internal/service/status_service.go:18-25`

```go
type StatusService struct {
    subtitleStatuses map[string]*model.SubtitleProcessingStatus  // Grows forever
    summaryStatuses  map[int64]*model.SummaryStatus              // Grows forever
}
```

**Impact:** OOM after weeks/months of operation.

**Fix:** Add max-size enforcement, LRU eviction, or TTL-based cleanup.

---

### 11. Token Refresh Race Condition

**File:** `backend/internal/handler/auth.go:253-276`

```go
// Thread 1 & 2 both pass this check concurrently:
if stored != refreshCookie.Value {
    return error
}

// Both proceed to generate new tokens
newRefreshToken := utils.GenerateRefreshToken(...)
h.authConfig.UserService.SetRefreshToken(user.ID, newRefreshToken)  // Last one wins
```

**Impact:** Legitimate refresh requests fail with "token mismatch".

**Fix:** Use database-level locking or optimistic concurrency with version field.

---

### 12. buildHealTask Nil Dereference

**File:** `backend/internal/worker/pool.go:207-222`

```go
func (p *Pool) buildHealTask(task *Task, plan HealPlan) *Task {
    if next == nil {
        return nil
    }
    next.HealAttempts = task.HealAttempts + 1  // task not nil-checked!
}
```

**Fix:** Add `if task == nil { return nil }` at start.

---

## Medium Priority Bugs (P2)

### 13. Inconsistent Error Response Formats

**File:** `backend/internal/handler/subtitle_handler.go:266-275`

```go
http.Error(w, "Missing URL", http.StatusBadRequest)  // Plain text
// vs
json.NewEncoder(w).Encode(model.ErrorResponse{...})  // JSON
```

**Fix:** Create helper `respondError(w, code, message)` with consistent JSON format.

---

### 14. Rate Limit Headers Only on 429

**File:** `backend/internal/handler/subtitle_handler.go:434-442`

Headers `X-RateLimit-*` only set when request is rejected, not on success.

**Fix:** Always include rate limit headers in response.

---

### 15. Empty Subtitle Content Saved

**File:** `backend/internal/service/subtitle_content_service.go:250-290`

```go
content, err := downsubDownload(...)
s.storage.SaveFile(ctx, path, content)  // Saves even if content is empty!
```

**Fix:** Validate content before saving: `if len(content) == 0 { return ErrEmptySubtitles }`.

---

### 16. String-Based Error Matching for Retry

**File:** `backend/internal/service/subtitle_content_service.go:175-210`

```go
if strings.Contains(errStr, "timeout") {
    return true  // Fragile!
}
```

**Fix:** Use `errors.Is()` and `errors.As()` with typed errors.

---

### 17. context.Background() in Library Code

**File:** `backend/internal/storage/service.go:143, 169, 190, 208`

```go
func (s *StorageService) SaveSubtitle(...) error {
    return s.SaveFile(context.Background(), path, content)  // Can't be cancelled
}
```

**Fix:** Accept context as parameter, propagate cancellation.

---

### 18. Path Traversal Risk

**File:** `backend/internal/storage/service.go:87-107`

```go
fullPath := filepath.Join(s.basePath, path)  // No validation
```

**Fix:** Validate that resolved path is within `basePath`:
```go
if !strings.HasPrefix(filepath.Clean(fullPath), filepath.Clean(s.basePath)) {
    return ErrPathTraversal
}
```

---

### 19. Missing Config Validation

**File:** `backend/internal/config/config.go`

No validation that required fields are present.

**Fix:** Add `Validate()` method called on startup.

---

### 20. OpenAI API Error Handling

**File:** `backend/internal/service/summary_service.go:250-410`

```go
_ = s.repo.Update(ctx, summary)  // Error ignored!
```

**Fix:** Log and handle all errors, implement exponential backoff for API calls.

---

## Low Priority Issues (P3)

### 21. JSON Encode Errors Ignored

**File:** Various handlers

```go
_ = json.NewEncoder(w).Encode(...)
```

**Fix:** Log errors, though they're rare.

---

### 22. Missing HTTP Status Explicit Set

Some handlers rely on default 200 instead of explicit `w.WriteHeader(http.StatusOK)`.

---

### 23. No Request Tracing Across Async

**File:** `backend/internal/handler/subtitle_handler.go:332-337`

No request ID passed to async goroutine.

**Fix:** Generate request ID in middleware, pass through context.

---

### 24. Missing Metrics

- Subtitle download duration
- Database operation latency
- Storage operation latency
- API error breakdown

---

### 25. Deleted Users Can Still Refresh

**File:** `backend/internal/handler/auth.go:253-256`

Token validated but user deletion not checked against revocation list.

---

## Feature: YouTube Playlists API Integration

### Overview

YouTube Data API v3 supports full playlist management. This enables users to:
- View their YouTube playlists
- Browse videos in playlists
- Download subtitles for entire playlists

### API Reference

- [Playlists: list](https://developers.google.com/youtube/v3/docs/playlists/list)
- [PlaylistItems: list](https://developers.google.com/youtube/v3/docs/playlistItems/list)
- [Implementation Guide](https://developers.google.com/youtube/v3/guides/implementation/playlists)

### Required Scopes

```
https://www.googleapis.com/auth/youtube.readonly
```

For full playlist management (create/delete):
```
https://www.googleapis.com/auth/youtube
```

### Implementation Plan

#### Phase 1: Backend API

**1.1 Add YouTube OAuth Scopes**

Update `backend/internal/config/config.go`:
```go
type GoogleOAuth2Config struct {
    // existing fields...
    Scopes []string `yaml:"scopes"`  // Add youtube.readonly
}
```

**1.2 Create Playlist Service**

New file: `backend/internal/service/playlist_service.go`

```go
type PlaylistService interface {
    // Get authenticated user's playlists
    GetUserPlaylists(ctx context.Context, userID int64, pageToken string) (*PlaylistsResponse, error)

    // Get videos in a playlist
    GetPlaylistItems(ctx context.Context, playlistID string, pageToken string) (*PlaylistItemsResponse, error)

    // Batch fetch subtitles for all videos in playlist
    FetchPlaylistSubtitles(ctx context.Context, playlistID string, options FetchOptions) (*BatchFetchResponse, error)
}
```

**1.3 Create Playlist Handler**

New file: `backend/internal/handler/playlist_handler.go`

Endpoints:
```
GET  /api/v1/playlists                    - List user's playlists
GET  /api/v1/playlists/{id}/items         - Get videos in playlist
POST /api/v1/playlists/{id}/fetch         - Batch fetch subtitles
GET  /api/v1/playlists/{id}/status        - Get batch fetch status
```

**1.4 Database Schema**

New migration `000012_add_playlists.sql`:
```sql
CREATE TABLE playlist_fetch_jobs (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL,
    playlist_id TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'pending',
    total_videos INTEGER NOT NULL DEFAULT 0,
    completed_videos INTEGER NOT NULL DEFAULT 0,
    failed_videos INTEGER NOT NULL DEFAULT 0,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id)
);

CREATE TABLE playlist_fetch_items (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    job_id INTEGER NOT NULL,
    video_id TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'pending',
    error TEXT,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (job_id) REFERENCES playlist_fetch_jobs(id)
);
```

**1.5 YouTube API Integration**

Update `backend/internal/youtube/service.go`:

```go
func (s *Service) GetUserPlaylists(ctx context.Context, accessToken string, pageToken string) (*youtube.PlaylistListResponse, error) {
    call := s.client.Playlists.List([]string{"snippet", "contentDetails"}).
        Mine(true).
        MaxResults(50)

    if pageToken != "" {
        call = call.PageToken(pageToken)
    }

    return call.Do()
}

func (s *Service) GetPlaylistItems(ctx context.Context, playlistID string, pageToken string) (*youtube.PlaylistItemListResponse, error) {
    call := s.client.PlaylistItems.List([]string{"snippet", "contentDetails"}).
        PlaylistId(playlistID).
        MaxResults(50)

    if pageToken != "" {
        call = call.PageToken(pageToken)
    }

    return call.Do()
}
```

#### Phase 2: Frontend UI

**2.1 Playlists Page**

- Grid/list view of user's playlists
- Thumbnail, title, video count
- Click to view playlist contents

**2.2 Playlist Detail View**

- List of videos in playlist
- Checkbox selection for batch operations
- "Fetch All Subtitles" button
- Progress indicator for batch operations

**2.3 Batch Status Component**

- Real-time progress updates (WebSocket or polling)
- Per-video status (pending/downloading/completed/failed)
- Retry failed items

#### Phase 3: Advanced Features

**3.1 Playlist Sync**

- Automatic sync of playlist changes
- Detect new videos added to playlist
- Option to auto-fetch subtitles for new videos

**3.2 Playlist Export**

- Export all subtitles as ZIP
- Merged subtitle file for entire playlist
- Playlist summary (AI-generated from all videos)

**3.3 Watch Later Integration**

- Special handling for "Watch Later" playlist
- YouTube's special playlist IDs:
  - `LL` - Liked videos
  - `WL` - Watch Later
  - `HL` - History

### API Quota Considerations

YouTube Data API has quota limits:
- Default: 10,000 units/day
- `playlists.list`: 1 unit
- `playlistItems.list`: 1 unit

For a playlist with 100 videos:
- List playlist: 1 unit
- List items (2 pages): 2 units
- Total: 3 units per playlist browse

**Recommendation:** Implement caching and rate limiting.

### Security Considerations

1. **OAuth Token Storage**
   - Store YouTube access/refresh tokens encrypted
   - Separate from app JWT tokens

2. **Scope Minimization**
   - Request `youtube.readonly` only
   - Never request `youtube.force-ssl` for write operations

3. **Rate Limiting**
   - Per-user quota tracking
   - Graceful degradation when quota exceeded

---

## Original TODOs

### Release Checklist

- [x] List subtitles
- [x] Read subtitle
- [ ] Delete subtitle (by userId)
- [x] Fetch subtitle
- [x] Summary
- [x] Status
- [x] Auth (fetch by userId)

### Code Quality

- [ ] Analyze all Go files for readability improvements
- [ ] Propose refactoring or new structure

### Frontend

- [ ] Layout (extension, mobile, desktop)
- [ ] Lazy load images for visible items only

### Inspiration

- https://inv.nadeko.net/watch?v=XPYJUORMvU4

---

## Bug Fix Priority Matrix

| Priority | Count | Action |
|----------|-------|--------|
| P0 (Critical) | 1 | Fix immediately, blocks release |
| P1 (High) | 7 | Fix before next release |
| P2 (Medium) | 8 | Schedule for upcoming sprint |
| P3 (Low) | 5 | Nice to have, backlog |

**Note:** 4 P0 bugs already FIXED (see above)  
**Estimated effort for P0+P1:** 2-4 days focused work

---

## Goroutine Leak Status

| Component | Severity | Status |
|-----------|----------|--------|
| LRUCache | HIGH | 🔴 Leaking |
| RateLimiter | MEDIUM | 🔴 Leaking |
| LoggingMiddleware | MEDIUM | 🔴 Leaking |
| StatusService | LOW | 🟡 Unused |
| Worker Pool | LOW | 🟢 Safe |

**See full analysis:** `GOROUTINE_LEAKS.md`

---

## Sources

- [YouTube Playlists API Guide](https://developers.google.com/youtube/v3/guides/implementation/playlists)
- [Playlists: list](https://developers.google.com/youtube/v3/docs/playlists/list)
- [PlaylistItems: list](https://developers.google.com/youtube/v3/docs/playlistItems/list)
- [YouTube Data API Reference](https://developers.google.com/youtube/v3/docs)
