package service

import (
	"context"

	"github.com/Jacke/downsub/internal/models"
	"go.uber.org/zap"
)

// UserSettingsService implements models.UserSettingsService
type UserSettingsService struct {
	logger *zap.Logger
	repo   models.UserSettingsRepository
}

// NewUserSettingsService creates a new UserSettingsService
func NewUserSettingsService(logger *zap.Logger, repo models.UserSettingsRepository) *UserSettingsService {
	return &UserSettingsService{
		logger: logger,
		repo:   repo,
	}
}

func (s *UserSettingsService) GetSettings(ctx context.Context, userID int64) (*models.UserSettings, error) {
	return s.repo.GetByUserID(ctx, userID)
}

func (s *UserSettingsService) UpdateSettings(ctx context.Context, settings *models.UserSettings) error {
	return s.repo.Update(ctx, settings)
}

func (s *UserSettingsService) DeleteSettings(ctx context.Context, userID int64) error {
	return s.repo.Delete(ctx, userID)
}

func (s *UserSettingsService) CreateSettings(ctx context.Context, settings *models.UserSettings) error {
	return s.repo.Create(ctx, settings)
}
