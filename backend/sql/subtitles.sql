-- name: GetSubtitle :one
SELECT id, video_id, title, added_at, author, author_url, url, thumbnail, user_id, status, error, created_at, updated_at FROM subtitles WHERE video_id = ?;

-- name: InsertSubtitle :exec
INSERT INTO subtitles (video_id, title, added_at, author, author_url, url, thumbnail, user_id, status, error, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
ON CONFLICT(video_id) DO UPDATE SET
  title = excluded.title,
  added_at = excluded.added_at,
  author = excluded.author,
  author_url = excluded.author_url,
  url = excluded.url,
  thumbnail = excluded.thumbnail,
  status = excluded.status,
  error = excluded.error,
  user_id = excluded.user_id,
  updated_at = CURRENT_TIMESTAMP;

-- name: ListSubtitles :many
SELECT id, video_id, title, added_at, author, author_url, url, thumbnail, user_id, status, error, created_at, updated_at FROM subtitles ORDER BY added_at DESC;

-- name: UpdateSubtitleRAGStatus :exec
UPDATE subtitles
SET rag_status = ?, rag_processed_at = ?, chunks_count = ?, updated_at = CURRENT_TIMESTAMP
WHERE id = ?;

-- name: GetSubtitleRAGStatus :one
SELECT id, video_id, rag_status, rag_processed_at, chunks_count FROM subtitles WHERE id = ?;

-- name: GetSubtitleByID :one
SELECT id, video_id, title, added_at, author, author_url, url, thumbnail, user_id, status, error, created_at, updated_at FROM subtitles WHERE id = ?;

-- name: ListSubtitlesPendingRAG :many
SELECT id, video_id, title, status FROM subtitles
WHERE rag_status = 'pending' AND status = 'completed'
ORDER BY created_at ASC
LIMIT ?; 
