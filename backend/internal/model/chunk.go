package model

import (
	"time"
)

// SubtitleChunk represents a chunk of subtitle text for RAG processing
type SubtitleChunk struct {
	ID           string    `json:"id" db:"id"`
	SubtitleID   int64     `json:"subtitle_id" db:"subtitle_id"`
	ChunkIndex   int       `json:"chunk_index" db:"chunk_index"`
	Content      string    `json:"content" db:"content"`
	TokenCount   int       `json:"token_count" db:"token_count"`
	StartTime    string    `json:"start_time,omitempty" db:"start_time"`
	EndTime      string    `json:"end_time,omitempty" db:"end_time"`
	Speaker      string    `json:"speaker,omitempty" db:"speaker"`
	Language     string    `json:"language,omitempty" db:"language"` // Detected language code (e.g., "en", "ru", "es")
	EmbeddingID  string    `json:"embedding_id,omitempty" db:"embedding_id"`
	ChunkSummary string    `json:"chunk_summary,omitempty" db:"chunk_summary"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
}

// TableName specifies the table name for the SubtitleChunk model
func (SubtitleChunk) TableName() string {
	return "subtitle_chunks"
}

// ChunkResult represents a chunk search result with relevance score
type ChunkResult struct {
	Chunk          *SubtitleChunk `json:"chunk"`
	RelevanceScore float32        `json:"relevance_score"`
}

// ChunkOptions defines options for chunking subtitles
type ChunkOptions struct {
	Strategy           string `json:"strategy"`             // "sliding_window" | "semantic" | "sentence"
	ChunkSize          int    `json:"chunk_size"`           // tokens per chunk (default: 500)
	ChunkOverlap       int    `json:"chunk_overlap"`        // overlap tokens (default: 100)
	PreserveTimestamps bool   `json:"preserve_timestamps"`
	PreserveSpeakers   bool   `json:"preserve_speakers"`
}

// DefaultChunkOptions returns default chunking options
func DefaultChunkOptions() ChunkOptions {
	return ChunkOptions{
		Strategy:           "sliding_window",
		ChunkSize:          500,
		ChunkOverlap:       100,
		PreserveTimestamps: true,
		PreserveSpeakers:   true,
	}
}

// SummaryTier represents a hierarchical summary tier
type SummaryTier struct {
	ID         string    `json:"id" db:"id"`
	SummaryID  string    `json:"summary_id" db:"summary_id"`
	TierLevel  int       `json:"tier_level" db:"tier_level"` // 1=base, 2=detailed, 3=comprehensive
	FocusAreas string    `json:"focus_areas,omitempty" db:"focus_areas"` // JSON array
	Content    string    `json:"content" db:"content"`
	Citations  string    `json:"citations,omitempty" db:"citations"` // JSON array of chunk_ids
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
}

// TableName specifies the table name for the SummaryTier model
func (SummaryTier) TableName() string {
	return "summary_tiers"
}

// SummaryParams stores parameters used for a summary generation (for caching)
type SummaryParams struct {
	ID                 string    `json:"id" db:"id"`
	SummaryID          string    `json:"summary_id" db:"summary_id"`
	ParamsHash         string    `json:"params_hash" db:"params_hash"`
	Language           string    `json:"language" db:"language"`
	Model              string    `json:"model" db:"model"`
	Provider           string    `json:"provider" db:"provider"`
	Temperature        float64   `json:"temperature" db:"temperature"`
	MaxTokens          int       `json:"max_tokens" db:"max_tokens"`
	FocusAreas         string    `json:"focus_areas,omitempty" db:"focus_areas"`
	IncludeTimestamps  bool      `json:"include_timestamps" db:"include_timestamps"`
	IncludeTopics      bool      `json:"include_topics" db:"include_topics"`
	IncludeActionItems bool      `json:"include_action_items" db:"include_action_items"`
	CustomInstructions string    `json:"custom_instructions,omitempty" db:"custom_instructions"`
	ToneStyle          string    `json:"tone_style" db:"tone_style"`
	CreatedAt          time.Time `json:"created_at" db:"created_at"`
}

// TableName specifies the table name for the SummaryParams model
func (SummaryParams) TableName() string {
	return "summary_params"
}

// RAGStatus represents RAG processing status for a subtitle
type RAGStatus string

// RAG status constants define the possible processing states.
const (
	RAGStatusPending    RAGStatus = "pending"
	RAGStatusProcessing RAGStatus = "processing"
	RAGStatusCompleted  RAGStatus = "completed"
	RAGStatusFailed     RAGStatus = "failed"
)

// TierLevel constants
const (
	TierLevelBase          = 1
	TierLevelDetailed      = 2
	TierLevelComprehensive = 3
)

// AvailableFocusAreas lists the available focus areas for deep summaries.
var AvailableFocusAreas = []string{
	"key_decisions",
	"action_items",
	"technical_details",
	"timeline",
	"speakers",
	"questions_answers",
	"controversies",
	"recommendations",
	"statistics",
	"quotes",
}

// AvailableToneStyles lists the available tone styles for summaries.
var AvailableToneStyles = []string{
	"formal",
	"casual",
	"academic",
	"bullet_points",
	"executive",
	"technical",
}
