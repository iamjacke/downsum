package model

// Citation represents a reference from a summary to a source chunk
type Citation struct {
	ChunkID        string  `json:"chunk_id"`
	StartTime      string  `json:"start_time,omitempty"`
	EndTime        string  `json:"end_time,omitempty"`
	TextPreview    string  `json:"text_preview"`
	RelevanceScore float32 `json:"relevance_score"`
}

// CitationList is a list of citations
type CitationList []Citation

// BaseSummaryData represents structured data for base summary (JSON output for UI)
type BaseSummaryData struct {
	Overview        string          `json:"overview"`
	ContentType     string          `json:"content_type"` // tutorial|discussion|interview|lecture|review|podcast
	DurationMinutes int             `json:"duration_minutes,omitempty"`
	Language        string          `json:"language"`
	Topics          []TopicWeight   `json:"topics"`
	KeyPoints       []KeyPoint      `json:"key_points"`
	Decisions       []Decision      `json:"decisions,omitempty"`
	ActionItems     []ActionItem    `json:"action_items,omitempty"`
	NotableQuotes   []Quote         `json:"notable_quotes,omitempty"`
	Sentiment       SentimentInfo   `json:"sentiment"`
	Speakers        []SpeakerInfo   `json:"speakers,omitempty"`
}

// TopicWeight represents a topic with its relevance weight
type TopicWeight struct {
	Name   string  `json:"name"`
	Weight float32 `json:"weight"`
}

// KeyPoint represents a key point from the video
type KeyPoint struct {
	Point     string `json:"point"`
	Timestamp string `json:"timestamp,omitempty"`
	ChunkID   string `json:"chunk_id,omitempty"`
}

// Decision represents a decision made in the video
type Decision struct {
	Decision  string `json:"decision"`
	Context   string `json:"context,omitempty"`
	Timestamp string `json:"timestamp,omitempty"`
}

// ActionItem represents an action item from the video
type ActionItem struct {
	Item     string `json:"item"`
	Assignee string `json:"assignee,omitempty"`
	Deadline string `json:"deadline,omitempty"`
}

// Quote represents a notable quote from the video
type Quote struct {
	Quote     string `json:"quote"`
	Speaker   string `json:"speaker,omitempty"`
	Timestamp string `json:"timestamp,omitempty"`
}

// SentimentInfo represents sentiment analysis results
type SentimentInfo struct {
	Overall    string  `json:"overall"` // positive|negative|neutral|mixed
	Confidence float32 `json:"confidence"`
}

// SpeakerInfo represents speaker information
type SpeakerInfo struct {
	Name                string `json:"name"`
	SpeakingTimePercent int    `json:"speaking_time_percent,omitempty"`
}

// DeepSummaryData represents structured data for deep summary
type DeepSummaryData struct {
	Overview         string       `json:"overview"`
	KeyDecisions     []string     `json:"key_decisions,omitempty"`
	ActionItems      []ActionItem `json:"action_items,omitempty"`
	TechnicalDetails string       `json:"technical_details,omitempty"`
	Topics           []string     `json:"topics,omitempty"`
	Timeline         []TimelineEvent `json:"timeline,omitempty"`
	CustomContent    string       `json:"custom_content,omitempty"` // For custom_query responses
}

// TimelineEvent represents an event in the video timeline
type TimelineEvent struct {
	Time        string `json:"time"`
	Description string `json:"description"`
}

// BaseSummaryRequest represents a request for base summary generation
type BaseSummaryRequest struct {
	SubtitleID   int64  `json:"subtitle_id" binding:"required"`
	Language     string `json:"language"`
	Provider     string `json:"provider,omitempty"`
	Model        string `json:"model,omitempty"`
	ForceRefresh bool   `json:"force_refresh"`
}

// DeepSummaryRequest represents a request for deep summary generation
type DeepSummaryRequest struct {
	SubtitleID         int64    `json:"subtitle_id" binding:"required"`
	BaseSummaryID      string   `json:"base_summary_id,omitempty"`
	FocusAreas         []string `json:"focus_areas,omitempty"`
	CustomQuery        string   `json:"custom_query,omitempty"`
	ToneStyle          string   `json:"tone_style,omitempty"`
	IncludeTimestamps  bool     `json:"include_timestamps"`
	IncludeTopics      bool     `json:"include_topics"`
	IncludeActionItems bool     `json:"include_action_items"`
	IncludeCitations   bool     `json:"include_citations"`
	MaxLength          string   `json:"max_length,omitempty"` // brief|medium|comprehensive
	Language           string   `json:"language,omitempty"`
	Provider           string   `json:"provider,omitempty"`
	Model              string   `json:"model,omitempty"`
	Temperature        float64  `json:"temperature,omitempty"`
	MaxTokens          int      `json:"max_tokens,omitempty"`
	ForceRefresh       bool     `json:"force_refresh"`
}

// BaseSummaryResponse represents the API response for base summary
type BaseSummaryResponse struct {
	ID         string           `json:"id"`
	SubtitleID int64            `json:"subtitle_id"`
	Tier       string           `json:"tier"`
	Status     string           `json:"status"`
	Data       *BaseSummaryData `json:"data,omitempty"`
	Metadata   *SummaryMetadata `json:"metadata,omitempty"`
}

// DeepSummaryResponse represents the API response for deep summary
type DeepSummaryResponse struct {
	ID            string           `json:"id"`
	SubtitleID    int64            `json:"subtitle_id"`
	BaseSummaryID string           `json:"base_summary_id,omitempty"`
	Tier          string           `json:"tier"`
	Status        string           `json:"status"`
	Content       string           `json:"content,omitempty"`
	Sections      *DeepSummaryData `json:"sections,omitempty"`
	Citations     []Citation       `json:"citations,omitempty"`
	Metadata      *SummaryMetadata `json:"metadata,omitempty"`
}

// SummaryMetadata represents metadata about a summary
type SummaryMetadata struct {
	TokenCount       int     `json:"token_count"`
	Cost             float64 `json:"cost"`
	Model            string  `json:"model"`
	Provider         string  `json:"provider"`
	ChunksProcessed  int     `json:"chunks_processed,omitempty"`
	ChunksRetrieved  int     `json:"chunks_retrieved,omitempty"`
	TotalChunks      int     `json:"total_chunks,omitempty"`
	ProcessingTimeMs int     `json:"processing_time_ms"`
	GeneratedAt      string  `json:"generated_at"`
}
