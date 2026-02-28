// Package interfaces defines shared service and repository contracts.
package interfaces

import (
	"context"
	"io"

	"github.com/Jacke/downsum/internal/model"
	"github.com/Jacke/downsum/internal/service"
)

// ServiceInterfaces contains all service interfaces
type ServiceInterfaces struct {
	SubtitleService     SubtitleServiceInterface
	SummaryService      SummaryServiceInterface
	UserService         UserServiceInterface
	UserSettingsService UserSettingsServiceInterface
	StorageService      StorageServiceInterface
	MetadataService     MetadataServiceInterface
	StateManager        StateManagerInterface
}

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

// SummaryServiceInterface defines the interface for summary operations
type SummaryServiceInterface interface {
	GenerateSummary(ctx context.Context, subtitleID int64, language string, promptTemplateID int64, content string) (*model.Summary, error)
	GetSummary(ctx context.Context, id string) (*model.Summary, error)
	GetSummaryBySubtitleAndTemplate(ctx context.Context, subtitleID int64, templateID int64) (*model.Summary, error)
	ListSummariesBySubtitle(ctx context.Context, subtitleID int64) ([]*model.Summary, error)
	CreateSummary(ctx context.Context, summary *model.Summary) error
	UpdateSummary(ctx context.Context, summary *model.Summary) error
	DeleteSummary(ctx context.Context, id string) error
	RegenerateSummary(ctx context.Context, summaryID string) (*model.Summary, error)
}

// UserServiceInterface defines the interface for user operations
type UserServiceInterface interface {
	GetOrCreateUser(email, name, picture, googleID string) (*model.User, error)
	GetUserByID(id int64) (*model.User, error)
	GetUserByEmail(email string) (*model.User, error)
	UpdateUser(user *model.User) error
	DeleteUser(id int64) error
}

// UserSettingsServiceInterface defines the interface for user settings operations
type UserSettingsServiceInterface interface {
	GetSettings(ctx context.Context, userID int64) (*model.UserSettings, error)
	UpdateSettings(ctx context.Context, settings *model.UserSettings) error
	DeleteSettings(ctx context.Context, userID int64) error
	CreateSettings(ctx context.Context, settings *model.UserSettings) error
}

// StorageServiceInterface defines the interface for storage operations
type StorageServiceInterface interface {
	SaveFile(path string, data []byte) error
	ReadFile(path string) ([]byte, error)
	DeleteFile(path string) error
	SaveSubtitle(videoID, format string, content []byte) error
	SaveMetadata(videoID string, metadata []byte) error
	DeleteFromS3(videoID string) error
	StoragePath() string
	UploadToS3(videoID string) error
	Delete(ctx context.Context, path string) error
	Put(ctx context.Context, path string, data []byte) error
	Get(ctx context.Context, path string) ([]byte, error)
	GetReader(ctx context.Context, path string) (io.ReadCloser, error)
	Exists(ctx context.Context, path string) (bool, error)
	List(ctx context.Context, prefix string) ([]string, error)
}

// MetadataServiceInterface defines the interface for metadata operations
type MetadataServiceInterface interface {
	FetchAndSaveMetadata(ctx context.Context, videoID string, force bool) (model.SubtitleInfo, error)
}

// StateManagerInterface defines the interface for state management
type StateManagerInterface interface {
	GetState(videoID string) service.SubtitleProgress
	SetState(videoID string, state service.SubtitleState, progress uint8, err error)
	UpdateProgress(videoID string, progress uint8)
	ValidateStateTransition(from, to service.SubtitleState) bool
}
