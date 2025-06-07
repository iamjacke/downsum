-- name: GetSubtitle :one
SELECT id, video_id, title, added_at, author, author_url, url, thumbnail, user_id FROM subtitles WHERE video_id = ?;

-- name: InsertSubtitle :exec
INSERT INTO subtitles (video_id, title, added_at, author, author_url, url, thumbnail, user_id)
VALUES (?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(video_id) DO UPDATE SET
  title = excluded.title,
  added_at = excluded.added_at,
  author = excluded.author,
  author_url = excluded.author_url,
  url = excluded.url,
  thumbnail = excluded.thumbnail,
  user_id = excluded.user_id;

-- name: ListSubtitles :many
SELECT id, video_id, title, added_at, author, author_url, url, thumbnail, user_id FROM subtitles ORDER BY added_at DESC; 