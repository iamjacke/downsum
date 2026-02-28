package repository

import (
	"context"
	"database/sql"

	"github.com/Jacke/downsum/internal/model"
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type summaryRepository struct {
	db *sqlx.DB
}

// NewSummaryRepository creates a new SummaryRepository backed by SQLite.
func NewSummaryRepository(db *sqlx.DB) SummaryRepository {
	return &summaryRepository{db: db}
}

func (r *summaryRepository) Create(ctx context.Context, summary *model.Summary) error {
	if summary.ID == "" {
		summary.ID = uuid.NewString()
	}

	query := `
		INSERT INTO summaries (id, subtitle_id, language, prompt_template_id, revision_number, storage_path, token_count, processing_time, status, error, cost, model, provider)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
		RETURNING created_at, updated_at
	`

	var result struct {
		CreatedAt sql.NullTime `db:"created_at"`
		UpdatedAt sql.NullTime `db:"updated_at"`
	}

	err := r.db.QueryRowContext(ctx, query,
		summary.ID,
		summary.SubtitleID,
		summary.Language,
		summary.PromptTemplateID,
		summary.RevisionNumber,
		summary.StoragePath,
		summary.TokenCount,
		summary.ProcessingTime,
		summary.Status,
		sql.NullString{String: summary.Error, Valid: summary.Error != ""},
		summary.Cost,
		sql.NullString{String: summary.Model, Valid: summary.Model != ""},
		sql.NullString{String: summary.Provider, Valid: summary.Provider != ""},
	).Scan(&result.CreatedAt, &result.UpdatedAt)
	if err != nil {
		return err
	}

	summary.CreatedAt = result.CreatedAt.Time
	summary.UpdatedAt = result.UpdatedAt.Time

	return nil
}

func (r *summaryRepository) Get(ctx context.Context, id string) (*model.Summary, error) {
	var result struct {
		ID               string          `db:"id"`
		SubtitleID       int64           `db:"subtitle_id"`
		Language         string          `db:"language"`
		PromptTemplateID int64           `db:"prompt_template_id"`
		RevisionNumber   int32           `db:"revision_number"`
		StoragePath      string          `db:"storage_path"`
		TokenCount       int32           `db:"token_count"`
		ProcessingTime   int32           `db:"processing_time"`
		Status           string          `db:"status"`
		Error            sql.NullString  `db:"error"`
		Cost             sql.NullFloat64 `db:"cost"`
		Model            sql.NullString  `db:"model"`
		Provider         sql.NullString  `db:"provider"`
		CreatedAt        sql.NullTime    `db:"created_at"`
		UpdatedAt        sql.NullTime    `db:"updated_at"`
	}

	err := r.db.GetContext(ctx, &result, `
		SELECT * FROM summaries WHERE id = $1
	`, id)
	if err != nil {
		return nil, err
	}

	summary := &model.Summary{
		ID:               result.ID,
		SubtitleID:       result.SubtitleID,
		Language:         result.Language,
		PromptTemplateID: result.PromptTemplateID,
		RevisionNumber:   result.RevisionNumber,
		StoragePath:      result.StoragePath,
		TokenCount:       result.TokenCount,
		ProcessingTime:   result.ProcessingTime,
		Status:           result.Status,
		Error:            result.Error.String,
		CreatedAt:        result.CreatedAt.Time,
		UpdatedAt:        result.UpdatedAt.Time,
	}

	if result.Cost.Valid {
		summary.Cost = result.Cost.Float64
	}

	if result.Model.Valid {
		summary.Model = result.Model.String
	}

	if result.Provider.Valid {
		summary.Provider = result.Provider.String
	}

	return summary, nil
}

func (r *summaryRepository) GetLatestRevision(ctx context.Context, subtitleID int64, templateID int64) (int32, error) {
	var revisionNumber int32

	err := r.db.GetContext(ctx, &revisionNumber, `
		SELECT COALESCE(MAX(revision_number), 0) FROM summaries 
		WHERE subtitle_id = $1 AND prompt_template_id = $2
	`, subtitleID, templateID)
	if err != nil {
		return 0, err
	}

	return revisionNumber, nil
}

func (r *summaryRepository) GetBySubtitleAndTemplate(ctx context.Context, subtitleID int64, templateID int64) (*model.Summary, error) {
	var result struct {
		ID               string          `db:"id"`
		SubtitleID       int64           `db:"subtitle_id"`
		Language         string          `db:"language"`
		PromptTemplateID int64           `db:"prompt_template_id"`
		RevisionNumber   int32           `db:"revision_number"`
		StoragePath      string          `db:"storage_path"`
		TokenCount       int32           `db:"token_count"`
		ProcessingTime   int32           `db:"processing_time"`
		Status           string          `db:"status"`
		Error            sql.NullString  `db:"error"`
		Cost             sql.NullFloat64 `db:"cost"`
		Model            sql.NullString  `db:"model"`
		Provider         sql.NullString  `db:"provider"`
		CreatedAt        sql.NullTime    `db:"created_at"`
		UpdatedAt        sql.NullTime    `db:"updated_at"`
	}

	err := r.db.GetContext(ctx, &result, `
		SELECT * FROM summaries 
		WHERE subtitle_id = $1 AND prompt_template_id = $2
		ORDER BY revision_number DESC 
		LIMIT 1
	`, subtitleID, templateID)
	if err != nil {
		return nil, err
	}

	summary := &model.Summary{
		ID:               result.ID,
		SubtitleID:       result.SubtitleID,
		Language:         result.Language,
		PromptTemplateID: result.PromptTemplateID,
		RevisionNumber:   result.RevisionNumber,
		StoragePath:      result.StoragePath,
		TokenCount:       result.TokenCount,
		ProcessingTime:   result.ProcessingTime,
		Status:           result.Status,
		Error:            result.Error.String,
		CreatedAt:        result.CreatedAt.Time,
		UpdatedAt:        result.UpdatedAt.Time,
	}

	if result.Cost.Valid {
		summary.Cost = result.Cost.Float64
	}

	if result.Model.Valid {
		summary.Model = result.Model.String
	}

	if result.Provider.Valid {
		summary.Provider = result.Provider.String
	}

	return summary, nil
}

func (r *summaryRepository) GetLatestBySubtitleTemplateLanguage(ctx context.Context, subtitleID int64, templateID int64, language string) (*model.Summary, error) {
	var result struct {
		ID               string          `db:"id"`
		SubtitleID       int64           `db:"subtitle_id"`
		Language         string          `db:"language"`
		PromptTemplateID int64           `db:"prompt_template_id"`
		RevisionNumber   int32           `db:"revision_number"`
		StoragePath      string          `db:"storage_path"`
		TokenCount       int32           `db:"token_count"`
		ProcessingTime   int32           `db:"processing_time"`
		Status           string          `db:"status"`
		Error            sql.NullString  `db:"error"`
		Cost             sql.NullFloat64 `db:"cost"`
		Model            sql.NullString  `db:"model"`
		Provider         sql.NullString  `db:"provider"`
		CreatedAt        sql.NullTime    `db:"created_at"`
		UpdatedAt        sql.NullTime    `db:"updated_at"`
	}

	err := r.db.GetContext(ctx, &result, `
		SELECT * FROM summaries
		WHERE subtitle_id = $1 AND prompt_template_id = $2 AND language = $3
		ORDER BY updated_at DESC, created_at DESC
		LIMIT 1
	`, subtitleID, templateID, language)
	if err != nil {
		return nil, err
	}

	summary := &model.Summary{
		ID:               result.ID,
		SubtitleID:       result.SubtitleID,
		Language:         result.Language,
		PromptTemplateID: result.PromptTemplateID,
		RevisionNumber:   result.RevisionNumber,
		StoragePath:      result.StoragePath,
		TokenCount:       result.TokenCount,
		ProcessingTime:   result.ProcessingTime,
		Status:           result.Status,
		Error:            result.Error.String,
		CreatedAt:        result.CreatedAt.Time,
		UpdatedAt:        result.UpdatedAt.Time,
	}

	if result.Cost.Valid {
		summary.Cost = result.Cost.Float64
	}

	if result.Model.Valid {
		summary.Model = result.Model.String
	}

	if result.Provider.Valid {
		summary.Provider = result.Provider.String
	}

	return summary, nil
}

func (r *summaryRepository) ListBySubtitle(ctx context.Context, subtitleID int64) ([]*model.Summary, error) {
	var results []struct {
		ID               string          `db:"id"`
		SubtitleID       int64           `db:"subtitle_id"`
		Language         string          `db:"language"`
		PromptTemplateID int64           `db:"prompt_template_id"`
		RevisionNumber   int32           `db:"revision_number"`
		StoragePath      string          `db:"storage_path"`
		TokenCount       int32           `db:"token_count"`
		ProcessingTime   int32           `db:"processing_time"`
		Status           string          `db:"status"`
		Error            sql.NullString  `db:"error"`
		Cost             sql.NullFloat64 `db:"cost"`
		Model            sql.NullString  `db:"model"`
		Provider         sql.NullString  `db:"provider"`
		CreatedAt        sql.NullTime    `db:"created_at"`
		UpdatedAt        sql.NullTime    `db:"updated_at"`
	}

	err := r.db.SelectContext(ctx, &results, `
		SELECT * FROM summaries 
		WHERE subtitle_id = $1
		ORDER BY revision_number DESC
	`, subtitleID)
	if err != nil {
		return nil, err
	}

	summaries := make([]*model.Summary, len(results))
	for i, result := range results {
		summary := &model.Summary{
			ID:               result.ID,
			SubtitleID:       result.SubtitleID,
			Language:         result.Language,
			PromptTemplateID: result.PromptTemplateID,
			RevisionNumber:   result.RevisionNumber,
			StoragePath:      result.StoragePath,
			TokenCount:       result.TokenCount,
			ProcessingTime:   result.ProcessingTime,
			Status:           result.Status,
			Error:            result.Error.String,
			CreatedAt:        result.CreatedAt.Time,
			UpdatedAt:        result.UpdatedAt.Time,
		}

		if result.Cost.Valid {
			summary.Cost = result.Cost.Float64
		}

		if result.Model.Valid {
			summary.Model = result.Model.String
		}

		if result.Provider.Valid {
			summary.Provider = result.Provider.String
		}

		summaries[i] = summary
	}

	return summaries, nil
}

func (r *summaryRepository) Update(ctx context.Context, summary *model.Summary) error {
	query := `
		UPDATE summaries 
		SET subtitle_id = $1, language = $2, prompt_template_id = $3, revision_number = $4, 
			storage_path = $5, token_count = $6, processing_time = $7, status = $8, error = $9,
			cost = $10, model = $11, provider = $12, updated_at = CURRENT_TIMESTAMP
		WHERE id = $13
		RETURNING updated_at
	`

	var updatedAt sql.NullTime

	err := r.db.QueryRowContext(ctx, query,
		summary.SubtitleID,
		summary.Language,
		summary.PromptTemplateID,
		summary.RevisionNumber,
		summary.StoragePath,
		summary.TokenCount,
		summary.ProcessingTime,
		summary.Status,
		sql.NullString{String: summary.Error, Valid: summary.Error != ""},
		summary.Cost,
		sql.NullString{String: summary.Model, Valid: summary.Model != ""},
		sql.NullString{String: summary.Provider, Valid: summary.Provider != ""},
		summary.ID,
	).Scan(&updatedAt)
	if err != nil {
		return err
	}

	summary.UpdatedAt = updatedAt.Time

	return nil
}

func (r *summaryRepository) Delete(ctx context.Context, id string) error {
	_, err := r.db.ExecContext(ctx, `
		DELETE FROM summaries WHERE id = $1
	`, id)

	return err
}

func (r *summaryRepository) MarkStaleSummariesFailed(ctx context.Context, subtitleID int64, templateID int64, excludeID string, reason string) error {
	if reason == "" {
		reason = "superseded by completed summary"
	}

	_, err := r.db.ExecContext(ctx, `
		UPDATE summaries
		SET status = 'failed', error = $1, updated_at = CURRENT_TIMESTAMP
		WHERE subtitle_id = $2
			AND prompt_template_id = $3
			AND status IN ('pending', 'processing')
			AND id != $4
	`, reason, subtitleID, templateID, excludeID)

	return err
}
