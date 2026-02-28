package worker

import (
	"fmt"
)

// TaskType represents the type of task
type TaskType string

const (
	// TaskTypeFetch is the task type for fetching subtitles.
	TaskTypeFetch       TaskType = "fetch_subtitle"
	// TaskTypeSummary is the task type for generating summaries.
	TaskTypeSummary     TaskType = "summary"
	// TaskTypeDelete is the task type for deleting subtitles.
	TaskTypeDelete      TaskType = "delete"
	// TaskTypeRAGProcess is the task type for RAG processing.
	TaskTypeRAGProcess  TaskType = "rag_process"
	// TaskTypeBaseSummary is the task type for base summary generation.
	TaskTypeBaseSummary TaskType = "base_summary"
	// TaskTypeDeepSummary is the task type for deep summary generation.
	TaskTypeDeepSummary TaskType = "deep_summary"
)

// VideoTaskPayload is a typed payload for video-related tasks.
type VideoTaskPayload struct {
	VideoID string
}

// FetchTaskPayload carries options for fetching subtitles.
type FetchTaskPayload struct {
	VideoID     string
	TemplateID  *int64
	Language    *string
	SkipSummary bool
}

// SummaryTaskPayload carries summary generation parameters.
type SummaryTaskPayload struct {
	SummaryID  string
	SubtitleID int64
	TemplateID int64
	Language   string
	Provider   string
	Model      string
}

// RAGProcessPayload carries RAG processing parameters.
type RAGProcessPayload struct {
	SubtitleID int64
	VideoID    string
}

// BaseSummaryPayload carries base summary generation parameters.
type BaseSummaryPayload struct {
	SubtitleID int64
	Language   string
	Provider   string
	Model      string
}

// DeepSummaryPayload carries deep summary generation parameters.
type DeepSummaryPayload struct {
	SubtitleID   int64
	Query        string
	Focus        string
	Depth        string
	Style        string
	Language     string
	TopK         int
	Provider     string
	Model        string
	CallbackURL  string // Optional URL to notify when complete
	RequestID    string // Unique ID to track the request
}

// PayloadAs extracts a typed payload from a task.
func PayloadAs[T any](task *Task) (T, bool) {
	var zero T
	if task == nil {
		return zero, false
	}

	payload, ok := task.Data.(T)
	if !ok {
		return zero, false
	}

	return payload, true
}

// Clone returns a shallow copy of the task.
func (t *Task) Clone() *Task {
	if t == nil {
		return nil
	}

	cloned := *t

	return &cloned
}

// NewFetchTask creates a new fetch task.
func NewFetchTask(videoID string) *Task {
	return &Task{
		ID:         fmt.Sprintf("fetch_%s", videoID),
		Type:       string(TaskTypeFetch),
		Data:       FetchTaskPayload{VideoID: videoID},
		Priority:   PriorityNormal,
		MaxRetries: 3,
	}
}

// NewFetchTaskWithOptions creates a new fetch task with optional summary generation parameters.
// Parameters:
//   - videoID: The YouTube video ID
//   - templateID: Optional template ID for auto-generated summary (nil = use user's preferred template)
//   - language: Optional language for summary (nil = use user's language setting)
//   - skipSummary: If true, skip automatic summary generation regardless of user settings
func NewFetchTaskWithOptions(videoID string, templateID *int64, language *string, skipSummary bool) *Task {
	return &Task{
		ID:   fmt.Sprintf("fetch_%s", videoID),
		Type: string(TaskTypeFetch),
		Data: FetchTaskPayload{
			VideoID:     videoID,
			TemplateID:  templateID,
			Language:    language,
			SkipSummary: skipSummary,
		},
		Priority:   PriorityNormal,
		MaxRetries: 3,
	}
}

// NewSummaryTask creates a new summary task with provider abstraction support.
// Parameters:
//   - summaryID: The ID of the summary record
//   - subtitleID: The ID of the subtitle to summarize
//   - templateID: The ID of the prompt template to use
//   - language: The language for the summary
func NewSummaryTask(summaryID string, subtitleID, templateID int64, language string) *Task {
	return &Task{
		ID:   fmt.Sprintf("summary_%s_%d", summaryID, subtitleID),
		Type: string(TaskTypeSummary),
		Data: SummaryTaskPayload{
			SummaryID:  summaryID,
			SubtitleID: subtitleID,
			TemplateID: templateID,
			Language:   language,
		},
		Priority:   PriorityNormal,
		MaxRetries: 3,
	}
}

