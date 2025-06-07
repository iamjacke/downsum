-- +goose Up
CREATE TABLE IF NOT EXISTS summaries (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    subtitle_id INTEGER NOT NULL REFERENCES subtitles(id) ON DELETE CASCADE,
    language VARCHAR(10) NOT NULL,
    prompt_template_id INTEGER NOT NULL REFERENCES prompt_templates(id),
    revision_number INTEGER NOT NULL DEFAULT 1,
    storage_path VARCHAR(255) NOT NULL,
    token_count INTEGER NOT NULL DEFAULT 0,
    processing_time INTEGER NOT NULL DEFAULT 0,
    status VARCHAR(20) NOT NULL DEFAULT 'pending',
    error TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Create indexes if they don't exist
CREATE INDEX IF NOT EXISTS idx_summaries_subtitle_id ON summaries(subtitle_id);
CREATE INDEX IF NOT EXISTS idx_summaries_prompt_template_id ON summaries(prompt_template_id);
CREATE INDEX IF NOT EXISTS idx_summaries_status ON summaries(status);

-- +goose Down
DROP TABLE IF EXISTS summaries; 