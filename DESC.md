# DownSum Project Description

## Overview

**DownSum** is a comprehensive YouTube subtitle downloading and AI-powered summarization platform. It extracts subtitles from YouTube videos, stores them, and generates AI summaries using modern language models with RAG (Retrieval-Augmented Generation) capabilities.

**Last Updated:** 2026-01-29  
**Lines of Code:** ~53K Go, ~130 TSX/TS files  
**Go Files:** 262  
**Frontend Components:** 19 UI components + 4 RAG components

---

## Architecture

The project follows a modular multi-tier architecture:

```
┌─────────────────┐  ┌─────────────────┐  ┌─────────────────┐
│   Chrome Ext    │  │  React Frontend │  │   Go Backend    │
│   (Manifest V3) │  │ (Vite + React)  │  │   (Chi Router)  │
└────────┬────────┘  └────────┬────────┘  └────────┬────────┘
         │                    │                    │
         └────────────────────┴────────────────────┘
                              │
                    ┌─────────┴─────────┐
                    │     Services      │
                    │  - Subtitle DL    │
                    │  - AI Summary     │
                    │  - RAG Search     │
                    └─────────┬─────────┘
                              │
          ┌───────────────────┼───────────────────┐
          │                   │                   │
    ┌─────▼─────┐     ┌──────▼─────┐    ┌───────▼──────┐
    │  SQLite/  │     │  Qdrant    │    │     S3/      │
    │ PostgreSQL│     │  (Vector)  │    │ Local Storage│
    └───────────┘     └────────────┘    └──────────────┘
```

---

## Components

### 1. Backend (`/backend`)

**Technology Stack:**
- **Language:** Go 1.24+
- **Router:** Chi (chi/v5)
- **Database:** SQLite (modernc.org/sqlite) with PostgreSQL support
- **Migrations:** Goose
- **Documentation:** Swagger (swaggo)
- **gRPC:** Internal services communication (port 50051)
- **Observability:** Prometheus metrics, Zap logging

**Key Features:**
- RESTful API with JWT authentication (access/refresh tokens via HTTP-only cookies)
- Google OAuth2 authentication with YouTube API scopes
- Async worker pool with priority queues and retry logic
- AI-powered summarization (OpenAI, OpenRouter providers)
- **RAG (Retrieval-Augmented Generation)** with:
  - Vector search (Qdrant)
  - Semantic chunking with multiple strategies
  - Hybrid search (vector + BM25)
  - Re-ranking service
  - Contextual enrichment
  - Smart chunking with language detection
  - Embedding caching
- Multi-language support (i18n)
- Rate limiting middleware
- RBAC (Role-Based Access Control) system
- Admin panel with basic auth

**Directory Structure:**
```
backend/
├── cmd/                    # CLI entry points
│   ├── server/            # Main HTTP/gRPC server
│   ├── gentoken/          # Token generation utility
│   └── storage_inspect/   # Storage diagnostics
├── config/                # YAML configuration
├── internal/
│   ├── app/              # Application initialization
│   ├── config/           # Configuration structs
│   ├── handler/          # HTTP handlers (REST API)
│   ├── service/          # Business logic layer
│   ├── repository/       # Data access layer
│   ├── middleware/       # HTTP middleware (auth, rate limit, CORS)
│   ├── model/            # Domain models
│   ├── db/               # Database queries (sqlc)
│   ├── worker/           # Background task worker pool
│   ├── storage/          # File storage (local/S3), cache, vector store
│   ├── youtube/          # YouTube API client
│   ├── grpcserver/       # gRPC service implementation
│   ├── utils/            # JWT, crypto, validators
│   └── tests/            # Integration and E2E tests
├── pkg/                  # Shared packages
└── docs/                 # Swagger documentation
```

### 2. Frontend (`/frontend`)

**Technology Stack:**
- **Framework:** React 18 + TypeScript
- **Build Tool:** Vite 5
- **UI Components:** Radix UI primitives + Tailwind CSS
- **Icons:** Lucide React
- **Testing:** Vitest + React Testing Library
- **State Management:** React Context (AuthContext)

**Key Features:**
- Responsive web interface with dark/light theme
- Real-time subtitle status polling
- Markdown rendering for summaries
- Playlist management UI
- User settings panel
- Chrome Extension build target

**Directory Structure:**
```
frontend/
├── components/           # React components
│   ├── ui/              # shadcn/ui components (19 components)
│   ├── rag/             # RAG-specific components
│   │   ├── ChunksViewer.tsx
│   │   ├── DeepSummaryForm.tsx
│   │   ├── RagPanel.tsx
│   │   └── RagSearchBox.tsx
│   ├── theme-provider.tsx
│   └── SummaryPanel.tsx
├── hooks/               # Custom React hooks
│   ├── use-deep-summary.ts
│   ├── use-rag-chunks.ts
│   └── use-rag-search.ts
├── contexts/            # React contexts (Auth)
├── lib/                 # Utility functions
├── web/                 # Next.js web app (experimental)
├── styles/              # Tailwind styles
├── *.config.ts          # Vite, Tailwind, TypeScript configs
└── package.json
```

