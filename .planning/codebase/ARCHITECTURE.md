# Architecture

**Analysis Date:** 2026-02-06

## Pattern Overview

**Overall:** Layered Clean Architecture + Event-Driven Async Processing

**Key Characteristics:**
- Multi-layered monolith with clear separation of concerns
- RESTful API design (chi/v5 router)
- Event-driven async processing (worker pool with priority queues)
- Workflow orchestration (go-workflows engine)
- RAG/Vector search capabilities (Qdrant integration)
- Multiple frontend implementations

## Layers

**Handler Layer (Presentation):**
- Purpose: HTTP request/response handling, validation, response formatting
- Location: `backend/internal/handler/`
- Contains: 25 handler files (`*_handler.go`)
- Depends on: Service layer only
- Key files:
  - `subtitle_handler.go` - Subtitle fetch/list/view (28KB)
  - `summary_handler.go` - AI summarization (18KB)
  - `auth.go` - OAuth2 & JWT (14KB)
  - `notebook_handler.go` - Notebook operations (17KB)
  - `rag_handler.go` - RAG queries (18KB)

**Service Layer (Business Logic):**
- Purpose: Core business logic, orchestration, data processing
- Location: `backend/internal/service/`
- Contains: 47 service files (`*_service.go`)
- Depends on: Repository layer, external providers
- Key files:
  - `subtitle_service.go` - Subtitle lifecycle (13KB)
  - `summary_service.go` - Summary generation (37KB)
  - `rag_summary_service.go` - RAG summaries (53KB)
  - `embedding_service.go` - Vector embeddings (13KB)
  - `hybrid_search_service.go` - BM25 + vector search

**Repository Layer (Data Access):**
- Purpose: Database access, query execution
- Location: `backend/internal/repository/`
- Contains: 16 repository files (`*_repository.go`)
- Depends on: Database (sqlc-generated)
- Key files:
  - `subtitle_repository.go` - Subtitle persistence (14KB)
  - `notebook_repository.go` - Notebook persistence (22KB)
  - `chunk_repository.go` - RAG chunk storage (11KB)

**Infrastructure Layer:**
- Database: `backend/internal/db/` (sqlc-generated)
- Storage: `backend/internal/storage/` (local + S3)
- External: `backend/internal/downsub/`, `backend/internal/youtube/`

**Worker Layer (Async Processing):**
- Purpose: Background task execution
- Location: `backend/internal/worker/`
- Contains: `pool.go`, `task.go`, `handlers.go`
- Features: Priority queues, exponential backoff, configurable concurrency

**Workflow Layer (Orchestration):**
- Purpose: Long-running multi-step workflows
- Location: `backend/internal/workflow/`
- Contains: Activities, engine, workflow definitions
- Pattern: Temporal-like (go-workflows)

## Data Flow

**Subtitle Fetch Request:**

1. HTTP Request → `GET /api/v1/fetch/{url}`
2. `SubtitleHandler.FetchHandler` validates URL
3. `SubtitleService` checks if exists via repository
4. `TaskService` creates task record
5. `Worker.Pool` submits async task
6. `Worker.Handlers.HandleFetchTask` executes downsub
7. `Downsub.Fetch` downloads subtitles
8. `StorageService` saves to local/S3
9. `StateManager` updates state: pending→processing→completed
10. Client polls `/api/v1/view/{videoID}/status`

**Summary Generation:**

1. Request triggers `SummaryHandler.GetSummaryHandler`
2. `SummaryService.GenerateSummaryByVideoID`
3. `ProviderFactory` returns OpenAI/OpenRouter/GenAI provider
4. `RAGSummaryService` (if RAG enabled)
5. `EmbeddingService` generates vectors
6. `HybridSearchService` combines BM25 + semantic search
7. AI API call via provider
8. `TokenCounter` tracks usage
9. `SummaryRepository` saves result

**State Management:**
- States: pending → processing → completed | failed
- Validation: `StateManager.ValidateStateTransition`
- Location: `backend/internal/service/state.go`

## Key Abstractions

**Service Pattern:**
- Purpose: Encapsulate business logic
- Interface: `backend/internal/service/interfaces.go`
- Examples: `SubtitleService`, `SummaryService`, `EmbeddingService`

**Repository Pattern:**
- Purpose: Abstract data access
- Interface: `backend/internal/repository/interfaces.go`
- Examples: `SubtitleRepository`, `NotebookRepository`

**Handler Pattern:**
- Purpose: HTTP request handling with DI
- Example structure:
  ```go
  type SubtitleHandler struct {
      repo      repository.SubtitleRepository
      statusSvc *service.StatusService
      subSvc    *service.SubtitleService
      taskSvc   *task.TaskService
      config    *config.Config
      logger    *zap.Logger
  }
  ```

**Provider Factory Pattern:**
- Purpose: Dynamic AI provider selection
- Location: `backend/internal/service/provider_factory.go`
- Providers: OpenAI, OpenRouter, Google GenAI

**Worker Pool Pattern:**
- Purpose: Concurrent task processing
- Features: Priority queues, retry logic, configurable workers
- Location: `backend/internal/worker/pool.go`

**Circuit Breaker Pattern:**
- Purpose: Prevent cascading failures
- Location: `backend/internal/service/circuit_breaker.go`

## Entry Points

**Main Server:**
- Location: `backend/cmd/server/main.go`
- Triggers: `go run cmd/server/main.go`
- Responsibilities: Load config, create App, start HTTP/gRPC servers

**Frontend Entry:**
- Vite: `frontend/main.tsx` → React 18 app
- Next.js: `frontend/web/app/page.tsx` → Production web
- Extension: `extension/manifest.json` → Chrome popup

**Utility CLIs:**
- `backend/cmd/gentoken/main.go` - JWT token generator
- `backend/cmd/storage_inspect/main.go` - Storage inspector

## Error Handling

**Strategy:** Return errors, catch at boundaries

**Patterns:**
- Services return `(result, error)` tuples
- Handlers catch errors, format HTTP responses
- Worker pool retries with exponential backoff
- Circuit breaker for external API failures

## Cross-Cutting Concerns

**Logging:**
- Zap structured logger injected via DI
- Location: `backend/internal/logger/logger.go`

**Validation:**
- ozzo-validation at handler level
- Location: `backend/internal/middleware/validation.go`

**Authentication:**
- JWT middleware validates cookies
- Location: `backend/internal/middleware/auth.go`

**Rate Limiting:**
- Per-endpoint and per-user limits
- Location: `backend/internal/middleware/ratelimit.go`

---

*Architecture analysis: 2026-02-06*
*Update when major patterns change*
