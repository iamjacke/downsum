-- +goose Up
-- +goose NO TRANSACTION
PRAGMA foreign_keys=OFF;
BEGIN TRANSACTION;

ALTER TABLE summaries RENAME TO summaries_old;

CREATE TEMP TABLE summary_id_map (
    old_id INTEGER PRIMARY KEY,
    new_id TEXT NOT NULL
);

INSERT INTO summary_id_map (old_id, new_id)
SELECT
    id,
    lower(hex(randomblob(16)))
FROM summaries_old;

CREATE TABLE summaries (
    id TEXT PRIMARY KEY,
    subtitle_id INTEGER NOT NULL REFERENCES subtitles(id) ON DELETE CASCADE,
    language VARCHAR(10) NOT NULL,
    prompt_template_id INTEGER NOT NULL REFERENCES prompt_templates(id),
    revision_number INTEGER NOT NULL DEFAULT 1,
    storage_path VARCHAR(255) NOT NULL,
    token_count INTEGER NOT NULL DEFAULT 0,
    processing_time INTEGER NOT NULL DEFAULT 0,
    status VARCHAR(20) NOT NULL DEFAULT 'pending',
    error TEXT,
    cost REAL NOT NULL DEFAULT 0.0,
    model VARCHAR(50) DEFAULT 'gpt-3.5-turbo',
    provider VARCHAR(50) DEFAULT 'openai',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

INSERT INTO summaries (
    id,
    subtitle_id,
    language,
    prompt_template_id,
    revision_number,
    storage_path,
    token_count,
    processing_time,
    status,
    error,
    cost,
    model,
    provider,
    created_at,
    updated_at
)
SELECT
    map.new_id,
    s.subtitle_id,
    s.language,
    s.prompt_template_id,
    s.revision_number,
    s.storage_path,
    s.token_count,
    s.processing_time,
    s.status,
    s.error,
    s.cost,
    s.model,
    s.provider,
    s.created_at,
    s.updated_at
FROM summaries_old s
JOIN summary_id_map map ON map.old_id = s.id;

CREATE INDEX IF NOT EXISTS idx_summaries_subtitle_id ON summaries(subtitle_id);
CREATE INDEX IF NOT EXISTS idx_summaries_prompt_template_id ON summaries(prompt_template_id);
CREATE INDEX IF NOT EXISTS idx_summaries_status ON summaries(status);

ALTER TABLE api_usage_logs RENAME TO api_usage_logs_old;

CREATE TABLE api_usage_logs (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER REFERENCES users(id),
    summary_id TEXT REFERENCES summaries(id),
    provider VARCHAR(50) NOT NULL,
    model VARCHAR(100) NOT NULL,
    operation VARCHAR(50) NOT NULL,
    input_tokens INTEGER NOT NULL DEFAULT 0,
    output_tokens INTEGER NOT NULL DEFAULT 0,
    total_tokens INTEGER NOT NULL DEFAULT 0,
    cost REAL NOT NULL DEFAULT 0.0,
    duration_ms INTEGER NOT NULL DEFAULT 0,
    request_payload TEXT,
    response_payload TEXT,
    status VARCHAR(20) NOT NULL DEFAULT 'success',
    error_message TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

INSERT INTO api_usage_logs (
    id,
    user_id,
    summary_id,
    provider,
    model,
    operation,
    input_tokens,
    output_tokens,
    total_tokens,
    cost,
    duration_ms,
    request_payload,
    response_payload,
    status,
    error_message,
    created_at
)
SELECT
    a.id,
    a.user_id,
    map.new_id,
    a.provider,
    a.model,
    a.operation,
    a.input_tokens,
    a.output_tokens,
    a.total_tokens,
    a.cost,
    a.duration_ms,
    a.request_payload,
    a.response_payload,
    a.status,
    a.error_message,
    a.created_at
FROM api_usage_logs_old a
LEFT JOIN summary_id_map map ON map.old_id = a.summary_id;

CREATE INDEX IF NOT EXISTS idx_api_usage_user ON api_usage_logs(user_id);
CREATE INDEX IF NOT EXISTS idx_api_usage_summary ON api_usage_logs(summary_id);
CREATE INDEX IF NOT EXISTS idx_api_usage_provider ON api_usage_logs(provider);
CREATE INDEX IF NOT EXISTS idx_api_usage_model ON api_usage_logs(model);
CREATE INDEX IF NOT EXISTS idx_api_usage_created ON api_usage_logs(created_at);
CREATE INDEX IF NOT EXISTS idx_api_usage_status ON api_usage_logs(status);
CREATE INDEX IF NOT EXISTS idx_api_usage_operation ON api_usage_logs(operation);
CREATE INDEX IF NOT EXISTS idx_api_usage_user_created ON api_usage_logs(user_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_api_usage_provider_model ON api_usage_logs(provider, model);

DROP TABLE api_usage_logs_old;
DROP TABLE summaries_old;
DROP TABLE summary_id_map;

COMMIT;
PRAGMA foreign_keys=ON;

-- +goose Down
-- +goose NO TRANSACTION
PRAGMA foreign_keys=OFF;
BEGIN TRANSACTION;

DROP TABLE IF EXISTS api_usage_logs;
DROP TABLE IF EXISTS summaries;

CREATE TABLE summaries (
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

CREATE INDEX IF NOT EXISTS idx_summaries_subtitle_id ON summaries(subtitle_id);
CREATE INDEX IF NOT EXISTS idx_summaries_prompt_template_id ON summaries(prompt_template_id);
CREATE INDEX IF NOT EXISTS idx_summaries_status ON summaries(status);

CREATE TABLE api_usage_logs (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER REFERENCES users(id),
    summary_id INTEGER REFERENCES summaries(id),
    provider VARCHAR(50) NOT NULL,
    model VARCHAR(100) NOT NULL,
    operation VARCHAR(50) NOT NULL,
    input_tokens INTEGER NOT NULL DEFAULT 0,
    output_tokens INTEGER NOT NULL DEFAULT 0,
    total_tokens INTEGER NOT NULL DEFAULT 0,
    cost REAL NOT NULL DEFAULT 0.0,
    duration_ms INTEGER NOT NULL DEFAULT 0,
    request_payload TEXT,
    response_payload TEXT,
    status VARCHAR(20) NOT NULL DEFAULT 'success',
    error_message TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_api_usage_user ON api_usage_logs(user_id);
CREATE INDEX IF NOT EXISTS idx_api_usage_summary ON api_usage_logs(summary_id);
CREATE INDEX IF NOT EXISTS idx_api_usage_provider ON api_usage_logs(provider);
CREATE INDEX IF NOT EXISTS idx_api_usage_model ON api_usage_logs(model);
CREATE INDEX IF NOT EXISTS idx_api_usage_created ON api_usage_logs(created_at);
CREATE INDEX IF NOT EXISTS idx_api_usage_status ON api_usage_logs(status);
CREATE INDEX IF NOT EXISTS idx_api_usage_operation ON api_usage_logs(operation);
CREATE INDEX IF NOT EXISTS idx_api_usage_user_created ON api_usage_logs(user_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_api_usage_provider_model ON api_usage_logs(provider, model);

COMMIT;
PRAGMA foreign_keys=ON;
