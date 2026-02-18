# Notebooks Feature — Implementation TODO

## Status Overview

| Layer | Status | Notes |
|-------|--------|-------|
| Database schema | ✅ Done | Migration 000030 |
| Models | ✅ Done | `model/notebook.go` |
| Repository | ✅ Done | `repository/notebook_repository.go` |
| Service | ✅ Done | `service/notebook_service.go` |
| Handler (CRUD) | ✅ Done | `handler/notebook_handler.go` |
| Routes | ✅ Done | `app/routes.go` |
| App init | ✅ Done | `app/app.go` |
| Source abstraction | ✅ Done | `workflow/source/` |
| Workflow (process_content) | ✅ Done | `workflow/workflows/process_content.go` |
| **QueryNotebook workflow** | ✅ Done | `service/notebook_service.go` — `QueryNotebook()` |
| **Query API endpoint** | ✅ Done | `handler/notebook_handler.go` + `routes.go` |
| **Frontend — Notebook list** | ✅ Done | `frontend/components/notebooks/NotebookList.tsx` |
| **Frontend — Notebook detail** | ✅ Done | `frontend/components/notebooks/NotebookDetail.tsx` |
| **Frontend — RAG chat** | ✅ Done | `frontend/components/notebooks/NotebookChat.tsx` |
| **Frontend — Source upload** | ✅ Done | `frontend/components/notebooks/SourceAddModal.tsx` |

---

## Backend TODOs

### 1. QueryNotebook Workflow
**File:** `backend/internal/workflow/workflows/notebook.go` line ~265

```go
func QueryNotebook(ctx context.Context, notebookID, query string, ...) (*QueryResult, error) {
    // 1. Generate embedding for query via EmbeddingService
    // 2. Search vector DB with notebook's vector_namespace
    // 3. Rerank retrieved chunks (HybridSearchService)
    // 4. Build LLM context from chunks with citations
    // 5. Call LLM (OpenAI/OpenRouter) with context + query
    // 6. Return answer + citations + token usage
}
```

**Dependencies already available:**
- `EmbeddingService.GenerateEmbedding()` — single text embedding
- `QdrantStore.Search()` — filter by `notebook_id` payload
- `HybridSearchService` — BM25 + vector fusion
- `ChatService.Chat()` — LLM call with RAG context (subtitle-based, needs notebook adapter)

### 2. Notebook Query API Endpoint
**File:** `backend/internal/handler/notebook_handler.go`

Add:
```
POST /api/v1/notebooks/{notebookID}/query
Body: { "query": "...", "top_k": 5 }
Response: { "answer": "...", "citations": [...], "tokens": N }
```

### 3. Add Query Route
**File:** `backend/internal/app/routes.go`

---

## Frontend TODOs

### Architecture Decision
Use existing **Vite frontend** (`frontend/`) — main dev UI and Chrome extension source.
Add "Notebooks" tab alongside existing subtitle list.

### Components to Create

#### `frontend/components/notebooks/`

| Component | Purpose |
|-----------|---------|
| `NotebookList.tsx` | Grid of notebook cards |
| `NotebookCard.tsx` | Single notebook preview (name, source count, status) |
| `NotebookCreateModal.tsx` | Modal: name + description + settings |
| `NotebookDetail.tsx` | Full notebook view (tabs: Sources, Content, Summaries, Chat) |
| `SourceList.tsx` | List of sources with status badges |
| `SourceAddModal.tsx` | Add source: YouTube URL / file upload |
| `SourceCard.tsx` | Individual source card with status |
| `NotebookChat.tsx` | RAG query interface (chat-like UI) |
| `NotebookSummaries.tsx` | List of generated summaries |

#### `frontend/hooks/`

| Hook | Purpose |
|------|---------|
| `use-notebooks.ts` | CRUD for notebooks list |
| `use-notebook-detail.ts` | Single notebook + sources + content |
| `use-notebook-sources.ts` | Source management (add, delete, status polling) |
| `use-notebook-query.ts` | RAG query with streaming support |

### API Endpoints Used (all exist in backend)

```
GET    /api/v1/notebooks
POST   /api/v1/notebooks
GET    /api/v1/notebooks/{id}
PUT    /api/v1/notebooks/{id}
DELETE /api/v1/notebooks/{id}
POST   /api/v1/notebooks/{id}/sources
GET    /api/v1/notebooks/{id}/sources
DELETE /api/v1/notebooks/{id}/sources/{sourceId}
GET    /api/v1/notebooks/{id}/content
GET    /api/v1/notebooks/{id}/summaries
GET    /api/v1/notebooks/{id}/workflows
POST   /api/v1/notebooks/{id}/query   ← need to implement
```

### UI Flow

```
popup.tsx
  └── Tab: "Notebooks"
        ├── NotebookList (grid)
        │     └── NotebookCard [click → detail]
        ├── [+ New Notebook] button → NotebookCreateModal
        └── NotebookDetail (drawer/panel)
              ├── Tab: Sources
              │     ├── SourceList
              │     └── [+ Add Source] → SourceAddModal
              │           ├── YouTube URL input
              │           └── File upload (PDF, TXT)
              ├── Tab: Summaries
              │     └── NotebookSummaries
              └── Tab: Chat
                    └── NotebookChat (query input + answer + citations)
```

---

## Implementation Order

1. `[backend]` Implement `QueryNotebook` in `workflow/workflows/notebook.go`
2. `[backend]` Add `POST /notebooks/{id}/query` endpoint in handler + routes
3. `[frontend]` API hooks: `use-notebooks.ts`, `use-notebook-sources.ts`
4. `[frontend]` `NotebookList` + `NotebookCard` + `NotebookCreateModal`
5. `[frontend]` `NotebookDetail` with tabs
6. `[frontend]` `SourceList` + `SourceCard` + `SourceAddModal`
7. `[frontend]` `NotebookChat` (RAG query UI)
8. `[frontend]` Wire everything into `popup.tsx` as new tab
