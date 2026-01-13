package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	apperrors "github.com/Jacke/downsum/internal/errors"
	"github.com/Jacke/downsum/internal/model"
	"github.com/jmoiron/sqlx"
)

// SQLitePromptTemplateRepository реализует репозиторий для работы с prompt templates через sql.DB (deprecated).
type SQLitePromptTemplateRepository struct {
	db *sql.DB
}

// NewSQLitePromptTemplateRepository создает новый экземпляр SQLitePromptTemplateRepository.
func NewSQLitePromptTemplateRepository(db *sql.DB) *SQLitePromptTemplateRepository {
	return &SQLitePromptTemplateRepository{db: db}
}

// Create создает новый prompt template.
func (r *SQLitePromptTemplateRepository) Create(ctx context.Context, template *model.PromptTemplate) error {
	if strings.TrimSpace(template.Language) == "" {
		template.Language = "en"
	}
	query := `
		INSERT INTO prompt_templates (name, template, description, language, owner_user_id, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`
	now := time.Now()
	result, err := r.db.ExecContext(
		ctx,
		query,
		template.Name,
		template.Content,
		template.Description,
		template.Language,
		template.OwnerUserID,
		now,
		now,
	)
	if err != nil {
		return fmt.Errorf("failed to create prompt template: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get last insert id: %w", err)
	}

	template.ID = id
	template.CreatedAt = now
	template.UpdatedAt = now
	return nil
}

// Get получает prompt template по ID.
func (r *SQLitePromptTemplateRepository) Get(ctx context.Context, id int64) (*model.PromptTemplate, error) {
	query := `
		SELECT id, name, template, description, language, owner_user_id, created_at, updated_at
		FROM prompt_templates
		WHERE id = ?
	`
	var template model.PromptTemplate
	var content string
	var ownerID sql.NullInt64
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&template.ID,
		&template.Name,
		&content,
		&template.Description,
		&template.Language,
		&ownerID,
		&template.CreatedAt,
		&template.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("prompt template with id %d: %w", id, apperrors.ErrNotFound)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get prompt template: %w", err)
	}

	template.Content = content
	if ownerID.Valid {
		template.OwnerUserID = &ownerID.Int64
	}
	return &template, nil
}

// List возвращает список всех prompt templates.
func (r *SQLitePromptTemplateRepository) List(ctx context.Context) ([]*model.PromptTemplate, error) {
	query := `
		SELECT id, name, template, description, language, owner_user_id, created_at, updated_at
		FROM prompt_templates
		ORDER BY created_at DESC
	`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to list prompt templates: %w", err)
	}
	defer rows.Close()

	var templates []*model.PromptTemplate
	for rows.Next() {
		var template model.PromptTemplate
		var content string
		var ownerID sql.NullInt64
		if err := rows.Scan(
			&template.ID,
			&template.Name,
			&content,
			&template.Description,
			&template.Language,
			&ownerID,
			&template.CreatedAt,
			&template.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan prompt template: %w", err)
		}
		template.Content = content
		if ownerID.Valid {
			template.OwnerUserID = &ownerID.Int64
		}
		templates = append(templates, &template)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating rows: %w", err)
	}

	return templates, nil
}

// ListForUser returns system templates plus templates owned by the user.
func (r *SQLitePromptTemplateRepository) ListForUser(ctx context.Context, userID int64) ([]*model.PromptTemplate, error) {
	query := `
		SELECT id, name, template, description, language, owner_user_id, created_at, updated_at
		FROM prompt_templates
		WHERE owner_user_id IS NULL OR owner_user_id = ?
		ORDER BY created_at DESC
	`
	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to list prompt templates: %w", err)
	}
	defer rows.Close()

	var templates []*model.PromptTemplate
	for rows.Next() {
		var template model.PromptTemplate
		var content string
		var ownerID sql.NullInt64
		if err := rows.Scan(
			&template.ID,
			&template.Name,
			&content,
			&template.Description,
			&template.Language,
			&ownerID,
			&template.CreatedAt,
			&template.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan prompt template: %w", err)
		}
		template.Content = content
		if ownerID.Valid {
			template.OwnerUserID = &ownerID.Int64
		}
		templates = append(templates, &template)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating rows: %w", err)
	}

	return templates, nil
}

// Delete удаляет prompt template по ID.
func (r *SQLitePromptTemplateRepository) Delete(ctx context.Context, id int64) error {
	query := `DELETE FROM prompt_templates WHERE id = ?`
	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete prompt template: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("prompt template with id %d: %w", id, apperrors.ErrNotFound)
	}

	return nil
}

