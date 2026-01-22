-- +goose Up
-- +goose StatementBegin
CREATE TABLE summary_params (
    id TEXT PRIMARY KEY,
    summary_id TEXT NOT NULL,
    params_hash TEXT NOT NULL,
    language TEXT NOT NULL DEFAULT 'en',
    model TEXT NOT NULL,
    provider TEXT NOT NULL,
    temperature REAL DEFAULT 0.7,
    max_tokens INTEGER DEFAULT 4000,
    focus_areas TEXT,
    include_timestamps INTEGER DEFAULT 0,
    include_topics INTEGER DEFAULT 0,
    include_action_items INTEGER DEFAULT 0,
    custom_instructions TEXT,
    tone_style TEXT DEFAULT 'formal',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (summary_id) REFERENCES summaries(id) ON DELETE CASCADE
);

CREATE UNIQUE INDEX idx_summary_params_hash ON summary_params(params_hash);
CREATE INDEX idx_summary_params_summary_id ON summary_params(summary_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_summary_params_summary_id;
DROP INDEX IF EXISTS idx_summary_params_hash;
DROP TABLE IF EXISTS summary_params;
-- +goose StatementEnd
