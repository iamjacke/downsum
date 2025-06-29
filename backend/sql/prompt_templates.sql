-- name: CreatePromptTemplate :exec
INSERT INTO prompt_templates (
    name,
    template
) VALUES (
    ?, ?
);

-- name: GetPromptTemplate :one
SELECT * FROM prompt_templates WHERE id = ?;

-- name: ListPromptTemplates :many
SELECT * FROM prompt_templates
ORDER BY created_at DESC;

-- name: UpdatePromptTemplate :exec
UPDATE prompt_templates
SET 
    name = ?,
    template = ?,
    updated_at = CURRENT_TIMESTAMP
WHERE id = ?;

-- name: DeletePromptTemplate :exec
DELETE FROM prompt_templates WHERE id = ?; 