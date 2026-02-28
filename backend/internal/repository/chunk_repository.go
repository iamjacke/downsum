package repository

import (
	"context"
	"database/sql"
	"time"

	"github.com/Jacke/downsum/internal/model"
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

// ChunkRepository defines the interface for chunk data access
type ChunkRepository interface {
	Create(ctx context.Context, chunk *model.SubtitleChunk) error
	CreateBatch(ctx context.Context, chunks []*model.SubtitleChunk) error
	Get(ctx context.Context, id string) (*model.SubtitleChunk, error)
	GetBySubtitle(ctx context.Context, subtitleID int64) ([]*model.SubtitleChunk, error)
	GetBySubtitleAndIndex(ctx context.Context, subtitleID int64, chunkIndex int) (*model.SubtitleChunk, error)
	GetByIDs(ctx context.Context, ids []string) ([]*model.SubtitleChunk, error)
	Update(ctx context.Context, chunk *model.SubtitleChunk) error
	UpdateEmbeddingID(ctx context.Context, id string, embeddingID string) error
	UpdateChunkSummary(ctx context.Context, id string, summary string) error
	Delete(ctx context.Context, id string) error
	DeleteBySubtitle(ctx context.Context, subtitleID int64) error
	CountBySubtitle(ctx context.Context, subtitleID int64) (int64, error)
}

type chunkRepository struct {
	db *sqlx.DB
}

// NewChunkRepository creates a new chunk repository
func NewChunkRepository(db *sqlx.DB) ChunkRepository {
	return &chunkRepository{db: db}
}

func (r *chunkRepository) Create(ctx context.Context, chunk *model.SubtitleChunk) error {
	if chunk.ID == "" {
		chunk.ID = uuid.NewString()
	}

	query := `
		INSERT INTO subtitle_chunks (id, subtitle_id, chunk_index, content, token_count, start_time, end_time, speaker, embedding_id, chunk_summary)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`

	_, err := r.db.ExecContext(ctx, query,
		chunk.ID,
		chunk.SubtitleID,
		chunk.ChunkIndex,
		chunk.Content,
		chunk.TokenCount,
		sql.NullString{String: chunk.StartTime, Valid: chunk.StartTime != ""},
		sql.NullString{String: chunk.EndTime, Valid: chunk.EndTime != ""},
		sql.NullString{String: chunk.Speaker, Valid: chunk.Speaker != ""},
		sql.NullString{String: chunk.EmbeddingID, Valid: chunk.EmbeddingID != ""},
		sql.NullString{String: chunk.ChunkSummary, Valid: chunk.ChunkSummary != ""},
	)
	if err != nil {
		return err
	}

	chunk.CreatedAt = time.Now()

	return nil
}

func (r *chunkRepository) CreateBatch(ctx context.Context, chunks []*model.SubtitleChunk) error {
	if len(chunks) == 0 {
		return nil
	}

	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}

	defer func() { _ = tx.Rollback() }()

	query := `
		INSERT INTO subtitle_chunks (id, subtitle_id, chunk_index, content, token_count, start_time, end_time, speaker, embedding_id, chunk_summary)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`

	stmt, err := tx.PrepareContext(ctx, query)
	if err != nil {
		return err
	}

	defer func() { _ = stmt.Close() }()

	now := time.Now()

	for _, chunk := range chunks {
		if chunk.ID == "" {
			chunk.ID = uuid.NewString()
		}

		_, err = stmt.ExecContext(ctx,
			chunk.ID,
			chunk.SubtitleID,
			chunk.ChunkIndex,
			chunk.Content,
			chunk.TokenCount,
			sql.NullString{String: chunk.StartTime, Valid: chunk.StartTime != ""},
			sql.NullString{String: chunk.EndTime, Valid: chunk.EndTime != ""},
			sql.NullString{String: chunk.Speaker, Valid: chunk.Speaker != ""},
			sql.NullString{String: chunk.EmbeddingID, Valid: chunk.EmbeddingID != ""},
			sql.NullString{String: chunk.ChunkSummary, Valid: chunk.ChunkSummary != ""},
		)
		if err != nil {
			return err
		}

		chunk.CreatedAt = now
	}

	return tx.Commit()
}

