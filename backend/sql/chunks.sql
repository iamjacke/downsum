-- name: CreateChunk :exec
INSERT INTO subtitle_chunks (
    id,
    subtitle_id,
    chunk_index,
    content,
    token_count,
    start_time,
    end_time,
    speaker,
    embedding_id,
    chunk_summary
) VALUES (
    ?, ?, ?, ?, ?, ?, ?, ?, ?, ?
);

-- name: GetChunk :one
SELECT * FROM subtitle_chunks WHERE id = ?;

-- name: GetChunksBySubtitle :many
SELECT * FROM subtitle_chunks
WHERE subtitle_id = ?
ORDER BY chunk_index ASC;

-- name: GetChunkBySubtitleAndIndex :one
SELECT * FROM subtitle_chunks
WHERE subtitle_id = ? AND chunk_index = ?;

-- name: UpdateChunk :exec
UPDATE subtitle_chunks
SET
    content = ?,
    token_count = ?,
    start_time = ?,
    end_time = ?,
    speaker = ?,
    embedding_id = ?,
    chunk_summary = ?
WHERE id = ?;

-- name: UpdateChunkEmbeddingID :exec
UPDATE subtitle_chunks
SET embedding_id = ?
WHERE id = ?;

-- name: UpdateChunkSummary :exec
UPDATE subtitle_chunks
SET chunk_summary = ?
WHERE id = ?;

-- name: DeleteChunk :exec
DELETE FROM subtitle_chunks WHERE id = ?;

-- name: DeleteChunksBySubtitle :exec
DELETE FROM subtitle_chunks WHERE subtitle_id = ?;

-- name: CountChunksBySubtitle :one
SELECT COUNT(*) as count FROM subtitle_chunks WHERE subtitle_id = ?;

-- name: GetChunksByIDs :many
SELECT * FROM subtitle_chunks
WHERE id IN (sqlc.slice('ids'))
ORDER BY subtitle_id, chunk_index ASC;

-- name: CreateSummaryTier :exec
INSERT INTO summary_tiers (
    id,
    summary_id,
    tier_level,
    focus_areas,
    content,
    citations
) VALUES (
    ?, ?, ?, ?, ?, ?
);

-- name: GetSummaryTier :one
SELECT * FROM summary_tiers WHERE id = ?;

-- name: GetSummaryTiersBySummary :many
SELECT * FROM summary_tiers
WHERE summary_id = ?
ORDER BY tier_level ASC;

-- name: GetSummaryTierByLevel :one
SELECT * FROM summary_tiers
WHERE summary_id = ? AND tier_level = ?;

-- name: UpdateSummaryTier :exec
UPDATE summary_tiers
SET
    focus_areas = ?,
    content = ?,
    citations = ?
WHERE id = ?;

-- name: DeleteSummaryTier :exec
DELETE FROM summary_tiers WHERE id = ?;

-- name: DeleteSummaryTiersBySummary :exec
DELETE FROM summary_tiers WHERE summary_id = ?;

-- name: CreateSummaryParams :exec
INSERT INTO summary_params (
    id,
    summary_id,
    params_hash,
    language,
    model,
    provider,
    temperature,
    max_tokens,
    focus_areas,
    include_timestamps,
    include_topics,
    include_action_items,
    custom_instructions,
    tone_style
) VALUES (
    ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?
);

-- name: GetSummaryParams :one
SELECT * FROM summary_params WHERE id = ?;

-- name: GetSummaryParamsByHash :one
SELECT * FROM summary_params WHERE params_hash = ?;

-- name: GetSummaryParamsBySummary :one
SELECT * FROM summary_params WHERE summary_id = ?;

-- name: DeleteSummaryParams :exec
DELETE FROM summary_params WHERE id = ?;

-- name: DeleteSummaryParamsBySummary :exec
DELETE FROM summary_params WHERE summary_id = ?;
