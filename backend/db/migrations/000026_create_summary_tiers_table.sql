-- +goose Up
-- +goose StatementBegin
CREATE TABLE summary_tiers (
    id TEXT PRIMARY KEY,
    summary_id TEXT NOT NULL,
    tier_level INTEGER NOT NULL DEFAULT 1,
    focus_areas TEXT,
    content TEXT NOT NULL,
    citations TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (summary_id) REFERENCES summaries(id) ON DELETE CASCADE
);

CREATE INDEX idx_summary_tiers_summary_id ON summary_tiers(summary_id);
CREATE INDEX idx_summary_tiers_tier_level ON summary_tiers(tier_level);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_summary_tiers_tier_level;
DROP INDEX IF EXISTS idx_summary_tiers_summary_id;
DROP TABLE IF EXISTS summary_tiers;
-- +goose StatementEnd