// Update обновляет существующий prompt template.
func (r *SQLitePromptTemplateRepository) Update(ctx context.Context, template *model.PromptTemplate) error {
	if strings.TrimSpace(template.Language) == "" {
		template.Language = "en"
	}
	query := `
		UPDATE prompt_templates
		SET name = ?, template = ?, description = ?, language = ?, updated_at = ?
		WHERE id = ?
	`
	now := time.Now()
	result, err := r.db.ExecContext(
		ctx,
		query,
		template.Name,
		template.Content,
		template.Description,
		template.Language,
		now,
		template.ID,
	)
	if err != nil {
		return fmt.Errorf("failed to update prompt template: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("prompt template with id %d: %w", template.ID, apperrors.ErrNotFound)
	}

	template.UpdatedAt = now
	return nil
}

// promptTemplateRepository реализует репозиторий для работы с prompt templates через sqlx.DB.
type promptTemplateRepository struct {
	db *sqlx.DB
}

// NewPromptTemplateRepository создает новый экземпляр promptTemplateRepository.
func NewPromptTemplateRepository(db *sqlx.DB) *promptTemplateRepository {
	return &promptTemplateRepository{db: db}
}

// Create создает новый prompt template.
func (r *promptTemplateRepository) Create(ctx context.Context, template *model.PromptTemplate) error {
	if strings.TrimSpace(template.Language) == "" {
		template.Language = "en"
	}
	if strings.TrimSpace(template.Intent) == "" {
		template.Intent = "overview"
	}
	query := `
		INSERT INTO prompt_templates (name, template, description, language, intent, owner_user_id, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`
	now := time.Now()
	result, err := r.db.ExecContext(
		ctx,
		query,
		template.Name,
		template.Content,
		template.Description,
		template.Language,
		template.Intent,
		template.OwnerUserID,
		now,
		now,
	)
	if err != nil {
		return fmt.Errorf("failed to create prompt template: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get last insert id: %w", err)
	}

	template.ID = id
	template.CreatedAt = now
	template.UpdatedAt = now
	return nil
}

// Get получает prompt template по ID.
func (r *promptTemplateRepository) Get(ctx context.Context, id int64) (*model.PromptTemplate, error) {
	query := `
		SELECT id, name, template, description, language, intent, owner_user_id, created_at, updated_at
		FROM prompt_templates
		WHERE id = ?
	`
	var template model.PromptTemplate
	var content string
	var ownerID sql.NullInt64
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&template.ID,
		&template.Name,
		&content,
		&template.Description,
		&template.Language,
		&template.Intent,
		&ownerID,
		&template.CreatedAt,
		&template.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("prompt template with id %d: %w", id, apperrors.ErrNotFound)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get prompt template: %w", err)
	}

	template.Content = content
	if ownerID.Valid {
		template.OwnerUserID = &ownerID.Int64
	}
	return &template, nil
}

// List возвращает список всех prompt templates.
func (r *promptTemplateRepository) List(ctx context.Context) ([]*model.PromptTemplate, error) {
	query := `
		SELECT id, name, template, description, language, intent, owner_user_id, created_at, updated_at
		FROM prompt_templates
		ORDER BY created_at DESC
	`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to list prompt templates: %w", err)
	}
	defer rows.Close()

	var templates []*model.PromptTemplate
	for rows.Next() {
		var template model.PromptTemplate
		var content string
		var ownerID sql.NullInt64
		if err := rows.Scan(
			&template.ID,
			&template.Name,
			&content,
			&template.Description,
			&template.Language,
			&template.Intent,
			&ownerID,
			&template.CreatedAt,
			&template.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan prompt template: %w", err)
		}
		template.Content = content
		if ownerID.Valid {
			template.OwnerUserID = &ownerID.Int64
		}
		templates = append(templates, &template)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating rows: %w", err)
	}

	return templates, nil
}

// ListForUser returns system templates plus templates owned by the user.
func (r *promptTemplateRepository) ListForUser(ctx context.Context, userID int64) ([]*model.PromptTemplate, error) {
	query := `
		SELECT id, name, template, description, language, intent, owner_user_id, created_at, updated_at
		FROM prompt_templates
		WHERE owner_user_id IS NULL OR owner_user_id = ?
		ORDER BY created_at DESC
	`
	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to list prompt templates: %w", err)
	}
	defer rows.Close()

	var templates []*model.PromptTemplate
	for rows.Next() {
		var template model.PromptTemplate
		var content string
		var ownerID sql.NullInt64
		if err := rows.Scan(
			&template.ID,
			&template.Name,
			&content,
			&template.Description,
			&template.Language,
			&template.Intent,
			&ownerID,
			&template.CreatedAt,
			&template.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan prompt template: %w", err)
		}
		template.Content = content
		if ownerID.Valid {
			template.OwnerUserID = &ownerID.Int64
		}
		templates = append(templates, &template)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating rows: %w", err)
	}

	return templates, nil
}

// Delete удаляет prompt template по ID.
func (r *promptTemplateRepository) Delete(ctx context.Context, id int64) error {
	query := `DELETE FROM prompt_templates WHERE id = ?`
	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete prompt template: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("prompt template with id %d: %w", id, apperrors.ErrNotFound)
	}

	return nil
}

// Update обновляет существующий prompt template.
func (r *promptTemplateRepository) Update(ctx context.Context, template *model.PromptTemplate) error {
	if strings.TrimSpace(template.Language) == "" {
		template.Language = "en"
	}
	if strings.TrimSpace(template.Intent) == "" {
		template.Intent = "overview"
	}
	query := `
		UPDATE prompt_templates
		SET name = ?, template = ?, description = ?, language = ?, intent = ?, updated_at = ?
		WHERE id = ?
	`
	now := time.Now()
	result, err := r.db.ExecContext(
		ctx,
		query,
		template.Name,
		template.Content,
		template.Description,
		template.Language,
		template.Intent,
		now,
		template.ID,
	)
	if err != nil {
		return fmt.Errorf("failed to update prompt template: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("prompt template with id %d: %w", template.ID, apperrors.ErrNotFound)
	}

	template.UpdatedAt = now
	return nil
}
