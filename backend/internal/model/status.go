package model

import (
	"time"
)

// StatusType represents the type of status
type StatusType string

const (
	StatusTypeUnknown    StatusType = "unknown"
	StatusTypeProcessing StatusType = "processing"
	StatusTypeCompleted  StatusType = "completed"
	StatusTypeError      StatusType = "error"
)

// BaseStatus represents the base status structure
type BaseStatus struct {
	Type      StatusType `json:"type"`
	Progress  uint8      `json:"progress"` // 0-100
	Error     string     `json:"error,omitempty"`
	UpdatedAt time.Time  `json:"updated_at"`
}

// SubtitleProgress represents the progress of a subtitle processing task
type SubtitleProgress struct {
	BaseStatus
	VideoID    string `json:"video_id"`
	Language   string `json:"language,omitempty"`
	Format     string `json:"format,omitempty"`
	TokenCount int32  `json:"token_count,omitempty"`
}

// SummaryProgress represents the progress of a summary generation task
type SummaryProgress struct {
	BaseStatus
	SubtitleID       int64  `json:"subtitle_id"`
	Language         string `json:"language"`
	PromptTemplateID int64  `json:"prompt_template_id"`
	RevisionNumber   int32  `json:"revision_number"`
	TokenCount       int32  `json:"token_count,omitempty"`
	ProcessingTime   int32  `json:"processing_time,omitempty"`
}

// NewSubtitleProgress creates a new SubtitleProgress
func NewSubtitleProgress(videoID string) *SubtitleProgress {
	return &SubtitleProgress{
		BaseStatus: BaseStatus{
			Type:      StatusTypeUnknown,
			Progress:  0,
			UpdatedAt: time.Now(),
		},
		VideoID: videoID,
	}
}

// NewSummaryProgress creates a new SummaryProgress
func NewSummaryProgress(subtitleID int64, language string, promptTemplateID int64) *SummaryProgress {
	return &SummaryProgress{
		BaseStatus: BaseStatus{
			Type:      StatusTypeUnknown,
			Progress:  0,
			UpdatedAt: time.Now(),
		},
		SubtitleID:       subtitleID,
		Language:         language,
		PromptTemplateID: promptTemplateID,
		RevisionNumber:   1,
	}
}
