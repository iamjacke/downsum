package models

import (
	"database/sql"
	"time"
)

// Subtitle represents the main subtitle model in the database
type Subtitle struct {
	ID        int64          `db:"id" json:"id"`
	VideoID   string         `db:"video_id" json:"videoId"`
	Title     sql.NullString `db:"title" json:"title,omitempty"`
	AddedAt   time.Time      `db:"added_at" json:"addedAt"`
	Author    string         `db:"author" json:"author,omitempty"`
	AuthorURL string         `db:"author_url" json:"authorUrl,omitempty"`
	URL       string         `db:"url" json:"url,omitempty"`
	Thumbnail string         `db:"thumbnail" json:"thumbnail,omitempty"`
	UserID    int64          `db:"user_id" json:"userId"`
}

// SubtitleInfo represents subtitle information for the API
type SubtitleInfo struct {
	VideoID   string          `json:"videoId"`
	Title     string          `json:"title,omitempty"`
	Files     []string        `json:"files"`
	AddedAt   time.Time       `json:"createdAt,omitempty"`
	Author    string          `json:"author,omitempty"`
	AuthorURL string          `json:"authorUrl,omitempty"`
	URL       string          `json:"url,omitempty"`
	Thumbnail string          `json:"thumbnail,omitempty"`
	Summary   *string         `json:"summary,omitempty"`
	Status    *SubtitleStatus `json:"status,omitempty"`
	UserID    int64           `json:"userId"`
}

// SubtitleStatus represents the subtitle processing status
type SubtitleStatus struct {
	State    string `json:"state,omitempty"`    // downloading | summarizing | completed | error
	Progress uint8  `json:"progress,omitempty"` // 0-100
}

// PyOutput represents the response from the Python script
type PyOutput struct {
	Title  string `json:"title"`
	Status string `json:"status"`
	Token  string `json:"token"`
}

// NoEmbedResponse represents the response from the oEmbed API
type NoEmbedResponse struct {
	Title        string `json:"title"`
	AuthorName   string `json:"author_name"`
	AuthorURL    string `json:"author_url"`
	ProviderName string `json:"provider_name"`
	ThumbnailURL string `json:"thumbnail_url"`
	Error        string `json:"error"`
}

// SummaryResponse represents the summarization response
type SummaryResponse struct {
	VideoID string  `json:"videoId"`
	Summary *string `json:"summary,omitempty"`
}

// SubtitleResponse represents the subtitle content response
type SubtitleResponse struct {
	VideoID string `json:"videoId"`
	Format  string `json:"format"`
	Content string `json:"content"`
}

// ToSubtitleInfo converts a Subtitle to SubtitleInfo
func (s *Subtitle) ToSubtitleInfo() *SubtitleInfo {
	info := &SubtitleInfo{
		VideoID:   s.VideoID,
		AddedAt:   s.AddedAt,
		Author:    s.Author,
		AuthorURL: s.AuthorURL,
		URL:       s.URL,
		Thumbnail: s.Thumbnail,
		UserID:    s.UserID,
	}

	if s.Title.Valid {
		info.Title = s.Title.String
	}

	return info
}
