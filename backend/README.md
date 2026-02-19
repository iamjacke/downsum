# DownSum Backend Project Structure

This document describes the structure and purpose of each file and directory in the `backend/` folder of the DownSum project.

---

## Root Files

- **main.go** — Main entry point for the backend application.
- **main_test.go** — Tests for the main application logic.
- **setup.go** — Application setup, dependency injection, and initialization logic.
- **go.mod / go.sum** — Go modules dependencies.
- **config.yaml** — Main configuration file for the backend.
- **sqlc.yaml** — Configuration for sqlc code generation.
- **metadata.go** — Utilities for handling video metadata.
- **constants.go** — Project-wide constants.
- **utils.go / utils_test.go** — Utility functions and their tests.
- **download_subtitles_test.go / download_benchmark_test.go** — Subtitle download tests and benchmarks.
- **fetch_handler_integration_test.go** — Integration tests for fetch handler.
- **active.*.yaml** — Language-specific configuration files.
- **TODO.go.md** — Project TODOs and notes.
- **downsum / main** — Compiled binaries.
- **subtitles.db** — SQLite database file (for development/testing).

---

## Key Directories

### migrations/
- **000001_create_subtitles_table.sql** — Creates the `subtitles` table.
- **000002_create_summaries_table.sql** — Creates the `summaries` table.
- **000003_create_user_settings.sql** — Creates the `user_settings` table.
- **000004_add_user_id_to_subtitles.sql** — Adds `user_id` column to `subtitles`.
- **000005_create_prompt_templates_table.sql** — Creates the `prompt_templates` table.

### sql/
- SQL migration and query files for use with sqlc (type-safe Go code generation from SQL).

### data/
- Storage for static or sample data files (if any).

### config/
- Additional configuration files and templates.

### models/
- Data model definitions (structs for subtitles, users, etc.).

