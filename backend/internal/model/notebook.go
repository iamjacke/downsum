package model

import (
	"encoding/json"
	"time"
)

// Notebook represents a collection of content sources for RAG.
type Notebook struct {
	ID              string            `db:"id" json:"id"`
	Name            string            `db:"name" json:"name"`
	Description     string            `db:"description" json:"description,omitempty"`
	OwnerID         int64             `db:"owner_id" json:"owner_id"`
	VectorNamespace string            `db:"vector_namespace" json:"vector_namespace"`
	Settings        *NotebookSettings `db:"-" json:"settings,omitempty"`
	SettingsJSON    string            `db:"settings_json" json:"-"`
	CreatedAt       time.Time         `db:"created_at" json:"created_at"`
	UpdatedAt       time.Time         `db:"updated_at" json:"updated_at"`

	// Computed fields (not stored)
	SourceCount int `db:"-" json:"source_count,omitempty"`
	ChunkCount  int `db:"-" json:"chunk_count,omitempty"`
}

// NotebookSettings contains configurable options for a notebook.
type NotebookSettings struct {
	DefaultLanguage     string   `json:"default_language,omitempty"`
	DefaultProviders    []string `json:"default_providers,omitempty"`
	ChunkSize           int      `json:"chunk_size,omitempty"`
	ChunkOverlap        int      `json:"chunk_overlap,omitempty"`
	EmbeddingModel      string   `json:"embedding_model,omitempty"`
	AutoSummarize       bool     `json:"auto_summarize,omitempty"`
	SummaryStyle        string   `json:"summary_style,omitempty"`
	AllowedSourceTypes  []string `json:"allowed_source_types,omitempty"`
}

// ParseSettings parses SettingsJSON into Settings struct.
func (n *Notebook) ParseSettings() error {
	if n.SettingsJSON == "" || n.SettingsJSON == "{}" {
		n.Settings = &NotebookSettings{}

		return nil
	}

	n.Settings = &NotebookSettings{}

	return json.Unmarshal([]byte(n.SettingsJSON), n.Settings)
}

// SerializeSettings serializes Settings into SettingsJSON.
func (n *Notebook) SerializeSettings() error {
	if n.Settings == nil {
		n.SettingsJSON = "{}"

		return nil
	}

	data, err := json.Marshal(n.Settings)
	if err != nil {
		return err
	}

	n.SettingsJSON = string(data)

	return nil
}

// NotebookSourceStatus represents the processing status of a notebook source.
type NotebookSourceStatus string

// NotebookSourceStatus constants define the possible processing states for a notebook source.
const (
	NotebookSourceStatusPending      NotebookSourceStatus = "pending"
	NotebookSourceStatusProcessing   NotebookSourceStatus = "processing"
	NotebookSourceStatusCompleted    NotebookSourceStatus = "completed"
	NotebookSourceStatusFailed       NotebookSourceStatus = "failed"
	NotebookSourceStatusNonRetryable NotebookSourceStatus = "non_retryable"
)

// NotebookSource represents a content source within a notebook.
type NotebookSource struct {
	ID           string                `db:"id" json:"id"`
	NotebookID   string                `db:"notebook_id" json:"notebook_id"`
	SourceType   string                `db:"source_type" json:"source_type"` // youtube, pdf, txt, url, docx
	Input        string                `db:"input" json:"input"`             // URL, file path, etc.
	Title        string                `db:"title" json:"title,omitempty"`
	Status       NotebookSourceStatus  `db:"status" json:"status"`
	ContentID    string                `db:"content_id" json:"content_id,omitempty"`
	ErrorMessage string                `db:"error_message" json:"error_message,omitempty"`
	Metadata     map[string]any        `db:"-" json:"metadata,omitempty"`
	MetadataJSON string                `db:"metadata_json" json:"-"`
	AddedAt      time.Time             `db:"added_at" json:"added_at"`
	ProcessedAt  *time.Time            `db:"processed_at" json:"processed_at,omitempty"`
}

// ParseMetadata parses MetadataJSON into Metadata map.
func (s *NotebookSource) ParseMetadata() error {
	if s.MetadataJSON == "" || s.MetadataJSON == "{}" {
		s.Metadata = make(map[string]any)

		return nil
	}

	s.Metadata = make(map[string]any)

	return json.Unmarshal([]byte(s.MetadataJSON), &s.Metadata)
}

