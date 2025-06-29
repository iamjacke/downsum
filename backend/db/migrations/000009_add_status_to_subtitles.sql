-- +goose Up
ALTER TABLE subtitles ADD COLUMN status TEXT DEFAULT 'pending';

-- +goose Down
ALTER TABLE subtitles DROP COLUMN status; 