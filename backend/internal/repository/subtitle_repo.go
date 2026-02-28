package repository

import (
	"context"
	"database/sql"

	"github.com/Jacke/downsum/internal/model"
	"github.com/jmoiron/sqlx"
)

type subtitleRepository struct {
	db *sqlx.DB
}

// NewSubtitleRepository creates a new subtitleRepository.
func NewSubtitleRepository(db *sqlx.DB) *subtitleRepository { //nolint:revive // internal use only
	return &subtitleRepository{db: db}
}

func (r *subtitleRepository) Create(ctx context.Context, subtitle *model.Subtitle) error {
	query := `
		INSERT INTO subtitles (video_id, title, added_at, author, author_url, url, thumbnail, user_id)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, created_at, updated_at
	`

	var result struct {
		ID        int64        `db:"id"`
		CreatedAt sql.NullTime `db:"created_at"`
		UpdatedAt sql.NullTime `db:"updated_at"`
	}

	err := r.db.QueryRowContext(ctx, query,
		subtitle.VideoID,
		subtitle.Title,
		subtitle.AddedAt,
		subtitle.Author,
		subtitle.AuthorURL,
		subtitle.URL,
		subtitle.Thumbnail,
		subtitle.UserID,
	).Scan(&result.ID, &result.CreatedAt, &result.UpdatedAt)
	if err != nil {
		return err
	}

	subtitle.ID = result.ID
	subtitle.CreatedAt = result.CreatedAt.Time
	subtitle.UpdatedAt = result.UpdatedAt.Time

	return nil
}

func (r *subtitleRepository) Get(ctx context.Context, id int64) (*model.Subtitle, error) {
	var subtitle model.Subtitle

	err := r.db.GetContext(ctx, &subtitle, `SELECT * FROM subtitles WHERE id = $1`, id)
	if err != nil {
		return nil, err
	}

	return &subtitle, nil
}

func (r *subtitleRepository) GetByVideoID(ctx context.Context, videoID string) (*model.Subtitle, error) {
	var subtitle model.Subtitle

	err := r.db.GetContext(ctx, &subtitle, `SELECT * FROM subtitles WHERE video_id = $1`, videoID)
	if err != nil {
		return nil, err
	}

	return &subtitle, nil
}

func (r *subtitleRepository) List(ctx context.Context) ([]*model.Subtitle, error) {
	var subtitles []*model.Subtitle

	err := r.db.SelectContext(ctx, &subtitles, `SELECT * FROM subtitles ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}

	return subtitles, nil
}

func (r *subtitleRepository) Update(ctx context.Context, subtitle *model.Subtitle) error {
	query := `
		UPDATE subtitles
		SET title = $1,
			added_at = $2,
			author = $3,
			author_url = $4,
			url = $5,
			thumbnail = $6,
			updated_at = CURRENT_TIMESTAMP
		WHERE id = $7
		RETURNING updated_at
	`

	var updatedAt sql.NullTime

	err := r.db.QueryRowContext(ctx, query,
		subtitle.Title,
		subtitle.AddedAt,
		subtitle.Author,
		subtitle.AuthorURL,
		subtitle.URL,
		subtitle.Thumbnail,
		subtitle.ID,
	).Scan(&updatedAt)
	if err != nil {
		return err
	}

	subtitle.UpdatedAt = updatedAt.Time

	return nil
}

func (r *subtitleRepository) Delete(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM subtitles WHERE id = $1`, id)
	return err
}
