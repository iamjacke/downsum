-- +goose Up
ALTER TABLE subtitles ADD COLUMN created_at TIMESTAMP;
ALTER TABLE subtitles ADD COLUMN updated_at TIMESTAMP;
UPDATE subtitles SET created_at = datetime('now'), updated_at = datetime('now') WHERE created_at IS NULL OR updated_at IS NULL;

-- +goose Down
ALTER TABLE subtitles DROP COLUMN created_at;
ALTER TABLE subtitles DROP COLUMN updated_at; 