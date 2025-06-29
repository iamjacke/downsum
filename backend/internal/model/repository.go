package model

import "context"

// SubtitleRepository defines the interface for subtitle operations
type SubtitleRepository interface {
	Create(ctx context.Context, subtitle *Subtitle) error
	Get(ctx context.Context, id int64) (*Subtitle, error)
	GetByID(ctx context.Context, id int64) (*Subtitle, error)
	GetByVideoID(ctx context.Context, videoID string) (*Subtitle, error)
	GetAll(ctx context.Context) ([]*Subtitle, error)
	List(ctx context.Context) ([]*Subtitle, error)
	Update(ctx context.Context, subtitle *Subtitle) error
	Delete(ctx context.Context, id int64) error
}
