-- name: InsertSubtitle :exec
INSERT INTO subtitles (video_id, title, added_at, author, author_url, url, thumbnail)
VALUES (:video_id, :title, :added_at, :author, :author_url, :url, :thumbnail)
ON CONFLICT(video_id) DO UPDATE SET
  title = excluded.title,
  added_at = excluded.added_at,
  author = excluded.author,
  author_url = excluded.author_url,
  url = excluded.url,
  thumbnail = excluded.thumbnail;

-- name: GetSubtitle :one
SELECT * FROM subtitles WHERE video_id = :video_id;

-- name: ListSubtitles :many
SELECT * FROM subtitles ORDER BY added_at DESC;

-- name: DeleteSubtitle :exec
DELETE FROM subtitles WHERE video_id = :video_id;