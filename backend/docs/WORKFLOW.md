# Workflow System Documentation

## Overview

The workflow system provides durable, fault-tolerant content processing pipelines using [go-workflows](https://github.com/cschleiden/go-workflows). It supports multiple content sources (YouTube, PDF, TXT, URL, DOCX) and enables complex processing chains including extraction, chunking, embedding, and summarization.

## Architecture

```
┌─────────────────────────────────────────────────────────────────────┐
│                         HTTP API Layer                               │
│  POST /api/v1/workflows/youtube                                      │
│  POST /api/v1/workflows/pdf                                          │
│  POST /api/v1/workflows/url                                          │
│  POST /api/v1/workflows/notebook/add                                 │
│  GET  /api/v1/workflows/{instanceID}                                 │
└─────────────────────────────────────────────────────────────────────┘
                                   │
                                   ▼
┌─────────────────────────────────────────────────────────────────────┐
│                      Workflow Manager                                │
│  - Orchestrates workflow execution                                   │
│  - Manages source registry                                           │
│  - Provides high-level API                                           │
└─────────────────────────────────────────────────────────────────────┘
                                   │
                                   ▼
┌─────────────────────────────────────────────────────────────────────┐
│                      Workflow Engine                                 │
│  - SQLite-backed durable execution                                   │
│  - Workflow and activity workers                                     │
│  - Automatic retry with exponential backoff                          │
└─────────────────────────────────────────────────────────────────────┘
                                   │
              ┌────────────────────┼────────────────────┐
              ▼                    ▼                    ▼
┌──────────────────┐  ┌──────────────────┐  ┌──────────────────┐
│    Workflows     │  │    Activities    │  │     Sources      │
│  ProcessContent  │  │  FetchContent    │  │  YouTubeSource   │
│  AddToNotebook   │  │  ChunkContent    │  │  PDFSource       │
│  BatchAdd...     │  │  EmbedChunks     │  │  TXTSource       │
│  QueryNotebook   │  │  Summarize       │  │  URLSource       │
└──────────────────┘  └──────────────────┘  └──────────────────┘
```

## Key Components

### 1. Workflow Manager (`internal/workflow/setup.go`)

The central orchestrator that initializes and coordinates all workflow components.

```go
config := workflow.Config{
    DatabasePath:    "storage/workflows.db",
    WorkflowWorkers: 2,
    ActivityWorkers: 4,
    StoragePath:     "storage/content",
    ContentService:  contentSvc,  // For YouTube retry logic
}

manager, err := workflow.NewManager(logger, config)
if err != nil {
    return err
}

// Start processing
if err := manager.Start(ctx); err != nil {
    return err
}

// Stop gracefully
defer manager.Stop(ctx)
```

### 2. Source Registry (`internal/workflow/source/`)

Manages different content sources with a unified interface:

| Source Type | Description | Implementation |
|-------------|-------------|----------------|
| `youtube` | YouTube video subtitles | Uses existing SubtitleContentService |
| `pdf` | PDF documents | Extracts text from PDF files |
| `txt` | Plain text files | Reads and processes text files |
| `url` | Web pages | Fetches and extracts web content |
| `docx` | Word documents | Extracts text from DOCX files |

```go
// Register a custom source
registry.Register(source.SourceTypeYouTube, NewYouTubeSource(contentService, logger))

// Fetch content from any source
raw, err := registry.Fetch(ctx, source.SourceTypeYouTube, videoURL, opts)
```

### 3. Activities (`internal/workflow/activities/`)

Activities are the atomic units of work:

| Activity | Description |
|----------|-------------|
| `FetchContent` | Fetches raw content from a source |
| `ExtractContent` | Extracts text from raw content |
| `ChunkContent` | Splits content into chunks |
| `EmbedChunks` | Generates embeddings and stores in vector DB |
| `Summarize` | Generates AI summary with provider fallback |
| `CheckSourceAvailability` | Checks if source is available for retry logic |

### 4. Workflows (`internal/workflow/workflows/`)

Workflows orchestrate activities:

#### ProcessContent
Main workflow for processing any content type:
```
Fetch → Extract → Chunk → [Embed, Summarize] (parallel)
```

#### AddSourceToNotebook
Adds a single source to a notebook with full processing.

#### BatchAddSourcesToNotebook
Adds multiple sources to a notebook (parallel or sequential).

#### QueryNotebook
Queries a notebook using RAG (Retrieval-Augmented Generation).

## Durable Execution

The workflow system uses **durable execution** - workflows survive crashes and continue from the last checkpoint:

1. **Event Sourcing**: All workflow state changes are persisted to SQLite
2. **Automatic Recovery**: On restart, workflows resume from their last state
3. **Retry Logic**: Activities automatically retry with exponential backoff
4. **Idempotency**: Activities can be safely re-executed

### Retry Configuration

```go
activityOpts := workflow.ActivityOptions{
    RetryOptions: workflow.RetryOptions{
        MaxAttempts:        3,              // Max retry attempts
        FirstRetryInterval: time.Second,    // Initial delay
        MaxRetryInterval:   time.Minute,    // Max delay
        BackoffCoefficient: 2.0,            // Exponential factor
    },
}
```

## Provider Fallback Chain

The summarization activity supports multiple AI providers with automatic fallback:

```go
input := SummarizeInput{
    Text:      content,
    Providers: []string{"claude", "openai", "openrouter"},
}
```

If Claude fails, it automatically tries OpenAI, then OpenRouter.

## API Endpoints

### Process YouTube Video
```http
POST /api/v1/workflows/youtube
Content-Type: application/json

{
  "video_url": "https://www.youtube.com/watch?v=abc123",
  "notebook_id": "notebook-uuid",
  "language": "en"
}

Response:
{
  "instance_id": "workflow-instance-uuid"
}
```

### Process PDF Document
```http
POST /api/v1/workflows/pdf
Content-Type: application/json

{
  "file_path": "/path/to/document.pdf",
  "notebook_id": "notebook-uuid"
}
```

### Process Web URL
```http
POST /api/v1/workflows/url
Content-Type: application/json

{
  "url": "https://example.com/article",
  "notebook_id": "notebook-uuid"
}
```

### Add Source to Notebook
```http
POST /api/v1/workflows/notebook/add
Content-Type: application/json

{
  "notebook_id": "notebook-uuid",
  "source_type": "youtube",
  "input": "https://www.youtube.com/watch?v=xyz789",
  "language": "en"
}
```

### Get Workflow Status
```http
GET /api/v1/workflows/{instanceID}

Response:
{
  "instance_id": "workflow-uuid",
  "status": "completed",
  "created_at": "2024-01-15T10:30:00Z",
  "completed_at": "2024-01-15T10:31:30Z"
}
```

## Database Schema

The workflow system uses the following tables (see `db/migrations/000030_create_notebooks_table.sql`):

- `notebooks` - Notebook metadata
- `notebook_sources` - Sources added to notebooks
- `notebook_content` - Processed content
- `notebook_chunks` - Content chunks
- `notebook_summaries` - Generated summaries
- `workflow_instances` - Workflow execution tracking

## Configuration

### Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `WORKFLOW_DB_PATH` | SQLite database path | `storage/workflows.db` |
| `WORKFLOW_WORKERS` | Number of workflow workers | `2` |
| `ACTIVITY_WORKERS` | Number of activity workers | `4` |

### Config File (`config/dev.yaml`)

```yaml
workflow:
  database_path: "storage/workflows.db"
  workflow_workers: 2
  activity_workers: 4
  storage_path: "storage/content"
```

## Error Handling

### Retryable vs Non-Retryable Errors

The system distinguishes between retryable and non-retryable errors:

```go
// Check source availability for retry decision
available, _ := checkSourceAvailability(ctx, sourceType, input)
if !available {
    // Source unavailable - mark as non-retryable
    output.Status = "failed_non_retryable"
    return output, nil
}
// Source available but fetch failed - retryable
return output, fetchErr
```

### Error States

| Status | Description | Action |
|--------|-------------|--------|
| `processing` | Workflow is running | Wait |
| `completed` | Successfully finished | Done |
| `failed` | Retryable error | Auto-retry or manual retry |
| `failed_non_retryable` | Source unavailable | Manual intervention |

## Extending the System

### Adding a New Source Type

1. Create source implementation in `internal/workflow/source/`:

```go
type CustomSource struct {
    logger *zap.Logger
}

func (s *CustomSource) Type() SourceType {
    return SourceType("custom")
}

func (s *CustomSource) Fetch(ctx context.Context, input string, opts FetchOptions) (*RawContent, error) {
    // Implementation
}

func (s *CustomSource) IsAvailable(ctx context.Context, input string) (bool, error) {
    // Check availability
}

func (s *CustomSource) Validate(input string) error {
    // Validate input
}

func (s *CustomSource) Extract(ctx context.Context, raw *RawContent) (*ExtractedContent, error) {
    // Extract text
}
```

2. Register in `setup.go`:

```go
m.sourceRegistry.Register(source.SourceType("custom"), NewCustomSource(logger))
```

### Adding a New Activity

1. Add input/output types in `activities.go`:

```go
type CustomInput struct {
    Data string `json:"data"`
}

type CustomOutput struct {
    Result string `json:"result"`
}
```

2. Add activity method:

```go
func (a *Activities) customActivity(ctx context.Context, input CustomInput) (*CustomOutput, error) {
    // Implementation
}
```

3. Add package-level wrapper:

```go
func CustomActivity(ctx context.Context, input CustomInput) (*CustomOutput, error) {
    a := getGlobalActivities()
    if a == nil {
        return nil, fmt.Errorf("activities not initialized")
    }
    return a.customActivity(ctx, input)
}
```

4. Register in `setup.go`:

```go
m.engine.RegisterActivity(activities.CustomActivity)
```

### Adding a New Workflow

1. Create workflow in `workflows/`:

```go
func CustomWorkflow(ctx workflow.Context, input CustomInput) (*CustomOutput, error) {
    // Use activities
    future := workflow.ExecuteActivity[*SomeOutput](ctx, opts, activities.SomeActivity, input)
    result, err := future.Get(ctx)
    // ...
}
```

2. Register in `setup.go`:

```go
m.engine.RegisterWorkflow(workflows.CustomWorkflow)
```

## Testing

Run workflow tests:

```bash
# Unit tests
cd backend && go test ./internal/workflow/... -v

# Integration tests
cd backend && go test ./internal/workflow/... -v -tags=integration
```

## Monitoring

### Workflow Metrics

The system exposes metrics via Prometheus:

- `workflow_executions_total` - Total workflow executions
- `workflow_duration_seconds` - Workflow execution duration
- `activity_executions_total` - Total activity executions
- `activity_errors_total` - Activity errors by type

### Logging

All workflow operations are logged with structured fields:

```go
logger.Info("content processing completed",
    zap.String("content_id", output.ContentID),
    zap.Int("chunk_count", output.ChunkCount),
    zap.Int("embedding_count", output.EmbeddingCount),
)
```

## Best Practices

1. **Keep activities small and focused** - Each activity should do one thing well
2. **Use idempotent operations** - Activities may be retried
3. **Set appropriate timeouts** - Prevent workflows from hanging
4. **Monitor workflow status** - Track failed workflows
5. **Use provider fallback** - Don't rely on a single AI provider
6. **Test with different sources** - Ensure all source types work correctly
