// Package repository provides data access layer implementations for all domain entities.
package repository

import (
	"context"
	"database/sql"
	"time"

	"github.com/Jacke/downsum/internal/db"
	"github.com/Jacke/downsum/internal/model"
	"github.com/jmoiron/sqlx"
)

// APIUsageRepository defines the interface for API usage log operations
type APIUsageRepository interface {
	Create(ctx context.Context, log *model.APIUsageLog) error
	GetByID(ctx context.Context, id int64) (*model.APIUsageLog, error)
	GetByUser(ctx context.Context, userID int64, from, to time.Time, limit, offset int) ([]*model.APIUsageLog, error)
	GetBySummary(ctx context.Context, summaryID string) ([]*model.APIUsageLog, error)
	GetByProvider(ctx context.Context, provider string, from, to time.Time, limit, offset int) ([]*model.APIUsageLog, error)
	GetByModel(ctx context.Context, model string, from, to time.Time, limit, offset int) ([]*model.APIUsageLog, error)
	GetByStatus(ctx context.Context, status string, from, to time.Time, limit, offset int) ([]*model.APIUsageLog, error)
	GetAll(ctx context.Context, from, to time.Time, limit, offset int) ([]*model.APIUsageLog, error)
	GetAggregatedStatsByProvider(ctx context.Context, from, to time.Time) ([]*model.ProviderStats, error)
	GetAggregatedStatsByModel(ctx context.Context, from, to time.Time) ([]*model.ModelStats, error)
	GetAggregatedStatsByOperation(ctx context.Context, from, to time.Time) ([]*model.OperationStats, error)
	GetUserTotalCost(ctx context.Context, userID int64, from, to time.Time) (float64, error)
	GetSummaryTotalCost(ctx context.Context, summaryID string) (float64, int, int, error)
	Count(ctx context.Context, from, to time.Time) (int64, error)
	DeleteOld(ctx context.Context, before time.Time) error
}

// apiUsageRepository implements APIUsageRepository using sqlx
type apiUsageRepository struct {
	db      *sqlx.DB
	queries *db.Queries
}

// NewAPIUsageRepository creates a new API usage repository
func NewAPIUsageRepository(database *sqlx.DB) APIUsageRepository {
	return &apiUsageRepository{
		db:      database,
		queries: db.New(database),
	}
}

// Create creates a new API usage log entry
func (r *apiUsageRepository) Create(ctx context.Context, log *model.APIUsageLog) error {
	result, err := r.queries.CreateAPIUsageLog(ctx, db.CreateAPIUsageLogParams{
		UserID: sql.NullInt64{
			Int64: func() int64 {
				if log.UserID != nil {
					return *log.UserID
				}

				return 0
			}(),
			Valid: log.UserID != nil,
		},
		SummaryID: sql.NullString{
			String: func() string {
				if log.SummaryID != nil {
					return *log.SummaryID
				}

				return ""
			}(),
			Valid: log.SummaryID != nil,
		},
		Provider:        log.Provider,
		Model:           log.Model,
		Operation:       log.Operation,
		InputTokens:     int64(log.InputTokens),
		OutputTokens:    int64(log.OutputTokens),
		TotalTokens:     int64(log.TotalTokens),
		Cost:            log.Cost,
		DurationMs:      int64(log.DurationMs),
		RequestPayload:  sql.NullString{String: log.RequestPayload, Valid: log.RequestPayload != ""},
		ResponsePayload: sql.NullString{String: log.ResponsePayload, Valid: log.ResponsePayload != ""},
		Status:          log.Status,
		ErrorMessage:    sql.NullString{String: log.ErrorMessage, Valid: log.ErrorMessage != ""},
	})
	if err != nil {
		return err
	}

	log.ID = result.ID
	if result.CreatedAt.Valid {
		log.CreatedAt = result.CreatedAt.Time
	}

	return nil
}

// GetByID retrieves an API usage log by ID
func (r *apiUsageRepository) GetByID(ctx context.Context, id int64) (*model.APIUsageLog, error) {
	dbLog, err := r.queries.GetAPIUsageLog(ctx, id)
	if err != nil {
		return nil, err
	}

	return r.toModel(dbLog), nil
}

