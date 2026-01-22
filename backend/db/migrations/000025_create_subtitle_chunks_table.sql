-- +goose Up
-- +goose StatementBegin
CREATE TABLE subtitle_chunks (
    id TEXT PRIMARY KEY,
    subtitle_id INTEGER NOT NULL,
    chunk_index INTEGER NOT NULL,
    content TEXT NOT NULL,
    token_count INTEGER NOT NULL DEFAULT 0,
    start_time TEXT,
    end_time TEXT,
    speaker TEXT,
    embedding_id TEXT,
    chunk_summary TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (subtitle_id) REFERENCES subtitles(id) ON DELETE CASCADE
);

CREATE INDEX idx_subtitle_chunks_subtitle_id ON subtitle_chunks(subtitle_id);
CREATE INDEX idx_subtitle_chunks_embedding_id ON subtitle_chunks(embedding_id);
CREATE UNIQUE INDEX idx_subtitle_chunks_unique ON subtitle_chunks(subtitle_id, chunk_index);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_subtitle_chunks_unique;
DROP INDEX IF EXISTS idx_subtitle_chunks_embedding_id;
DROP INDEX IF EXISTS idx_subtitle_chunks_subtitle_id;
DROP TABLE IF EXISTS subtitle_chunks;
-- +goose StatementEnd
