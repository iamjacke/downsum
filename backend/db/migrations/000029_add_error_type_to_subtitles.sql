-- +goose Up
-- +goose StatementBegin
ALTER TABLE subtitles ADD COLUMN error_type TEXT NOT NULL DEFAULT '';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE subtitles DROP COLUMN error_type;
-- +goose StatementEnd