// GetByUser retrieves API usage logs for a specific user
func (r *apiUsageRepository) GetByUser(ctx context.Context, userID int64, from, to time.Time, limit, offset int) ([]*model.APIUsageLog, error) {
	dbLogs, err := r.queries.GetAPIUsageLogsByUser(ctx, db.GetAPIUsageLogsByUserParams{
		UserID:      sql.NullInt64{Int64: userID, Valid: true},
		CreatedAt:   sql.NullTime{Time: from, Valid: true},
		CreatedAt_2: sql.NullTime{Time: to, Valid: true},
		Limit:       int64(limit),
		Offset:      int64(offset),
	})
	if err != nil {
		return nil, err
	}

	logs := make([]*model.APIUsageLog, len(dbLogs))
	for i, dbLog := range dbLogs {
		logs[i] = r.toModel(dbLog)
	}

	return logs, nil
}

// GetBySummary retrieves all API usage logs for a specific summary
func (r *apiUsageRepository) GetBySummary(ctx context.Context, summaryID string) ([]*model.APIUsageLog, error) {
	dbLogs, err := r.queries.GetAPIUsageLogsBySummary(ctx, sql.NullString{String: summaryID, Valid: summaryID != ""})
	if err != nil {
		return nil, err
	}

	logs := make([]*model.APIUsageLog, len(dbLogs))
	for i, dbLog := range dbLogs {
		logs[i] = r.toModel(dbLog)
	}

	return logs, nil
}

// GetByProvider retrieves API usage logs filtered by provider
func (r *apiUsageRepository) GetByProvider(ctx context.Context, provider string, from, to time.Time, limit, offset int) ([]*model.APIUsageLog, error) {
	dbLogs, err := r.queries.GetAPIUsageLogsByProvider(ctx, db.GetAPIUsageLogsByProviderParams{
		Provider:    provider,
		CreatedAt:   sql.NullTime{Time: from, Valid: true},
		CreatedAt_2: sql.NullTime{Time: to, Valid: true},
		Limit:       int64(limit),
		Offset:      int64(offset),
	})
	if err != nil {
		return nil, err
	}

	logs := make([]*model.APIUsageLog, len(dbLogs))
	for i, dbLog := range dbLogs {
		logs[i] = r.toModel(dbLog)
	}

	return logs, nil
}

// GetByModel retrieves API usage logs filtered by model
func (r *apiUsageRepository) GetByModel(ctx context.Context, modelName string, from, to time.Time, limit, offset int) ([]*model.APIUsageLog, error) {
	dbLogs, err := r.queries.GetAPIUsageLogsByModel(ctx, db.GetAPIUsageLogsByModelParams{
		Model:       modelName,
		CreatedAt:   sql.NullTime{Time: from, Valid: true},
		CreatedAt_2: sql.NullTime{Time: to, Valid: true},
		Limit:       int64(limit),
		Offset:      int64(offset),
	})
	if err != nil {
		return nil, err
	}

	logs := make([]*model.APIUsageLog, len(dbLogs))
	for i, dbLog := range dbLogs {
		logs[i] = r.toModel(dbLog)
	}

	return logs, nil
}

// GetByStatus retrieves API usage logs filtered by status
func (r *apiUsageRepository) GetByStatus(ctx context.Context, status string, from, to time.Time, limit, offset int) ([]*model.APIUsageLog, error) {
	dbLogs, err := r.queries.GetAPIUsageLogsByStatus(ctx, db.GetAPIUsageLogsByStatusParams{
		Status:      status,
		CreatedAt:   sql.NullTime{Time: from, Valid: true},
		CreatedAt_2: sql.NullTime{Time: to, Valid: true},
		Limit:       int64(limit),
		Offset:      int64(offset),
	})
	if err != nil {
		return nil, err
	}

	logs := make([]*model.APIUsageLog, len(dbLogs))
	for i, dbLog := range dbLogs {
		logs[i] = r.toModel(dbLog)
	}

	return logs, nil
}

