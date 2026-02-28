// Package source provides content source abstractions for different input types.
// Each source can fetch raw content from its respective platform/format.
package source

import (
	"context"
	"fmt"
	"time"
)

// SourceType represents the type of content source.
type SourceType string //nolint:revive

// Supported source types.
const (
	// SourceTypeYouTube is the YouTube video source.
	SourceTypeYouTube SourceType = "youtube"
	// SourceTypePDF is the PDF file source.
	SourceTypePDF SourceType = "pdf"
	// SourceTypeDOCX is the DOCX file source.
	SourceTypeDOCX SourceType = "docx"
	// SourceTypeTXT is the plain text file source.
	SourceTypeTXT SourceType = "txt"
	// SourceTypeURL is the web URL source.
	SourceTypeURL SourceType = "url"
	// SourceTypeAudio is the audio file source.
	SourceTypeAudio SourceType = "audio"
)

// ContentType represents the type of extracted content.
type ContentType string

// Supported content types.
const (
	// ContentTypeText is plain text content.
	ContentTypeText ContentType = "text"
	// ContentTypeMarkdown is markdown-formatted content.
	ContentTypeMarkdown ContentType = "markdown"
	// ContentTypeSubtitle is subtitle/caption content.
	ContentTypeSubtitle ContentType = "subtitle"
	// ContentTypeAudio is audio content.
	ContentTypeAudio ContentType = "audio"
)

// RawContent represents the raw content fetched from a source.
type RawContent struct {
	// Unique identifier for this content
	ID string `json:"id"`

	// Source type
	SourceType SourceType `json:"source_type"`

	// Original input (URL, file path, etc.)
	OriginalInput string `json:"original_input"`

	// Title/name of the content
	Title string `json:"title"`

	// Raw content bytes
	Data []byte `json:"data,omitempty"`

	// Content type of the raw data
	ContentType ContentType `json:"content_type"`

	// MIME type of the raw data
	MimeType string `json:"mime_type"`

	// Metadata specific to the source
	Metadata map[string]interface{} `json:"metadata,omitempty"`

	// Timestamps
	FetchedAt time.Time `json:"fetched_at"`

	// Duration for video/audio content
	Duration time.Duration `json:"duration,omitempty"`

	// Language if detected
	Language string `json:"language,omitempty"`

	// File paths if content is stored on disk
	FilePaths []string `json:"file_paths,omitempty"`
}

// ExtractedContent represents processed/extracted text content.
type ExtractedContent struct {
	// Reference to original raw content
	SourceID string `json:"source_id"`

	// Extracted text content
	Text string `json:"text"`

	// Structured sections (if applicable)
	Sections []Section `json:"sections,omitempty"`

	// Chunks ready for embedding
	Chunks []Chunk `json:"chunks,omitempty"`

	// Word count
	WordCount int `json:"word_count"`

	// Character count
	CharCount int `json:"char_count"`

	// Detected language
	Language string `json:"language"`

	// Extraction metadata
	ExtractedAt time.Time `json:"extracted_at"`
}

// Section represents a logical section of content.
type Section struct {
	Title   string `json:"title,omitempty"`
	Content string `json:"content"`
	Level   int    `json:"level"` // Heading level (1-6)
	Start   int    `json:"start"` // Character offset
	End     int    `json:"end"`
}

// Chunk represents a text chunk ready for embedding.
type Chunk struct {
	ID        string `json:"id"`
	Content   string `json:"content"`
	Index     int    `json:"index"`
	StartChar int    `json:"start_char"`
	EndChar   int    `json:"end_char"`

	// For subtitle/video content
	StartTime string `json:"start_time,omitempty"`
	EndTime   string `json:"end_time,omitempty"`

	// For document content
	PageNumber int `json:"page_number,omitempty"`

	// Speaker for transcripts
	Speaker string `json:"speaker,omitempty"`
}

// FetchOptions contains options for fetching content.
type FetchOptions struct {
	// Language preference (for subtitles, translations)
	Language string

	// Quality preference (for video/audio)
	Quality string

	// Timeout for the fetch operation
	Timeout time.Duration

	// Skip cache and force re-fetch
	ForceRefresh bool

	// Additional source-specific options
	Extra map[string]interface{}
}

// Source is the interface for content sources.
type Source interface {
	// Type returns the source type.
	Type() SourceType

	// Fetch fetches raw content from the source.
	Fetch(ctx context.Context, input string, opts FetchOptions) (*RawContent, error)

	// IsAvailable checks if the source is available/accessible.
	// Used for retry logic - if source is unavailable, mark as non-retryable.
	IsAvailable(ctx context.Context, input string) (bool, error)

	// Validate validates the input for this source.
	Validate(input string) error

	// Extract extracts text content from raw content.
	Extract(ctx context.Context, raw *RawContent) (*ExtractedContent, error)
}

// SourceError represents an error from a content source.
type SourceError struct { //nolint:revive
	Source    SourceType
	Input     string
	Err       error
	Retryable bool
	Code      string
}

func (e *SourceError) Error() string {
	return fmt.Sprintf("[%s] %s: %v", e.Source, e.Code, e.Err)
}

func (e *SourceError) Unwrap() error {
	return e.Err
}

// IsRetryable returns whether the error is retryable.
func (e *SourceError) IsRetryable() bool {
	return e.Retryable
}

// Common error codes
const (
	ErrCodeNotFound     = "NOT_FOUND"
	ErrCodeUnavailable  = "UNAVAILABLE"
	ErrCodeInvalidInput = "INVALID_INPUT"
	ErrCodeRateLimited  = "RATE_LIMITED"
	ErrCodePermission   = "PERMISSION_DENIED"
	ErrCodeExtraction   = "EXTRACTION_FAILED"
	ErrCodeTimeout      = "TIMEOUT"
	ErrCodeUnsupported  = "UNSUPPORTED"
	ErrCodeCorrupted    = "CORRUPTED"
	ErrCodeTooLarge     = "TOO_LARGE"
)

// NewSourceError creates a new SourceError.
func NewSourceError(source SourceType, input, code string, err error, retryable bool) *SourceError {
	return &SourceError{
		Source:    source,
		Input:     input,
		Code:      code,
		Err:       err,
		Retryable: retryable,
	}
}

// NonRetryableError creates a non-retryable source error.
func NonRetryableError(source SourceType, input, code string, err error) *SourceError {
	return NewSourceError(source, input, code, err, false)
}

// RetryableError creates a retryable source error.
func RetryableError(source SourceType, input, code string, err error) *SourceError {
	return NewSourceError(source, input, code, err, true)
}
