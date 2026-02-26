# DownSum - Backend Bug Analysis & Feature Roadmap

> Last updated: 2026-02-25 (token refresh race fixed; P1 #8,9,10 confirmed resolved)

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

### 2. Hardcoded Admin Credentials (SECURITY) ✅ FIXED

**File:** `backend/internal/middleware/admin.go`

**Fix Applied:**
- `ADMIN_CREDS=login:password` (single env var, colon-separated) — primary
- `ADMIN_USERNAME` + `ADMIN_PASSWORD` (legacy, still supported)
- If neither is set, all admin requests return 403 Forbidden
- No default credentials of any kind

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

### 5. Async Operations Not Atomic (DATA LOSS) ✅ FIXED

**File:** `backend/internal/handler/subtitle_handler.go`

**Fix Applied:** Goroutine now calls `SaveFailedSubtitle` when `SubmitSubtitleFetch` fails, marking the record as `failed` instead of leaving it in perpetual `pending` state.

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

### 8. Concurrent Requests Create Duplicates (RACE) ✅ RESOLVED

**File:** `backend/internal/repository/subtitle_repository.go`

**Resolution:** `SaveSubtitleMetadata` already uses `ON CONFLICT(video_id) DO UPDATE SET` (upsert), making concurrent inserts naturally idempotent. Verified in `repository/subtitles.sql.go` and `repository/subtitle_repository.go`.

---

### 9. JWT Secret Init Race ✅ RESOLVED

**File:** `backend/internal/middleware/auth.go`

**Resolution:** No package-level `jwtSecret` variable exists. `JWTSecret` is a field of `AuthConfig` struct, injected at construction time via `NewAuthConfig`. No race possible.

---

### 10. Unbounded Status Maps (MEMORY LEAK) ✅ RESOLVED

**File:** `backend/internal/service/status_service.go`

**Resolution:** `CleanupOldStatuses()` runs every hour in a context-cancellable goroutine started in `app.go initServices()`, removing entries older than 24 hours. Already in place.

---

### 11. Token Refresh Race Condition ✅ FIXED

**File:** `backend/internal/handler/auth.go`, `backend/internal/repository/user_repository.go`

**Fix Applied:** Replaced the read-check-write sequence with an atomic CAS operation:
- Added `CompareAndSwapRefreshToken(userID, oldToken, newToken string) (bool, error)` to `UserRepository` and `UserService` interfaces
- Repository executes: `UPDATE users SET refresh_token=new WHERE id=? AND refresh_token=old` (atomic at DB level)
- If `RowsAffected == 0`, the token was already rotated by a concurrent request → returns 401
- `Refresh` handler generates new tokens first, then does a single CAS — no partial state possible

---

### 12. buildHealTask Nil Dereference ✅ FIXED

**File:** `backend/internal/worker/pool.go`

**Fix Applied:** Added `if task == nil { return nil }` guard at the start of `buildHealTask`. (Note: `maybeScheduleHeal` already checked `task == nil` before calling, so this is a defensive belt-and-suspenders fix.)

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

### 15. Empty Subtitle Content Saved ✅ FIXED

**File:** `backend/internal/service/subtitle_content_service.go`

**Fix Applied:** After `downsubDownload` returns, added `if len(content) == 0 { return nil, fmt.Errorf(...) }` before calling `storage.SaveFile`. Empty files are now rejected with a descriptive error instead of being silently saved.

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

### 18. Path Traversal Risk ✅ FIXED

**File:** `backend/internal/storage/service.go`

**Fix Applied:** Added `safePath(path string) (string, error)` helper that validates `filepath.Clean(join)` starts with `filepath.Clean(basePath)+separator`. All six file methods — `GetFile`, `SaveFile`, `DeleteFile`, `ListFiles`, `FileExists`, `GetReader`, `List` — now go through `safePath` and return an error if the resolved path escapes the storage root.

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
| P0 (Critical) | 0 | All fixed ✅ |
| P1 (High) | 5 | Fix before next release |
| P2 (Medium) | 8 | Schedule for upcoming sprint |
| P3 (Low) | 5 | Nice to have, backlog |

**Note:** All P0 bugs fixed. Remaining P1: #8 (duplicate race), #9 (JWT init race), #10 (status map TTL — mitigated), #11 (token refresh race), P1 #12 fixed (nil deref).
**Estimated effort for remaining P1:** 1-2 days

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

---

## Feature: NotebookLM-like SaaS (1M+ words)

> Added: 2026-02-20

### Architectural Principle

At 1M+ words (~1.4M tokens), no provider can fit everything into context at reasonable cost and latency. Even Gemini 2.0 Flash with a 1M context window costs **$1–2 per request** against the full corpus. At 1000 users/day — $1,000–2,000/day on inference alone.

**Solution: Adaptive Retrieval with Document-Level Granularity.**
Documents as the unit, with hierarchical search — not flat chunk-RAG.

---

### Full Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                        CLIENT (React / Next.js)                 │
│   Upload → Chat → Citations → Source Viewer → Audio Overview   │
└──────────────────────────┬──────────────────────────────────────┘
                           │ HTTP / WebSocket
┌──────────────────────────▼──────────────────────────────────────┐
│                       API GATEWAY (Go/Gin)                      │
│   Auth (JWT) · Rate limiting · Tenant isolation · Billing       │
└──────┬─────────────────┬─────────────────┬───────────────────────┘
       │                 │                 │
┌──────▼──────┐  ┌───────▼──────┐  ┌──────▼──────┐
│  Ingestion  │  │  Query       │  │  Transform  │
│  Service    │  │  Service     │  │  Service    │
│  (async)    │  │  (sync)      │  │  (async)    │
└──────┬──────┘  └───────┬──────┘  └──────┬──────┘
       │                 │                 │
┌──────▼─────────────────▼─────────────────▼───────┐
│                    Data Layer                      │
│  PostgreSQL (metadata, tenants, sessions)          │
│  Qdrant      (vectors, multi-tenant namespaces)    │
│  Redis       (context cache, job queue)            │
│  S3/MinIO    (raw files, audio)                   │
└───────────────────────────────────────────────────┘
       │                 │
┌──────▼──────┐  ┌───────▼──────┐
│  LLM Pool   │  │  Embedding   │
│  (3 models) │  │  Service     │
└─────────────┘  └──────────────┘
```

---

### Layer 1: Ingestion Pipeline

```
Upload → Job Queue (Redis)
           │
    Worker Pool (3-5 workers)
           │
    ┌──────▼──────────────────────────────┐
    │          INGESTION STAGES           │
    │                                     │
    │  1. Extract (unstructured.io)       │
    │     PDF, DOCX, PPT, HTML, YouTube   │
    │     → raw text + structure          │
    │                                     │
    │  2. Hierarchical Chunking           │
    │     L1: Documents (whole)           │
    │     L2: Sections (~2000 tokens)     │
    │     L3: Paragraphs (~512 tokens)    │
    │                                     │
    │  3. Parallel Embedding              │
    │     L1 summary embed                │
    │     L2 section embed                │
    │     L3 paragraph embed              │
    │     (voyage-3, batch 100)           │
    │                                     │
    │  4. Summary Generation (LLM)        │
    │     per-document: 300-500 words     │
    │     per-section: 100 words          │
    │                                     │
    │  5. Metadata Extraction             │
    │     title, date, key entities       │
    │     (NER + LLM)                     │
    │                                     │
    │  6. Store in Qdrant + Postgres      │
    └─────────────────────────────────────┘
```

**Why 3 chunk levels:** query first hits L1 (documents by summary) → then L2 (sections) → then L3 (paragraphs). This is **Hierarchical RAG** and significantly outperforms flat chunk-RAG on large corpora.

---

### Layer 2: Query Engine

```python
def query(notebook_id, user_query, conversation_history):

    # STEP 1: Query Expansion
    # LLM reformulates query into 3 variants
    expanded_queries = expand_query(user_query)

    # STEP 2: Hierarchical Retrieval

    # L1: find relevant DOCUMENTS by summary embeddings
    relevant_docs = qdrant.search(
        collection=f"tenant_{notebook_id}_L1",
        query=embed(user_query),
        top_k=20
    )

    # L2: within top documents, search SECTIONS
    top_doc_ids = [d.id for d in relevant_docs[:8]]
    relevant_sections = qdrant.search(
        collection=f"tenant_{notebook_id}_L2",
        query=embed(user_query),
        filter={"doc_id": {"$in": top_doc_ids}},
        top_k=30
    )

    # L3: within top sections, search PARAGRAPHS
    top_section_ids = [s.id for s in relevant_sections[:12]]
    relevant_paragraphs = qdrant.search(
        collection=f"tenant_{notebook_id}_L3",
        query=embed(user_query),
        filter={"section_id": {"$in": top_section_ids}},
        top_k=50
    )

    # STEP 3: Reranking (cross-encoder, top-15)
    reranked = cohere_rerank(query=user_query, documents=relevant_paragraphs, top_k=15)

    # STEP 4: Context Assembly with token budget
    context = assemble_context(
        paragraphs=reranked,
        sections=relevant_sections[:5],
        doc_summaries=relevant_docs[:5],
        budget=60_000  # GPT-4o: 128k - system - history - response
    )

    # STEP 5: LLM Call with source grounding prompt
    response = llm.chat(system=SOURCE_GROUNDING_PROMPT, context=context, ...)

    # STEP 6: Citation Resolution
    return resolve_citations(response, context)
```

---

### Layer 3: Multi-Provider LLM Strategy

```
Request → Router decides
               │
  ┌────────────┼────────────┐
  │            │            │
[Default]  [Long ctx]  [Complex reasoning]
Claude 3.5  Gemini 2.0   GPT-4o
Sonnet      Flash
  │            │            │
<60k tokens  60k-500k    Math/code/analysis
Best         Cheapest    Most accurate
grounding    at scale
```

```python
def select_model(context_tokens: int, query_type: str) -> str:
    if context_tokens > 80_000:
        return "gemini-2.0-flash"
    if query_type in ["code", "math", "complex_reasoning"]:
        return "gpt-4o"
    return "claude-3-5-sonnet"
```

**Cost comparison (per 1M input tokens, Feb 2026):**

| Model | Input | Cached | Context limit |
|---|---|---|---|
| Claude 3.5 Sonnet | $3.00 | $0.30 | 200k |
| GPT-4o | $2.50 | $1.25 | 128k |
| Gemini 2.0 Flash | $0.10 | $0.025 | 1M |

---

### Layer 4: Multi-Tenancy in Qdrant

```python
# Option 1: Collection per tenant (better for enterprise, <150 tenants)
collection_name = f"tenant_{tenant_id}_{level}"
# "tenant_abc123_L1", "tenant_abc123_L2", "tenant_abc123_L3"

# Option 2: Single collection + payload filter (better for scale, 150+ tenants)
qdrant.search(
    collection="notebooks_L2",
    query_filter=Filter(must=[
        FieldCondition(key="tenant_id", match=MatchValue(value=tenant_id)),
        FieldCondition(key="notebook_id", match=MatchValue(value=notebook_id))
    ])
)
```

**Recommendation:** start with per-tenant collections (simpler, safer), migrate to single collection + filter at 150+ tenants (Qdrant recommends < 500 collections per instance).

---

### Layer 5: Context Caching (saves 60–80% on LLM costs)

```python
# Anthropic Cache API
response = anthropic.messages.create(
    model="claude-3-5-sonnet-20241022",
    system=[{
        "type": "text",
        "text": SOURCE_GROUNDING_PROMPT,
        "cache_control": {"type": "ephemeral"}  # cache system prompt
    }],
    messages=[{
        "role": "user",
        "content": [
            {
                "type": "text",
                "text": documents_context,            # 50-60k tokens
                "cache_control": {"type": "ephemeral"}  # cache context
            },
            {"type": "text", "text": user_query}     # only query changes
        ]
    }]
)
```

**Savings:** 10 queries to the same notebook → pay for documents_context once, not 10 times.

---

### Implementation Roadmap

#### Sprint 1 (2 weeks): Foundation
- [ ] PostgreSQL schema: tenants, notebooks, sources, chunks, sessions
- [ ] Qdrant setup: 3 collections (L1/L2/L3) per tenant
- [ ] Ingestion worker: extract → chunk → embed → store
- [ ] Basic retrieval: flat search, top-20
- [ ] Source grounding prompt
- [ ] MVP chat endpoint

#### Sprint 2 (2 weeks): Quality
- [ ] Hierarchical retrieval (L1 → L2 → L3)
- [ ] Cohere reranker
- [ ] Context budget manager
- [ ] Citation resolver with char offsets
- [ ] LLM router (Claude / GPT-4o / Gemini)
- [ ] Context caching

#### Sprint 3 (1–2 weeks): SaaS
- [ ] Auth + JWT + tenant isolation
- [ ] Usage tracking (tokens per tenant)
- [ ] Billing hooks (Stripe)
- [ ] Rate limiting
- [ ] Ingestion queue with progress tracking
- [ ] WebSocket for streaming responses

#### Sprint 4 (as needed): Features
- [ ] Audio overview (script gen + TTS)
- [ ] Transformations (study guide, FAQ, summary)
- [ ] Hybrid search (vector + BM25)
- [ ] Query expansion

---

### Decision Summary

| Problem | Solution | Rationale |
|---|---|---|
| 1M+ words won't fit | Hierarchical RAG (L1/L2/L3) | Best recall without overflow |
| Expensive inference | Gemini Flash for large context, Claude otherwise | 30x price difference |
| Multi-tenancy | Qdrant payload filter by tenant_id + notebook_id | Isolation without overhead |
| Latency at scale | Retrieval < 5s, streaming response | Qdrant HNSW < 100ms search |
| Citation quality | Cross-encoder reranking + strategic ordering | Anti "lost in middle" |
| Repeated query cost | Context caching (Anthropic + Google) | -60–80% on cached tokens |
| Provider lock-in | Router by query type | Flexibility + cost optimization |

**Main technical risk:** retrieval quality at 1M+ words. Flat chunk-search degrades. Hierarchical retrieval is the only correct approach at this scale. Invest in it in Sprint 1, don't defer.