// SerializeMetadata serializes Metadata into MetadataJSON.
func (s *NotebookSource) SerializeMetadata() error {
	if s.Metadata == nil {
		s.MetadataJSON = "{}"

		return nil
	}

	data, err := json.Marshal(s.Metadata)
	if err != nil {
		return err
	}

	s.MetadataJSON = string(data)

	return nil
}

// NotebookContent represents processed content for RAG retrieval.
type NotebookContent struct {
	ID             string    `db:"id" json:"id"`
	NotebookID     string    `db:"notebook_id" json:"notebook_id"`
	SourceID       string    `db:"source_id" json:"source_id"`
	SourceType     string    `db:"source_type" json:"source_type"`
	Title          string    `db:"title" json:"title"`
	CharCount      int       `db:"char_count" json:"char_count"`
	WordCount      int       `db:"word_count" json:"word_count"`
	ChunkCount     int       `db:"chunk_count" json:"chunk_count"`
	EmbeddingCount int       `db:"embedding_count" json:"embedding_count"`
	Language       string    `db:"language" json:"language,omitempty"`
	SummaryID      string    `db:"summary_id" json:"summary_id,omitempty"`
	RawContentPath string    `db:"raw_content_path" json:"raw_content_path,omitempty"`
	FullText       string    `db:"full_text" json:"-"`
	SummaryText    string    `db:"summary_text" json:"summary_text,omitempty"`
	CreatedAt      time.Time `db:"created_at" json:"created_at"`
	UpdatedAt      time.Time `db:"updated_at" json:"updated_at"`
}

// NotebookChunk represents a text chunk for RAG retrieval.
type NotebookChunk struct {
	ID          string     `db:"id" json:"id"`
	NotebookID  string     `db:"notebook_id" json:"notebook_id"`
	ContentID   string     `db:"content_id" json:"content_id"`
	ChunkIndex  int        `db:"chunk_index" json:"chunk_index"`
	Content     string     `db:"content" json:"content"`
	Level       int        `db:"level" json:"level"`                   // 1=section, 2=paragraph, 3=sentence
	ParentID    string     `db:"parent_id" json:"parent_id,omitempty"` // empty for L1
	CharStart   int        `db:"char_start" json:"char_start"`
	CharEnd     int        `db:"char_end" json:"char_end"`
	StartChar   *int       `db:"start_char" json:"start_char,omitempty"`
	EndChar     *int       `db:"end_char" json:"end_char,omitempty"`
	PageNumber  *int       `db:"page_number" json:"page_number,omitempty"`
	StartTime   string     `db:"start_time" json:"start_time,omitempty"`
	EndTime     string     `db:"end_time" json:"end_time,omitempty"`
	Speaker     string     `db:"speaker" json:"speaker,omitempty"`
	EmbeddingID string     `db:"embedding_id" json:"embedding_id,omitempty"`
	CreatedAt   time.Time  `db:"created_at" json:"created_at"`
}

// NotebookCitation is a chunk used as a source in a notebook query response.
type NotebookCitation struct {
	ChunkID     string  `json:"chunk_id"`
	ContentID   string  `json:"content_id"`
	Title       string  `json:"title,omitempty"`
	TextPreview string  `json:"text_preview"`
	Score       float32 `json:"score"`
	CharStart   int     `json:"char_start,omitempty"`
	CharEnd     int     `json:"char_end,omitempty"`
	StartTime   string  `json:"start_time,omitempty"`
	EndTime     string  `json:"end_time,omitempty"`
	PageNumber  *int    `json:"page_number,omitempty"`
}

// NotebookSummary represents an AI-generated summary.
type NotebookSummary struct {
	ID          string    `db:"id" json:"id"`
	NotebookID  string    `db:"notebook_id" json:"notebook_id"`
	ContentID   string    `db:"content_id" json:"content_id,omitempty"` // NULL for notebook-level
	SummaryType string    `db:"summary_type" json:"summary_type"`       // base, deep, custom
	Summary     string    `db:"summary" json:"summary"`
	Provider    string    `db:"provider" json:"provider"`
	Model       string    `db:"model" json:"model"`
	Language    string    `db:"language" json:"language,omitempty"`
	TokenCount  int       `db:"token_count" json:"token_count"`
	Cost        float64   `db:"cost" json:"cost"`
	ParamsHash  string    `db:"params_hash" json:"params_hash,omitempty"`
	CreatedAt   time.Time `db:"created_at" json:"created_at"`
}

