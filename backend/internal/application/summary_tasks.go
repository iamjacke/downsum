package application

import (
	"context"
	"fmt"
	"time"

	"github.com/Jacke/downsum/internal/model"
	"go.uber.org/zap"
)

// SummaryTaskPort defines summary operations used by task processing.
type SummaryTaskPort interface {
	GetSummary(ctx context.Context, summaryID string) (*model.Summary, error)
	UpdateSummary(ctx context.Context, summary *model.Summary) error
	GenerateSummaryWithTemplate(
		ctx context.Context,
		subtitleID int64,
		templateID int64,
		language string,
		providerName string,
		modelName string,
	) (*model.Summary, error)
	GenerateSummaryWithTemplateForSummaryID(
		ctx context.Context,
		summaryID string,
		subtitleID int64,
		templateID int64,
		language string,
		providerName string,
		modelName string,
	) (*model.Summary, error)
}

// SummaryTaskService handles summary task orchestration.
type SummaryTaskService struct {
	logger     *zap.Logger
	summarySvc SummaryTaskPort
}

// NewSummaryTaskService creates a summary task service.
func NewSummaryTaskService(logger *zap.Logger, summarySvc SummaryTaskPort) *SummaryTaskService {
	return &SummaryTaskService{
		logger:     logger,
		summarySvc: summarySvc,
	}
}

// ProcessSummaryTask executes a summary task using provider abstraction.
func (s *SummaryTaskService) ProcessSummaryTask(ctx context.Context, request SummaryTaskRequest) error {
	if request.SummaryID == "" || request.SubtitleID <= 0 || request.TemplateID <= 0 {
		return fmt.Errorf("invalid summary task payload")
	}

	language := request.Language
	if language == "" {
		language = "en"
	}

	summary, err := s.summarySvc.GetSummary(ctx, request.SummaryID)
	if err != nil {
		return fmt.Errorf("failed to get summary: %w", err)
	}

	summary.Status = "processing"
	summary.UpdatedAt = time.Now()

	if err := s.summarySvc.UpdateSummary(ctx, summary); err != nil {
		s.logger.Error("failed to update summary status to processing",
			zap.String("summary_id", request.SummaryID),
			zap.Error(err))
	}

	result, err := s.summarySvc.GenerateSummaryWithTemplateForSummaryID(
		ctx,
		request.SummaryID,
		request.SubtitleID,
		request.TemplateID,
		language,
		request.Provider,
		request.Model,
	)
	if err != nil {
		summary.Status = "failed"
		summary.Error = model.SanitizeSummaryError(err)
		summary.UpdatedAt = time.Now()
		_ = s.summarySvc.UpdateSummary(ctx, summary)

		s.logger.Error("summary generation failed",
			zap.String("summary_id", request.SummaryID),
			zap.Error(err))

		return err
	}

	s.logger.Info("summary generation completed successfully",
		zap.String("summary_id", result.ID),
		zap.Int32("token_count", result.TokenCount),
		zap.Float64("cost", result.Cost),
		zap.Int32("processing_time_ms", result.ProcessingTime),
	)

	return nil
}
