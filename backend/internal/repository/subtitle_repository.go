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
		INSERT INTO subtitles (video_id, title, added_at, author, author_url, url, thumbnail, user_id, status, error, error_type, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	status := subtitle.Status
	if !status.Valid || status.String == "" {
		status = sql.NullString{String: "pending", Valid: true}
	}

	result, err := r.db.ExecContext(ctx, query,
		subtitle.VideoID,
		subtitle.Title,
		subtitle.AddedAt,
		subtitle.Author,
		subtitle.AuthorURL,
		subtitle.URL,
		subtitle.Thumbnail,
		subtitle.UserID,
		status,
		subtitle.Error,
		subtitle.ErrorType,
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
		SET title = ?, added_at = ?, author = ?, author_url = ?, url = ?, thumbnail = ?, user_id = ?, status = ?, error = ?, error_type = ?, updated_at = ?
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
		subtitle.Status,
		subtitle.Error,
		subtitle.ErrorType,
		time.Now(),
		subtitle.ID,
	)

	return err
}

// Delete deletes a subtitle by internal ID
func (r *SQLiteSubtitleRepository) Delete(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM subtitles WHERE id = ?", id)
	return err
}

// Get is an alias for GetByID for backward compatibility
func (r *SQLiteSubtitleRepository) Get(ctx context.Context, id int64) (*model.Subtitle, error) {
	return r.GetByID(ctx, id)
}

// List is an alias for GetAll for backward compatibility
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

// SaveSubtitleMetadata saves or updates metadata in the database.
// Business logic for deciding whether to insert or update should be handled
// by the service layer. This method uses UPSERT for convenience.
func (r *SQLiteSubtitleRepository) SaveSubtitleMetadata(ctx context.Context, metadata *model.SubtitleMetadata) error {
	query := `
		INSERT INTO subtitles (
			video_id, title, added_at, author, author_url, thumbnail, url, status, error, error_type, created_at
		) VALUES (
			:video_id, :title, :added_at, :author, :author_url, :thumbnail, :url,
			COALESCE(NULLIF(:status, ''), 'pending'), :error, :error_type, :created_at
		) ON CONFLICT(video_id) DO UPDATE SET
			title = :title,
			added_at = :added_at,
			author = :author,
			author_url = :author_url,
			thumbnail = :thumbnail,
			url = :url,
			status = CASE WHEN :status != '' THEN :status ELSE status END,
			error = :error,
			error_type = :error_type,
			updated_at = CURRENT_TIMESTAMP
	`
	// Create a temporary struct for saving
	type tempMetadata struct {
		VideoID   string    `db:"video_id"`
		Title     string    `db:"title"`
		AddedAt   string    `db:"added_at"`
		Author    string    `db:"author"`
		AuthorURL string    `db:"author_url"`
		Thumbnail string    `db:"thumbnail"`
		URL       string    `db:"url"`
		Status    string    `db:"status"`
		Error     string    `db:"error"`
		ErrorType string    `db:"error_type"`
		CreatedAt time.Time `db:"created_at"`
	}

	addedAt := metadata.CreatedAt
	if addedAt.IsZero() {
		addedAt = time.Now()
	}

	status := ""
	if metadata.Status != nil {
		status = metadata.Status.State
	}

	temp := tempMetadata{
		VideoID:   metadata.VideoID,
		Title:     metadata.Title,
		AddedAt:   addedAt.Format(time.RFC3339),
		Author:    metadata.Author,
		AuthorURL: metadata.AuthorURL,
		Thumbnail: metadata.Thumbnail,
		URL:       metadata.URL,
		Status:    status,
		Error:     metadata.Error,
		ErrorType: metadata.ErrorType,
		CreatedAt: metadata.CreatedAt,
	}

	_, err := r.db.NamedExecContext(ctx, query, temp)

	return err
}

