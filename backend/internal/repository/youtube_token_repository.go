package repository

import (
	"context"
	"database/sql"
	"time"

	"github.com/Jacke/downsum/internal/model"
	"github.com/jmoiron/sqlx"
)

// YouTubeTokenRepository implements model.YouTubeTokenRepository
type YouTubeTokenRepository struct {
	db *sqlx.DB
}

// NewYouTubeTokenRepository creates a new YouTubeTokenRepository
func NewYouTubeTokenRepository(db *sqlx.DB) *YouTubeTokenRepository {
	return &YouTubeTokenRepository{db: db}
}

// Create creates a new YouTube token
func (r *YouTubeTokenRepository) Create(ctx context.Context, token *model.YouTubeToken) error {
	query := `
		INSERT INTO youtube_tokens (user_id, access_token, refresh_token, token_type, expiry, scopes, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`

	now := time.Now()

	result, err := r.db.ExecContext(ctx, query,
		token.UserID,
		token.AccessToken,
		token.RefreshToken,
		token.TokenType,
		token.Expiry,
		token.Scopes,
		now,
		now,
	)
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}

	token.ID = id
	token.CreatedAt = now
	token.UpdatedAt = now

	return nil
}

// GetByUserID gets YouTube token by user ID
func (r *YouTubeTokenRepository) GetByUserID(ctx context.Context, userID int64) (*model.YouTubeToken, error) {
	var token model.YouTubeToken

	err := r.db.GetContext(ctx, &token, "SELECT * FROM youtube_tokens WHERE user_id = ?", userID)
	if err == sql.ErrNoRows {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	return &token, nil
}

// Update updates a YouTube token
func (r *YouTubeTokenRepository) Update(ctx context.Context, token *model.YouTubeToken) error {
	query := `
		UPDATE youtube_tokens
		SET access_token = ?, refresh_token = ?, token_type = ?, expiry = ?, scopes = ?, updated_at = ?
		WHERE user_id = ?
	`

	now := time.Now()

	_, err := r.db.ExecContext(ctx, query,
		token.AccessToken,
		token.RefreshToken,
		token.TokenType,
		token.Expiry,
		token.Scopes,
		now,
		token.UserID,
	)
	if err != nil {
		return err
	}

	token.UpdatedAt = now

	return nil
}

// Upsert creates or updates a YouTube token
func (r *YouTubeTokenRepository) Upsert(ctx context.Context, token *model.YouTubeToken) error {
	query := `
		INSERT INTO youtube_tokens (user_id, access_token, refresh_token, token_type, expiry, scopes, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(user_id) DO UPDATE SET
			access_token = excluded.access_token,
			refresh_token = CASE
				WHEN excluded.refresh_token != '' THEN excluded.refresh_token
				ELSE youtube_tokens.refresh_token
			END,
			token_type = excluded.token_type,
			expiry = excluded.expiry,
			scopes = excluded.scopes,
			updated_at = excluded.updated_at
	`

	now := time.Now()

	_, err := r.db.ExecContext(ctx, query,
		token.UserID,
		token.AccessToken,
		token.RefreshToken,
		token.TokenType,
		token.Expiry,
		token.Scopes,
		now,
		now,
	)
	if err != nil {
		return err
	}

	token.UpdatedAt = now

	return nil
}

// Delete deletes a YouTube token by user ID
func (r *YouTubeTokenRepository) Delete(ctx context.Context, userID int64) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM youtube_tokens WHERE user_id = ?", userID)
	return err
}
