# External Integrations

**Analysis Date:** 2026-02-06

## APIs & External Services

**AI/LLM Providers:**

- **OpenAI** - Primary AI provider for summarization and embeddings
  - SDK/Client: `github.com/sashabaranov/go-openai` v1.39.1
  - Auth: API key in `OPENAI_API_KEY` env var
  - Models: GPT-3.5-turbo, GPT-4-turbo-preview
  - Embeddings: text-embedding-3-small (1536 dims)
  - Integration: `backend/internal/service/openai_provider.go`

- **OpenRouter** - Multi-model aggregation (free + paid models)
  - SDK/Client: OpenAI-compatible client
  - Auth: API key in `OPENROUTER_API_KEY` env var
  - Free models: Nvidia Nemotron, DeepSeek, Qwen, Kimi
  - Paid models: Claude 3.5 Sonnet, GPT-4, Gemini Pro 1.5
  - Integration: `backend/internal/service/openrouter_provider.go`

- **Google GenAI** - Alternative embedding provider
  - SDK/Client: `google.golang.org/genai` v1.43.0
  - Integration: `backend/internal/service/embedding_service.go`

**YouTube Integration:**
- YouTube Data API v3 - Video metadata and captions
  - Auth: API key in `YOUTUBE_API_KEY` env var
  - Integration: `backend/internal/youtube/youtube.go`

- **Custom Downsub Client** - Native Go subtitle downloader
  - Package: `backend/internal/downsub/downsub.go`
  - Features: AES encryption for subtitle URLs, retry logic
  - Fallback: youtube-dl/yt-dlp for additional sources

## Data Storage

**Databases:**
- SQLite - Primary data store
  - Connection: `DB_PATH` env var or `data/subtitles.db` default
  - Client: `github.com/mattn/go-sqlite3` + sqlc
  - Migrations: Goose in `backend/db/migrations/` (30+ migrations)
  - Integration: `backend/internal/db/db.go`

**Vector Database:**
- Qdrant - Vector similarity search for RAG
  - Connection: localhost:6334 (gRPC) in dev
  - Collection: `subtitle_chunks`
  - Dimensions: 1536 (OpenAI embeddings)
  - Integration: `backend/internal/storage/qdrant_store.go`

**File Storage:**
- Local filesystem - Default storage
  - Path: `storage/{videoId}/`
  - Integration: `backend/internal/storage/local_storage.go`

- Supabase S3 - Optional cloud storage
  - SDK/Client: `github.com/aws/aws-sdk-go-v2/service/s3`
  - Auth: `S3_ACCESS_KEY_ID`, `S3_SECRET_ACCESS_KEY` env vars
  - Endpoint: `S3_ENDPOINT` env var
  - Integration: `backend/internal/storage/s3_sync.go`

**Caching:**
- LRU Cache - In-memory subtitle caching
  - Integration: `backend/internal/storage/cache.go`
  - TTL-based expiration

## Authentication & Identity

**Auth Provider:**
- Google OAuth2 - User authentication
  - Credentials: `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET` env vars
  - Redirect: `GOOGLE_REDIRECT_URL` env var
  - Integration: `backend/internal/handler/auth.go`

**Token Management:**
- JWT - Access tokens (15 min expiry)
  - Secret: `JWT_SECRET` env var (min 32 chars)
  - Storage: HttpOnly Secure cookies
  - Integration: `backend/internal/utils/jwt.go`

- Refresh tokens (7 days expiry)
  - Secret: `REFRESH_TOKEN_SECRET` env var
  - Storage: Encrypted in database + HttpOnly cookie

## Monitoring & Observability

**Metrics:**
- Prometheus - Application metrics
  - Client: `github.com/prometheus/client_golang` v1.22.0
  - Integration: `backend/internal/metrics/metrics.go`

**Tracing:**
- OpenTelemetry - Distributed tracing
  - Packages: `go.opentelemetry.io/otel`, `otelhttp`
  - Integration: HTTP middleware instrumentation

**Logging:**
- Zap - Structured logging
  - Integration: `backend/internal/logger/logger.go`
  - Levels: debug, info, warn, error

## CI/CD & Deployment

**Hosting:**
- Railway - Production deployment
  - Deployment: Automatic on main branch push
  - Environment vars: Configured in Railway dashboard

**Containerization:**
- Docker - Multi-stage build
  - Base: golang:1.24-alpine → alpine:3.21
  - Dockerfile: `backend/Dockerfile`

## Environment Configuration

**Development:**
- Required env vars: `JWT_SECRET`, `REFRESH_TOKEN_SECRET`, `GOOGLE_CLIENT_*`
- Secrets location: `backend/.env` (gitignored)
- Sample: `backend/.env.sample`
- Config: `backend/config/dev.yaml`

**Production:**
- Secrets management: Railway environment variables
- Config: `backend/config/prod.yaml`
- S3 storage enabled

## Webhooks & Callbacks

**Incoming:**
- Google OAuth callback - `/api/v1/auth/callback`
  - Verification: State parameter validation
  - Integration: `backend/internal/handler/auth.go`

**Outgoing:**
- None currently configured

---

*Integration audit: 2026-02-06*
*Update when adding/removing external services*
