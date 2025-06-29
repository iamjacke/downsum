-- +goose Up
CREATE TABLE IF NOT EXISTS subtitle_files (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    subtitle_id INTEGER NOT NULL,
    name TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (subtitle_id) REFERENCES subtitles(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_subtitle_files_subtitle_id ON subtitle_files(subtitle_id);

-- +goose Down
DROP INDEX IF EXISTS idx_subtitle_files_subtitle_id;
DROP TABLE IF EXISTS subtitle_files; 