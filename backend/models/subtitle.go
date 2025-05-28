package models

import "database/sql"

type Subtitle struct {
	Id        int64          `db:"id"`
	VideoID   string         `db:"video_id"`
	Title     sql.NullString `db:"title"`
	AddedAt   string         `db:"added_at"`
	Author    string         `db:"author"`
	AuthorURL string         `db:"author_url"`
	URL       string         `db:"url"`
	Thumbnail string         `db:"thumbnail"`
}

type SubtitleInfo struct {
	VideoID   string          `json:"videoId"`
	Title     string          `json:"title,omitempty"`
	Files     []string        `json:"files"`
	AddedAt   string          `json:"createdAt,omitempty"`
	Author    string          `json:"author,omitempty"`
	AuthorURL string          `json:"authorUrl,omitempty"`
	URL       string          `json:"url,omitempty"`
	Thumbnail string          `json:"thumbnail,omitempty"`
	Summary   *string         `json:"summary,omitempty"`
	Status    *SubtitleStatus `json:"status,omitempty"`
}
type SubtitleStatus struct {
	State    string `json:"state,omitempty"`    // Статус: downloading | summarizing | completed | error
	Progress uint8  `json:"progress,omitempty"` // Прогресс: 0–100
}

type PyOutput struct {
	Title  string `json:"title"`
	Status string `json:"status"`
	Token  string `json:"token"`
}

type NoEmbedResponse struct {
	Title        string `json:"title"`
	AuthorName   string `json:"author_name"`
	AuthorURL    string `json:"author_url"`
	ProviderName string `json:"provider_name"`
	ThumbnailURL string `json:"thumbnail_url"`
	Error        string `json:"error"`
}

type SummaryResponse struct {
	VideoID string  `json:"videoId"`
	Summary *string `json:"summary,omitempty"`
}

type SubtitleResponse struct {
	VideoID string `json:"videoId"`
	Format  string `json:"format"`
	Content string `json:"content"`
}
