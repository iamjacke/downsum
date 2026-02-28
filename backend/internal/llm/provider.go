// Package llm provides a unified interface for LLM providers with routing support.
package llm

import "context"

// Provider is the unified interface for LLM providers.
type Provider interface {
	// Complete generates a chat completion.
	Complete(ctx context.Context, req ChatRequest) (ChatResponse, error)
	// Name returns the provider name (e.g., "anthropic", "gemini", "openai").
	Name() string
	// DefaultModel returns the default model for this provider.
	DefaultModel() string
}

// QueryType classifies user queries for intelligent routing.
type QueryType string

const (
	QueryTypeGeneral   QueryType = "general"
	QueryTypeCode      QueryType = "code"
	QueryTypeMath      QueryType = "math"
	QueryTypeReasoning QueryType = "deep_reasoning"
)

// ChatRequest is the unified request for LLM chat completion.
type ChatRequest struct {
	// SystemPrompt is the system-level instruction.
	SystemPrompt string
	// Messages is the conversation history.
	Messages []Message
	// Temperature controls randomness (0.0–1.0).
	Temperature float64
	// MaxTokens limits the response length.
	MaxTokens int
	// ModelOverride optionally overrides the provider's default model.
	ModelOverride string
	// DocsBlock is a separate context block for Anthropic prompt caching.
	DocsBlock string
	// UseCache enables Anthropic prompt caching for system/docs blocks.
	UseCache bool
}

// Message is a single conversation message.
type Message struct {
	// Role is "user" or "assistant".
	Role    string
	Content string
}

// ChatResponse is the unified response from an LLM provider.
type ChatResponse struct {
	Content      string
	InputTokens  int
	OutputTokens int
	CachedTokens int // tokens served from prompt cache
	Model        string
	Provider     string
	FinishReason string
}

// RoutingRequest contains the criteria used by the Router to select a provider.
type RoutingRequest struct {
	// Tier is the user tier: "free", "pro", or "enterprise".
	Tier string
	// ModelOverride optionally forces a specific model regardless of tier.
	ModelOverride string
	// QueryType classifies the query for intelligent routing.
	QueryType QueryType
	// ContextTokens is the estimated context size in tokens.
	ContextTokens int
}

// StreamChunk is a single piece of a streaming LLM response.
type StreamChunk struct {
	Delta string
	Done  bool
	Err   error
}

// StreamingProvider extends Provider with streaming support.
type StreamingProvider interface {
	Provider
	ChatStream(ctx context.Context, req ChatRequest) (<-chan StreamChunk, error)
}
