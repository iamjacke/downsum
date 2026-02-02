package model

import (
	"time"

	"github.com/Jacke/downsum/internal/db"
	apperrors "github.com/Jacke/downsum/internal/errors"
)

// Summary represents a generated summary for subtitles
type Summary struct {
	ID               string    `json:"id"`
	SubtitleID       int64     `json:"subtitle_id"`
	Language         string    `json:"language"`
	PromptTemplateID int64     `json:"prompt_template_id"`
	RevisionNumber   int32     `json:"revision_number"`
	StoragePath      string    `json:"storage_path"`
	TokenCount       int32     `json:"token_count"`
	Cost             float64   `json:"cost"`
	Model            string    `json:"model"`
	Provider         string    `json:"provider"`
	ProcessingTime   int32     `json:"processing_time_ms"`
	Status           string    `json:"status"`
	Error            string    `json:"error,omitempty"`
	ErrorType        string    `json:"error_type,omitempty"`
	IsTerminal       bool      `json:"is_terminal,omitempty"`
	IsRetryable      bool      `json:"is_retryable,omitempty"`
	RetryCount       int32     `json:"retry_count,omitempty"`
	Content          string    `json:"content,omitempty"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// TableName specifies the table name for the Summary model
func (Summary) TableName() string {
	return "summaries"
}

// FromDBSummary converts a database Summary to a model Summary
func FromDBSummary(dbSummary *db.Summary) *Summary {
	summary := &Summary{
		ID:               dbSummary.ID,
		SubtitleID:       dbSummary.SubtitleID,
		Language:         dbSummary.Language,
		PromptTemplateID: dbSummary.PromptTemplateID,
		RevisionNumber:   int32(dbSummary.RevisionNumber),
		StoragePath:      dbSummary.StoragePath,
		TokenCount:       int32(dbSummary.TokenCount),
		ProcessingTime:   int32(dbSummary.ProcessingTime),
		Status:           dbSummary.Status,
	}

	// Handle optional fields from database
	summary.Cost = dbSummary.Cost

	if dbSummary.Model.Valid {
		summary.Model = dbSummary.Model.String
	}

	if dbSummary.Provider.Valid {
		summary.Provider = dbSummary.Provider.String
	}

	if dbSummary.Error.Valid && dbSummary.Error.String != "" {
		summary.Error = dbSummary.Error.String
		// Classify the error
		classification := apperrors.ClassifyErrorString(dbSummary.Error.String)
		summary.ErrorType = classification.TechnicalReason
		summary.IsTerminal = classification.IsTerminal
		summary.IsRetryable = classification.IsRetryable
	}

	if dbSummary.CreatedAt.Valid {
		summary.CreatedAt = dbSummary.CreatedAt.Time
	}

	if dbSummary.UpdatedAt.Valid {
		summary.UpdatedAt = dbSummary.UpdatedAt.Time
	}

	return summary
}
