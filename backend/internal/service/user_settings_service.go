package service

import (
	"context"

	"github.com/Jacke/downsub/internal/model"
	"go.uber.org/zap"
)

// UserSettingsService implements model.UserSettingsService
type UserSettingsService struct {
	logger *zap.Logger
	repo   model.UserSettingsRepository
}

// NewUserSettingsService creates a new UserSettingsService
func NewUserSettingsService(logger *zap.Logger, repo model.UserSettingsRepository) *UserSettingsService {
	return &UserSettingsService{
		logger: logger,
		repo:   repo,
	}
}

// GetSettings gets user settings
func (s *UserSettingsService) GetSettings(ctx context.Context, userID int64) (*model.UserSettings, error) {
	return s.repo.GetByUserID(ctx, userID)
}

// UpdateSettings updates user settings
func (s *UserSettingsService) UpdateSettings(ctx context.Context, settings *model.UserSettings) error {
	return s.repo.Update(ctx, settings)
}

// DeleteSettings deletes user settings
func (s *UserSettingsService) DeleteSettings(ctx context.Context, userID int64) error {
	return s.repo.Delete(ctx, userID)
}

func (s *UserSettingsService) CreateSettings(ctx context.Context, settings *model.UserSettings) error {
	return s.repo.Create(ctx, settings)
}
