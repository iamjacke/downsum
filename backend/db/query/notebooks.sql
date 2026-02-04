-- ============================================================================
-- Notebooks
-- ============================================================================

-- name: CreateNotebook :one
INSERT INTO notebooks (id, name, description, owner_id, vector_namespace, settings_json, created_at, updated_at)
VALUES (:id, :name, :description, :owner_id, :vector_namespace, :settings_json, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
RETURNING *;

-- name: GetNotebook :one
SELECT * FROM notebooks WHERE id = :id;

-- name: GetNotebookByOwner :one
SELECT * FROM notebooks WHERE id = :id AND owner_id = :owner_id;

-- name: ListNotebooksByOwner :many
SELECT * FROM notebooks WHERE owner_id = :owner_id ORDER BY updated_at DESC;

-- name: UpdateNotebook :exec
UPDATE notebooks
SET name = :name, description = :description, settings_json = :settings_json, updated_at = CURRENT_TIMESTAMP
WHERE id = :id AND owner_id = :owner_id;

-- name: DeleteNotebook :exec
DELETE FROM notebooks WHERE id = :id AND owner_id = :owner_id;

-- name: CountNotebooksByOwner :one
SELECT COUNT(*) FROM notebooks WHERE owner_id = :owner_id;

-- ============================================================================
-- Notebook Sources
-- ============================================================================

-- name: AddNotebookSource :one
INSERT INTO notebook_sources (id, notebook_id, source_type, input, title, status, metadata_json, added_at)
VALUES (:id, :notebook_id, :source_type, :input, :title, :status, :metadata_json, CURRENT_TIMESTAMP)
RETURNING *;

-- name: GetNotebookSource :one
SELECT * FROM notebook_sources WHERE id = :id;

-- name: GetNotebookSourceByInput :one
SELECT * FROM notebook_sources WHERE notebook_id = :notebook_id AND source_type = :source_type AND input = :input;

-- name: ListNotebookSources :many
SELECT * FROM notebook_sources WHERE notebook_id = :notebook_id ORDER BY added_at DESC;

-- name: ListNotebookSourcesByStatus :many
SELECT * FROM notebook_sources WHERE notebook_id = :notebook_id AND status = :status ORDER BY added_at DESC;

-- name: UpdateNotebookSourceStatus :exec
UPDATE notebook_sources
SET status = :status, error_message = :error_message, processed_at = CASE WHEN :status IN ('completed', 'failed', 'non_retryable') THEN CURRENT_TIMESTAMP ELSE processed_at END
WHERE id = :id;

-- name: UpdateNotebookSourceContent :exec
UPDATE notebook_sources
SET content_id = :content_id, title = :title, status = 'completed', processed_at = CURRENT_TIMESTAMP
WHERE id = :id;

-- name: DeleteNotebookSource :exec
DELETE FROM notebook_sources WHERE id = :id;

-- name: CountNotebookSources :one
SELECT COUNT(*) FROM notebook_sources WHERE notebook_id = :notebook_id;

-- name: CountNotebookSourcesByStatus :one
SELECT COUNT(*) FROM notebook_sources WHERE notebook_id = :notebook_id AND status = :status;

-- ============================================================================
-- Notebook Content
-- ============================================================================

-- name: CreateNotebookContent :one
INSERT INTO notebook_content (id, notebook_id, source_id, source_type, title, char_count, word_count, chunk_count, embedding_count, language, summary_id, raw_content_path, created_at, updated_at)
VALUES (:id, :notebook_id, :source_id, :source_type, :title, :char_count, :word_count, :chunk_count, :embedding_count, :language, :summary_id, :raw_content_path, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
RETURNING *;

-- name: GetNotebookContent :one
SELECT * FROM notebook_content WHERE id = :id;

-- name: GetNotebookContentBySourceID :one
SELECT * FROM notebook_content WHERE source_id = :source_id;

-- name: ListNotebookContent :many
SELECT * FROM notebook_content WHERE notebook_id = :notebook_id ORDER BY created_at DESC;

-- name: UpdateNotebookContentStats :exec
UPDATE notebook_content
SET chunk_count = :chunk_count, embedding_count = :embedding_count, updated_at = CURRENT_TIMESTAMP
WHERE id = :id;

-- name: UpdateNotebookContentSummary :exec
UPDATE notebook_content
SET summary_id = :summary_id, updated_at = CURRENT_TIMESTAMP
WHERE id = :id;

-- name: DeleteNotebookContent :exec
DELETE FROM notebook_content WHERE id = :id;

-- ============================================================================
-- Notebook Chunks
-- ============================================================================

-- name: CreateNotebookChunk :one
INSERT INTO notebook_chunks (id, notebook_id, content_id, chunk_index, content, start_char, end_char, page_number, start_time, end_time, speaker, embedding_id, created_at)
VALUES (:id, :notebook_id, :content_id, :chunk_index, :content, :start_char, :end_char, :page_number, :start_time, :end_time, :speaker, :embedding_id, CURRENT_TIMESTAMP)
RETURNING *;

-- name: CreateNotebookChunksBatch :copyfrom
INSERT INTO notebook_chunks (id, notebook_id, content_id, chunk_index, content, start_char, end_char, page_number, start_time, end_time, speaker, embedding_id, created_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: GetNotebookChunk :one
SELECT * FROM notebook_chunks WHERE id = :id;

-- name: ListNotebookChunks :many
SELECT * FROM notebook_chunks WHERE notebook_id = :notebook_id ORDER BY content_id, chunk_index;

-- name: ListContentChunks :many
SELECT * FROM notebook_chunks WHERE content_id = :content_id ORDER BY chunk_index;

-- name: GetChunksByEmbeddingIDs :many
SELECT * FROM notebook_chunks WHERE embedding_id IN (sqlc.slice('embedding_ids'));

-- name: UpdateChunkEmbeddingID :exec
UPDATE notebook_chunks SET embedding_id = :embedding_id WHERE id = :id;

-- name: DeleteContentChunks :exec
DELETE FROM notebook_chunks WHERE content_id = :content_id;

-- name: CountNotebookChunks :one
SELECT COUNT(*) FROM notebook_chunks WHERE notebook_id = :notebook_id;

-- ============================================================================
-- Notebook Summaries
-- ============================================================================

-- name: CreateNotebookSummary :one
INSERT INTO notebook_summaries (id, notebook_id, content_id, summary_type, summary, provider, model, language, token_count, cost, params_hash, created_at)
VALUES (:id, :notebook_id, :content_id, :summary_type, :summary, :provider, :model, :language, :token_count, :cost, :params_hash, CURRENT_TIMESTAMP)
RETURNING *;

-- name: GetNotebookSummary :one
SELECT * FROM notebook_summaries WHERE id = :id;

-- name: GetNotebookSummaryByHash :one
SELECT * FROM notebook_summaries WHERE notebook_id = :notebook_id AND content_id = :content_id AND params_hash = :params_hash;

-- name: ListNotebookSummaries :many
SELECT * FROM notebook_summaries WHERE notebook_id = :notebook_id ORDER BY created_at DESC;

-- name: ListContentSummaries :many
SELECT * FROM notebook_summaries WHERE content_id = :content_id ORDER BY created_at DESC;

-- name: DeleteNotebookSummary :exec
DELETE FROM notebook_summaries WHERE id = :id;

-- ============================================================================
-- Workflow Instances
-- ============================================================================

-- name: CreateWorkflowInstance :one
INSERT INTO workflow_instances (id, workflow_type, notebook_id, source_id, status, input_json, created_at)
VALUES (:id, :workflow_type, :notebook_id, :source_id, :status, :input_json, CURRENT_TIMESTAMP)
RETURNING *;

-- name: GetWorkflowInstance :one
SELECT * FROM workflow_instances WHERE id = :id;

-- name: ListWorkflowInstances :many
SELECT * FROM workflow_instances WHERE notebook_id = :notebook_id ORDER BY created_at DESC LIMIT :limit_count;

-- name: ListWorkflowInstancesByStatus :many
SELECT * FROM workflow_instances WHERE status = :status ORDER BY created_at DESC LIMIT :limit_count;

-- name: UpdateWorkflowInstanceStatus :exec
UPDATE workflow_instances
SET status = :status,
    started_at = CASE WHEN :status = 'running' AND started_at IS NULL THEN CURRENT_TIMESTAMP ELSE started_at END,
    completed_at = CASE WHEN :status IN ('completed', 'failed', 'cancelled') THEN CURRENT_TIMESTAMP ELSE completed_at END,
    error_message = :error_message
WHERE id = :id;

-- name: UpdateWorkflowInstanceOutput :exec
UPDATE workflow_instances
SET output_json = :output_json, status = 'completed', completed_at = CURRENT_TIMESTAMP
WHERE id = :id;

-- name: DeleteWorkflowInstance :exec
DELETE FROM workflow_instances WHERE id = :id;

-- name: CountWorkflowInstancesByStatus :one
SELECT COUNT(*) FROM workflow_instances WHERE status = :status;

-- name: CleanupOldWorkflowInstances :exec
DELETE FROM workflow_instances WHERE completed_at < :before_date;
