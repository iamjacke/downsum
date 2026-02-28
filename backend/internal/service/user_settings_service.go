// Package service provides business logic implementation for the application.
package service

import (
	"context"
	"database/sql"

	"github.com/Jacke/downsum/internal/model"
	"go.uber.org/zap"
)

// UserSettingsService implements user settings business logic.
// It handles operations related to user preferences and settings.
type UserSettingsService struct {
	logger *zap.Logger
	repo   model.UserSettingsRepository
}

// NewUserSettingsService creates a new instance of UserSettingsService.
// It requires a logger for logging operations and a repository for data access.
func NewUserSettingsService(logger *zap.Logger, repo model.UserSettingsRepository) *UserSettingsService {
	return &UserSettingsService{
		logger: logger,
		repo:   repo,
	}
}

// GetSettings retrieves the settings for a specific user.
//
// Parameters:
//   - ctx: The context for the operation
//   - userID: The ID of the user whose settings to retrieve
//
// Returns:
//   - *model.UserSettings: The user's settings
//   - error: Any error that occurred during the operation
func (s *UserSettingsService) GetSettings(ctx context.Context, userID int64) (*model.UserSettings, error) {
	settings, err := s.repo.GetByUserID(ctx, userID)
	if err != nil {
		if err == sql.ErrNoRows {
			// Create default settings
			settings = &model.UserSettings{
				UserID:    userID,
				Language:  "en",
				Theme:     "default",
				ColorMode: "system",
			}

			err = s.repo.Create(ctx, settings)
			if err != nil {
				s.logger.Error("Failed to create default user settings", zap.Error(err))
				return nil, err
			}

			s.logger.Info("Created default user settings", zap.Any("settings", settings))

			return settings, nil
		}

		return nil, err
	}

	return settings, nil
}

// UpdateSettings updates the settings for a specific user.
//
// Parameters:
//   - ctx: The context for the operation
//   - settings: The updated settings object
//
// Returns:
//   - error: Any error that occurred during the operation
func (s *UserSettingsService) UpdateSettings(ctx context.Context, settings *model.UserSettings) error {
	return s.repo.Update(ctx, settings)
}

// DeleteSettings removes the settings for a specific user.
//
// Parameters:
//   - ctx: The context for the operation
//   - userID: The ID of the user whose settings to delete
//
// Returns:
//   - error: Any error that occurred during the operation
func (s *UserSettingsService) DeleteSettings(ctx context.Context, userID int64) error {
	return s.repo.Delete(ctx, userID)
}

// CreateSettings creates new settings for a user.
//
// Parameters:
//   - ctx: The context for the operation
//   - settings: The settings object to create
//
// Returns:
//   - error: Any error that occurred during the operation
func (s *UserSettingsService) CreateSettings(ctx context.Context, settings *model.UserSettings) error {
	return s.repo.Create(ctx, settings)
}