### 3. Chrome Extension (`/extension`)

- Manifest V3 compliant
- Built from frontend source (`npm run build-ext`)
- Permissions: activeTab, clipboard, scripting, tabs
- Popup interface for quick subtitle access

### 4. Python Utilities (`/utils`, `/youtube-transcript-api`)

- Subtitle downloading scripts
- Token encryption utilities (`encrypt_post_token.py`)
- YouTube transcript extraction fallback

---

## Core Workflows

### Subtitle Download Flow
```
1. User submits YouTube URL
2. Backend validates URL and extracts video ID
3. Metadata fetched from YouTube API (sync)
4. Subtitle download queued in worker pool (async)
5. Client polls for status updates via /api/v1/status
6. Downloaded subtitle stored (local/S3)
```

### AI Summarization Flow
```
1. User requests summary for subtitle
2. Content chunked using smart chunking (token-aware)
3. Embeddings generated (OpenAI text-embedding-3-small)
4. Embeddings cached for reuse
5. Semantic search for relevant chunks (RAG)
6. Hybrid search (vector + BM25) for better retrieval
7. Re-ranking for result quality
8. Contextual enrichment with surrounding chunks
9. LLM generates summary with grounded citations
10. Result cached and returned
```

### Authentication Flow
```
1. User logs in via Google OAuth
2. Backend issues JWT access token (short-lived) + refresh token (long-lived)
3. Tokens stored in HTTP-only cookies
4. Refresh endpoint rotates tokens securely
5. RBAC middleware checks permissions for protected routes
```

---

## Configuration

Backend uses YAML configuration files:
- `config/dev.yaml` - Development
- `config/prod.yaml` - Production

Key configuration sections:
- `app` - Application metadata
- `server` - HTTP/gRPC server settings
- `database` - SQLite/PostgreSQL connection
- `storage` - Local/S3 storage with LRU cache
- `auth` - JWT secrets, OAuth credentials
- `ai` - AI provider config (OpenAI/OpenRouter)
- `rag` - Vector store (Qdrant), embedding, chunking settings
- `youtube` - YouTube Data API key
- `rate_limit` - Per-user rate limiting

---

## Database Schema

Primary entities:
- `users` - User accounts with OAuth info
- `subtitles` - Subtitle metadata (video_id, title, author, etc.)
- `summaries` - AI-generated summaries with tier (base/deep)
- `chunks` - RAG document chunks with embeddings
- `youtube_tokens` - OAuth tokens for YouTube API access
- `api_usage_logs` - Rate limiting and billing tracking
- `prompt_templates` - Customizable AI prompts
- `user_settings` - Per-user preferences
- `rbac_permissions` - Role-based access control

---

## API Endpoints (v1)

**Authentication:**
- `POST /api/v1/auth/google` - Google OAuth login
- `POST /api/v1/auth/refresh` - Token refresh
- `POST /api/v1/auth/logout` - Logout

**Subtitles:**
- `GET /api/v1/subtitles` - List user's subtitles
- `POST /api/v1/subtitles/fetch` - Fetch new subtitle (async)
- `GET /api/v1/subtitles/{id}` - Get subtitle content
- `DELETE /api/v1/subtitles/{id}` - Delete subtitle

**Summaries:**
- `POST /api/v1/summaries` - Create summary (async)
- `GET /api/v1/summaries/{id}` - Get summary

**RAG (Retrieval-Augmented Generation):**
- `POST /api/v1/rag/subtitles/{id}/index` - Index subtitle for RAG
- `GET /api/v1/rag/subtitles/{id}/chunks` - Get indexed chunks
- `POST /api/v1/rag/search` - Semantic search with hybrid retrieval
- `POST /api/v1/rag/summaries/base` - Generate base tier summary
- `GET /api/v1/rag/summaries/base/{id}` - Get base summary
- `POST /api/v1/rag/summaries/deep` - Generate deep tier summary
- `GET /api/v1/rag/summaries/{id}/citations` - Get summary citations
- `POST /api/v1/rag/process/{id}` - Process subtitle for RAG

**Playlists:**
- `GET /api/v1/playlists` - List user's YouTube playlists
- `GET /api/v1/playlists/{id}/items` - Get playlist videos
- `POST /api/v1/playlists/{id}/fetch` - Batch fetch subtitles

**Admin:**
- `GET /admin/stats` - System statistics
- `GET /admin/users` - User management

**gRPC:**
- `DownloadSubtitles` - Streaming subtitle download
- `GetSubtitleContent` - Get parsed subtitle content

---

## Development Workflow

**Prerequisites:**
- Go 1.24+
- Node.js 18+
- Python 3.8+
- `just` command runner