func (r *chunkRepository) Get(ctx context.Context, id string) (*model.SubtitleChunk, error) {
	var result struct {
		ID           string         `db:"id"`
		SubtitleID   int64          `db:"subtitle_id"`
		ChunkIndex   int            `db:"chunk_index"`
		Content      string         `db:"content"`
		TokenCount   int            `db:"token_count"`
		StartTime    sql.NullString `db:"start_time"`
		EndTime      sql.NullString `db:"end_time"`
		Speaker      sql.NullString `db:"speaker"`
		EmbeddingID  sql.NullString `db:"embedding_id"`
		ChunkSummary sql.NullString `db:"chunk_summary"`
		CreatedAt    sql.NullTime   `db:"created_at"`
	}

	err := r.db.GetContext(ctx, &result, `
		SELECT * FROM subtitle_chunks WHERE id = $1
	`, id)
	if err != nil {
		return nil, err
	}

	return r.resultToChunk(&result), nil
}

func (r *chunkRepository) GetBySubtitle(ctx context.Context, subtitleID int64) ([]*model.SubtitleChunk, error) {
	var results []struct {
		ID           string         `db:"id"`
		SubtitleID   int64          `db:"subtitle_id"`
		ChunkIndex   int            `db:"chunk_index"`
		Content      string         `db:"content"`
		TokenCount   int            `db:"token_count"`
		StartTime    sql.NullString `db:"start_time"`
		EndTime      sql.NullString `db:"end_time"`
		Speaker      sql.NullString `db:"speaker"`
		EmbeddingID  sql.NullString `db:"embedding_id"`
		ChunkSummary sql.NullString `db:"chunk_summary"`
		CreatedAt    sql.NullTime   `db:"created_at"`
	}

	err := r.db.SelectContext(ctx, &results, `
		SELECT * FROM subtitle_chunks
		WHERE subtitle_id = $1
		ORDER BY chunk_index ASC
	`, subtitleID)
	if err != nil {
		return nil, err
	}

	chunks := make([]*model.SubtitleChunk, len(results))
	for i, result := range results {
		chunks[i] = r.resultToChunk(&result)
	}

	return chunks, nil
}

func (r *chunkRepository) GetBySubtitleAndIndex(ctx context.Context, subtitleID int64, chunkIndex int) (*model.SubtitleChunk, error) {
	var result struct {
		ID           string         `db:"id"`
		SubtitleID   int64          `db:"subtitle_id"`
		ChunkIndex   int            `db:"chunk_index"`
		Content      string         `db:"content"`
		TokenCount   int            `db:"token_count"`
		StartTime    sql.NullString `db:"start_time"`
		EndTime      sql.NullString `db:"end_time"`
		Speaker      sql.NullString `db:"speaker"`
		EmbeddingID  sql.NullString `db:"embedding_id"`
		ChunkSummary sql.NullString `db:"chunk_summary"`
		CreatedAt    sql.NullTime   `db:"created_at"`
	}

	err := r.db.GetContext(ctx, &result, `
		SELECT * FROM subtitle_chunks
		WHERE subtitle_id = $1 AND chunk_index = $2
	`, subtitleID, chunkIndex)
	if err != nil {
		return nil, err
	}

	return r.resultToChunk(&result), nil
}

func (r *chunkRepository) GetByIDs(ctx context.Context, ids []string) ([]*model.SubtitleChunk, error) {
	if len(ids) == 0 {
		return []*model.SubtitleChunk{}, nil
	}

	query, args, err := sqlx.In(`
		SELECT * FROM subtitle_chunks
		WHERE id IN (?)
		ORDER BY subtitle_id, chunk_index ASC
	`, ids)
	if err != nil {
		return nil, err
	}

	query = r.db.Rebind(query)

	var results []struct {
		ID           string         `db:"id"`
		SubtitleID   int64          `db:"subtitle_id"`
		ChunkIndex   int            `db:"chunk_index"`
		Content      string         `db:"content"`
		TokenCount   int            `db:"token_count"`
		StartTime    sql.NullString `db:"start_time"`
		EndTime      sql.NullString `db:"end_time"`
		Speaker      sql.NullString `db:"speaker"`
		EmbeddingID  sql.NullString `db:"embedding_id"`
		ChunkSummary sql.NullString `db:"chunk_summary"`
		CreatedAt    sql.NullTime   `db:"created_at"`
	}

	err = r.db.SelectContext(ctx, &results, query, args...)
	if err != nil {
		return nil, err
	}

	chunks := make([]*model.SubtitleChunk, len(results))
	for i, result := range results {
		chunks[i] = r.resultToChunk(&result)
	}

	return chunks, nil
}