// WorkflowInstanceStatus represents the status of a workflow instance.
type WorkflowInstanceStatus string

// WorkflowInstanceStatus constants define the possible execution states for a workflow instance.
const (
	WorkflowInstanceStatusPending   WorkflowInstanceStatus = "pending"
	WorkflowInstanceStatusRunning   WorkflowInstanceStatus = "running"
	WorkflowInstanceStatusCompleted WorkflowInstanceStatus = "completed"
	WorkflowInstanceStatusFailed    WorkflowInstanceStatus = "failed"
	WorkflowInstanceStatusCancelled WorkflowInstanceStatus = "cancelled"
)

// WorkflowInstance tracks workflow execution.
type WorkflowInstance struct {
	ID           string                 `db:"id" json:"id"`
	WorkflowType string                 `db:"workflow_type" json:"workflow_type"` // process_content, add_source, batch_add, query
	NotebookID   string                 `db:"notebook_id" json:"notebook_id,omitempty"`
	SourceID     string                 `db:"source_id" json:"source_id,omitempty"`
	Status       WorkflowInstanceStatus `db:"status" json:"status"`
	Input        map[string]any         `db:"-" json:"input,omitempty"`
	InputJSON    string                 `db:"input_json" json:"-"`
	Output       map[string]any         `db:"-" json:"output,omitempty"`
	OutputJSON   string                 `db:"output_json" json:"-"`
	ErrorMessage string                 `db:"error_message" json:"error_message,omitempty"`
	CreatedAt    time.Time              `db:"created_at" json:"created_at"`
	StartedAt    *time.Time             `db:"started_at" json:"started_at,omitempty"`
	CompletedAt  *time.Time             `db:"completed_at" json:"completed_at,omitempty"`
}

// ParseInput parses InputJSON into Input map.
func (w *WorkflowInstance) ParseInput() error {
	if w.InputJSON == "" {
		w.Input = make(map[string]any)

		return nil
	}

	w.Input = make(map[string]any)

	return json.Unmarshal([]byte(w.InputJSON), &w.Input)
}

// SerializeInput serializes Input into InputJSON.
func (w *WorkflowInstance) SerializeInput() error {
	if w.Input == nil {
		w.InputJSON = "{}"

		return nil
	}

	data, err := json.Marshal(w.Input)
	if err != nil {
		return err
	}

	w.InputJSON = string(data)

	return nil
}

// ParseOutput parses OutputJSON into Output map.
func (w *WorkflowInstance) ParseOutput() error {
	if w.OutputJSON == "" {
		w.Output = make(map[string]any)

		return nil
	}

	w.Output = make(map[string]any)

	return json.Unmarshal([]byte(w.OutputJSON), &w.Output)
}

// NotebookSession represents a chat session within a notebook.
type NotebookSession struct {
	ID           string           `db:"id" json:"id"`
	NotebookID   string           `db:"notebook_id" json:"notebook_id"`
	OwnerID      int64            `db:"owner_id" json:"owner_id"`
	Messages     []SessionMessage `db:"-" json:"messages"`
	MessagesJSON string           `db:"messages_json" json:"-"`
	CreatedAt    time.Time        `db:"created_at" json:"created_at"`
	UpdatedAt    time.Time        `db:"updated_at" json:"updated_at"`
}

// SessionMessage represents a single message in a notebook chat session.
type SessionMessage struct {
	Role      string             `json:"role"` // user, assistant
	Content   string             `json:"content"`
	Citations []NotebookCitation `json:"citations,omitempty"`
	CreatedAt time.Time          `json:"created_at"`
}

// ParseMessages deserializes MessagesJSON into Messages.
func (s *NotebookSession) ParseMessages() error {
	if s.MessagesJSON == "" || s.MessagesJSON == "[]" {
		s.Messages = []SessionMessage{}
		return nil
	}

	return json.Unmarshal([]byte(s.MessagesJSON), &s.Messages)
}

