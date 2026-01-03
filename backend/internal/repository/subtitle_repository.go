package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	apperrors "github.com/Jacke/downsum/internal/errors"
	"github.com/Jacke/downsum/internal/model"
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
		return nil, fmt.Errorf("subtitle with id %d: %w", id, apperrors.ErrNotFound)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get subtitle by id: %w", err)
	}
	return &subtitle, nil
}

// GetByVideoID gets a subtitle by video ID
func (r *SQLiteSubtitleRepository) GetByVideoID(ctx context.Context, videoID string) (*model.Subtitle, error) {
	var subtitle model.Subtitle
	err := r.db.GetContext(ctx, &subtitle, "SELECT * FROM subtitles WHERE video_id = ?", videoID)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("subtitle with video_id %s: %w", videoID, apperrors.ErrNotFound)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get subtitle by video_id: %w", err)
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

// Get is an alias for GetByID (deprecated: use GetByID)
func (r *SQLiteSubtitleRepository) Get(ctx context.Context, id int64) (*model.Subtitle, error) {
	return r.GetByID(ctx, id)
}

// List is an alias for GetAll (deprecated: use GetAll)
func (r *SQLiteSubtitleRepository) List(ctx context.Context) ([]*model.Subtitle, error) {
	return r.GetAll(ctx)
}

// GetSubtitle retrieves a subtitle by video ID (canonical method)
func (r *SQLiteSubtitleRepository) GetSubtitle(ctx context.Context, videoID string) (*model.Subtitle, error) {
	return r.GetByVideoID(ctx, videoID)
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
			video_id, title, author, author_url, thumbnail, url, created_at
		) VALUES (
			:video_id, :title, :author, :author_url, :thumbnail, :url, :created_at
		) ON CONFLICT(video_id) DO UPDATE SET
			title = :title,
			author = :author,
			author_url = :author_url,
			thumbnail = :thumbnail,
			url = :url
	`
	// Создаем временную структуру для сохранения
	type tempMetadata struct {
		VideoID   string    `db:"video_id"`
		Title     string    `db:"title"`
		Author    string    `db:"author"`
		AuthorURL string    `db:"author_url"`
		Thumbnail string    `db:"thumbnail"`
		URL       string    `db:"url"`
		CreatedAt time.Time `db:"created_at"`
	}

	temp := tempMetadata{
		VideoID:   metadata.VideoID,
		Title:     metadata.Title,
		Author:    metadata.Author,
		AuthorURL: metadata.AuthorURL,
		Thumbnail: metadata.Thumbnail,
		URL:       metadata.URL,
		CreatedAt: metadata.CreatedAt,
	}

	_, err := r.db.NamedExecContext(ctx, query, temp)
	return err
}

// SearchSubtitles ищет субтитры по title с пагинацией
func (r *SQLiteSubtitleRepository) SearchSubtitles(ctx context.Context, query string, offset, limit int) ([]*model.Subtitle, int, error) {
	var subtitles []*model.Subtitle
	likeQuery := "%" + query + "%"
	// Теперь ищем по title ИЛИ по url
	err := r.db.SelectContext(ctx, &subtitles,
		`SELECT * FROM subtitles WHERE LOWER(title) LIKE LOWER(?) OR LOWER(url) LIKE LOWER(?) ORDER BY created_at DESC LIMIT ? OFFSET ?`,
		likeQuery, likeQuery, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	// Получаем общее количество совпадений
	var total int
	err = r.db.GetContext(ctx, &total, `SELECT COUNT(*) FROM subtitles WHERE LOWER(title) LIKE LOWER(?) OR LOWER(url) LIKE LOWER(?)`, likeQuery, likeQuery)
	if err != nil {
		return nil, 0, err
	}
	return subtitles, total, nil
}

// ListSubtitlesPaginated возвращает все субтитры с пагинацией
func (r *SQLiteSubtitleRepository) ListSubtitlesPaginated(ctx context.Context, offset, limit int) ([]*model.Subtitle, int, error) {
	var subtitles []*model.Subtitle
	err := r.db.SelectContext(ctx, &subtitles,
		`SELECT * FROM subtitles ORDER BY created_at DESC LIMIT ? OFFSET ?`,
		limit, offset)
	if err != nil {
		return nil, 0, err
	}
	var total int
	err = r.db.GetContext(ctx, &total, `SELECT COUNT(*) FROM subtitles`)
	if err != nil {
		return nil, 0, err
	}
	return subtitles, total, nil
}
