-- +goose Up
INSERT OR IGNORE INTO prompt_templates (name, template, description, language, intent, owner_user_id)
VALUES
    (
        'Quick Digest',
        'Summarize the following content as a short, bullet-based digest. Focus on the main ideas and key takeaways.\n\n{{.Content}}',
        'Short, bullet-based summary with the main points only.',
        'en',
        'overview',
        NULL
    ),
    (
        'Actionable Notes',
        'Extract action items, decisions, and next steps from the content. Use clear bullets and highlight owners or deadlines when mentioned.\n\n{{.Content}}',
        'Focus on next steps, tasks, and decisions.',
        'en',
        'actions',
        NULL
    ),
    (
        'Study Notes',
        'Create a structured study outline: key terms, definitions, examples, and connections between ideas.\n\n{{.Content}}',
        'Structured outline with definitions and examples.',
        'en',
        'study',
        NULL
    ),
    (
        'Highlights + Quotes',
        'Provide key takeaways and notable quotes. Use bullets for highlights and include short quotes where relevant.\n\n{{.Content}}',
        'Key takeaways plus notable quotes.',
        'en',
        'highlights',
        NULL
    ),
    (
        'Key Theses',
        'Formulate concise theses and main ideas. Use a numbered list.\n\n{{.Content}}',
        'Concise theses and main ideas.',
        'en',
        'overview',
        NULL
    ),
    (
        'Tech Breakdown',
        'Summarize the technical content: architecture, components, terminology, and flow. Use structured bullets.\n\n{{.Content}}',
        'Technical outline with terminology and architecture.',
        'en',
        'technical',
        NULL
    );

-- +goose Down
DELETE FROM prompt_templates
WHERE name IN (
    'Quick Digest',
    'Actionable Notes',
    'Study Notes',
    'Highlights + Quotes',
    'Key Theses',
    'Tech Breakdown'
);
