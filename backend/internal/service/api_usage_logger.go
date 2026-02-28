package service

import (
	"context"
	"encoding/json"
	"time"

	"github.com/Jacke/downsum/internal/model"
	"github.com/Jacke/downsum/internal/repository"
	"go.uber.org/zap"
)

// APIUsageLogger provides high-level API for logging AI API usage
type APIUsageLogger struct {
	repo   repository.APIUsageRepository
	logger *zap.Logger
}

// NewAPIUsageLogger creates a new API usage logger service
func NewAPIUsageLogger(repo repository.APIUsageRepository, logger *zap.Logger) *APIUsageLogger {
	return &APIUsageLogger{
		repo:   repo,
		logger: logger,
	}
}

// LogAPICall logs a single AI API call with all relevant details
func (l *APIUsageLogger) LogAPICall(ctx context.Context, log *model.APIUsageLog) error {
	if err := l.repo.Create(ctx, log); err != nil {
		l.logger.Error("failed to log API usage",
			zap.String("provider", log.Provider),
			zap.String("model", log.Model),
			zap.String("operation", log.Operation),
			zap.Error(err),
		)

		return err
	}

	l.logger.Info("logged API usage",
		zap.Int64("log_id", log.ID),
		zap.String("provider", log.Provider),
		zap.String("model", log.Model),
		zap.Int("input_tokens", log.InputTokens),
		zap.Int("output_tokens", log.OutputTokens),
		zap.Float64("cost", log.Cost),
	)

	return nil
}

// LogCompletionRequest logs an AI completion request (helper method)
func (l *APIUsageLogger) LogCompletionRequest(
	ctx context.Context,
	userID *int64,
	summaryID *string,
	provider string,
	modelName string,
	operation string,
	req *CompletionRequest,
	resp *CompletionResponse,
	cost float64,
	durationMs int,
	err error,
) error {
	// Marshal request for payload
	reqJSON, _ := json.Marshal(req)

	// Prepare log entry
	log := &model.APIUsageLog{
		UserID:         userID,
		SummaryID:      summaryID,
		Provider:       provider,
		Model:          modelName,
		Operation:      operation,
		InputTokens:    resp.InputTokens,
		OutputTokens:   resp.OutputTokens,
		TotalTokens:    resp.TotalTokens,
		Cost:           cost,
		DurationMs:     durationMs,
		RequestPayload: string(reqJSON),
		Status:         "success",
	}

	// Truncate response payload if too large (keep first 1000 chars)
	respContent := resp.Content
	if len(respContent) > 1000 {
		respContent = respContent[:1000] + "... [truncated]"
	}

	respJSON, _ := json.Marshal(map[string]interface{}{
		"content":       respContent,
		"finish_reason": resp.FinishReason,
	})
	log.ResponsePayload = string(respJSON)

	// Handle errors
	if err != nil {
		log.Status = "error"
		log.ErrorMessage = err.Error()
	}

	return l.LogAPICall(ctx, log)
}

// GetUsageByUser retrieves all API usage logs for a specific user
func (l *APIUsageLogger) GetUsageByUser(ctx context.Context, userID int64, from, to time.Time, limit, offset int) ([]*model.APIUsageLog, error) {
	return l.repo.GetByUser(ctx, userID, from, to, limit, offset)
}

// GetUsageBySummary retrieves all API usage logs for a specific summary
func (l *APIUsageLogger) GetUsageBySummary(ctx context.Context, summaryID string) ([]*model.APIUsageLog, error) {
	return l.repo.GetBySummary(ctx, summaryID)
}

// GetAggregatedStats retrieves aggregated usage statistics
func (l *APIUsageLogger) GetAggregatedStats(ctx context.Context, from, to time.Time) (*model.UsageStats, error) {
	stats := &model.UsageStats{
		ByProvider:  make(map[string]*model.ProviderStats),
		ByModel:     make(map[string]*model.ModelStats),
		ByOperation: make(map[string]*model.OperationStats),
	}

	// Get provider stats
	providerStats, err := l.repo.GetAggregatedStatsByProvider(ctx, from, to)
	if err != nil {
		return nil, err
	}

	for _, ps := range providerStats {
		stats.TotalCalls += ps.TotalCalls
		stats.SuccessCalls += ps.SuccessCalls
		stats.ErrorCalls += ps.ErrorCalls
		stats.TotalInputTokens += ps.TotalInputTokens
		stats.TotalOutputTokens += ps.TotalOutputTokens
		stats.TotalCost += ps.TotalCost
		stats.ByProvider[ps.Provider] = ps
	}

	// Calculate average duration
	if stats.TotalCalls > 0 {
		totalDuration := 0
		for _, ps := range providerStats {
			totalDuration += ps.AvgDurationMs * ps.TotalCalls
		}

		stats.AverageDuration = totalDuration / stats.TotalCalls
	}

	// Get model stats
	modelStats, err := l.repo.GetAggregatedStatsByModel(ctx, from, to)
	if err != nil {
		return nil, err
	}

	for _, ms := range modelStats {
		key := ms.Provider + "/" + ms.Model
		stats.ByModel[key] = ms
	}

	// Get operation stats
	operationStats, err := l.repo.GetAggregatedStatsByOperation(ctx, from, to)
	if err != nil {
		return nil, err
	}

	for _, os := range operationStats {
		stats.ByOperation[os.Operation] = os
	}

	return stats, nil
}

// GetUserTotalCost calculates total cost for a user within a time range
func (l *APIUsageLogger) GetUserTotalCost(ctx context.Context, userID int64, from, to time.Time) (float64, error) {
	return l.repo.GetUserTotalCost(ctx, userID, from, to)
}

// GetSummaryTotalCost calculates total cost and tokens for a summary
func (l *APIUsageLogger) GetSummaryTotalCost(ctx context.Context, summaryID string) (float64, int, int, error) {
	return l.repo.GetSummaryTotalCost(ctx, summaryID)
}

// CleanupOldLogs deletes API usage logs older than the specified duration
func (l *APIUsageLogger) CleanupOldLogs(ctx context.Context, olderThan time.Duration) error {
	before := time.Now().Add(-olderThan)
	if err := l.repo.DeleteOld(ctx, before); err != nil {
		l.logger.Error("failed to cleanup old API usage logs",
			zap.Time("before", before),
			zap.Error(err),
		)

		return err
	}

	l.logger.Info("cleaned up old API usage logs",
		zap.Time("before", before),
	)

	return nil
}
