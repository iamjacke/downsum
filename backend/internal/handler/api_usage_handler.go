package handler

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/Jacke/downsum/internal/service"
	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
)

// APIUsageHandler handles API usage analytics and reporting
type APIUsageHandler struct {
	usageLogger *service.APIUsageLogger
	logger      *zap.Logger
}

// NewAPIUsageHandler creates a new API usage handler
func NewAPIUsageHandler(usageLogger *service.APIUsageLogger, logger *zap.Logger) *APIUsageHandler {
	return &APIUsageHandler{
		usageLogger: usageLogger,
		logger:      logger,
	}
}

// RegisterRoutes registers the API usage routes
func (h *APIUsageHandler) RegisterRoutes(r chi.Router) {
	r.Route("/usage", func(r chi.Router) {
		r.Get("/user/{userID}", h.GetUserUsage)
		r.Get("/summary/{summaryID}", h.GetSummaryUsage)
		r.Get("/stats", h.GetStats)
		r.Get("/export", h.ExportCSV)
	})
}

// GetUserUsageRequest represents query parameters for user usage
type GetUserUsageRequest struct {
	From   time.Time
	To     time.Time
	Limit  int
	Offset int
}

// GetUserUsage handles GET /api/v1/usage/user/{userID}
// @Summary Get API usage logs for a user
// @Description Returns detailed API usage logs for a specific user with optional time range filtering
// @Tags usage
// @Accept json
// @Produce json
// @Param userID path int true "User ID"
// @Param from query string false "Start date (RFC3339 format, default: 30 days ago)"
// @Param to query string false "End date (RFC3339 format, default: now)"
// @Param limit query int false "Limit number of results (default: 100)"
// @Param offset query int false "Offset for pagination (default: 0)"
// @Success 200 {object} map[string]interface{} "User usage logs with metadata"
// @Failure 400 {object} model.ErrorResponse "Invalid parameters"
// @Failure 500 {object} model.ErrorResponse "Internal server error"
// @Router /usage/user/{userID} [get]
func (h *APIUsageHandler) GetUserUsage(w http.ResponseWriter, r *http.Request) {
	userIDStr := chi.URLParam(r, "userID")

	userID, err := strconv.ParseInt(userIDStr, 10, 64)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	// Parse query parameters
	fromStr := r.URL.Query().Get("from")
	toStr := r.URL.Query().Get("to")
	limitStr := r.URL.Query().Get("limit")
	offsetStr := r.URL.Query().Get("offset")

	// Default time range: last 30 days
	to := time.Now()
	from := to.AddDate(0, 0, -30)

	if fromStr != "" {
		from, err = time.Parse(time.RFC3339, fromStr)
		if err != nil {
			http.Error(w, "Invalid 'from' date format, use RFC3339", http.StatusBadRequest)
			return
		}
	}

	if toStr != "" {
		to, err = time.Parse(time.RFC3339, toStr)
		if err != nil {
			http.Error(w, "Invalid 'to' date format, use RFC3339", http.StatusBadRequest)
			return
		}
	}

	limit := 100 // default
	if limitStr != "" {
		limit, err = strconv.Atoi(limitStr)
		if err != nil || limit <= 0 {
			http.Error(w, "Invalid limit", http.StatusBadRequest)
			return
		}
	}

	offset := 0
	if offsetStr != "" {
		offset, err = strconv.Atoi(offsetStr)
		if err != nil || offset < 0 {
			http.Error(w, "Invalid offset", http.StatusBadRequest)
			return
		}
	}

	logs, err := h.usageLogger.GetUsageByUser(r.Context(), userID, from, to, limit, offset)
	if err != nil {
		h.logger.Error("failed to get user usage",
			zap.Int64("user_id", userID),
			zap.Error(err))
		http.Error(w, "Failed to get usage logs: "+err.Error(), http.StatusInternalServerError)

		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"user_id": userID,
		"from":    from,
		"to":      to,
		"count":   len(logs),
		"logs":    logs,
	})
}

// GetSummaryUsage handles GET /api/v1/usage/summary/{summaryID}
// @Summary Get API usage for a specific summary
// @Description Returns all API calls made during summary generation (including chunking breakdown)
// @Tags usage
// @Accept json
// @Produce json
// @Param summaryID path int true "Summary ID"
// @Success 200 {object} map[string]interface{} "Summary usage with breakdown by operation"
// @Failure 400 {object} model.ErrorResponse "Invalid summary ID"
// @Failure 500 {object} model.ErrorResponse "Internal server error"
// @Router /usage/summary/{summaryID} [get]
func (h *APIUsageHandler) GetSummaryUsage(w http.ResponseWriter, r *http.Request) {
	summaryID := chi.URLParam(r, "summaryID")
	if summaryID == "" {
		http.Error(w, "Invalid summary ID", http.StatusBadRequest)
		return
	}

	logs, err := h.usageLogger.GetUsageBySummary(r.Context(), summaryID)
	if err != nil {
		h.logger.Error("failed to get summary usage",
			zap.String("summary_id", summaryID),
			zap.Error(err))
		http.Error(w, "Failed to get usage logs: "+err.Error(), http.StatusInternalServerError)

		return
	}

	// Calculate totals
	var (
		totalInputTokens, totalOutputTokens int
		totalCost                           float64
	)

	operationCounts := make(map[string]int)

	for _, log := range logs {
		totalInputTokens += log.InputTokens
		totalOutputTokens += log.OutputTokens
		totalCost += log.Cost
		operationCounts[log.Operation]++
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"summary_id":          summaryID,
		"total_calls":         len(logs),
		"total_input_tokens":  totalInputTokens,
		"total_output_tokens": totalOutputTokens,
		"total_cost":          totalCost,
		"operations":          operationCounts,
		"logs":                logs,
	})
}

