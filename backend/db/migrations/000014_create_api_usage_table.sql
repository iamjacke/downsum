-- +goose Up
-- Create comprehensive API usage logging table for tracking all AI API calls
CREATE TABLE IF NOT EXISTS api_usage_logs (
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

-- Indexes for efficient querying
CREATE INDEX IF NOT EXISTS idx_api_usage_user ON api_usage_logs(user_id);
CREATE INDEX IF NOT EXISTS idx_api_usage_summary ON api_usage_logs(summary_id);
CREATE INDEX IF NOT EXISTS idx_api_usage_provider ON api_usage_logs(provider);
CREATE INDEX IF NOT EXISTS idx_api_usage_model ON api_usage_logs(model);
CREATE INDEX IF NOT EXISTS idx_api_usage_created ON api_usage_logs(created_at);
CREATE INDEX IF NOT EXISTS idx_api_usage_status ON api_usage_logs(status);
CREATE INDEX IF NOT EXISTS idx_api_usage_operation ON api_usage_logs(operation);

-- Composite index for common queries
CREATE INDEX IF NOT EXISTS idx_api_usage_user_created ON api_usage_logs(user_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_api_usage_provider_model ON api_usage_logs(provider, model);

-- +goose Down
DROP INDEX IF EXISTS idx_api_usage_provider_model;
DROP INDEX IF NOT EXISTS idx_api_usage_user_created;
DROP INDEX IF EXISTS idx_api_usage_operation;
DROP INDEX IF EXISTS idx_api_usage_status;
DROP INDEX IF EXISTS idx_api_usage_created;
DROP INDEX IF EXISTS idx_api_usage_model;
DROP INDEX IF EXISTS idx_api_usage_provider;
DROP INDEX IF EXISTS idx_api_usage_summary;
DROP INDEX IF EXISTS idx_api_usage_user;
DROP TABLE IF EXISTS api_usage_logs;
