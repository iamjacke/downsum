-- +goose Up
CREATE TABLE IF NOT EXISTS subtitle_progress (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    video_id TEXT NOT NULL UNIQUE,
    type TEXT NOT NULL DEFAULT 'pending',
    progress INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_subtitle_progress_video_id ON subtitle_progress(video_id);

-- +goose Down
DROP INDEX IF EXISTS idx_subtitle_progress_video_id;
DROP TABLE IF EXISTS subtitle_progress; 