// GetStats handles GET /api/v1/usage/stats
// @Summary Get aggregated API usage statistics
// @Description Returns aggregated statistics grouped by provider, model, and operation
// @Tags usage
// @Accept json
// @Produce json
// @Param from query string false "Start date (RFC3339 format, default: 30 days ago)"
// @Param to query string false "End date (RFC3339 format, default: now)"
// @Success 200 {object} map[string]interface{} "Aggregated statistics with provider/model/operation breakdown"
// @Failure 400 {object} model.ErrorResponse "Invalid date format"
// @Failure 500 {object} model.ErrorResponse "Internal server error"
// @Router /usage/stats [get]
func (h *APIUsageHandler) GetStats(w http.ResponseWriter, r *http.Request) {
	// Parse query parameters
	fromStr := r.URL.Query().Get("from")
	toStr := r.URL.Query().Get("to")

	// Default time range: last 30 days
	to := time.Now()
	from := to.AddDate(0, 0, -30)

	var err error
	if fromStr != "" {
		from, err = time.Parse(time.RFC3339, fromStr)
		if err != nil {
			http.Error(w, "Invalid 'from' date format, use RFC3339", http.StatusBadRequest)
			return
		}
	}

	if toStr != "" {
		to, err = time.Parse(time.RFC3339, toStr)
		if err != nil {
			http.Error(w, "Invalid 'to' date format, use RFC3339", http.StatusBadRequest)
			return
		}
	}

	stats, err := h.usageLogger.GetAggregatedStats(r.Context(), from, to)
	if err != nil {
		h.logger.Error("failed to get aggregated stats",
			zap.Error(err))
		http.Error(w, "Failed to get stats: "+err.Error(), http.StatusInternalServerError)

		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"from":  from,
		"to":    to,
		"stats": stats,
	})
}

// ExportCSV handles GET /api/v1/usage/export
// @Summary Export API usage logs as CSV
// @Description Exports usage logs in CSV format for specified time range
// @Tags usage
// @Accept json
// @Produce text/csv
// @Param from query string false "Start date (RFC3339 format, default: 30 days ago)"
// @Param to query string false "End date (RFC3339 format, default: now)"
// @Success 200 {file} file "CSV file with usage logs"
// @Failure 400 {object} model.ErrorResponse "Invalid date format"
// @Failure 500 {object} model.ErrorResponse "Internal server error"
// @Router /usage/export [get]
func (h *APIUsageHandler) ExportCSV(w http.ResponseWriter, r *http.Request) {
	// Parse query parameters (similar to GetStats)
	fromStr := r.URL.Query().Get("from")
	toStr := r.URL.Query().Get("to")

	to := time.Now()
	from := to.AddDate(0, 0, -30)

	var err error
	if fromStr != "" {
		from, err = time.Parse(time.RFC3339, fromStr)
		if err != nil {
			http.Error(w, "Invalid 'from' date format, use RFC3339", http.StatusBadRequest)
			return
		}
	}

	if toStr != "" {
		to, err = time.Parse(time.RFC3339, toStr)
		if err != nil {
			http.Error(w, "Invalid 'to' date format, use RFC3339", http.StatusBadRequest)
			return
		}
	}

	// Get all logs in time range (using GetAll from repository)
	// Note: We need to add this method or use a large limit
	stats, err := h.usageLogger.GetAggregatedStats(r.Context(), from, to)
	if err != nil {
		h.logger.Error("failed to get usage for export",
			zap.Error(err))
		http.Error(w, "Failed to export: "+err.Error(), http.StatusInternalServerError)

		return
	}

	// Set CSV headers
	w.Header().Set("Content-Type", "text/csv")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=api_usage_%s_%s.csv",
		from.Format("2006-01-02"), to.Format("2006-01-02")))

	// Create CSV writer
	csvWriter := csv.NewWriter(w)
	defer csvWriter.Flush()

	// Write CSV header
	_ = csvWriter.Write([]string{
		"Provider", "Total Calls", "Success Calls", "Error Calls",
		"Total Input Tokens", "Total Output Tokens", "Total Cost",
		"Avg Duration (ms)",
	})

	// Write provider stats
	for provider, providerStats := range stats.ByProvider {
		_ = csvWriter.Write([]string{
			provider,
			strconv.Itoa(providerStats.TotalCalls),
			strconv.Itoa(providerStats.SuccessCalls),
			strconv.Itoa(providerStats.ErrorCalls),
			strconv.Itoa(providerStats.TotalInputTokens),
			strconv.Itoa(providerStats.TotalOutputTokens),
			fmt.Sprintf("%.4f", providerStats.TotalCost),
			strconv.Itoa(providerStats.AvgDurationMs),
		})
	}

	h.logger.Info("exported usage to CSV",
		zap.Time("from", from),
		zap.Time("to", to),
	)
}
