-- name: CreateSummary :exec
INSERT INTO summaries (
    id,
    subtitle_id,
    language,
    prompt_template_id,
    revision_number,
    storage_path,
    token_count,
    processing_time,
    status,
    error,
    cost,
    model,
    provider
) VALUES (
    ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?
);

-- name: GetSummary :one
SELECT * FROM summaries WHERE id = ?;

-- name: GetSummaryBySubtitleAndTemplate :one
SELECT * FROM summaries 
WHERE subtitle_id = ? AND prompt_template_id = ?
ORDER BY revision_number DESC
LIMIT 1;

-- name: ListSummariesBySubtitle :many
SELECT * FROM summaries 
WHERE subtitle_id = ?
ORDER BY created_at DESC;

-- name: UpdateSummary :exec
UPDATE summaries
SET 
    language = ?,
    prompt_template_id = ?,
    revision_number = ?,
    storage_path = ?,
    token_count = ?,
    processing_time = ?,
    status = ?,
    error = ?,
    cost = ?,
    model = ?,
    provider = ?,
    updated_at = CURRENT_TIMESTAMP
WHERE id = ?;

-- name: DeleteSummary :exec
DELETE FROM summaries WHERE id = ?;

-- name: GetLatestRevision :one
SELECT revision_number FROM summaries
WHERE subtitle_id = ? AND prompt_template_id = ?
ORDER BY revision_number DESC
LIMIT 1; 