// SearchSubtitles searches subtitles by title with pagination
func (r *SQLiteSubtitleRepository) SearchSubtitles(ctx context.Context, query string, offset, limit int) ([]*model.Subtitle, int, error) {
	var subtitles []*model.Subtitle

	likeQuery := "%" + query + "%"
	// Search by title OR by url
	err := r.db.SelectContext(ctx, &subtitles,
		`SELECT * FROM subtitles WHERE LOWER(title) LIKE LOWER(?) OR LOWER(url) LIKE LOWER(?) ORDER BY created_at DESC LIMIT ? OFFSET ?`,
		likeQuery, likeQuery, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	// Get the total number of matches
	var total int

	err = r.db.GetContext(ctx, &total, `SELECT COUNT(*) FROM subtitles WHERE LOWER(title) LIKE LOWER(?) OR LOWER(url) LIKE LOWER(?)`, likeQuery, likeQuery)
	if err != nil {
		return nil, 0, err
	}

	return subtitles, total, nil
}

// ListSubtitlesPaginated returns all subtitles with pagination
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

// GetUserStats returns statistics about user activity
func (r *SQLiteSubtitleRepository) GetUserStats(ctx context.Context, userID int64) (*model.UserStats, error) {
	stats := &model.UserStats{}

	// Total subtitles count
	err := r.db.GetContext(ctx, &stats.TotalSubtitles,
		`SELECT COUNT(*) FROM subtitles WHERE user_id = ?`, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get total subtitles: %w", err)
	}

	// Total summaries count (join with subtitles)
	err = r.db.GetContext(ctx, &stats.TotalSummaries,
		`SELECT COUNT(DISTINCT s.id)
		 FROM summaries s
		 JOIN subtitles sub ON s.subtitle_id = sub.id
		 WHERE sub.user_id = ?`, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get total summaries: %w", err)
	}

	// Pending subtitles (status = 'processing' or 'pending')
	err = r.db.GetContext(ctx, &stats.PendingSubtitles,
		`SELECT COUNT(*) FROM subtitles
		 WHERE user_id = ? AND status IN ('processing', 'pending')`, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get pending subtitles: %w", err)
	}

	// Completed today (created_at >= start of today)
	err = r.db.GetContext(ctx, &stats.CompletedToday,
		`SELECT COUNT(*) FROM subtitles
		 WHERE user_id = ? AND DATE(created_at) = DATE('now')`, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get completed today: %w", err)
	}

	// Last activity (most recent created_at or updated_at)
	// SQLite returns MAX(datetime) as a string, so we scan into NullString and parse
	var lastActivityStr sql.NullString

	err = r.db.GetContext(ctx, &lastActivityStr,
		`SELECT MAX(updated_at) FROM subtitles WHERE user_id = ?`, userID)
	if err != nil && err != sql.ErrNoRows {
		return nil, fmt.Errorf("failed to get last activity: %w", err)
	}

	if lastActivityStr.Valid && lastActivityStr.String != "" {
		// Try parsing with different formats SQLite might use
		formats := []string{
			time.RFC3339,
			"2006-01-02 15:04:05",
			"2006-01-02T15:04:05Z",
			"2006-01-02T15:04:05",
		}
		for _, format := range formats {
			if t, parseErr := time.Parse(format, lastActivityStr.String); parseErr == nil {
				stats.LastActivityAt = &t
				break
			}
		}
	}

	return stats, nil
}

// UpdateRAGStatus updates the RAG processing status for a subtitle
func (r *SQLiteSubtitleRepository) UpdateRAGStatus(ctx context.Context, id int64, status string) error {
	query := `UPDATE subtitles SET rag_status = ?, rag_processed_at = ? WHERE id = ?`
	_, err := r.db.ExecContext(ctx, query, status, time.Now(), id)

	return err
}

// UpdateChunksCount updates the chunks count for a subtitle
func (r *SQLiteSubtitleRepository) UpdateChunksCount(ctx context.Context, id int64, count int64) error {
	query := `UPDATE subtitles SET chunks_count = ? WHERE id = ?`
	_, err := r.db.ExecContext(ctx, query, count, id)

	return err
}

// FindStaleSubtitles finds subtitles that have been in pending/processing status for too long
// staleThreshold is the duration after which a task is considered stale
func (r *SQLiteSubtitleRepository) FindStaleSubtitles(ctx context.Context, staleThreshold time.Duration) ([]*model.Subtitle, error) {
	cutoffTime := time.Now().Add(-staleThreshold)
	query := `
		SELECT id, video_id, title, status, error, error_type,
		       created_at, updated_at, user_id, rag_status, chunks_count
		FROM subtitles
		WHERE status IN ('pending', 'processing')
		  AND updated_at < ?
		ORDER BY updated_at ASC`

	var subtitles []*model.Subtitle

	err := r.db.SelectContext(ctx, &subtitles, query, cutoffTime)
	if err != nil {
		return nil, fmt.Errorf("failed to find stale subtitles: %w", err)
	}

	return subtitles, nil
}

// MarkSubtitleFailed marks a subtitle as failed with an error message
func (r *SQLiteSubtitleRepository) MarkSubtitleFailed(ctx context.Context, id int64, errorMsg, errorType string) error {
	query := `UPDATE subtitles SET status = 'failed', error = ?, error_type = ?, updated_at = ? WHERE id = ?`
	_, err := r.db.ExecContext(ctx, query, errorMsg, errorType, time.Now(), id)

	return err
}

// ResetSubtitleToPending resets a subtitle back to pending status for retry
func (r *SQLiteSubtitleRepository) ResetSubtitleToPending(ctx context.Context, id int64) error {
	query := `UPDATE subtitles SET status = 'pending', error = NULL, error_type = NULL, updated_at = ? WHERE id = ?`
	_, err := r.db.ExecContext(ctx, query, time.Now(), id)

	return err
}

// GetFailedSubtitles returns all subtitles with failed/error status
func (r *SQLiteSubtitleRepository) GetFailedSubtitles(ctx context.Context) ([]*model.Subtitle, error) {
	query := `SELECT * FROM subtitles WHERE status IN ('failed', 'error') ORDER BY updated_at DESC`

	var subtitles []*model.Subtitle

	err := r.db.SelectContext(ctx, &subtitles, query)
	if err != nil {
		return nil, fmt.Errorf("failed to get failed subtitles: %w", err)
	}

	return subtitles, nil
}

// UpdateSubtitleErrorClassification updates the error classification for a subtitle
func (r *SQLiteSubtitleRepository) UpdateSubtitleErrorClassification(ctx context.Context, id int64, errorType string, isTerminal bool) error {
	// Use error_type field to store classification, status remains 'failed'
	// For terminal failures, we could add a special prefix like "terminal_"
	finalErrorType := errorType
	if isTerminal {
		finalErrorType = "terminal_" + errorType
	}

	query := `UPDATE subtitles SET error_type = ?, updated_at = ? WHERE id = ?`
	_, err := r.db.ExecContext(ctx, query, finalErrorType, time.Now(), id)

	return err
}

// GetSubtitleByID returns a subtitle by its ID
func (r *SQLiteSubtitleRepository) GetSubtitleByID(ctx context.Context, id int64) (*model.Subtitle, error) {
	query := `SELECT * FROM subtitles WHERE id = ?`

	var subtitle model.Subtitle

	err := r.db.GetContext(ctx, &subtitle, query, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get subtitle by id: %w", err)
	}

	return &subtitle, nil
}
