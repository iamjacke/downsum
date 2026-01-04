-- +goose Up
-- Add cost tracking and provider information to summaries table
ALTER TABLE summaries ADD COLUMN cost REAL DEFAULT 0.0;
ALTER TABLE summaries ADD COLUMN model VARCHAR(50) DEFAULT 'gpt-3.5-turbo';
ALTER TABLE summaries ADD COLUMN provider VARCHAR(50) DEFAULT 'openai';

CREATE INDEX IF NOT EXISTS idx_summaries_model ON summaries(model);
CREATE INDEX IF NOT EXISTS idx_summaries_provider ON summaries(provider);

-- +goose Down
DROP INDEX IF EXISTS idx_summaries_provider;
DROP INDEX IF EXISTS idx_summaries_model;
ALTER TABLE summaries DROP COLUMN provider;
ALTER TABLE summaries DROP COLUMN model;
ALTER TABLE summaries DROP COLUMN cost;
