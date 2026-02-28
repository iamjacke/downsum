// Package model defines the domain models used throughout the application.
package model

import "time"

// APIUsageLog represents a log entry for AI API usage
type APIUsageLog struct {
	ID              int64     `json:"id"`
	UserID          *int64    `json:"user_id,omitempty"`
	SummaryID       *string   `json:"summary_id,omitempty"`
	Provider        string    `json:"provider"`
	Model           string    `json:"model"`
	Operation       string    `json:"operation"`
	InputTokens     int       `json:"input_tokens"`
	OutputTokens    int       `json:"output_tokens"`
	TotalTokens     int       `json:"total_tokens"`
	Cost            float64   `json:"cost"`
	DurationMs      int       `json:"duration_ms"`
	RequestPayload  string    `json:"request_payload,omitempty"`
	ResponsePayload string    `json:"response_payload,omitempty"`
	Status          string    `json:"status"`
	ErrorMessage    string    `json:"error_message,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
}

// UsageStats represents aggregated usage statistics
type UsageStats struct {
	TotalCalls        int                        `json:"total_calls"`
	SuccessCalls      int                        `json:"success_calls"`
	ErrorCalls        int                        `json:"error_calls"`
	TotalInputTokens  int                        `json:"total_input_tokens"`
	TotalOutputTokens int                        `json:"total_output_tokens"`
	TotalCost         float64                    `json:"total_cost"`
	AverageDuration   int                        `json:"average_duration_ms"`
	ByProvider        map[string]*ProviderStats  `json:"by_provider"`
	ByModel           map[string]*ModelStats     `json:"by_model"`
	ByOperation       map[string]*OperationStats `json:"by_operation"`
}

// ProviderStats represents statistics for a specific provider
type ProviderStats struct {
	Provider          string  `json:"provider"`
	TotalCalls        int     `json:"total_calls"`
	SuccessCalls      int     `json:"success_calls"`
	ErrorCalls        int     `json:"error_calls"`
	TotalInputTokens  int     `json:"total_input_tokens"`
	TotalOutputTokens int     `json:"total_output_tokens"`
	TotalTokens       int     `json:"total_tokens"`
	TotalCost         float64 `json:"total_cost"`
	AvgDurationMs     int     `json:"avg_duration_ms"`
}

// ModelStats represents statistics for a specific model.
type ModelStats struct { //nolint:revive // ModelStats name is intentional for clarity
	Model             string  `json:"model"`
	Provider          string  `json:"provider"`
	TotalCalls        int     `json:"total_calls"`
	SuccessCalls      int     `json:"success_calls"`
	TotalInputTokens  int     `json:"total_input_tokens"`
	TotalOutputTokens int     `json:"total_output_tokens"`
	TotalCost         float64 `json:"total_cost"`
	AvgDurationMs     int     `json:"avg_duration_ms"`
}

// OperationStats represents statistics for a specific operation type
type OperationStats struct {
	Operation         string  `json:"operation"`
	TotalCalls        int     `json:"total_calls"`
	SuccessCalls      int     `json:"success_calls"`
	TotalInputTokens  int     `json:"total_input_tokens"`
	TotalOutputTokens int     `json:"total_output_tokens"`
	TotalCost         float64 `json:"total_cost"`
	AvgDurationMs     int     `json:"avg_duration_ms"`
}