**Common Commands:**
```bash
just dev              # Start full dev environment
just watch-backend    # Backend with hot reload (air)
just dev-frontend     # Frontend dev server
just build-frontend   # Production build
just backend-test     # Run Go tests
```

---

## Deployment

- Backend compiles to single binary
- Frontend builds to static files
- Supports SQLite (single node) and PostgreSQL (multi-node)
- S3-compatible storage support
- Containerized deployment ready (Docker/Railway)

---

## Known Issues & Technical Debt

### Fixed Issues (Previously Critical)

1. **StatusService RLock with Write Operations** ✅ FIXED
   - Changed from `RLock()` to `Lock()` for write operations
   - File: `backend/internal/service/status_service.go`

2. **Double Channel Close** ✅ FIXED
   - Added context cancellation and proper shutdown sequence
   - Uses `sync.Once` pattern implicitly via context
   - File: `backend/internal/worker/pool.go`

3. **LRUCache RLock with MoveToFront** ✅ FIXED
   - Now uses `RLock()` correctly (read-only for Get)
   - File: `backend/internal/storage/cache.go`

4. **Nil YouTube Service Wrapper** ✅ MITIGATED
   - Service continues without YouTube if API key invalid
   - Warns but doesn't crash
   - File: `backend/internal/app/app.go:281-289`

### Remaining Issues

#### Security (P1)

1. **Hardcoded Admin Credentials** ⚠️ PARTIAL
   - Default credentials "admin"/"admin" in development mode
   - File: `backend/internal/middleware/admin.go:14-19`
   - **Risk:** Unauthorized admin access if env vars not set in production
   - **Fix:** Remove defaults, require explicit env vars

#### Concurrency (P1)

2. **Token Refresh Race Condition** ⚠️ ACTIVE
   - Multiple concurrent refresh requests can cause token mismatch
   - File: `backend/internal/handler/auth.go:276-296`
   - **Risk:** Legitimate users logged out unexpectedly
   - **Fix:** Add database-level locking or optimistic concurrency

#### Goroutine Leaks (P1) ✅ FIXED

3. **LRUCache Cleanup Goroutine** ✅ FIXED
   - Added `ctx/cancel` to struct, `Stop()` method
   - File: `backend/internal/storage/cache.go`

4. **RateLimiter Cleanup Goroutine** ✅ FIXED
   - Added `ctx/cancel` to struct, `Stop()` method
   - File: `backend/internal/middleware/ratelimit.go`

5. **LoggingMiddleware Stats Goroutine** ✅ FIXED
   - Created `LoggingMiddlewareInstance` with `Stop()` method
   - File: `backend/internal/middleware/logging.go`

6. **StatusService Cleanup** ✅ FIXED
   - Now started in `initServices()` with proper context
   - File: `backend/internal/app/app.go`

#### Code Quality (P2)

7. **JWT Secret Init at Import Time** ⚠️ ACTIVE
   - `var jwtSecret = os.Getenv("JWT_SECRET")` at package level
   - File: `backend/internal/middleware/auth.go:15`
   - **Risk:** Empty secret if env not loaded at import time
   - **Fix:** Initialize in `NewAuthConfig()` with validation

8. **Unbounded Status Maps** ⚠️ ACTIVE
   - `subtitleStatuses` and `summaryStatuses` grow without limit
   - File: `backend/internal/service/status_service.go:24-26`
   - **Risk:** OOM after long runtime
   - **Mitigation:** Cleanup goroutine now started in `initServices()`

#### Data Consistency (P2)

6. **Async Operations Not Atomic** ⚠️ ACTIVE
   - Metadata saved before async subtitle fetch
   - File: `backend/internal/handler/subtitle_handler.go`
   - **Risk:** Orphaned records if fetch fails
   - **Mitigation:** Status tracking + periodic cleanup

#### API Design (P3)

7. **Inconsistent Error Response Formats**
   - Mix of plain text and JSON error responses
   - File: Various handlers
   - **Fix:** Standardize on JSON error responses

8. **Rate Limit Headers Only on 429**
   - Headers not included on successful responses
   - **Fix:** Always include rate limit headers

---

## Recent Major Updates

### RAG Integration (Completed)
- ✅ Vector search with Qdrant
- ✅ Semantic chunking with multiple strategies
- ✅ Hybrid search (BM25 + vector)
- ✅ Re-ranking service
- ✅ Embedding cache
- ✅ Contextual enrichment
- ✅ Smart chunking with language detection
- ✅ Grounded generation with citations
- ✅ Deep summary tier

## Future Roadmap

- [ ] Fix remaining P1 security and concurrency issues
- [ ] Add comprehensive request tracing
- [ ] Implement playlist auto-sync
- [ ] Enhanced metrics and monitoring
- [ ] Multi-modal RAG (video frames)
- [ ] Mobile application

---

## License

Private project - All rights reserved.