### pkg/
- **models/** — Shared models for use across the project.
- **utils/** — Shared utility functions.

### cmd/
- **server/** — Entry point for running the backend server (`main.go`).
- **api/** — (Reserved for future API-specific commands).

### internal/
Contains all main backend logic, organized by responsibility:

- **app/** — Application bootstrap and main app struct.
- **api/** — (Reserved for API versioning or OpenAPI specs).
- **config/** — Internal configuration helpers.
- **db/** — Database access, models, and sqlc-generated code.
- **errors/** — Custom error types and error handling utilities.
- **handler/** — HTTP handlers for business logic (subtitles, summaries, admin, user settings, status).
- **handlers/** — Additional grouped handlers (admin, auth).
- **i18n/** — Internationalization and error message localization.
- **interfaces/** — Service and repository interface definitions.
- **middleware/** — HTTP middleware (auth, logging, CORS, rate limiting, validation, error handling, etc.).
- **metrics/** — Prometheus metrics and monitoring integration.
- **model/** — Core business models (subtitle, status, summary, prompt_template).
- **models/** — Data models for DB and API (status, user, subtitle, user_settings).
- **prompts/** — Prompt templates and prompt management for summarization.
- **repository/** — Database repositories for all entities (subtitles, users, summaries, prompt templates, user settings).
- **service/** — Business logic services (subtitle, summary, user, user settings, status, metadata, state management).
- **storage/** — File and cache storage logic (local, S3, cache, tests).
- **subtitle/** — (Reserved for subtitle-specific logic).
- **worker/** — Task queue, worker pool, and async job processing.

### summarizer/
- **summarizer.go** — Summarization logic and integration with LLMs or external services.

---

## Example: How a Request Flows
1. **HTTP request** → handled by a router in `main.go`/`setup.go`.
2. **Middleware** (auth, logging, etc.) in `internal/middleware/` is applied.
3. **Handler** (e.g., `internal/handler/subtitle_handler.go`) processes the request.
4. **Service** (e.g., `internal/service/subtitle_service.go`) contains business logic.
5. **Repository** (e.g., `internal/repository/subtitle_repo.go`) interacts with the database.
6. **Storage** (e.g., `internal/storage/service.go`) handles file operations if needed.
7. **Response** is returned to the client.

---

## Notes
- All migrations are now in `backend/migrations`.
- The SQLite database is by default in `storage/subtitles.db` (relative to project root).
- All business logic and API endpoints are in `internal/`.
- The project is modular and ready for extension (new services, handlers, migrations, etc.).

---

For any questions, see the code comments in each file or contact the project maintainer.

---

## Internal Go Files Overview

Below is a detailed list of all Go files in the `internal/` directory and their purpose:

### internal/app/
- **app.go** — Main application struct and bootstrap logic.

### internal/api/
- *(empty/reserved)*

### internal/config/
- **config.go** — Internal configuration helpers and structures.

### internal/db/
- **db.go** — Database connection and helper functions.
- **init.go** — DB initialization logic.
- **models.go** — DB models for sqlc.
- **prompt_templates.sql.go, summaries.sql.go** — sqlc-generated code for prompt_templates and summaries.
- **querier.go** — sqlc interface for DB queries.

### internal/errors/
- **errors.go** — Custom error types and error handling utilities.

### internal/handler/
- **subtitle_handler.go** — HTTP handlers for subtitle operations.
- **summary_handler.go** — HTTP handlers for summary operations.
- **admin_handler.go** — HTTP handlers for admin operations.
- **user_settings_handler.go** — HTTP handlers for user settings.
- **status_handler.go** — HTTP handlers for status endpoints.

### internal/handlers/
- **admin.go** — Grouped admin HTTP handlers.
- **auth.go** — Authentication handlers (OAuth, login, etc).

### internal/i18n/
- **errors.go** — Error message localization and i18n helpers.

### internal/interfaces/
- **interfaces.go** — Service and repository interface definitions.

### internal/middleware/
- **auth.go** — Authentication middleware.
- **middleware.go** — Middleware registration and helpers.
- **admin.go** — Admin-only middleware.
- **cors.go** — CORS middleware.
- **ratelimit.go** — Rate limiting middleware.
- **logging.go** — Logging middleware.
- **language.go** — Language detection middleware.
- **middleware_test.go** — Middleware tests.
- **validation.go** — Request validation middleware.
- **error.go** — Error handling middleware.

### internal/metrics/
- **metrics.go** — Prometheus metrics and monitoring integration.

### internal/model/
- **subtitle.go** — Subtitle business model.
- **status.go** — Status business model.
- **summary.go** — Summary business model.
- **prompt_template.go** — Prompt template business model.

### internal/models/
- **status.go** — Status data model for DB/API.
- **user_settings.go** — User settings data model.
- **subtitle.go** — Subtitle data model.
- **user.go** — User data model.

### internal/prompts/
- **default_templates.go** — Default prompt templates for summarization.
- **init.go** — Prompt templates initialization.
- **prompts.go** — Prompt management logic.
- **prompts_test.go** — Tests for prompt logic.

### internal/repository/
- **models.go** — DB models for sqlc.
- **subtitles.sql.go** — sqlc-generated code for subtitles.
- **subtitle_repo.go** — Repository for subtitle entity.
- **user_settings_repository.go** — Repository for user settings.
- **summary_repository.go** — Repository for summaries.
- **prompt_template_repository.go** — Repository for prompt templates.
- **interfaces.go** — Repository interfaces.
- **user_repository.go** — Repository for users.
- **db.go** — DB connection helpers.

### internal/service/
- **subtitle_service.go** — Business logic for subtitles.
- **interfaces.go** — Service interfaces.
- **user_settings_service.go** — Business logic for user settings.
- **status_service.go** — Business logic for status.
- **summary_service.go** — Business logic for summaries.
- **metadata.go** — Video metadata logic.
- **user_service.go** — Business logic for users.
- **state.go** — State management logic.

### internal/storage/
- **service.go** — Storage service logic (local/S3).
- **service_test.go** — Storage service tests.
- **local_storage.go** — Local file storage implementation.
- **storage.go** — Storage interface and helpers.
- **cache.go** — In-memory cache implementation.
- **cache_test.go** — Cache tests.

### internal/subtitle/
- **subtitle.go** — Subtitle-specific logic (reserved/experimental).

### internal/worker/
- **pool.go** — Worker pool and task queue implementation.
- **pool_test.go** — Worker pool tests.
- **handlers.go** — Task handlers for the worker pool.
- **task.go** — Task definition and helpers.
- **interfaces.go** — Worker pool interfaces.

---

# How to Run

## 1. Requirements
- Go 1.20+ (recommended: latest stable)
- SQLite3 (for local development)
- (Optional) AWS credentials for S3 if using S3 storage
- (Optional) OpenAI API key for summarization
- (Optional) Google OAuth2 credentials for authentication

## 2. Configuration
All configuration is done via `config.yaml` in the `backend/` directory. Below are all available settings with explanations and defaults:

```yaml
server:
  port: 8080                # Port to run the HTTP server on
  read_timeout: 5s          # HTTP server read timeout
  write_timeout: 10s        # HTTP server write timeout
  shutdown_timeout: 15s     # Graceful shutdown timeout

database:
  path: data/subtitles.db   # Path to SQLite database file

storage:
  path: data/storage        # Path to local storage directory
  cache_ttl: 24h            # Cache time-to-live
  cache:
    capacity: 1000          # Max number of items in cache
    max_size_mb: 100        # Max cache size in MB

worker:
  pool_size: 10             # Number of worker goroutines
  max_retries: 3            # Max retries for failed tasks

s3:
  region: us-east-1
  bucket: subtitles
  endpoint: https://your-project.supabase.co/storage/v1/s3
  access_key_id: ""         # S3 access key (required if using S3)
  secret_key: ""            # S3 secret key (required if using S3)

openai:
  api_key: ""               # OpenAI API key (required for summarization)

google:
  client_id: ""             # Google OAuth2 client ID (required for login)
  client_secret: ""         # Google OAuth2 client secret
  redirect_url: http://localhost:8080/auth/callback

llm:
  max_tokens_per_chunk: 4000

prompt:
  templates_path: data/prompts/templates.json
  default_template: "Summarize the following text in a concise way:"

timeouts:
  default_timeout: "30s"
  llm_timeout: "60s"
  storage_timeout: "30s"
  metadata_timeout: "30s"
  download_timeout: "30s"
  upload_timeout: "30s"
  summary_timeout: "120s"
  retry_timeout: "5s"
  max_retry_timeout: "60s"

debug: false                # Enable debug mode (more logging)
```

**Required fields for production:**
- `openai.api_key` (for summarization)
- `google.client_id`, `google.client_secret` (for OAuth2 login)
- `s3.access_key_id`, `s3.secret_key` (if using S3 storage)

**For local development:**
You can use only SQLite and local storage, leaving S3 and OpenAI keys empty (summarization and S3 sync will be disabled).

## 3. Running the Application
From the `backend/` directory:

```sh
go build -o downsum
./downsum
```

## Versioning
- The project version lives in `internal/version`. The default value of `Version` is `0.1.0`; the Swagger UI at `/swagger/doc.json`/`/swagger/doc.yaml` uses the same string via `docs.SwaggerInfo.Version = version.Get()`.
- To set a specific version (for example, during a release), set `PROJECT_VERSION` or build with `-ldflags`:

  ```sh
  go build -ldflags "-X github.com/Jacke/downsum/internal/version.Version=v0.2.0 -X github.com/Jacke/downsum/internal/version.GitCommit=$(git rev-parse --short HEAD)" ./cmd/server
  ```

  The same value will appear in Swagger UI.
- For quick checks, you can export `PROJECT_VERSION`:

  ```sh
  PROJECT_VERSION=local go run ./cmd/server
  ```


Or, to run with hot reload (if you use [air](https://github.com/cosmtrek/air)):

```sh
air
```

## 4. Environment Variables
- `ENV=DEV` — enables development mode (auto-admin, test user, etc).
- `CONFIG_PATH` — path to config file (optional, default: `./config.yaml`).

## 5. Database Migrations
To apply migrations (using goose):

```sh
goose -dir migrations sqlite3 ../storage/subtitles.db up
```

---

## Subtitle Summarization

### Current state
- Asynchronous summary generation via `/api/v1/summaries/create` by submitting a task to the worker pool and saving the result to the `summaries` table and a file in storage.
- Auto-summarization on `/api/v1/fetch/{url}` (if `skip_summary=true` is not passed and user settings have it enabled).
- Legacy branch: background summarization from `setup.Setup` via `backend/summarizer` (uses OpenAI client and `summary_*` templates), writes files such as `summary.txt`/`summary_common.txt`.

### How to trigger summarization (API)
1. Ensure the `prompt_templates` table has at least one template (by default `template_id=1` is used).
2. Configure AI keys in `config/dev.yaml` or `config/prod.yaml`:
   - `ai.default_provider` (`openrouter` or `openai`)
   - `ai.openrouter.api_key` or `ai.openai.api_key`
   - `ai.summarization.default_model`
3. Start the backend and call the summary creation endpoint:

```sh
curl -X POST http://localhost:8666/api/v1/summaries/create \
  -H "Content-Type: application/json" \
  -d '{
    "subtitle_id": 123,
    "template_id": 1,
    "language": "en",
    "provider": "openrouter",
    "model": "google/gemma-2-9b-it:free"
  }'
```

4. Check the status:

```sh
curl http://localhost:8666/api/v1/summaries/123/status
```

5. Retrieve the finished text:

```sh
curl http://localhost:8666/api/v1/summaries/123/content
```

### Model and provider
- If `provider`/`model` are specified in the request, those values are used.
- Otherwise, values are taken from `ai.default_provider` and `ai.summarization.default_model`.
  - `config/dev.yaml`: `google/gemma-2-9b-it:free`
  - `config/prod.yaml`: `meta-llama/llama-3.2-3b-instruct:free`

### Prompts
- The main prompt is taken from `prompt_templates.template` and rendered via `text/template` with `{{.Content}}`.
- `backend/internal/prompts/default_templates.go` contains base templates that are convenient to use as starting points:

`summary_chunk`:
```
Please analyze the following subtitles and provide a concise summary. Focus on the main points, key ideas, and important details. Format the summary in a clear, structured way.

Subtitles:
{{.Content}}
```

`summary_reduce`:
```
Please analyze the following chunk summaries and create a comprehensive final summary. Maintain the key points while eliminating redundancy. Organize the information in a logical flow.

Chunk Summaries:
{{.Content}}
```

`summary_common`:
```
Please analyze the following summaries and create a unified summary that captures the most important information from all sources. Focus on common themes and key points while maintaining clarity and coherence.

Summaries:
{{.Content}}
```

- For the reduce step during chunking, a fallback prompt from `backend/internal/service/summary_service.go` is used:
```
Combine the following summaries into a single coherent summary:

<combinedSummaries>
```

### Where results are stored
- New pipeline: `storage/{videoID}/summaries/{summaryID}.txt` and a record in `summaries`.
- Legacy `/api/v1/view/{videoID}/summary` reads `summary_common.txt`.

---

## Authentication Flow (OAuth2, JWT, Secure Cookies)

### Overview
- The user logs in through Google OAuth2 (via `/auth/login` -> `/auth/callback`).
- After a successful login:
  - A user record is created/updated in the database.
  - JWT access (15 min) and refresh (7 days) tokens are generated.
  - **Access token** is placed in an HttpOnly Secure cookie (`access_token`).
  - **Refresh token** is placed in an HttpOnly Secure cookie (`refresh_token`) and stored encrypted in the database (never returned by the API).
  - All cookies have the flags: `HttpOnly`, `Secure`, `SameSite=Strict`, `Max-Age`.

### Endpoints
- `POST /auth/refresh` — refreshes access/refresh tokens using the refresh_token from the cookie (and updates cookies).
- `POST /auth/logout` — deletes both cookies (logout).
- `GET /auth/profile` — returns the user profile (requires a valid access_token in the cookie).

### Security Best Practices
- **Tokens only in cookies**: access/refresh are not returned in JSON, only in cookies.
- **Refresh token** is stored only in the database and cookie, never returned by the API.
- **All cookies**: HttpOnly, Secure, SameSite=Strict, Max-Age.
- **Validation**: access_token is validated as JWT in middleware; the user is fetched by claims.UserID.
- **HTTPS**: must only be used over HTTPS.

### Example Flow
1. The frontend obtains a link to Google OAuth2 via `/auth/login`.
2. After authorization, Google redirects to `/auth/callback?code=...`.
3. The server exchanges the code for a Google access_token, retrieves user info, and creates/updates the user.
4. It generates its own access/refresh tokens and places them in a secure cookie.
5. For protected endpoints (`/auth/profile`, etc.) the access_token is taken from the cookie and validated by middleware.
6. If the access_token has expired, the frontend calls `/auth/refresh` (cookie), receiving new tokens in the cookie.
7. To log out: `/auth/logout` (cookies are cleared).

---

For any questions, see the code comments in each file or contact the project maintainer.
