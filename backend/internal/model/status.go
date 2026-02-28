package model

import (
	"time"
)

// StatusType represents the type of status
type StatusType string

// StatusType constants define the possible status values.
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

// StatusProvider defines the interface for status providers
type StatusProvider interface {
	GetStatus() *BaseStatus
	GetType() StatusType
	GetProgress() uint8
	GetError() string
	GetUpdatedAt() time.Time
}

// SubtitleProcessingStatus represents the status of subtitle processing
type SubtitleProcessingStatus struct {
	BaseStatus
	VideoID    string `json:"video_id"`
	Language   string `json:"language,omitempty"`
	Format     string `json:"format,omitempty"`
	TokenCount int32  `json:"token_count,omitempty"`
}

// SummaryStatus represents the status of summary generation
type SummaryStatus struct {
	BaseStatus
	SubtitleID       int64  `json:"subtitle_id"`
	Language         string `json:"language"`
	PromptTemplateID int64  `json:"prompt_template_id"`
	RevisionNumber   int32  `json:"revision_number"`
	TokenCount       int32  `json:"token_count,omitempty"`
	ProcessingTime   int32  `json:"processing_time,omitempty"`
}

// NewSubtitleProcessingStatus creates a new SubtitleProcessingStatus
func NewSubtitleProcessingStatus(videoID string) *SubtitleProcessingStatus {
	return &SubtitleProcessingStatus{
		BaseStatus: BaseStatus{
			Type:      StatusTypeUnknown,
			Progress:  0,
			UpdatedAt: time.Now(),
		},
		VideoID: videoID,
	}
}

// NewSummaryStatus creates a new SummaryStatus
func NewSummaryStatus(subtitleID int64, language string, promptTemplateID int64) *SummaryStatus {
	return &SummaryStatus{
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

// GetStatus implements StatusProvider interface for SubtitleProcessingStatus
func (s *SubtitleProcessingStatus) GetStatus() *BaseStatus {
	return &s.BaseStatus
}

// GetType implements StatusProvider interface for SubtitleProcessingStatus
func (s *SubtitleProcessingStatus) GetType() StatusType {
	return s.Type
}

// GetProgress implements StatusProvider interface for SubtitleProcessingStatus
func (s *SubtitleProcessingStatus) GetProgress() uint8 {
	return s.Progress
}

// GetError implements StatusProvider interface for SubtitleProcessingStatus
func (s *SubtitleProcessingStatus) GetError() string {
	return s.Error
}

// GetUpdatedAt implements StatusProvider interface for SubtitleProcessingStatus
func (s *SubtitleProcessingStatus) GetUpdatedAt() time.Time {
	return s.UpdatedAt
}

// GetStatus implements StatusProvider interface for SummaryStatus
func (s *SummaryStatus) GetStatus() *BaseStatus {
	return &s.BaseStatus
}

// GetType implements StatusProvider interface for SummaryStatus
func (s *SummaryStatus) GetType() StatusType {
	return s.Type
}

// GetProgress implements StatusProvider interface for SummaryStatus
func (s *SummaryStatus) GetProgress() uint8 {
	return s.Progress
}

// GetError implements StatusProvider interface for SummaryStatus
func (s *SummaryStatus) GetError() string {
	return s.Error
}

// GetUpdatedAt implements StatusProvider interface for SummaryStatus
func (s *SummaryStatus) GetUpdatedAt() time.Time {
	return s.UpdatedAt
}
