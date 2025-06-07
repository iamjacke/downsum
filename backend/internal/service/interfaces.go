package service

import (
	"context"

	"github.com/Jacke/downsub/internal/model"
)

// SubtitleServiceInterface defines the interface for subtitle operations
type SubtitleServiceInterface interface {
	GetSubtitles(ctx context.Context) ([]*model.Subtitle, error)
	GetSubtitle(ctx context.Context, videoID string) (*model.Subtitle, error)
	GetSubtitleByID(ctx context.Context, id string) (*model.Subtitle, error)
	CreateSubtitle(ctx context.Context, subtitle *model.Subtitle) error
	UpdateSubtitle(ctx context.Context, subtitle *model.Subtitle) error
	DeleteSubtitle(ctx context.Context, id string) error
	HasSubtitles(ctx context.Context, videoID string) bool
}

// SubtitleContentServiceInterface defines the interface for subtitle content operations
type SubtitleContentServiceInterface interface {
	GetSubtitleContent(videoID, format string) ([]byte, error)
	DeleteSubtitleContent(videoID string) error
}

// StateManagerInterface defines the interface for state management
type StateManagerInterface interface {
	GetState(videoID string) SubtitleProgress
	SetState(videoID string, state SubtitleState, progress uint8, err error)
	UpdateProgress(videoID string, progress uint8)
	ValidateStateTransition(from, to SubtitleState) bool
}

// SummaryServiceInterface defines the interface for summary operations
type SummaryServiceInterface interface {
	GenerateSummary(ctx context.Context, subtitleID int64, language string, promptTemplateID int64, content string) (*model.Summary, error)
	GetSummary(ctx context.Context, id int64) (*model.Summary, error)
	GetSummaryBySubtitleAndTemplate(ctx context.Context, subtitleID int64, templateID int64) (*model.Summary, error)
	ListSummariesBySubtitle(ctx context.Context, subtitleID int64) ([]*model.Summary, error)
	CreateSummary(ctx context.Context, summary *model.Summary) error
	UpdateSummary(ctx context.Context, summary *model.Summary) error
	DeleteSummary(ctx context.Context, id int64) error
	RegenerateSummary(ctx context.Context, summaryID int64) (*model.Summary, error)
}
