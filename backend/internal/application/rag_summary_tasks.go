// Package application contains application-level task orchestration logic.
package application

import (
	"context"
	"fmt"

	"github.com/Jacke/downsum/internal/model"
	"go.uber.org/zap"
)

// RAGSummaryTaskPort defines RAG summary operations used by task processing.
type RAGSummaryTaskPort interface {
	ProcessSubtitleForRAG(ctx context.Context, subtitleID int64) error
	GenerateBaseSummary(ctx context.Context, req *model.BaseSummaryRequest) (*model.BaseSummaryResponse, error)
	GenerateDeepSummary(ctx context.Context, req *model.DeepSummaryRequest) (*model.DeepSummaryResponse, error)
}

// RAGSummaryTaskService handles RAG summary task orchestration.
type RAGSummaryTaskService struct {
	logger       *zap.Logger
	ragSummarySvc RAGSummaryTaskPort
}

// NewRAGSummaryTaskService creates a RAG summary task service.
func NewRAGSummaryTaskService(logger *zap.Logger, ragSummarySvc RAGSummaryTaskPort) *RAGSummaryTaskService {
	return &RAGSummaryTaskService{
		logger:       logger,
		ragSummarySvc: ragSummarySvc,
	}
}

// ProcessRAGTask processes a subtitle for RAG (chunking, embedding, vector storage).
func (s *RAGSummaryTaskService) ProcessRAGTask(ctx context.Context, subtitleID int64) error {
	if subtitleID <= 0 {
		return fmt.Errorf("invalid subtitle ID: %d", subtitleID)
	}

	s.logger.Info("starting RAG processing task",
		zap.Int64("subtitle_id", subtitleID),
	)

	if err := s.ragSummarySvc.ProcessSubtitleForRAG(ctx, subtitleID); err != nil {
		s.logger.Error("RAG processing failed",
			zap.Int64("subtitle_id", subtitleID),
			zap.Error(err),
		)

		return fmt.Errorf("RAG processing failed: %w", err)
	}

	s.logger.Info("RAG processing completed",
		zap.Int64("subtitle_id", subtitleID),
	)

	return nil
}

// ProcessBaseSummaryTask generates a base summary for a subtitle.
func (s *RAGSummaryTaskService) ProcessBaseSummaryTask(ctx context.Context, req BaseSummaryTaskRequest) error {
	if req.SubtitleID <= 0 {
		return fmt.Errorf("invalid subtitle ID: %d", req.SubtitleID)
	}

	language := req.Language
	if language == "" {
		language = "en"
	}

	s.logger.Info("starting base summary generation task",
		zap.Int64("subtitle_id", req.SubtitleID),
		zap.String("language", language),
	)

	result, err := s.ragSummarySvc.GenerateBaseSummary(ctx, &model.BaseSummaryRequest{
		SubtitleID: req.SubtitleID,
		Language:   language,
		Provider:   req.Provider,
		Model:      req.Model,
	})
	if err != nil {
		s.logger.Error("base summary generation failed",
			zap.Int64("subtitle_id", req.SubtitleID),
			zap.Error(err),
		)

		return fmt.Errorf("base summary generation failed: %w", err)
	}

	s.logger.Info("base summary generation completed",
		zap.Int64("subtitle_id", req.SubtitleID),
		zap.String("summary_id", result.ID),
	)

	return nil
}

// BaseSummaryTaskRequest contains parameters for base summary generation task.
type BaseSummaryTaskRequest struct {
	SubtitleID int64
	Language   string
	Provider   string
	Model      string
}

// DeepSummaryTaskRequest contains parameters for deep summary generation task.
type DeepSummaryTaskRequest struct {
	SubtitleID  int64
	RequestID   string
	Query       string
	Focus       string
	Depth       string
	Style       string
	Language    string
	TopK        int
	Provider    string
	Model       string
	CallbackURL string
}

// ProcessDeepSummaryTask generates a deep summary for a subtitle asynchronously.
func (s *RAGSummaryTaskService) ProcessDeepSummaryTask(ctx context.Context, req DeepSummaryTaskRequest) error {
	if req.SubtitleID <= 0 {
		return fmt.Errorf("invalid subtitle ID: %d", req.SubtitleID)
	}

	language := req.Language
	if language == "" {
		language = "en"
	}

	s.logger.Info("starting deep summary generation task",
		zap.Int64("subtitle_id", req.SubtitleID),
		zap.String("request_id", req.RequestID),
		zap.String("query", req.Query),
		zap.String("focus", req.Focus),
		zap.String("language", language),
	)

	// Build focus areas from focus type
	var focusAreas []string
	if req.Focus != "" {
		focusAreas = []string{req.Focus}
	}

	// Map depth to max_length
	maxLength := "medium"

	switch req.Depth {
	case "basic":
		maxLength = "brief"
	case "comprehensive":
		maxLength = "comprehensive"
	}

	result, err := s.ragSummarySvc.GenerateDeepSummary(ctx, &model.DeepSummaryRequest{
		SubtitleID:        req.SubtitleID,
		CustomQuery:       req.Query,
		FocusAreas:        focusAreas,
		ToneStyle:         req.Style,
		MaxLength:         maxLength,
		Language:          language,
		Provider:          req.Provider,
		Model:             req.Model,
		IncludeTimestamps: true,
		IncludeTopics:     true,
		IncludeCitations:  true,
	})
	if err != nil {
		s.logger.Error("deep summary generation failed",
			zap.Int64("subtitle_id", req.SubtitleID),
			zap.String("request_id", req.RequestID),
			zap.Error(err),
		)

		return fmt.Errorf("deep summary generation failed: %w", err)
	}

	s.logger.Info("deep summary generation completed",
		zap.Int64("subtitle_id", req.SubtitleID),
		zap.String("request_id", req.RequestID),
		zap.String("summary_id", result.ID),
	)

	// If callback URL is provided, notify the caller
	// (Callback notification is handled separately to avoid blocking the task)
	if req.CallbackURL != "" {
		s.logger.Info("callback URL provided, notification should be handled externally",
			zap.String("callback_url", req.CallbackURL),
			zap.String("summary_id", result.ID),
		)
	}

	return nil
}