func (r *chunkRepository) Update(ctx context.Context, chunk *model.SubtitleChunk) error {
	query := `
		UPDATE subtitle_chunks
		SET content = $1, token_count = $2, start_time = $3, end_time = $4,
			speaker = $5, embedding_id = $6, chunk_summary = $7
		WHERE id = $8
	`

	_, err := r.db.ExecContext(ctx, query,
		chunk.Content,
		chunk.TokenCount,
		sql.NullString{String: chunk.StartTime, Valid: chunk.StartTime != ""},
		sql.NullString{String: chunk.EndTime, Valid: chunk.EndTime != ""},
		sql.NullString{String: chunk.Speaker, Valid: chunk.Speaker != ""},
		sql.NullString{String: chunk.EmbeddingID, Valid: chunk.EmbeddingID != ""},
		sql.NullString{String: chunk.ChunkSummary, Valid: chunk.ChunkSummary != ""},
		chunk.ID,
	)

	return err
}

func (r *chunkRepository) UpdateEmbeddingID(ctx context.Context, id string, embeddingID string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE subtitle_chunks SET embedding_id = $1 WHERE id = $2
	`, sql.NullString{String: embeddingID, Valid: embeddingID != ""}, id)

	return err
}

func (r *chunkRepository) UpdateChunkSummary(ctx context.Context, id string, summary string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE subtitle_chunks SET chunk_summary = $1 WHERE id = $2
	`, sql.NullString{String: summary, Valid: summary != ""}, id)

	return err
}

func (r *chunkRepository) Delete(ctx context.Context, id string) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM subtitle_chunks WHERE id = $1`, id)
	return err
}

func (r *chunkRepository) DeleteBySubtitle(ctx context.Context, subtitleID int64) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM subtitle_chunks WHERE subtitle_id = $1`, subtitleID)
	return err
}

func (r *chunkRepository) CountBySubtitle(ctx context.Context, subtitleID int64) (int64, error) {
	var count int64

	err := r.db.GetContext(ctx, &count, `
		SELECT COUNT(*) FROM subtitle_chunks WHERE subtitle_id = $1
	`, subtitleID)

	return count, err
}

// resultToChunk converts a database result to a model.SubtitleChunk
func (r *chunkRepository) resultToChunk(result *struct {
	ID           string         `db:"id"`
	SubtitleID   int64          `db:"subtitle_id"`
	ChunkIndex   int            `db:"chunk_index"`
	Content      string         `db:"content"`
	TokenCount   int            `db:"token_count"`
	StartTime    sql.NullString `db:"start_time"`
	EndTime      sql.NullString `db:"end_time"`
	Speaker      sql.NullString `db:"speaker"`
	EmbeddingID  sql.NullString `db:"embedding_id"`
	ChunkSummary sql.NullString `db:"chunk_summary"`
	CreatedAt    sql.NullTime   `db:"created_at"`
}) *model.SubtitleChunk {
	chunk := &model.SubtitleChunk{
		ID:         result.ID,
		SubtitleID: result.SubtitleID,
		ChunkIndex: result.ChunkIndex,
		Content:    result.Content,
		TokenCount: result.TokenCount,
	}

	if result.StartTime.Valid {
		chunk.StartTime = result.StartTime.String
	}

	if result.EndTime.Valid {
		chunk.EndTime = result.EndTime.String
	}

	if result.Speaker.Valid {
		chunk.Speaker = result.Speaker.String
	}

	if result.EmbeddingID.Valid {
		chunk.EmbeddingID = result.EmbeddingID.String
	}

	if result.ChunkSummary.Valid {
		chunk.ChunkSummary = result.ChunkSummary.String
	}

	if result.CreatedAt.Valid {
		chunk.CreatedAt = result.CreatedAt.Time
	}

	return chunk
}
