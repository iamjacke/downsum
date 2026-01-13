-- +goose Up
-- mark older in-flight duplicates as failed to allow unique index
WITH ranked AS (
    SELECT
        id,
        ROW_NUMBER() OVER (
            PARTITION BY subtitle_id, prompt_template_id, language
            ORDER BY updated_at DESC, created_at DESC
        ) AS rn
    FROM summaries
    WHERE status IN ('pending', 'processing')
)
UPDATE summaries
SET status = 'failed',
    error = 'superseded by newer in-flight summary',
    updated_at = CURRENT_TIMESTAMP
WHERE id IN (SELECT id FROM ranked WHERE rn > 1);

CREATE UNIQUE INDEX IF NOT EXISTS idx_summaries_inflight_unique
ON summaries (subtitle_id, prompt_template_id, language)
WHERE status IN ('pending', 'processing');

-- +goose Down
DROP INDEX IF EXISTS idx_summaries_inflight_unique;
