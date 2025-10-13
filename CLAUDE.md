# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

**DownSum** is a YouTube subtitle downloading and summarization platform with three main components:
1. **Go Backend** - RESTful API server for subtitle management and AI summarization
2. **React Frontend** - Web UI built with Vite, React, and Tailwind CSS
3. **Chrome Extension** - Browser extension for quick access to subtitle viewing

The system downloads YouTube subtitles, stores them locally or in S3, and generates AI-powered summaries using OpenAI.

## Development Commands

### Prerequisites
- Python 3.8+
- Node.js v18+
- Go 1.23+
- [just](https://github.com/casey/just) (command runner)
- yt-dlp (auto-installed via justfile)

### Essential Commands

```bash
# Start full dev environment (backend + frontend)
just dev

# Backend only
just dev-backend          # Run backend server
just watch-backend        # Run backend with hot-reload (air)
just backend-test         # Run all Go tests

# Frontend only
just dev-frontend         # Start frontend dev server
just build-frontend       # Build frontend for production

# Chrome Extension
just build-extension      # Build extension assets
just watch-extension      # Watch and rebuild extension on changes

# Utilities
just generate-swagger     # Generate Swagger/OpenAPI docs
just help                 # List all available commands
```

### Running Tests

```bash
# Run all backend tests
cd backend && go test ./...

# Run specific test package
cd backend && go test ./internal/handler -v

# Run specific test
cd backend && go test ./internal/handler -run TestAuthHandler

# Run benchmarks
cd backend && go test ./internal/tests/benchmarks -bench=. -benchmem
```

## Architecture

### Backend Structure (Go)

**Main Entry Point**: [`backend/cmd/server/main.go`](backend/cmd/server/main.go)

**Layered Architecture**:
1. **Handler Layer** (`internal/handler/`) - HTTP request handlers
2. **Service Layer** (`internal/service/`) - Business logic
3. **Repository Layer** (`internal/repository/`) - Data access
4. **Worker Pool** (`internal/worker/`) - Async task processing

**Key Components**:

- **Worker Pool System** ([`internal/worker/pool.go`](backend/internal/worker/pool.go))
  - Concurrent task processing with priority queues
  - Exponential backoff retry logic
  - Task types: `TaskTypeFetch` for subtitle downloads
  - Handlers in [`internal/worker/handlers.go`](backend/internal/worker/handlers.go)

- **Subtitle Processing Flow**:
  1. Client requests subtitle via `/api/v1/fetch/{url}`
  2. Task submitted to worker pool
  3. Worker executes Python script (`short-en-retry.py`) to download subtitles
  4. Results stored in SQLite + local storage/S3
  5. Status tracked via `StateManager` ([`internal/service/state.go`](backend/internal/service/state.go))

- **Retry System** (see [`RETRY_README.md`](backend/RETRY_README.md))
  - Network errors automatically retried with exponential backoff
  - Python script has built-in retry logic (30s, 60s, 120s timeouts)
  - Go service wrapper: `GetSubtitlePyOutputWithRetry` in [`internal/service/subtitle_content_service.go`](backend/internal/service/subtitle_content_service.go)

- **Storage Abstraction** ([`internal/storage/service.go`](backend/internal/storage/service.go))
  - Supports local filesystem and S3 (Supabase)
  - LRU cache for frequently accessed subtitles
  - Configured via `storage.type` in config (dev: local, prod: s3)

- **Database**
  - SQLite with sqlc-generated queries
  - Migrations in [`backend/db/migrations/`](backend/db/migrations/)
  - Main tables: `subtitles`, `summaries`, `users`, `prompt_templates`, `user_settings`

- **Authentication**
  - Google OAuth2 via [`internal/handler/auth.go`](backend/internal/handler/auth.go)
  - JWT tokens with refresh token support
  - Middleware: [`internal/middleware/auth.go`](backend/internal/middleware/auth.go)

### Configuration

Configs are in [`backend/config/`](backend/config/):
- **dev.yaml** - Development (local storage, debug logging)
- **prod.yaml** - Production (S3 storage, optimized settings)

Environment determined by `APP_ENV` variable (defaults to development).

Key config sections:
```yaml
server:        # HTTP server settings
database:      # SQLite path
storage:       # Local or S3 configuration
youtube:       # Retry/timeout settings for subtitle fetching
rate_limit:    # API rate limiting
google_oauth2: # OAuth credentials
```

### Frontend Structure (React + TypeScript)

- Built with Vite + React 18
- Tailwind CSS + shadcn/ui components ([`frontend/components/ui/`](frontend/components/ui/))
- Main config: [`frontend/vite.config.ts`](frontend/vite.config.ts)
- Build outputs to `frontend/dist/`

### Chrome Extension

- Manifest V3 extension in [`extension/`](extension/)
- Popup UI for viewing subtitles from YouTube pages
- Builds from frontend source via [`vite.extension.config.ts`](frontend/vite.extension.config.ts)
- `just build-extension` copies built assets to extension folder

## Testing Strategy

- **Unit Tests**: Service and repository layer (`*_test.go`)
- **Integration Tests**: [`backend/internal/tests/`](backend/internal/tests/)
- **E2E Tests**: [`backend/internal/tests/e2e/`](backend/internal/tests/e2e/)
- **Benchmarks**: [`backend/internal/tests/benchmarks/`](backend/internal/tests/benchmarks/)
- **Mocks**: Auto-generated in [`backend/internal/mocks/`](backend/internal/mocks/) (use mockery)

## API Endpoints

**Base URL**: `http://localhost:8080/api/v1`

Key endpoints:
- `GET /fetch/{url}` - Download subtitle from YouTube URL
- `GET /list` - List all subtitles (with pagination: `/list?page=1&limit=10`)
- `GET /view/{videoID}` - Get subtitle by video ID
- `GET /view/{videoID}/{filename}` - Get subtitle file content
- `GET /view/{videoID}/summary` - Get AI-generated summary
- `GET /view/{videoID}/status` - Get processing status
- `POST /subtitles/fetch` - Fetch subtitle (JSON body: `{"url": "..."}`)
- `GET /pool` - View worker pool queue status

Auth endpoints:
- `GET /auth/google` - Initiate Google OAuth
- `GET /auth/callback` - OAuth callback
- `POST /auth/refresh` - Refresh JWT token

## Important Patterns

### Adding New Service

1. Define interface in [`internal/service/interfaces.go`](backend/internal/service/interfaces.go)
2. Implement in `internal/service/{service_name}.go`
3. Register in [`cmd/server/main.go`](backend/cmd/server/main.go) dependency injection
4. Create handler in `internal/handler/`
5. Add routes in main.go

### Adding Database Migration

```bash
# Create migration (use goose format)
cd backend/db/migrations
# Create files: 000012_{description}.sql

# Run migrations (auto-runs on server start)
# Or manually: goose -dir ./migrations sqlite3 ./data/subtitles.db up
```

### Python Script Integration

The system uses Python scripts for subtitle downloading:
- **Main script**: [`backend/short-en-retry.py`](backend/short-en-retry.py) (with retry logic)
- **Legacy**: `backend/short-en.py` (deprecated)
- Returns JSON: `{"title": "...", "token": "..."}`
- Token is encrypted download URL for subtitle content

Always use `GetSubtitlePyOutputWithRetry` instead of `GetSubtitlePyOutput` for network reliability.

## Rate Limiting

Configured per endpoint in `dev.yaml`:
```yaml
rate_limit:
  subtitles_fetch:
    requests: 5
    per_seconds: 600
    burst: 5
```

Applied via [`internal/middleware/ratelimit.go`](backend/internal/middleware/ratelimit.go)

## Monitoring

- Prometheus metrics: [`internal/metrics/metrics.go`](backend/internal/metrics/metrics.go)
- Worker pool monitoring: `GET /api/v1/pool`
- Structured logging with zap: [`internal/logger/logger.go`](backend/internal/logger/logger.go)

## Common Gotchas

1. **Subtitle Status Flow**: Tasks go through states: `pending → processing → completed|failed`
   - State transitions validated by `StateManager.ValidateStateTransition`

2. **Storage Paths**: Video ID `abc123` stores files as `storage/abc123/subtitle.{srt,txt,json}`

3. **OAuth**: Google OAuth requires correct `redirect_url` in config matching OAuth console settings

4. **Python Scripts**: Must be executable and accessible from Go process working directory

5. **Database**: Uses sqlc for type-safe queries - regenerate after schema changes:
   ```bash
   cd backend && sqlc generate
   ```

## Module Path

All Go imports use: `github.com/Jacke/downsum`
