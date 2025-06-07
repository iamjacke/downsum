package repository

import (
	"time"

	"github.com/Jacke/downsub/internal/models"
	"github.com/jmoiron/sqlx"
)

// UserSettingsRepository implements models.UserSettingsRepository
type UserSettingsRepository struct {
	db *sqlx.DB
}

// NewUserSettingsRepository creates a new UserSettingsRepository
func NewUserSettingsRepository(db *sqlx.DB) *UserSettingsRepository {
	return &UserSettingsRepository{db: db}
}

// Create creates new user settings
func (r *UserSettingsRepository) Create(settings *models.UserSettings) error {
	query := `
		INSERT INTO user_settings (user_id, language, default_prompt_template_id, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?)
	`
	result, err := r.db.Exec(query,
		settings.UserID,
		settings.Language,
		settings.DefaultPromptTemplateID,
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

	settings.ID = id
	return nil
}

// GetByUserID gets user settings by user ID
func (r *UserSettingsRepository) GetByUserID(userID int64) (*models.UserSettings, error) {
	var settings models.UserSettings
	err := r.db.Get(&settings, "SELECT * FROM user_settings WHERE user_id = ?", userID)
	if err != nil {
		return nil, err
	}
	return &settings, nil
}

// Update updates user settings
func (r *UserSettingsRepository) Update(settings *models.UserSettings) error {
	query := `
		UPDATE user_settings
		SET language = ?, default_prompt_template_id = ?, updated_at = ?
		WHERE user_id = ?
	`
	_, err := r.db.Exec(query,
		settings.Language,
		settings.DefaultPromptTemplateID,
		time.Now(),
		settings.UserID,
	)
	return err
}

// Delete deletes user settings
func (r *UserSettingsRepository) Delete(userID int64) error {
	_, err := r.db.Exec("DELETE FROM user_settings WHERE user_id = ?", userID)
	return err
}
