-- name: GetUserSettings :one
SELECT * FROM user_settings WHERE user_id = ?;

-- name: CreateUserSettings :exec
INSERT INTO user_settings (user_id, language, created_at, updated_at)
VALUES (?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP);

-- name: UpdateUserSettings :exec
UPDATE user_settings
SET language = ?, updated_at = CURRENT_TIMESTAMP
WHERE user_id = ?; 