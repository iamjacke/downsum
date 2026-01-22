-- +goose Up
-- +goose StatementBegin
ALTER TABLE subtitles ADD COLUMN rag_status TEXT DEFAULT 'pending';
ALTER TABLE subtitles ADD COLUMN rag_processed_at TIMESTAMP;
ALTER TABLE subtitles ADD COLUMN chunks_count INTEGER DEFAULT 0;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- SQLite doesn't support DROP COLUMN in older versions, so we recreate the table
-- For newer SQLite versions (3.35.0+), these would work:
-- ALTER TABLE subtitles DROP COLUMN rag_status;
-- ALTER TABLE subtitles DROP COLUMN rag_processed_at;
-- ALTER TABLE subtitles DROP COLUMN chunks_count;

-- Create backup table without rag columns
CREATE TABLE subtitles_backup AS
SELECT id, video_id, title, added_at, author, author_url, url, thumbnail,
       user_id, status, error, created_at, updated_at
FROM subtitles;

-- Drop original table
DROP TABLE subtitles;

-- Recreate table from backup
CREATE TABLE subtitles (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    video_id TEXT NOT NULL UNIQUE,
    title TEXT NOT NULL,
    added_at TEXT NOT NULL,
    author TEXT,
    author_url TEXT,
    url TEXT NOT NULL,
    thumbnail TEXT,
    user_id INTEGER NOT NULL,
    status TEXT DEFAULT 'pending',
    error TEXT DEFAULT '',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

INSERT INTO subtitles SELECT * FROM subtitles_backup;
DROP TABLE subtitles_backup;
-- +goose StatementEnd
