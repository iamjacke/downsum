# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

**DownSum** is a YouTube subtitle downloading and summarization platform with multiple components:

1. **Go Backend** (`backend/`) - RESTful API server for subtitle management and AI summarization
2. **Web Frontend** (`frontend/web/`) - Next.js app for production web interface
3. **SSR Frontend** (`frontend/ssr/`) - Alternative Next.js implementation
4. **Vite Frontend** (`frontend/`) - Vite + React 18 dev interface with Tailwind CSS
5. **Chrome Extension** (`extension/`) - Manifest V3 browser extension for quick subtitle access

The system downloads YouTube subtitles using the built-in Go downsub client, stores them locally or in S3, and generates AI-powered summaries using OpenAI.

**Module Path**: All Go imports use `github.com/Jacke/downsum`

## Development Commands

### Prerequisites
- Node.js v18+
- Go 1.24+
- [just](https://github.com/casey/just) (command runner)
- [air](https://github.com/air-verse/air) (optional, for hot-reload)
- [swag](https://github.com/swaggo/swag) (optional, for Swagger docs)

### Essential Commands

```bash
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
  3. Worker executes Go downsub client to download subtitles
  4. Results stored in SQLite + local storage/S3
  5. Status tracked via `StateManager` (backend/internal/service/state.go:59)

- **Retry System** (see backend/RETRY_README.md)
  - Network errors automatically retried with exponential backoff
  - Go downsub client has built-in retry logic (30s, 60s, 90s delays)
  - Use `GetSubtitleGoOutputWithRetry` for automatic retries on network errors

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

**Base URL**: `http://localhost:8666/api/v1` (dev) or `http://localhost:8080/api/v1` (production)

**Authentication**: All endpoints except OAuth login/callback require authentication via JWT cookie.

**How to Authenticate**:

1. Navigate to `http://localhost:8080/api/v1/auth/login` in browser
2. Complete Google OAuth flow
3. Get redirected with JWT tokens stored in HttpOnly cookies
4. All subsequent API requests will include cookies automatically

**Admin-Only Endpoints** (require admin role):

- `/api/v1/admin/*` - Admin panel
- `/api/v1/pool` - Worker pool status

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

### Subtitle Download Integration

The system uses a native Go client (downsub) for subtitle downloading:
- **Package**: `backend/internal/downsub/`
- **Main functions**: `downsub.Fetch()` and `downsub.Download()`
- Returns: `{Title, Token}` - Token is encrypted download URL for subtitle content
- No external dependencies required

**Important**: Use `GetSubtitleGoOutputWithRetry` for automatic retries on network errors.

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

4. **Database**: Uses sqlc for type-safe queries - regenerate after schema changes:
   ```bash
   cd backend && sqlc generate
   ```

5. **Multiple Frontends**: Three frontend directories exist - make sure you're working in the right one:
   - `frontend/` - Vite dev UI and extension source
   - `frontend/web/` - Next.js production app
   - `frontend/ssr/` - Alternative Next.js app

6. **Extension Development**: Extension builds from Vite frontend, not directly from extension/ folder

## Environment Variables

- `APP_ENV` - Set to `DEV` for development or `PROD` for production (default: PROD)
- `OPENAI_API_KEY` - Required for AI summarization
- `JWT_SECRET` - JWT signing secret (min 32 characters)
- `REFRESH_TOKEN_SECRET` - Refresh token encryption secret
- `GOOGLE_CLIENT_ID` - Google OAuth2 client ID
- `GOOGLE_CLIENT_SECRET` - Google OAuth2 client secret
- `GOOGLE_REDIRECT_URL` - OAuth callback URL
- `S3_ACCESS_KEY_ID` - S3/Supabase access key (optional)
- `S3_SECRET_ACCESS_KEY` - S3/Supabase secret key (optional)
- `S3_REGION` - S3 region (default: us-east-1)
- `S3_ENDPOINT` - S3/Supabase endpoint URL
- Secrets loaded from `.env` file via justfile (`set dotenv-load := true`)

## Authentication Flow (OAuth2, JWT, Secure Cookies)

### Overview
- User logs in through Google OAuth2 (via `/auth/google` → `/auth/callback`)
- After successful login:
  - User is created/updated in database
  - JWT access (15 min) and refresh (7 days) tokens are generated
  - **Access token** stored in HttpOnly Secure cookie (`access_token`)
  - **Refresh token** stored in HttpOnly Secure cookie (`refresh_token`) and encrypted in database (never returned in API)
  - All cookies have flags: `HttpOnly`, `Secure`, `SameSite=Strict`, `Max-Age`

### Endpoints
- `GET /auth/google` - Initiate Google OAuth
- `GET /auth/callback` - OAuth callback handler
- `POST /auth/refresh` - Refresh access/refresh tokens using refresh_token from cookie (updates cookies)
- `POST /auth/logout` - Delete both cookies (logout)
- `GET /auth/profile` - Return user profile (requires valid access_token in cookie)

### Security Best Practices
- **Tokens only in cookies**: access/refresh are not returned in JSON, only in cookies
- **Refresh token** stored only in database and cookie, never returned in API
- **All cookies**: HttpOnly, Secure, SameSite=Strict, Max-Age
- **Validation**: access_token validated as JWT in middleware, user fetched by claims.UserID
- **HTTPS**: must use HTTPS only in production

## Backend Directory Structure

```
backend/
├── cmd/
│   ├── server/            # Main entry point (main.go)
│   └── gentoken/          # Token generation utility
├── config/                # Configuration files (dev.yaml, prod.yaml)
├── db/
│   └── migrations/        # SQL migrations (000001-000011)
├── docs/                  # Swagger/OpenAPI documentation
├── internal/
│   ├── api/               # API versioning
│   ├── app/               # Application bootstrap
│   ├── config/            # Internal config helpers
│   ├── constants/         # Project-wide constants
│   ├── db/                # Database access, sqlc-generated code
│   ├── downsub/           # Native Go YouTube subtitle downloader
│   ├── errors/            # Custom error types
│   ├── handler/           # HTTP handlers (subtitle, summary, auth, admin, etc.)
│   ├── i18n/              # Internationalization
│   ├── interfaces/        # Service/repository interfaces
│   ├── logger/            # Structured logging (zap)
│   ├── metadata/          # Video metadata handling
│   ├── metrics/           # Prometheus metrics
│   ├── middleware/        # HTTP middleware (auth, rate limit, CORS, etc.)
│   ├── mocks/             # Auto-generated mocks (mockery)
│   ├── model/             # Business models
│   ├── prompts/           # Prompt templates for AI
│   ├── repository/        # Data access layer (sqlc-generated)
│   ├── service/           # Business logic services
│   ├── storage/           # Storage abstraction (local/S3, cache)
│   ├── tests/             # Integration tests, benchmarks
│   ├── translator/        # Translation utilities
│   ├── utils/             # Shared utilities
│   ├── worker/            # Worker pool, task queue
│   └── youtube/           # YouTube API integration
├── go.mod                 # Go dependencies
└── sqlc.yaml              # sqlc configuration
```

## Database Schema

**Tables** (11 migrations):

1. `subtitles` - Subtitle metadata and status
2. `summaries` - AI-generated summaries
3. `prompt_templates` - Customizable prompt templates
4. `users` - User accounts (Google OAuth)
5. `user_settings` - User preferences
6. `subtitle_files` - File storage metadata
7. `subtitle_progress` - Download/processing progress

**Key Fields**:
- `subtitles.status` - Tracks processing state (pending/processing/completed/failed)
- `users.refresh_token` - Encrypted refresh token
- `summaries.prompt_template_id` - Links to prompt template used

## S3 Storage (Optional)

- S3 is **optional** - system runs in local-only mode without credentials
- Configuration via environment variables:
  - `S3_ACCESS_KEY_ID`
  - `S3_SECRET_ACCESS_KEY`
  - `S3_REGION` (default: us-east-1)
  - `S3_ENDPOINT` (Supabase endpoint)
- If S3 credentials not provided, logs warning and continues with local storage only
- Supports Supabase S3-compatible storage

## Development Tips

1. **Hot Reload**: Use `just watch-backend` with air for automatic Go server restart on code changes
2. **Swagger Docs**: After adding new endpoints, run `just generate-swagger` to update API docs
3. **Database**: Migrations run automatically on server start - no manual intervention needed
4. **Testing**: Always run tests before committing: `just backend-test`
5. **Logging**: Use structured logging with zap - never use `fmt.Println` or `log.Println`
6. **Context**: Always pass `context.Context` to functions that do I/O or network operations
7. **Error Handling**: Use custom error types in `internal/errors/` for better error categorization
8. **Rate Limiting**: Be aware of rate limits when testing API endpoints

---

## Testing

**IMPORTANT**: After modifying any code, always run the relevant test suite before committing.

### Go Backend
```bash
# Run all tests
cd backend && go test ./...

# Run specific package tests
cd backend && go test ./internal/handler -v
cd backend && go test ./internal/service -v

# Run with race detection
cd backend && go test -race ./...

# Run benchmarks
cd backend && go test ./internal/tests/benchmarks -bench=. -benchmem
```

### TypeScript/Frontend
```bash
# Vite frontend
cd frontend && npm test

# Next.js web
cd frontend/web && npm test

# Type checking
cd frontend && npx tsc --noEmit
```

### Pre-commit Checklist
1. Run tests for affected packages
2. Check for linting errors (`golangci-lint run` for Go)
3. Verify no hardcoded secrets or credentials
4. Ensure migrations are up to date if schema changed

---

## Deployment

**Standard deployment workflow** (use `/deploy` command for automation):

1. **Run tests** for all affected code
2. **Commit** with a descriptive conventional commit message:
   - `feat:` - new feature
   - `fix:` - bug fix
   - `refactor:` - code refactoring
   - `docs:` - documentation
   - `chore:` - maintenance
3. **Push** to current branch
4. **Monitor** initial deployment logs for 30 seconds to verify startup
5. **Verify** health endpoint responds correctly

### Railway Deployment
```bash
# Deploy to Railway (auto-deploys on push to main)
git push origin main

# Check deployment status
railway status

# Tail production logs
railway logs --follow
```

### Rollback Procedure
If deployment fails:
1. Check logs for error messages
2. Revert commit: `git revert HEAD`
3. Push revert: `git push`
4. Investigate root cause before re-deploying

---

## Code Migration & Refactoring

**Before making changes that affect multiple files or update versioned APIs:**

1. **Search for all references** using Grep before making changes:
   ```bash
   # Find all usages of a function/type/constant
   rg "functionName" --type go

   # Find version references
   rg "v4\.0" --type-add 'config:*.yaml,*.json'
   ```

2. **Document the migration** in commit message or PR description

3. **Update tests** to reflect new behavior

4. **Check for breaking changes** in:
   - API endpoints (update Swagger docs)
   - Database schema (create migration)
   - Configuration files (update both dev.yaml and prod.yaml)
   - Environment variables (update documentation)

### Safe Migration Steps
1. Add new code alongside old (deprecate, don't delete immediately)
2. Migrate consumers to new code
3. Verify all tests pass
4. Remove deprecated code
5. Final test run

---

## Language-Specific Conventions

### Go (Backend)
```bash
# Test command
go test ./...

# Format command
gofmt -w . && goimports -w .

# Lint command
golangci-lint run

# Build command
go build -o bin/server ./cmd/server
```

**Conventions:**
- Use `context.Context` as first parameter for I/O functions
- Return errors, don't panic (except for unrecoverable states)
- Use structured logging with zap
- Follow standard Go project layout

### TypeScript (Frontend)
```bash
# Test command
npm test

# Format command
npx prettier --write .

# Lint command
npx eslint . --fix

# Type check
npx tsc --noEmit
```

**Conventions:**
- Use TypeScript strict mode
- Prefer functional components with hooks
- Use shadcn/ui components from `components/ui/`
- Keep components small and focused

### Python (Scripts)
```bash
# Test command
pytest

# Format command
ruff format .

# Lint command
ruff check --fix .
```

**Conventions:**
- Use type hints
- Load secrets from environment variables
- Use `if __name__ == "__main__":` guard

---

## Custom Commands

### `/deploy` - Full Deployment Workflow
Automates the entire deployment process:
1. Runs tests for affected code
2. Creates conventional commit
3. Pushes to remote
4. Monitors deployment logs
5. Verifies health endpoint

Usage: Just type `/deploy` after making changes
