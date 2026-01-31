package service

import (
	"context"

	"github.com/Jacke/downsum/internal/config"
	"github.com/Jacke/downsum/internal/model"
	"github.com/jmoiron/sqlx"
)

// PyOutput is an alias to model.PyOutput for backward compatibility
type PyOutput = model.PyOutput

// SubtitleServiceInterface defines the interface for subtitle operations
type SubtitleServiceInterface interface {
	GetSubtitles(ctx context.Context) ([]*model.Subtitle, error)
	GetSubtitle(ctx context.Context, videoID string) (*model.Subtitle, error)
	GetSubtitleByID(ctx context.Context, id string) (*model.Subtitle, error)
	CreateSubtitle(ctx context.Context, subtitle *model.Subtitle) error
	UpdateSubtitle(ctx context.Context, subtitle *model.Subtitle) error
	DeleteSubtitle(ctx context.Context, videoID string) error
	HasSubtitles(ctx context.Context, videoID string) bool
	GetSubtitleWithSummaries(ctx context.Context, id int64) (*model.Subtitle, []*model.Summary, error)
	RetrySubtitle(ctx context.Context, videoID string) (*model.Subtitle, error)
	GetDB() *sqlx.DB
	GetConfig() *config.Config
}

// SubtitleContentServiceInterface defines the interface for subtitle content operations
type SubtitleContentServiceInterface interface {
	GetSubtitleContent(ctx context.Context, videoID string, format string) ([]byte, error)
	GetSubtitleMetadata(ctx context.Context, videoID string) (map[string]interface{}, error)
	DeleteSubtitleContent(ctx context.Context, videoID string) error
	DownloadAndSaveSubtitle(ctx context.Context, videoID string, format string) ([]byte, error)
	GetSubtitlePyOutput(ctx context.Context, videoID string) (*PyOutput, error)
	GetSubtitleGoOutput(ctx context.Context, videoID string) (*PyOutput, error)
	GetSubtitlePyOutputWithRetry(ctx context.Context, videoID string, maxRetries int) (*PyOutput, error)
	GetSubtitleGoOutputWithRetry(ctx context.Context, videoID string, maxRetries int) (*PyOutput, error)
	DownloadAndSaveSubtitleWithPyOut(ctx context.Context, videoID string, format string, pyOut *PyOutput) ([]byte, error)
	ValidateSubtitleFiles(ctx context.Context, videoID string) error
}

// StateManagerInterface defines the interface for state management
type StateManagerInterface interface {
	SetState(videoID string, state SubtitleState, progress uint8, err error)
	GetState(videoID string) SubtitleProgress
	UpdateProgress(videoID string, progress uint8)
	ValidateStateTransition(from, to SubtitleState) bool
}

// SummaryServiceInterface defines the interface for summary operations
type SummaryServiceInterface interface {
	GetSummary(ctx context.Context, id string) (*model.Summary, error)
	CreateSummary(ctx context.Context, summary *model.Summary) error
	UpdateSummary(ctx context.Context, summary *model.Summary) error
	DeleteSummary(ctx context.Context, id string) error
	RegenerateSummary(ctx context.Context, summaryID string) (*model.Summary, error)
	RetrySummary(ctx context.Context, summaryID string) (*model.Summary, error)
	GenerateSummaryByVideoID(ctx context.Context, videoID string) (*model.Summary, error)
	ListSummariesBySubtitle(ctx context.Context, subtitleID int64) ([]*model.Summary, error)
}

// ProviderFactoryInterface defines the interface for AI provider factories
type ProviderFactoryInterface interface {
	GetProvider(providerName string) (AIProvider, error)
	GetDefaultProvider() (AIProvider, error)
	GetProviderForModel(modelName string) (AIProvider, error)
	ListAvailableModels() []ModelInfo
}

// ChatServiceInterface defines the interface for chat operations
type ChatServiceInterface interface {
	Chat(ctx context.Context, req *model.ChatRequest) (*model.ChatResponse, error)
}
