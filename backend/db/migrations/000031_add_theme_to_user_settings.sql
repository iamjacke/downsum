-- +goose Up
ALTER TABLE user_settings ADD COLUMN theme TEXT NOT NULL DEFAULT 'default';
ALTER TABLE user_settings ADD COLUMN color_mode TEXT NOT NULL DEFAULT 'system';

-- +goose Down
ALTER TABLE user_settings DROP COLUMN color_mode;
ALTER TABLE user_settings DROP COLUMN theme;
