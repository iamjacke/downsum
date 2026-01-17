-- name: CreateYouTubeToken :one
INSERT INTO youtube_tokens (user_id, access_token, refresh_token, token_type, expiry, scopes, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
RETURNING *;

-- name: GetYouTubeTokenByUserID :one
SELECT * FROM youtube_tokens WHERE user_id = ?;

-- name: UpdateYouTubeToken :exec
UPDATE youtube_tokens
SET access_token = ?, refresh_token = ?, token_type = ?, expiry = ?, scopes = ?, updated_at = CURRENT_TIMESTAMP
WHERE user_id = ?;

-- name: UpsertYouTubeToken :exec
INSERT INTO youtube_tokens (user_id, access_token, refresh_token, token_type, expiry, scopes, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
ON CONFLICT(user_id) DO UPDATE SET
    access_token = excluded.access_token,
    refresh_token = excluded.refresh_token,
    token_type = excluded.token_type,
    expiry = excluded.expiry,
    scopes = excluded.scopes,
    updated_at = CURRENT_TIMESTAMP;

-- name: DeleteYouTubeToken :exec
DELETE FROM youtube_tokens WHERE user_id = ?;

-- name: GetExpiredYouTubeTokens :many
SELECT * FROM youtube_tokens WHERE expiry < CURRENT_TIMESTAMP;
