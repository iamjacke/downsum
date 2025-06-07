-- +goose Up
-- Drop existing indexes if they exist
DROP INDEX IF EXISTS idx_subtitles_video_id;
DROP INDEX IF EXISTS idx_subtitles_user_id;

-- Create new table with correct structure
CREATE TABLE subtitles_new (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    video_id TEXT NOT NULL UNIQUE,
    title TEXT NOT NULL DEFAULT '',
    added_at TEXT NOT NULL DEFAULT '',
    author TEXT NOT NULL DEFAULT '',
    author_url TEXT NOT NULL DEFAULT '',
    url TEXT NOT NULL DEFAULT '',
    thumbnail TEXT NOT NULL DEFAULT '',
    user_id INTEGER NOT NULL DEFAULT 1,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Copy data from old table to new table
INSERT INTO subtitles_new (
    id, video_id, title, added_at, author, author_url, url, thumbnail, user_id, created_at, updated_at
)
SELECT 
    id, video_id, title, added_at, author, author_url, url, thumbnail, user_id,
    COALESCE(created_at, CURRENT_TIMESTAMP),
    COALESCE(updated_at, CURRENT_TIMESTAMP)
FROM subtitles;

-- Drop old table and rename new one
DROP TABLE subtitles;
ALTER TABLE subtitles_new RENAME TO subtitles;

-- Create indexes
CREATE INDEX IF NOT EXISTS idx_subtitles_video_id ON subtitles(video_id);
CREATE INDEX IF NOT EXISTS idx_subtitles_user_id ON subtitles(user_id);

-- +goose Down
-- Drop existing indexes
DROP INDEX IF EXISTS idx_subtitles_video_id;
DROP INDEX IF EXISTS idx_subtitles_user_id;

-- Create old table structure
CREATE TABLE subtitles_old (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    video_id TEXT NOT NULL UNIQUE,
    title TEXT NOT NULL DEFAULT '',
    added_at TEXT NOT NULL DEFAULT '',
    author TEXT NOT NULL DEFAULT '',
    author_url TEXT NOT NULL DEFAULT '',
    url TEXT NOT NULL DEFAULT '',
    thumbnail TEXT NOT NULL DEFAULT '',
    user_id INTEGER NOT NULL DEFAULT 1
);

-- Copy data back
INSERT INTO subtitles_old (
    id, video_id, title, added_at, author, author_url, url, thumbnail, user_id
)
SELECT 
    id, video_id, title, added_at, author, author_url, url, thumbnail, user_id
FROM subtitles;

-- Drop new table and rename old one
DROP TABLE subtitles;
ALTER TABLE subtitles_old RENAME TO subtitles; 