package model

// ChatMessage represents a single message in conversation
type ChatMessage struct {
	Role      string `json:"role"`                // "user" | "assistant" | "system"
	Content   string `json:"content"`
	Timestamp string `json:"timestamp,omitempty"`
}

// ChatRequest represents a chat completion request
type ChatRequest struct {
	SubtitleID int64         `json:"subtitle_id"`
	Message    string        `json:"message"`
	History    []ChatMessage `json:"history,omitempty"`
	Provider   string        `json:"provider,omitempty"`
	Model      string        `json:"model,omitempty"`
	TopK       int           `json:"top_k,omitempty"`      // Number of chunks to retrieve (default: 5)
	Language   string        `json:"language,omitempty"`
}

// ChatResponse represents a chat completion response
type ChatResponse struct {
	Message   string        `json:"message"`
	Citations []Citation    `json:"citations,omitempty"`
	Metadata  *ChatMetadata `json:"metadata,omitempty"`
}

// ChatMetadata contains metadata about the chat response
type ChatMetadata struct {
	TokenCount      int     `json:"token_count"`
	Cost            float64 `json:"cost"`
	Model           string  `json:"model"`
	Provider        string  `json:"provider"`
	ChunksRetrieved int     `json:"chunks_retrieved"`
	ProcessingMs    int64   `json:"processing_ms"`
}

// ChatStreamChunk represents a chunk of streamed response (Phase 2)
type ChatStreamChunk struct {
	Type      string        `json:"type"` // "content" | "citations" | "done" | "error"
	Content   string        `json:"content,omitempty"`
	Citations []Citation    `json:"citations,omitempty"`
	Metadata  *ChatMetadata `json:"metadata,omitempty"`
	Error     string        `json:"error,omitempty"`
}
