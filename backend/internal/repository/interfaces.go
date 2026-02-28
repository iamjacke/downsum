package repository

import (
	"context"
	"time"

	"github.com/Jacke/downsum/internal/model"
)

// SubtitleRepository defines the interface for subtitle data access
type SubtitleRepository interface {
	GetSubtitle(ctx context.Context, videoID string) (*model.Subtitle, error)
	GetSubtitles(ctx context.Context) ([]*model.Subtitle, error)
	DeleteSubtitle(ctx context.Context, videoID string) error
	SaveSubtitleMetadata(ctx context.Context, metadata *model.SubtitleMetadata) error
	GetByID(ctx context.Context, id int64) (*model.Subtitle, error)
	GetByVideoID(ctx context.Context, videoID string) (*model.Subtitle, error)
	Create(ctx context.Context, subtitle *model.Subtitle) error
	Update(ctx context.Context, subtitle *model.Subtitle) error
	Delete(ctx context.Context, id int64) error
	Get(ctx context.Context, id int64) (*model.Subtitle, error)
	List(ctx context.Context) ([]*model.Subtitle, error)
	SearchSubtitles(ctx context.Context, query string, offset, limit int) ([]*model.Subtitle, int, error)
	ListSubtitlesPaginated(ctx context.Context, offset, limit int) ([]*model.Subtitle, int, error)
	GetUserStats(ctx context.Context, userID int64) (*model.UserStats, error)
	// RAG-related methods
	UpdateRAGStatus(ctx context.Context, id int64, status string) error
	UpdateChunksCount(ctx context.Context, id int64, count int64) error

	// Stale task detection methods
	FindStaleSubtitles(ctx context.Context, staleThreshold time.Duration) ([]*model.Subtitle, error)
	MarkSubtitleFailed(ctx context.Context, id int64, errorMsg, errorType string) error
	ResetSubtitleToPending(ctx context.Context, id int64) error

	// Failed video processing methods
	GetFailedSubtitles(ctx context.Context) ([]*model.Subtitle, error)
	UpdateSubtitleErrorClassification(ctx context.Context, id int64, errorType string, isTerminal bool) error
	GetSubtitleByID(ctx context.Context, id int64) (*model.Subtitle, error)
}

// SummaryRepository defines the interface for summary data access operations.
type SummaryRepository interface {
	Create(ctx context.Context, summary *model.Summary) error
	Get(ctx context.Context, id string) (*model.Summary, error)
	GetBySubtitleAndTemplate(ctx context.Context, subtitleID int64, templateID int64) (*model.Summary, error)
	GetLatestBySubtitleTemplateLanguage(ctx context.Context, subtitleID int64, templateID int64, language string) (*model.Summary, error)
	ListBySubtitle(ctx context.Context, subtitleID int64) ([]*model.Summary, error)
	Update(ctx context.Context, summary *model.Summary) error
	Delete(ctx context.Context, id string) error
	GetLatestRevision(ctx context.Context, subtitleID int64, templateID int64) (int32, error)
	MarkStaleSummariesFailed(ctx context.Context, subtitleID int64, templateID int64, excludeID string, reason string) error
}

// PromptTemplateRepository defines the interface for prompt template data access operations.
type PromptTemplateRepository interface {
	Create(ctx context.Context, template *model.PromptTemplate) error
	Get(ctx context.Context, id int64) (*model.PromptTemplate, error)
	List(ctx context.Context) ([]*model.PromptTemplate, error)
	ListForUser(ctx context.Context, userID int64) ([]*model.PromptTemplate, error)
	Update(ctx context.Context, template *model.PromptTemplate) error
	Delete(ctx context.Context, id int64) error
}
