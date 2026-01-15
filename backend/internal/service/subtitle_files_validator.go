// Package service provides business logic implementation for the application.
package service

import (
	"context"

	"github.com/Jacke/downsum/internal/storage"
	"github.com/Jacke/downsum/internal/utils"
	"go.uber.org/zap"
)

// SubtitleFilesValidator validates downloaded subtitle files.
type SubtitleFilesValidator struct {
	storage   storage.Storage
	logger    *zap.Logger
	validator *utils.SubtitleValidator
}

// NewSubtitleFilesValidator creates a new SubtitleFilesValidator.
func NewSubtitleFilesValidator(storage storage.Storage, logger *zap.Logger) *SubtitleFilesValidator {
	return &SubtitleFilesValidator{
		storage:   storage,
		logger:    logger,
		validator: utils.NewSubtitleValidator(),
	}
}

// ValidateAll validates all subtitle files for a video ID.
// It checks subtitle.txt, subtitle.srt, and metadata.json.
func (v *SubtitleFilesValidator) ValidateAll(ctx context.Context, videoID string) error {
	v.logger.Debug("validating subtitle files",
		zap.String("videoID", videoID))

	result := v.validator.ValidateSubtitleFiles(ctx, v.storage, videoID)
	if !result.IsValid() {
		v.logger.Warn("subtitle validation failed",
			zap.String("videoID", videoID),
			zap.Int("errorCount", len(result.Errors)))

		for _, err := range result.Errors {
			v.logger.Debug("validation error",
				zap.String("videoID", videoID),
				zap.String("field", err.Field),
				zap.String("message", err.Message))
		}

		return result.Error()
	}

	v.logger.Debug("subtitle validation passed",
		zap.String("videoID", videoID))

	return nil
}
