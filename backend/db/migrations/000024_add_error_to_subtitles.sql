-- +goose Up
ALTER TABLE subtitles ADD COLUMN error TEXT NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE subtitles DROP COLUMN error;
