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
}
