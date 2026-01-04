-- +goose Up
-- Add automatic summary generation settings to user_settings table
ALTER TABLE user_settings ADD COLUMN auto_generate_summary BOOLEAN DEFAULT 0;
ALTER TABLE user_settings ADD COLUMN preferred_summary_template_id INTEGER REFERENCES prompt_templates(id);

CREATE INDEX IF NOT EXISTS idx_user_settings_template ON user_settings(preferred_summary_template_id);

-- +goose Down
DROP INDEX IF EXISTS idx_user_settings_template;
ALTER TABLE user_settings DROP COLUMN preferred_summary_template_id;
ALTER TABLE user_settings DROP COLUMN auto_generate_summary;
