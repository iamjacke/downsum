-- name: CreateAPIUsageLog :one
INSERT INTO api_usage_logs (
    user_id,
    summary_id,
    provider,
    model,
    operation,
    input_tokens,
    output_tokens,
    total_tokens,
    cost,
    duration_ms,
    request_payload,
    response_payload,
    status,
    error_message
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
RETURNING *;

-- name: GetAPIUsageLog :one
SELECT * FROM api_usage_logs
WHERE id = ?;

-- name: GetAPIUsageLogsByUser :many
SELECT * FROM api_usage_logs
WHERE user_id = ?
  AND created_at >= ?
  AND created_at <= ?
ORDER BY created_at DESC
LIMIT ? OFFSET ?;

-- name: GetAPIUsageLogsBySummary :many
SELECT * FROM api_usage_logs
WHERE summary_id = ?
ORDER BY created_at ASC;

-- name: GetAPIUsageLogsByProvider :many
SELECT * FROM api_usage_logs
WHERE provider = ?
  AND created_at >= ?
  AND created_at <= ?
ORDER BY created_at DESC
LIMIT ? OFFSET ?;

-- name: GetAPIUsageLogsByModel :many
SELECT * FROM api_usage_logs
WHERE model = ?
  AND created_at >= ?
  AND created_at <= ?
ORDER BY created_at DESC
LIMIT ? OFFSET ?;

-- name: GetAPIUsageLogsByStatus :many
SELECT * FROM api_usage_logs
WHERE status = ?
  AND created_at >= ?
  AND created_at <= ?
ORDER BY created_at DESC
LIMIT ? OFFSET ?;

-- name: GetAllAPIUsageLogs :many
SELECT * FROM api_usage_logs
WHERE created_at >= ?
  AND created_at <= ?
ORDER BY created_at DESC
LIMIT ? OFFSET ?;

-- name: GetAggregatedStatsByProvider :many
SELECT
    provider,
    COUNT(*) as total_calls,
    SUM(CASE WHEN status = 'success' THEN 1 ELSE 0 END) as success_calls,
    SUM(CASE WHEN status = 'error' THEN 1 ELSE 0 END) as error_calls,
    SUM(input_tokens) as total_input_tokens,
    SUM(output_tokens) as total_output_tokens,
    SUM(total_tokens) as total_tokens,
    SUM(cost) as total_cost,
    AVG(duration_ms) as avg_duration_ms
FROM api_usage_logs
WHERE created_at >= ? AND created_at <= ?
GROUP BY provider;

-- name: GetAggregatedStatsByModel :many
SELECT
    model,
    provider,
    COUNT(*) as total_calls,
    SUM(CASE WHEN status = 'success' THEN 1 ELSE 0 END) as success_calls,
    SUM(input_tokens) as total_input_tokens,
    SUM(output_tokens) as total_output_tokens,
    SUM(cost) as total_cost,
    AVG(duration_ms) as avg_duration_ms
FROM api_usage_logs
WHERE created_at >= ? AND created_at <= ?
GROUP BY model, provider;

-- name: GetAggregatedStatsByOperation :many
SELECT
    operation,
    COUNT(*) as total_calls,
    SUM(CASE WHEN status = 'success' THEN 1 ELSE 0 END) as success_calls,
    SUM(input_tokens) as total_input_tokens,
    SUM(output_tokens) as total_output_tokens,
    SUM(cost) as total_cost,
    AVG(duration_ms) as avg_duration_ms
FROM api_usage_logs
WHERE created_at >= ? AND created_at <= ?
GROUP BY operation;

-- name: GetUserTotalCost :one
SELECT
    COALESCE(SUM(cost), 0) as total_cost
FROM api_usage_logs
WHERE user_id = ?
  AND created_at >= ?
  AND created_at <= ?;

-- name: GetSummaryTotalCost :one
SELECT
    COALESCE(SUM(cost), 0) as total_cost,
    COALESCE(SUM(input_tokens), 0) as total_input_tokens,
    COALESCE(SUM(output_tokens), 0) as total_output_tokens
FROM api_usage_logs
WHERE summary_id = ?;

-- name: CountAPIUsageLogs :one
SELECT COUNT(*) FROM api_usage_logs
WHERE created_at >= ? AND created_at <= ?;

-- name: DeleteOldAPIUsageLogs :exec
DELETE FROM api_usage_logs
WHERE created_at < ?;
