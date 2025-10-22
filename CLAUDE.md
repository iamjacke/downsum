# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

**DownSum** is a YouTube subtitle downloading and summarization platform with multiple components:

1. **Go Backend** (`backend/`) - RESTful API server for subtitle management and AI summarization
2. **Web Frontend** (`frontend/web/`) - Next.js app for production web interface
3. **SSR Frontend** (`frontend/ssr/`) - Alternative Next.js implementation
4. **Vite Frontend** (`frontend/`) - Vite + React 18 dev interface with Tailwind CSS
5. **Chrome Extension** (`extension/`) - Manifest V3 browser extension for quick subtitle access

The system downloads YouTube subtitles via yt-dlp, stores them locally or in S3, and generates AI-powered summaries using OpenAI.

**Module Path**: All Go imports use `github.com/Jacke/downsum`

## Development Commands

### Prerequisites
- Python 3.8+ with venv
- Node.js v18+
- Go 1.23+
- [just](https://github.com/casey/just) (command runner)
- yt-dlp (auto-installed via justfile)
- [air](https://github.com/air-verse/air) (optional, for hot-reload)
- [swag](https://github.com/swaggo/swag) (optional, for Swagger docs)

### Essential Commands

```bash
# Initial setup
just init-venv            # Create Python venv
just install-python-deps  # Install Python dependencies via uv

# Start full dev environment (backend + frontend)
just dev                  # Starts watch-backend + dev-frontend

# Backend only
just dev-backend          # Run backend server (go run)
just watch-backend        # Run backend with hot-reload (air)
just backend-test         # Run all Go tests

# Frontend only (multiple targets)
just dev-frontend         # Start Vite dev server (root frontend/)
cd frontend/web && npm run dev      # Next.js web app
cd frontend/ssr && npm run dev      # Next.js SSR app

# Build
just build-frontend       # Build Vite frontend
just build-prod           # Build for Railway deployment

# Chrome Extension
just build-extension      # Build extension assets from frontend
just watch-extension      # Watch and rebuild extension on changes

# Utilities
just generate-swagger     # Generate Swagger/OpenAPI docs (requires swag)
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

**Main Entry Point**: `backend/cmd/server/main.go`

**Detailed file structure**: See `backend/README.md` for comprehensive directory breakdown.

**Layered Architecture**:
1. **Handler Layer** (`internal/handler/`) - HTTP request handlers
2. **Service Layer** (`internal/service/`) - Business logic
3. **Repository Layer** (`internal/repository/`) - Data access (sqlc-generated)
4. **Worker Pool** (`internal/worker/`) - Async task processing with priority queues

**Key Components**:

- **Worker Pool System** (backend/internal/worker/pool.go)
  - Concurrent task processing with priority queues
  - Exponential backoff retry logic
  - Task types: `TaskTypeFetch` for subtitle downloads
  - Handlers in backend/internal/worker/handlers.go

- **Subtitle Processing Flow**:
  1. Client requests subtitle via `/api/v1/fetch/{url}`
  2. Task submitted to worker pool
  3. Worker executes Python script (`short-en-retry.py`) to download subtitles via yt-dlp
  4. Results stored in SQLite + local storage/S3
  5. Status tracked via `StateManager` (backend/internal/service/state.go:59)

- **Retry System** (see backend/RETRY_README.md)
  - Network errors automatically retried with exponential backoff
  - Python script has built-in retry logic (30s, 60s, 120s timeouts)
  - Always use `GetSubtitlePyOutputWithRetry` instead of `GetSubtitlePyOutput`

- **Storage Abstraction** (backend/internal/storage/)
  - Supports local filesystem and S3 (Supabase)
  - LRU cache for frequently accessed subtitles
  - Configured via `storage.type` in config (dev: local, prod: s3)

- **Database**
  - SQLite with sqlc-generated type-safe queries
  - Migrations in backend/db/migrations/ (000001-000011)
  - Main tables: `subtitles`, `summaries`, `users`, `prompt_templates`, `user_settings`
  - Run migrations: `cd backend && goose -dir db/migrations sqlite3 ../storage/subtitles.db up`
  - Regenerate queries: `cd backend && sqlc generate`

- **Authentication**
  - Google OAuth2 with JWT access (15min) + refresh (7 days) tokens
  - Tokens stored in HttpOnly Secure cookies
  - Refresh token encrypted in database
  - Middleware validates JWT from cookies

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

### Frontend Structure

The project has **three frontend implementations**:

1. **Vite + React** (`frontend/`) - Development UI
   - React 18 + TypeScript + Tailwind CSS
   - shadcn/ui components (frontend/components/ui/)
   - Main entry: frontend/popup.tsx
   - Config: frontend/vite.config.ts
   - Build: `just build-frontend` → frontend/dist/

2. **Next.js Web** (`frontend/web/`) - Production web app
   - Next.js 14 with App Router
   - Deployed to production
   - Run: `cd frontend/web && npm run dev`

3. **Next.js SSR** (`frontend/ssr/`) - Alternative SSR implementation
   - Similar to web, different configuration
   - Run: `cd frontend/ssr && npm run dev`

**Key Frontend Features**:
- Subtitle viewer with search and filtering
- YouTube video ID extraction from URLs
- Polling for subtitle processing status
- Copy/export subtitles in multiple formats (SRT, TXT, JSON)
- Integration with Chrome Extension popup

### Chrome Extension

- **Manifest V3** extension in extension/
- Popup UI for viewing subtitles directly from YouTube pages
- Permissions: `activeTab`, `clipboardRead`, `scripting`
- Host: `http://localhost:8080/` (local backend)
- Build process:
  1. `just build-extension` runs `npm run build-ext` in frontend/
  2. Copies built assets from Vite to extension/
  3. Uses frontend/vite.extension.config.ts
- Main component: frontend/popup.tsx

## Testing Strategy

- **Unit Tests**: Service and repository layer (`*_test.go`)
- **Integration Tests**: backend/internal/tests/
- **E2E Tests**: backend/internal/tests/e2e/
- **Benchmarks**: backend/internal/tests/benchmarks/
- **Mocks**: Auto-generated in backend/internal/mocks/ using mockery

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
# Create migration files in backend/db/migrations/
# Follow naming: 000012_{description}.sql (next number after 000011)
# Use goose format with -- +goose Up and -- +goose Down sections

# Migrations auto-run on server start
# Or manually:
cd backend
goose -dir db/migrations sqlite3 ../storage/subtitles.db up

# After schema changes, regenerate sqlc:
cd backend && sqlc generate
```

### Python Script Integration

The system uses Python scripts for subtitle downloading:
- **Main script**: backend/short-en-retry.py (with retry logic)
- **Legacy**: backend/short-en.py (deprecated, do not use)
- Returns JSON: `{"title": "...", "token": "..."}`
- Token is encrypted download URL for subtitle content
- Uses yt-dlp under the hood

**Important**: Always use `GetSubtitlePyOutputWithRetry` instead of `GetSubtitlePyOutput` for network reliability.

## Rate Limiting

Configured per endpoint in `dev.yaml`:
```yaml
rate_limit:
  subtitles_fetch:
    requests: 5
    per_seconds: 600
    burst: 5
```

Applied via backend/internal/middleware/ratelimit.go

## Monitoring

- Prometheus metrics: backend/internal/metrics/metrics.go
- Worker pool monitoring: `GET /api/v1/pool`
- Structured logging with zap: backend/internal/logger/logger.go

## Common Gotchas

1. **Subtitle Status Flow**: Tasks go through states: `pending → processing → completed|failed`
   - State transitions validated by `StateManager.ValidateStateTransition`

2. **Storage Paths**: Video ID `abc123` stores files as `storage/abc123/subtitle.{srt,txt,json}`

3. **OAuth**: Google OAuth requires correct `redirect_url` in config matching OAuth console settings
   - Tokens stored in HttpOnly Secure cookies, not returned in JSON responses

4. **Python Scripts**: Must be executable and accessible from Go process working directory
   - Requires Python venv with dependencies: `just init-venv && just install-python-deps`

5. **Database**: Uses sqlc for type-safe queries - regenerate after schema changes:
   ```bash
   cd backend && sqlc generate
   ```

6. **Multiple Frontends**: Three frontend directories exist - make sure you're working in the right one:
   - `frontend/` - Vite dev UI and extension source
   - `frontend/web/` - Next.js production app
   - `frontend/ssr/` - Alternative Next.js app

7. **Extension Development**: Extension builds from Vite frontend, not directly from extension/ folder

## Environment Variables

- `APP_ENV` - Set to `production` or `development` (default: development)
- `ENV=DEV` - Enables dev mode (auto-admin, test user, etc)
- `OPENAI_API_KEY` - Required for AI summarization
- Secrets loaded from `.env` file via justfile (`set dotenv-load := true`)
