-- +goose Up
-- Add hierarchical chunking columns to notebook_chunks table.
-- level: 1=section (~2000 chars), 2=paragraph (~500 chars), 3=sentence (~100 chars).
-- parent_id: ID of the parent chunk (NULL for L1 chunks).
-- char_start / char_end: absolute byte offsets within the original source document.

ALTER TABLE notebook_chunks ADD COLUMN level INTEGER NOT NULL DEFAULT 3;
ALTER TABLE notebook_chunks ADD COLUMN parent_id TEXT REFERENCES notebook_chunks(id);
ALTER TABLE notebook_chunks ADD COLUMN char_start INTEGER NOT NULL DEFAULT 0;
ALTER TABLE notebook_chunks ADD COLUMN char_end INTEGER NOT NULL DEFAULT 0;

CREATE INDEX IF NOT EXISTS idx_notebook_chunks_parent_id ON notebook_chunks(parent_id);
CREATE INDEX IF NOT EXISTS idx_notebook_chunks_level ON notebook_chunks(level);

-- +goose Down
-- SQLite supports DROP COLUMN since version 3.35.0 (2021-03-12).
DROP INDEX IF EXISTS idx_notebook_chunks_level;
DROP INDEX IF EXISTS idx_notebook_chunks_parent_id;
ALTER TABLE notebook_chunks DROP COLUMN char_end;
ALTER TABLE notebook_chunks DROP COLUMN char_start;
ALTER TABLE notebook_chunks DROP COLUMN parent_id;
ALTER TABLE notebook_chunks DROP COLUMN level;
