-- +goose Up
INSERT OR IGNORE INTO prompt_templates (id, name, template)
VALUES (
    1,
    'default',
    'Summarize the following text in a concise way while highlighting key points and providing actionable insights:\n\n{{.Content}}'
);

-- +goose Down
DELETE FROM prompt_templates
WHERE id = 1 AND name = 'default';
