package repository

import (
	"context"

	"github.com/Jacke/downsub/internal/model"
	"github.com/jmoiron/sqlx"
)

// UserSettingsRepository implements model.UserSettingsRepository
type UserSettingsRepository struct {
	db *sqlx.DB
}

// NewUserSettingsRepository creates a new UserSettingsRepository
func NewUserSettingsRepository(db *sqlx.DB) *UserSettingsRepository {
	return &UserSettingsRepository{db: db}
}

// Create creates new user settings
func (r *UserSettingsRepository) Create(ctx context.Context, settings *model.UserSettings) error {
	query := `
		INSERT INTO user_settings (user_id, language, created_at, updated_at)
		VALUES (?, ?, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
	`
	result, err := r.db.ExecContext(ctx, query,
		settings.UserID,
		settings.Language,
	)
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}

	settings.ID = id
	return nil
}

// GetByUserID gets user settings by user ID
func (r *UserSettingsRepository) GetByUserID(ctx context.Context, userID int64) (*model.UserSettings, error) {
	var settings model.UserSettings
	err := r.db.GetContext(ctx, &settings, "SELECT * FROM user_settings WHERE user_id = ?", userID)
	if err != nil {
		return nil, err
	}
	return &settings, nil
}

// Update updates user settings
func (r *UserSettingsRepository) Update(ctx context.Context, settings *model.UserSettings) error {
	query := `
		UPDATE user_settings
		SET language = ?, updated_at = CURRENT_TIMESTAMP
		WHERE user_id = ?
	`
	_, err := r.db.ExecContext(ctx, query,
		settings.Language,
		settings.UserID,
	)
	return err
}

// Delete deletes user settings
func (r *UserSettingsRepository) Delete(ctx context.Context, userID int64) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM user_settings WHERE user_id = ?", userID)
	return err
}
