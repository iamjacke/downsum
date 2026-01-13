-- +goose Up
ALTER TABLE prompt_templates ADD COLUMN description TEXT NOT NULL DEFAULT '';
ALTER TABLE prompt_templates ADD COLUMN language TEXT NOT NULL DEFAULT 'en';
ALTER TABLE prompt_templates ADD COLUMN owner_user_id INTEGER NULL REFERENCES users(id);

UPDATE prompt_templates
SET language = CASE
    WHEN language IS NULL OR TRIM(language) = '' THEN 'en'
    ELSE language
END,
    description = COALESCE(description, '');

UPDATE prompt_templates
SET template = 'Summarize the following text concisely, highlighting key points and main takeaways:\n\n{{.Content}}'
WHERE id = 1 AND name = 'default';

-- +goose Down
ALTER TABLE prompt_templates DROP COLUMN owner_user_id;
ALTER TABLE prompt_templates DROP COLUMN language;
ALTER TABLE prompt_templates DROP COLUMN description;
