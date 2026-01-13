-- name: CreatePromptTemplate :exec
INSERT INTO prompt_templates (
    name,
    template,
    description,
    language,
    intent,
    owner_user_id
) VALUES (
    ?, ?, ?, ?, ?, ?
);

-- name: GetPromptTemplate :one
SELECT * FROM prompt_templates WHERE id = ?;

-- name: ListPromptTemplates :many
SELECT * FROM prompt_templates
ORDER BY created_at DESC;

-- name: ListPromptTemplatesForUser :many
SELECT * FROM prompt_templates
WHERE owner_user_id IS NULL OR owner_user_id = ?
ORDER BY created_at DESC;

-- name: UpdatePromptTemplate :exec
UPDATE prompt_templates
SET 
    name = ?,
    template = ?,
    description = ?,
    language = ?,
    intent = ?,
    updated_at = CURRENT_TIMESTAMP
WHERE id = ?;

-- name: DeletePromptTemplate :exec
DELETE FROM prompt_templates WHERE id = ?; 