// GetAll retrieves all API usage logs within a time range
func (r *apiUsageRepository) GetAll(ctx context.Context, from, to time.Time, limit, offset int) ([]*model.APIUsageLog, error) {
	dbLogs, err := r.queries.GetAllAPIUsageLogs(ctx, db.GetAllAPIUsageLogsParams{
		CreatedAt:   sql.NullTime{Time: from, Valid: true},
		CreatedAt_2: sql.NullTime{Time: to, Valid: true},
		Limit:       int64(limit),
		Offset:      int64(offset),
	})
	if err != nil {
		return nil, err
	}

	logs := make([]*model.APIUsageLog, len(dbLogs))
	for i, dbLog := range dbLogs {
		logs[i] = r.toModel(dbLog)
	}

	return logs, nil
}

// GetAggregatedStatsByProvider retrieves aggregated statistics grouped by provider
func (r *apiUsageRepository) GetAggregatedStatsByProvider(ctx context.Context, from, to time.Time) ([]*model.ProviderStats, error) {
	dbStats, err := r.queries.GetAggregatedStatsByProvider(ctx, db.GetAggregatedStatsByProviderParams{
		CreatedAt:   sql.NullTime{Time: from, Valid: true},
		CreatedAt_2: sql.NullTime{Time: to, Valid: true},
	})
	if err != nil {
		return nil, err
	}

	stats := make([]*model.ProviderStats, len(dbStats))
	for i, s := range dbStats {
		stats[i] = &model.ProviderStats{
			Provider:          s.Provider,
			TotalCalls:        int(s.TotalCalls),
			SuccessCalls:      int(s.SuccessCalls.Float64),
			ErrorCalls:        int(s.ErrorCalls.Float64),
			TotalInputTokens:  int(s.TotalInputTokens.Float64),
			TotalOutputTokens: int(s.TotalOutputTokens.Float64),
			TotalTokens:       int(s.TotalTokens.Float64),
			TotalCost:         s.TotalCost.Float64,
			AvgDurationMs:     int(s.AvgDurationMs.Float64),
		}
	}

	return stats, nil
}

// GetAggregatedStatsByModel retrieves aggregated statistics grouped by model
func (r *apiUsageRepository) GetAggregatedStatsByModel(ctx context.Context, from, to time.Time) ([]*model.ModelStats, error) {
	dbStats, err := r.queries.GetAggregatedStatsByModel(ctx, db.GetAggregatedStatsByModelParams{
		CreatedAt:   sql.NullTime{Time: from, Valid: true},
		CreatedAt_2: sql.NullTime{Time: to, Valid: true},
	})
	if err != nil {
		return nil, err
	}

	stats := make([]*model.ModelStats, len(dbStats))
	for i, s := range dbStats {
		stats[i] = &model.ModelStats{
			Model:             s.Model,
			Provider:          s.Provider,
			TotalCalls:        int(s.TotalCalls),
			SuccessCalls:      int(s.SuccessCalls.Float64),
			TotalInputTokens:  int(s.TotalInputTokens.Float64),
			TotalOutputTokens: int(s.TotalOutputTokens.Float64),
			TotalCost:         s.TotalCost.Float64,
			AvgDurationMs:     int(s.AvgDurationMs.Float64),
		}
	}

	return stats, nil
}

// GetAggregatedStatsByOperation retrieves aggregated statistics grouped by operation
func (r *apiUsageRepository) GetAggregatedStatsByOperation(ctx context.Context, from, to time.Time) ([]*model.OperationStats, error) {
	dbStats, err := r.queries.GetAggregatedStatsByOperation(ctx, db.GetAggregatedStatsByOperationParams{
		CreatedAt:   sql.NullTime{Time: from, Valid: true},
		CreatedAt_2: sql.NullTime{Time: to, Valid: true},
	})
	if err != nil {
		return nil, err
	}

	stats := make([]*model.OperationStats, len(dbStats))
	for i, s := range dbStats {
		stats[i] = &model.OperationStats{
			Operation:         s.Operation,
			TotalCalls:        int(s.TotalCalls),
			SuccessCalls:      int(s.SuccessCalls.Float64),
			TotalInputTokens:  int(s.TotalInputTokens.Float64),
			TotalOutputTokens: int(s.TotalOutputTokens.Float64),
			TotalCost:         s.TotalCost.Float64,
			AvgDurationMs:     int(s.AvgDurationMs.Float64),
		}
	}

	return stats, nil
}

