-- name: GetSubtitle :one
SELECT id, video_id, title, added_at, author, author_url, url, thumbnail, user_id, created_at, updated_at FROM subtitles WHERE video_id = ?;

-- name: InsertSubtitle :exec
INSERT INTO subtitles (video_id, title, added_at, author, author_url, url, thumbnail, user_id, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
ON CONFLICT(video_id) DO UPDATE SET
  title = excluded.title,
  added_at = excluded.added_at,
  author = excluded.author,
  author_url = excluded.author_url,
  url = excluded.url,
  thumbnail = excluded.thumbnail,
  user_id = excluded.user_id,
  updated_at = CURRENT_TIMESTAMP;

-- name: ListSubtitles :many
SELECT id, video_id, title, added_at, author, author_url, url, thumbnail, user_id, created_at, updated_at FROM subtitles ORDER BY added_at DESC; 