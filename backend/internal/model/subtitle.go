package model

import (
	"database/sql"
	"time"

	"github.com/Jacke/downsum/internal/db"
)

// NullString is a wrapper around sql.NullString
type NullString struct {
	sql.NullString
}

// NewNullString creates a new NullString
func NewNullString(s string) NullString {
	return NullString{sql.NullString{String: s, Valid: s != ""}}
}

// Subtitle represents a subtitle record
// @Description Subtitle information
type Subtitle struct {
	ID             int64          `json:"id" db:"id"`
	VideoID        string         `json:"videoId" db:"video_id"`
	Title          string         `json:"title" db:"title"`
	AddedAt        string         `json:"added_at" db:"added_at"`
	Author         string         `json:"author" db:"author"`
	AuthorURL      string         `json:"authorUrl" db:"author_url"`
	URL            string         `json:"url" db:"url"`
	Thumbnail      string         `json:"thumbnail" db:"thumbnail"`
	UserID         int64          `json:"user_id" db:"user_id"`
	CreatedAt      time.Time      `json:"createdAt" db:"created_at"`
	UpdatedAt      time.Time      `json:"updatedAt" db:"updated_at"`
	Summary        string         `json:"summary,omitempty"`
	Files          []SubtitleFile `json:"files" db:"files"`
	Status         sql.NullString `json:"status,omitempty" db:"status"`
	Error          string         `json:"error,omitempty" db:"error"`
	ErrorType      string         `json:"errorType,omitempty" db:"error_type"`
	RagStatus      sql.NullString `json:"ragStatus,omitempty" db:"rag_status"`
	RagProcessedAt sql.NullTime   `json:"ragProcessedAt,omitempty" db:"rag_processed_at"`
	ChunksCount    sql.NullInt64  `json:"chunksCount,omitempty" db:"chunks_count"`
}

// TableName specifies the table name for the Subtitle model
func (Subtitle) TableName() string {
	return "subtitles"
}

// FromDBSubtitle converts a database Subtitle to a model Subtitle
func FromDBSubtitle(dbSubtitle *db.Subtitle) *Subtitle {
	return &Subtitle{
		ID:             dbSubtitle.ID,
		VideoID:        dbSubtitle.VideoID,
		Title:          dbSubtitle.Title,
		AddedAt:        dbSubtitle.AddedAt,
		Author:         dbSubtitle.Author,
		AuthorURL:      dbSubtitle.AuthorUrl,
		URL:            dbSubtitle.Url,
		Thumbnail:      dbSubtitle.Thumbnail,
		UserID:         dbSubtitle.UserID,
		CreatedAt:      dbSubtitle.CreatedAt,
		UpdatedAt:      dbSubtitle.UpdatedAt,
		Error:          dbSubtitle.Error,
		ErrorType:      dbSubtitle.ErrorType,
		Files:          []SubtitleFile{{Format: "subtitle.txt", URL: "subtitle.txt"}, {Format: "subtitle.srt", URL: "subtitle.srt"}, {Format: "metadata.json", URL: "metadata.json"}},
		Status:         dbSubtitle.Status,
		RagStatus:      dbSubtitle.RagStatus,
		RagProcessedAt: dbSubtitle.RagProcessedAt,
		ChunksCount:    dbSubtitle.ChunksCount,
	}
}

// GetStatus returns the status as a string (empty if null)
func (s *Subtitle) GetStatus() string {
	if s.Status.Valid {
		return s.Status.String
	}

	return ""
}

// GetRagStatus returns the RAG status as a string (empty if null)
func (s *Subtitle) GetRagStatus() string {
	if s.RagStatus.Valid {
		return s.RagStatus.String
	}

	return ""
}

// GetChunksCount returns the chunks count (0 if null)
func (s *Subtitle) GetChunksCount() int64 {
	if s.ChunksCount.Valid {
		return s.ChunksCount.Int64
	}

	return 0
}

// SubtitleStatus represents the status of a subtitle
type SubtitleStatus struct {
	State    string `json:"state"`
	Progress int    `json:"progress"`
}

// SubtitleInfo represents metadata for a subtitle
type SubtitleInfo struct {
	ID        int64           `json:"id"`
	VideoID   string          `json:"videoId"`
	Title     string          `json:"title"`
	Files     []string        `json:"files"`
	AddedAt   time.Time       `json:"added_at"`
	Author    string          `json:"author"`
	AuthorURL string          `json:"author_url"`
	URL       string          `json:"url"`
	Thumbnail string          `json:"thumbnail"`
	Status    *SubtitleStatus `json:"status,omitempty"`
	Summary   string          `json:"summary,omitempty"`
	Error     string          `json:"error,omitempty"`
	ErrorType string          `json:"errorType,omitempty"`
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

// SubtitleMetadata represents metadata for a video
type SubtitleMetadata struct {
	VideoID   string          `json:"videoId" db:"video_id"`
	Title     string          `json:"title" db:"title"`
	Author    string          `json:"author" db:"author"`
	AuthorURL string          `json:"authorUrl" db:"author_url"`
	Thumbnail string          `json:"thumbnail" db:"thumbnail"`
	URL       string          `json:"url" db:"url"`
	CreatedAt time.Time       `json:"createdAt" db:"created_at"`
	Files     []SubtitleFile  `json:"files" db:"files"`
	Status    *SubtitleStatus `json:"status,omitempty"`
	Error     string          `json:"error,omitempty" db:"error"`
	ErrorType string          `json:"errorType,omitempty" db:"error_type"`
}

// SubtitleMetadataRaw stores both the parsed metadata and the raw JSON.
// Used for persistence, debugging, and auditing.
// json.RawMessage allows storing the raw bytes as-is.
type SubtitleMetadataRaw struct {
	Metadata *SubtitleMetadata `json:"metadata"`
	RawJSON  []byte            `json:"raw_json"`
}

// Status represents the status of a subtitle
type Status struct {
	State string `json:"state" db:"state"`
}

// SubtitleFile represents a subtitle file
type SubtitleFile struct {
	Format string `json:"format" db:"format"`
	URL    string `json:"url" db:"url"`
}
