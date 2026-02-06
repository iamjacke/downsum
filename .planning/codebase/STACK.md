# Technology Stack

**Analysis Date:** 2026-02-06

## Languages

**Primary:**
- Go 1.24.5 (toolchain 1.24.7) - All backend code - `backend/go.mod`
- TypeScript 5.8+ - All frontend code - `frontend/package.json`

**Secondary:**
- JavaScript - Build scripts, config files
- SQL - Database migrations - `backend/db/migrations/`

## Runtime

**Environment:**
- Go 1.24+ - Backend server
- Node.js v18+ - Frontend development
- Alpine Linux 3.21 - Docker container runtime

**Package Manager:**
- Go modules - `backend/go.mod`, `backend/go.sum` (161+ dependencies)
- npm - `frontend/package.json`, `frontend/package-lock.json`

## Frameworks

**Core:**
- chi/v5 - HTTP router - `backend/go.mod`
- React 18/19 - UI framework - `frontend/package.json`
- Next.js 15.3.4 - Production web app - `frontend/web/package.json`

**Testing:**
- Go testing + testify - Backend unit tests
- Vitest - Frontend tests - `frontend/vitest.config.ts`
- @testing-library/react - Component testing

**Build/Dev:**
- Vite 5.4+ - Frontend bundling - `frontend/vite.config.ts`
- TypeScript 5.8+ - Type checking
- Air - Go hot-reload - `backend/.air.toml`
- just - Task runner - `justfile`

## Key Dependencies

**Critical:**
- `github.com/sashabaranov/go-openai` v1.39.1 - OpenAI API client
- `github.com/go-chi/chi/v5` - HTTP routing
- `github.com/mattn/go-sqlite3` - SQLite driver
- `github.com/golang-jwt/jwt/v5` - JWT authentication
- `github.com/qdrant/go-client` v1.16.2 - Vector database client
- `github.com/pkoukk/tiktoken-go` v0.1.7 - Token counting

**Infrastructure:**
- `github.com/aws/aws-sdk-go-v2` v1.36+ - S3 storage
- `github.com/pressly/goose/v3` - Database migrations
- `go.uber.org/zap` - Structured logging
- `github.com/prometheus/client_golang` v1.22.0 - Metrics

**Frontend:**
- Radix UI + shadcn/ui - Component library
- Tailwind CSS 3.4+ - Styling
- lucide-react - Icons
- react-markdown - Markdown rendering

## Configuration

**Environment:**
- `.env` file loaded via justfile (`set dotenv-load := true`)
- Sample: `backend/.env.sample`
- Required: `JWT_SECRET`, `REFRESH_TOKEN_SECRET`, `GOOGLE_CLIENT_*`
- Optional: `OPENAI_API_KEY`, `S3_*`, `YOUTUBE_API_KEY`

**Build:**
- `backend/config/dev.yaml` - Development config
- `backend/config/prod.yaml` - Production config
- `frontend/vite.config.ts` - Vite bundler
- `frontend/tsconfig.json` - TypeScript config
- `backend/sqlc.yaml` - SQL code generation
- `backend/.golangci.yml` - Go linting (8 linters)

## Platform Requirements

**Development:**
- macOS/Linux/Windows with Go 1.24+, Node.js 18+
- Docker (optional, for Qdrant vector DB)
- just command runner

**Production:**
- Docker container (Alpine Linux)
- Ports: 8080 (HTTP), 50051 (gRPC), 6334 (Qdrant)
- Railway deployment supported

---

*Stack analysis: 2026-02-06*
*Update after major dependency changes*
