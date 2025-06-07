package repository

import (
	"context"
	"database/sql"
	"time"

	"github.com/Jacke/downsub/internal/model"
	"github.com/jmoiron/sqlx"
)

// SQLiteSubtitleRepository implements model.SubtitleRepository
type SQLiteSubtitleRepository struct {
	db *sqlx.DB
}

// NewSQLiteSubtitleRepository creates a new SQLiteSubtitleRepository instance
func NewSQLiteSubtitleRepository(db *sqlx.DB) *SQLiteSubtitleRepository {
	return &SQLiteSubtitleRepository{
		db: db,
	}
}

// Create creates a new subtitle
func (r *SQLiteSubtitleRepository) Create(ctx context.Context, subtitle *model.Subtitle) error {
	query := `
		INSERT INTO subtitles (video_id, title, added_at, author, author_url, url, thumbnail, user_id, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	result, err := r.db.ExecContext(ctx, query,
		subtitle.VideoID,
		subtitle.Title,
		subtitle.AddedAt,
		subtitle.Author,
		subtitle.AuthorURL,
		subtitle.URL,
		subtitle.Thumbnail,
		subtitle.UserID,
		time.Now(),
		time.Now(),
	)
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}

	subtitle.ID = id
	return nil
}

// GetByID gets a subtitle by ID
func (r *SQLiteSubtitleRepository) GetByID(ctx context.Context, id int64) (*model.Subtitle, error) {
	var subtitle model.Subtitle
	err := r.db.GetContext(ctx, &subtitle, "SELECT * FROM subtitles WHERE id = ?", id)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &subtitle, nil
}

// GetByVideoID gets a subtitle by video ID
func (r *SQLiteSubtitleRepository) GetByVideoID(ctx context.Context, videoID string) (*model.Subtitle, error) {
	var subtitle model.Subtitle
	err := r.db.GetContext(ctx, &subtitle, "SELECT * FROM subtitles WHERE video_id = ?", videoID)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &subtitle, nil
}

// GetAll gets all subtitles
func (r *SQLiteSubtitleRepository) GetAll(ctx context.Context) ([]*model.Subtitle, error) {
	var subtitles []*model.Subtitle
	err := r.db.SelectContext(ctx, &subtitles, "SELECT * FROM subtitles")
	if err != nil {
		return nil, err
	}
	return subtitles, nil
}

// Update updates a subtitle
func (r *SQLiteSubtitleRepository) Update(ctx context.Context, subtitle *model.Subtitle) error {
	query := `
		UPDATE subtitles
		SET title = ?, added_at = ?, author = ?, author_url = ?, url = ?, thumbnail = ?, user_id = ?, updated_at = ?
		WHERE id = ?
	`
	_, err := r.db.ExecContext(ctx, query,
		subtitle.Title,
		subtitle.AddedAt,
		subtitle.Author,
		subtitle.AuthorURL,
		subtitle.URL,
		subtitle.Thumbnail,
		subtitle.UserID,
		time.Now(),
		subtitle.ID,
	)
	return err
}

// Delete deletes a subtitle
func (r *SQLiteSubtitleRepository) Delete(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM subtitles WHERE id = ?", id)
	return err
}

// Get gets a subtitle by ID
func (r *SQLiteSubtitleRepository) Get(ctx context.Context, id int64) (*model.Subtitle, error) {
	return r.GetByID(ctx, id)
}

// List gets all subtitles
func (r *SQLiteSubtitleRepository) List(ctx context.Context) ([]*model.Subtitle, error) {
	return r.GetAll(ctx)
}

// GetSubtitle retrieves a subtitle by video ID
func (r *SQLiteSubtitleRepository) GetSubtitle(ctx context.Context, videoID string) (*model.Subtitle, error) {
	var subtitle model.Subtitle
	err := r.db.GetContext(ctx, &subtitle, "SELECT * FROM subtitles WHERE video_id = ?", videoID)
	if err != nil {
		return nil, err
	}
	return &subtitle, nil
}

// GetSubtitles retrieves all subtitles
func (r *SQLiteSubtitleRepository) GetSubtitles(ctx context.Context) ([]*model.Subtitle, error) {
	var subtitles []*model.Subtitle
	err := r.db.SelectContext(ctx, &subtitles, "SELECT * FROM subtitles ORDER BY created_at DESC")
	if err != nil {
		return nil, err
	}
	return subtitles, nil
}

// DeleteSubtitle deletes a subtitle by video ID
func (r *SQLiteSubtitleRepository) DeleteSubtitle(ctx context.Context, videoID string) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM subtitles WHERE video_id = ?", videoID)
	return err
}

// SaveSubtitleMetadata saves metadata to the database
func (r *SQLiteSubtitleRepository) SaveSubtitleMetadata(ctx context.Context, metadata *model.SubtitleMetadata) error {
	query := `
		INSERT INTO subtitles (
			video_id, title, author, author_url, thumbnail, url, created_at, status
		) VALUES (
			:video_id, :title, :author, :author_url, :thumbnail, :url, :created_at, :status
		) ON CONFLICT(video_id) DO UPDATE SET
			title = :title,
			author = :author,
			author_url = :author_url,
			thumbnail = :thumbnail,
			url = :url,
			status = :status
	`
	_, err := r.db.NamedExecContext(ctx, query, metadata)
	return err
}