// GetUserTotalCost calculates total cost for a user within a time range
func (r *apiUsageRepository) GetUserTotalCost(ctx context.Context, userID int64, from, to time.Time) (float64, error) {
	cost, err := r.queries.GetUserTotalCost(ctx, db.GetUserTotalCostParams{
		UserID:      sql.NullInt64{Int64: userID, Valid: true},
		CreatedAt:   sql.NullTime{Time: from, Valid: true},
		CreatedAt_2: sql.NullTime{Time: to, Valid: true},
	})
	if err != nil {
		return 0, err
	}

	// Type assert interface{} to float64
	if cost == nil {
		return 0.0, nil
	}

	return cost.(float64), nil
}

// GetSummaryTotalCost calculates total cost and tokens for a summary
func (r *apiUsageRepository) GetSummaryTotalCost(ctx context.Context, summaryID string) (float64, int, int, error) {
	result, err := r.queries.GetSummaryTotalCost(ctx, sql.NullString{String: summaryID, Valid: summaryID != ""})
	if err != nil {
		return 0, 0, 0, err
	}

	// Type assert interface{} values
	totalCost := 0.0
	if result.TotalCost != nil {
		totalCost = result.TotalCost.(float64)
	}

	totalInputTokens := 0
	if result.TotalInputTokens != nil {
		totalInputTokens = int(result.TotalInputTokens.(int64))
	}

	totalOutputTokens := 0
	if result.TotalOutputTokens != nil {
		totalOutputTokens = int(result.TotalOutputTokens.(int64))
	}

	return totalCost, totalInputTokens, totalOutputTokens, nil
}

// Count counts API usage logs within a time range
func (r *apiUsageRepository) Count(ctx context.Context, from, to time.Time) (int64, error) {
	return r.queries.CountAPIUsageLogs(ctx, db.CountAPIUsageLogsParams{
		CreatedAt:   sql.NullTime{Time: from, Valid: true},
		CreatedAt_2: sql.NullTime{Time: to, Valid: true},
	})
}

// DeleteOld deletes API usage logs older than the specified time
func (r *apiUsageRepository) DeleteOld(ctx context.Context, before time.Time) error {
	return r.queries.DeleteOldAPIUsageLogs(ctx, sql.NullTime{Time: before, Valid: true})
}

// toModel converts a database API usage log to a model
func (r *apiUsageRepository) toModel(dbLog db.ApiUsageLog) *model.APIUsageLog {
	log := &model.APIUsageLog{
		ID:              dbLog.ID,
		Provider:        dbLog.Provider,
		Model:           dbLog.Model,
		Operation:       dbLog.Operation,
		InputTokens:     int(dbLog.InputTokens),
		OutputTokens:    int(dbLog.OutputTokens),
		TotalTokens:     int(dbLog.TotalTokens),
		Cost:            dbLog.Cost,
		DurationMs:      int(dbLog.DurationMs),
		RequestPayload:  dbLog.RequestPayload.String,
		ResponsePayload: dbLog.ResponsePayload.String,
		Status:          dbLog.Status,
		ErrorMessage:    dbLog.ErrorMessage.String,
	}

	if dbLog.CreatedAt.Valid {
		log.CreatedAt = dbLog.CreatedAt.Time
	}

	if dbLog.UserID.Valid {
		userID := dbLog.UserID.Int64
		log.UserID = &userID
	}

	if dbLog.SummaryID.Valid {
		summaryID := dbLog.SummaryID.String
		log.SummaryID = &summaryID
	}

	return log
}
