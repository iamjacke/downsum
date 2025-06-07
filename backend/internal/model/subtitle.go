package model

import (
	"database/sql"
	"time"
)

// NullString is a wrapper around sql.NullString
type NullString struct {
	sql.NullString
}

// NewNullString creates a new NullString
func NewNullString(s string) NullString {
	return NullString{sql.NullString{String: s, Valid: s != ""}}
}

// Subtitle represents a subtitle file
type Subtitle struct {
	ID        int64     `json:"id"`
	VideoID   string    `json:"video_id"`
	Title     string    `json:"title,omitempty"`
	AddedAt   string    `json:"added_at,omitempty"`
	Author    string    `json:"author,omitempty"`
	AuthorURL string    `json:"author_url,omitempty"`
	URL       string    `json:"url,omitempty"`
	Thumbnail string    `json:"thumbnail,omitempty"`
	UserID    int64     `json:"user_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName specifies the table name for the Subtitle model
func (Subtitle) TableName() string {
	return "subtitles"
}

// SubtitleInfo represents metadata for a subtitle
type SubtitleInfo struct {
	VideoID   string    `json:"video_id"`
	Title     string    `json:"title"`
	Author    string    `json:"author,omitempty"`
	AuthorURL string    `json:"author_url,omitempty"`
	Thumbnail string    `json:"thumbnail,omitempty"`
	URL       string    `json:"url,omitempty"`
	AddedAt   time.Time `json:"added_at"`
	Files     []string  `json:"files,omitempty"`
}

// NoEmbedResponse represents the response from noembed.com
type NoEmbedResponse struct {
	Title        string `json:"title"`
	AuthorName   string `json:"author_name"`
	AuthorURL    string `json:"author_url"`
	ThumbnailURL string `json:"thumbnail_url"`
	Error        string `json:"error"`
}

// PyOutput represents the output from the Python script
type PyOutput struct {
	Title  string `json:"title"`
	Token  string `json:"token"`
	Status string `json:"status"`
}
