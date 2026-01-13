-- +goose Up
ALTER TABLE prompt_templates ADD COLUMN intent TEXT NOT NULL DEFAULT 'overview';

UPDATE prompt_templates
SET intent = 'overview'
WHERE intent IS NULL OR TRIM(intent) = '';

-- +goose Down
ALTER TABLE prompt_templates DROP COLUMN intent;
