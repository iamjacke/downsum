package service

import (
	"context"

	"github.com/Jacke/downsum/internal/config"
)

// AIProvider defines the interface for AI completion providers (OpenAI, OpenRouter, etc.)
type AIProvider interface {
	// GenerateCompletion generates a chat completion using the provider's API
	GenerateCompletion(ctx context.Context, req *CompletionRequest) (*CompletionResponse, error)

	// GetModelInfo retrieves pricing and configuration for a specific model
	GetModelInfo(modelName string) (*ModelInfo, error)

	// GetProviderName returns the name of the provider (e.g., "openai", "openrouter")
	GetProviderName() string
}

// StreamingAIProvider extends AIProvider with streaming capabilities
type StreamingAIProvider interface {
	AIProvider

	// GenerateCompletionStream generates a streaming chat completion
	// Sends chunks to the provided channel as they are received
	// The channel is closed when the stream is complete
	GenerateCompletionStream(ctx context.Context, req *CompletionRequest, chunks chan<- StreamChunk) error

	// SupportsStreaming returns true if the provider supports streaming
	SupportsStreaming() bool
}

// StreamChunk represents a single chunk in a streaming response
type StreamChunk struct {
	Content      string // The text content of this chunk
	Done         bool   // True if this is the final chunk
	Error        error  // Non-nil if an error occurred
	FinishReason string // Only set on the final chunk
	// Usage is only available in the final chunk for some providers
	InputTokens  int
	OutputTokens int
}

// CompletionRequest represents a request for AI completion
type CompletionRequest struct {
	Model       string
	Messages    []Message
	Temperature float64
	MaxTokens   int
}

// Message represents a single message in a conversation
type Message struct {
	Role    string // "system", "user", "assistant"
	Content string
}

// CompletionResponse represents the response from an AI completion
type CompletionResponse struct {
	Content       string
	InputTokens   int
	OutputTokens  int
	TotalTokens   int
	Model         string
	Provider      string
	FinishReason  string
}

// ModelInfo contains pricing and configuration information for a model
type ModelInfo struct {
	Name          string
	Provider      string
	InputPrice    float64 // Cost per input token
	OutputPrice   float64 // Cost per output token
	ContextLength int     // Maximum context length in tokens
}

// NewModelInfoFromConfig creates ModelInfo from config.ModelConfig
func NewModelInfoFromConfig(cfg config.ModelConfig, providerName string) *ModelInfo {
	return &ModelInfo{
		Name:          cfg.Name,
		Provider:      providerName,
		InputPrice:    cfg.InputPrice,
		OutputPrice:   cfg.OutputPrice,
		ContextLength: cfg.ContextLength,
	}
}
