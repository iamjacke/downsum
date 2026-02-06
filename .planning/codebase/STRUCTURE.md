# Codebase Structure

**Analysis Date:** 2026-02-06

## Directory Layout

```
downsum/
├── backend/               # Go backend server
│   ├── cmd/              # CLI applications
│   ├── config/           # Configuration files
│   ├── db/               # Database migrations
│   ├── docs/             # Swagger/OpenAPI docs
│   └── internal/         # Private packages
├── frontend/             # Vite + React dev interface
│   ├── web/             # Next.js production app
│   └── ssr/             # Next.js SSR alternative
├── extension/            # Chrome Extension (Manifest V3)
├── storage/              # Local subtitle storage (gitignored)
├── scripts/              # Python utility scripts
├── utils/                # Python utilities
└── justfile              # Task runner commands
```

## Directory Purposes

**backend/cmd/**
- Purpose: CLI entry points
- Contains: `main.go` files for each application
- Key files:
  - `server/main.go` - Main HTTP server
  - `gentoken/main.go` - JWT token generator
  - `storage_inspect/main.go` - Storage inspector

**backend/config/**
- Purpose: Configuration files
- Contains: YAML config files
- Key files:
  - `dev.yaml` - Development config
  - `prod.yaml` - Production config

**backend/db/migrations/**
- Purpose: SQL database migrations
- Contains: 30+ numbered migration files
- Pattern: `{number}_{description}.sql`
- Examples: `000001_create_subtitles_table.sql`, `000030_create_notebooks_table.sql`

**backend/internal/handler/**
- Purpose: HTTP request handlers
- Contains: 25 handler files
- Pattern: `{name}_handler.go`
- Key files:
  - `subtitle_handler.go` (28KB)
  - `summary_handler.go` (18KB)
  - `auth.go` (14KB)
  - `notebook_handler.go` (17KB)

**backend/internal/service/**
- Purpose: Business logic services
- Contains: 47 service files
- Pattern: `{name}_service.go`
- Key files:
  - `rag_summary_service.go` (53KB - largest)
  - `summary_service.go` (37KB)
  - `embedding_service.go` (13KB)

**backend/internal/repository/**
- Purpose: Data access layer
- Contains: 16 repository files
- Pattern: `{name}_repository.go`
- Key files:
  - `notebook_repository.go` (22KB)
  - `subtitle_repository.go` (14KB)

**backend/internal/db/**
- Purpose: sqlc-generated database code
- Contains: Generated Go files from SQL
- Key files:
  - `db.go` - Connection pool
  - `models.go` - Generated models
  - `notebooks.sql.go` (39KB)

**backend/internal/worker/**
- Purpose: Async task processing
- Contains: Worker pool implementation
- Key files:
  - `pool.go` (14KB) - Worker pool
  - `handlers.go` (22KB) - Task handlers
  - `task.go` (7KB) - Task definition

**backend/internal/storage/**
- Purpose: Storage abstraction
- Contains: Local + S3 implementations
- Key files:
  - `service.go` (13KB)
  - `s3_sync.go` (12KB)
  - `qdrant_store.go` (8.6KB)
  - `bm25_store.go` (11KB)

**frontend/**
- Purpose: Vite + React dev interface
- Contains: React components, hooks, contexts
- Key files:
  - `main.tsx` - Entry point
  - `popup.tsx` - Extension popup
  - `components/ui/` - shadcn/ui components

**frontend/web/**
- Purpose: Next.js production app
- Contains: App router pages
- Key files:
  - `app/page.tsx` - Home page
  - `app/video/[videoId]/page.tsx` - Video page

**extension/**
- Purpose: Chrome Extension
- Contains: Manifest V3 extension
- Key files:
  - `manifest.json` - Extension config
  - `popup.html` - Popup UI

## Key File Locations

**Entry Points:**
- `backend/cmd/server/main.go` - Backend server
- `frontend/main.tsx` - Vite dev UI
- `frontend/web/app/page.tsx` - Next.js web

**Configuration:**
- `backend/config/dev.yaml` - Dev config
- `backend/config/prod.yaml` - Prod config
- `backend/.env.sample` - Environment template
- `frontend/vite.config.ts` - Vite config
- `frontend/tsconfig.json` - TypeScript config

**Core Logic:**
- `backend/internal/service/` - Business services
- `backend/internal/handler/` - HTTP handlers
- `backend/internal/repository/` - Data access

**Testing:**
- `backend/internal/*_test.go` - Unit tests
- `backend/internal/tests/integration/` - Integration tests
- `backend/internal/tests/e2e/` - E2E tests
- `backend/internal/tests/benchmarks/` - Benchmarks

**Documentation:**
- `CLAUDE.md` - Development guide
- `backend/README.md` - Backend docs
- `backend/RETRY_README.md` - Retry system docs

## Naming Conventions

**Files:**
- Go: `snake_case.go` - `subtitle_service.go`
- Go tests: `{name}_test.go` - `subtitle_service_test.go`
- TypeScript: `kebab-case.ts` or `PascalCase.tsx`
- Migrations: `{number}_{description}.sql`

**Directories:**
- Go: lowercase - `handler`, `service`, `repository`
- Frontend: kebab-case - `components`, `hooks`

**Special Patterns:**
- `*_handler.go` - HTTP handlers
- `*_service.go` - Business logic
- `*_repository.go` - Data access
- `*.sql.go` - sqlc-generated

## Where to Add New Code

**New Feature:**
- Handler: `backend/internal/handler/{name}_handler.go`
- Service: `backend/internal/service/{name}_service.go`
- Repository: `backend/internal/repository/{name}_repository.go`
- Tests: Same directory with `_test.go` suffix

**New API Endpoint:**
- Handler method in existing or new handler
- Route registration in `backend/internal/app/routes.go`
- Swagger docs via annotations

**New Migration:**
- Location: `backend/db/migrations/`
- Pattern: `000031_{description}.sql`
- Run: `goose up` or auto on server start

**New Frontend Component:**
- Component: `frontend/components/{Name}.tsx`
- Hook: `frontend/hooks/use-{name}.ts`
- Test: Same directory with `.test.ts(x)` suffix

## Special Directories

**backend/internal/mocks/**
- Purpose: Auto-generated test mocks
- Source: mockery tool
- Committed: Yes (version controlled)

**backend/docs/**
- Purpose: Swagger/OpenAPI documentation
- Source: swag generate
- Contains: `docs.go` (4,167 lines)

**storage/**
- Purpose: Local subtitle storage
- Pattern: `storage/{videoId}/`
- Committed: No (.gitignored)

---

*Structure analysis: 2026-02-06*
*Update when directory structure changes*