// NewSummaryTaskWithProvider creates a summary task with specific provider and model.
func NewSummaryTaskWithProvider(summaryID string, subtitleID, templateID int64, language, provider, model string) *Task {
	task := NewSummaryTask(summaryID, subtitleID, templateID, language)
	if payload, ok := task.Data.(SummaryTaskPayload); ok {
		payload.Provider = provider
		payload.Model = model
		task.Data = payload
	}

	return task
}

// NewDeleteTask creates a new delete task.
func NewDeleteTask(videoID string) *Task {
	return &Task{
		ID:         fmt.Sprintf("delete_%s", videoID),
		Type:       string(TaskTypeDelete),
		Data:       VideoTaskPayload{VideoID: videoID},
		Priority:   PriorityNormal,
		MaxRetries: 3,
	}
}

// NewSummarizeTask creates a new summarize task (legacy).
func NewSummarizeTask(videoID string) *Task {
	return &Task{
		ID:         fmt.Sprintf("summarize_%s", videoID),
		Type:       string(TaskTypeSummary),
		Data:       VideoTaskPayload{VideoID: videoID},
		Priority:   PriorityNormal,
		MaxRetries: 3,
	}
}

// NewRAGProcessTask creates a new RAG processing task.
// This task chunks the subtitle, generates embeddings, and stores them in vector DB.
func NewRAGProcessTask(subtitleID int64, videoID string) *Task {
	return &Task{
		ID:   fmt.Sprintf("rag_%d_%s", subtitleID, videoID),
		Type: string(TaskTypeRAGProcess),
		Data: RAGProcessPayload{
			SubtitleID: subtitleID,
			VideoID:    videoID,
		},
		Priority:   PriorityNormal,
		MaxRetries: 3,
	}
}

// NewBaseSummaryTask creates a new base summary generation task.
// This task generates a structured base summary using RAG.
func NewBaseSummaryTask(subtitleID int64, language, provider, model string) *Task {
	return &Task{
		ID:   fmt.Sprintf("base_summary_%d", subtitleID),
		Type: string(TaskTypeBaseSummary),
		Data: BaseSummaryPayload{
			SubtitleID: subtitleID,
			Language:   language,
			Provider:   provider,
			Model:      model,
		},
		Priority:   PriorityNormal,
		MaxRetries: 3,
	}
}

// NewDeepSummaryTask creates a new deep summary generation task.
// This task generates a detailed, query-focused deep summary using RAG retrieval.
// Parameters:
//   - subtitleID: The ID of the subtitle to analyze
//   - requestID: Unique ID to track this async request
//   - query: Optional user question/focus area
//   - focus: Focus type (overview, technical, etc.)
//   - depth: Detail depth (basic, detailed, comprehensive)
//   - style: Summary style (narrative, bullet, academic)
//   - language: Target language for the summary
//   - topK: Number of chunks to retrieve for context
//   - provider: AI provider to use
//   - model: Specific model to use
//   - callbackURL: Optional URL to POST result when complete
func NewDeepSummaryTask(subtitleID int64, requestID string, query, focus, depth, style, language string, topK int, provider, model, callbackURL string) *Task {
	return &Task{
		ID:   fmt.Sprintf("deep_summary_%d_%s", subtitleID, requestID),
		Type: string(TaskTypeDeepSummary),
		Data: DeepSummaryPayload{
			SubtitleID:  subtitleID,
			Query:       query,
			Focus:       focus,
			Depth:       depth,
			Style:       style,
			Language:    language,
			TopK:        topK,
			Provider:    provider,
			Model:       model,
			CallbackURL: callbackURL,
			RequestID:   requestID,
		},
		Priority:   PriorityNormal,
		MaxRetries: 2, // Lower retries for expensive operations
	}
}
