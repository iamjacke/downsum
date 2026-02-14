package model

import (
	"context"
	"time"
)

// UserSettings represents user preferences
type UserSettings struct {
	ID                          int64     `json:"-" db:"id"`
	UserID                      int64     `json:"user_id" db:"user_id"`
	Language                    string    `json:"language" db:"language"`
	AutoGenerateSummary         bool      `json:"auto_generate_summary" db:"auto_generate_summary"`
	PreferredSummaryTemplateID  int64     `json:"preferred_summary_template_id,omitempty" db:"preferred_summary_template_id"`
	Theme                       string    `json:"theme" db:"theme"`
	ColorMode                   string    `json:"color_mode" db:"color_mode"`
	CreatedAt                   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt                   time.Time `json:"updated_at" db:"updated_at"`
}

// UserSettingsRepository defines the interface for user settings storage
type UserSettingsRepository interface {
	GetByUserID(ctx context.Context, userID int64) (*UserSettings, error)
	Create(ctx context.Context, settings *UserSettings) error
	Update(ctx context.Context, settings *UserSettings) error
	Delete(ctx context.Context, userID int64) error
}

// UserSettingsService defines the interface for user settings business logic
type UserSettingsService interface {
	GetSettings(ctx context.Context, userID int64) (*UserSettings, error)
	UpdateSettings(ctx context.Context, settings *UserSettings) error
	DeleteSettings(ctx context.Context, userID int64) error
}
