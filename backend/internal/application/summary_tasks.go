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
	GetSummary(ctx context.Context, summaryID int64) (*model.Summary, error)
	UpdateSummary(ctx context.Context, summary *model.Summary) error
	GenerateSummaryWithTemplate(
		ctx context.Context,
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
	if request.SummaryID <= 0 || request.SubtitleID <= 0 || request.TemplateID <= 0 {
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
			zap.Int64("summary_id", request.SummaryID),
			zap.Error(err))
	}

	result, err := s.summarySvc.GenerateSummaryWithTemplate(
		ctx,
		request.SubtitleID,
		request.TemplateID,
		language,
		request.Provider,
		request.Model,
	)
	if err != nil {
		summary.Status = "failed"
		summary.Error = err.Error()
		summary.UpdatedAt = time.Now()
		_ = s.summarySvc.UpdateSummary(ctx, summary)

		s.logger.Error("summary generation failed",
			zap.Int64("summary_id", request.SummaryID),
			zap.Error(err))
		return err
	}

	s.logger.Info("summary generation completed successfully",
		zap.Int64("summary_id", result.ID),
		zap.Int32("token_count", result.TokenCount),
		zap.Float64("cost", result.Cost),
		zap.Int32("processing_time_ms", result.ProcessingTime),
	)

	return nil
}
