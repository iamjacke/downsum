-- +goose Up
CREATE TABLE IF NOT EXISTS subtitles (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    video_id TEXT NOT NULL UNIQUE,
    title TEXT,
    added_at TEXT,
    author TEXT,
    author_url TEXT,
    url TEXT,
    thumbnail TEXT
);

-- +goose Down
DROP TABLE subtitles;