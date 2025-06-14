-- +goose Up
ALTER TABLE subtitles ADD COLUMN status TEXT NOT NULL DEFAULT 'pending';

-- +goose Down
ALTER TABLE subtitles DROP COLUMN status; 