// SerializeMessages serializes Messages into MessagesJSON.
func (s *NotebookSession) SerializeMessages() error {
	if s.Messages == nil {
		s.MessagesJSON = "[]"
		return nil
	}

	data, err := json.Marshal(s.Messages)
	if err != nil {
		return err
	}

	s.MessagesJSON = string(data)

	return nil
}

// NotebookRepository defines the interface for notebook data access.
type NotebookRepository interface {
	// Notebook CRUD
	Create(notebook *Notebook) error
	GetByID(id string) (*Notebook, error)
	GetByIDAndOwner(id string, ownerID int64) (*Notebook, error)
	ListByOwner(ownerID int64) ([]*Notebook, error)
	Update(notebook *Notebook) error
	Delete(id string, ownerID int64) error
	CountByOwner(ownerID int64) (int, error)

	// Notebook Sources
	AddSource(source *NotebookSource) error
	GetSource(id string) (*NotebookSource, error)
	GetSourceByInput(notebookID, sourceType, input string) (*NotebookSource, error)
	ListSources(notebookID string) ([]*NotebookSource, error)
	ListSourcesByStatus(notebookID string, status NotebookSourceStatus) ([]*NotebookSource, error)
	UpdateSourceStatus(id string, status NotebookSourceStatus, errorMsg string) error
	UpdateSourceContent(id, contentID, title string) error
	DeleteSource(id string) error
	CountSources(notebookID string) (int, error)

	// Notebook Content
	CreateContent(content *NotebookContent) error
	GetContent(id string) (*NotebookContent, error)
	GetContentBySourceID(sourceID string) (*NotebookContent, error)
	ListContent(notebookID string) ([]*NotebookContent, error)
	UpdateContentStats(id string, chunkCount, embeddingCount int) error
	UpdateContentSummary(id, summaryID string) error
	DeleteContent(id string) error

	// Notebook Chunks
	CreateChunk(chunk *NotebookChunk) error
	CreateChunks(chunks []*NotebookChunk) error
	GetChunk(id string) (*NotebookChunk, error)
	ListChunks(notebookID string) ([]*NotebookChunk, error)
	ListContentChunks(contentID string) ([]*NotebookChunk, error)
	GetChunksByEmbeddingIDs(embeddingIDs []string) ([]*NotebookChunk, error)
	GetChunksByIDs(ids []string) ([]*NotebookChunk, error)
	UpdateChunkEmbeddingID(id, embeddingID string) error
	DeleteContentChunks(contentID string) error
	CountChunks(notebookID string) (int, error)

	// Notebook Summaries
	CreateSummary(summary *NotebookSummary) error
	GetSummary(id string) (*NotebookSummary, error)
	GetSummaryByHash(notebookID, contentID, paramsHash string) (*NotebookSummary, error)
	ListSummaries(notebookID string) ([]*NotebookSummary, error)
	ListContentSummaries(contentID string) ([]*NotebookSummary, error)
	DeleteSummary(id string) error

	// Content full text
	UpdateContentFullText(id, fullText string) error
	UpdateContentSummaryText(id, summaryText string) error

	// Sessions
	CreateSession(session *NotebookSession) error
	GetSession(id string) (*NotebookSession, error)
	GetSessionByNotebookAndOwner(notebookID string, ownerID int64) (*NotebookSession, error)
	UpdateSessionMessages(id string, messagesJSON string) error
	DeleteSession(id string) error
	ListSessions(ownerID int64, limit int) ([]*NotebookSession, error)
	ListNotebookSessions(notebookID string, limit int) ([]*NotebookSession, error)

	// Workflow Instances
	CreateWorkflowInstance(instance *WorkflowInstance) error
	GetWorkflowInstance(id string) (*WorkflowInstance, error)
	ListWorkflowInstances(notebookID string, limit int) ([]*WorkflowInstance, error)
	ListWorkflowInstancesByStatus(status WorkflowInstanceStatus, limit int) ([]*WorkflowInstance, error)
	UpdateWorkflowInstanceStatus(id string, status WorkflowInstanceStatus, errorMsg string) error
	UpdateWorkflowInstanceOutput(id, outputJSON string) error
	DeleteWorkflowInstance(id string) error
	CleanupOldWorkflowInstances(before time.Time) error
}
