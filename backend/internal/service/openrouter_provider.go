package service

import (
	"context"
	"fmt"
	"net/http"

	"github.com/Jacke/downsum/internal/config"
	"github.com/sashabaranov/go-openai"
)

// OpenRouterProvider implements the AIProvider interface for OpenRouter's API
// OpenRouter provides access to multiple AI models through an OpenAI-compatible API
type OpenRouterProvider struct {
	client *openai.Client
	config config.ProviderConfig
}

// openRouterHTTPClient creates an HTTP client with OpenRouter-specific headers
type openRouterHTTPClient struct {
	base   *http.Client
	apiKey string
}

func (c *openRouterHTTPClient) Do(req *http.Request) (*http.Response, error) {
	// Add OpenRouter-specific headers
	req.Header.Set("HTTP-Referer", "https://github.com/Jacke/downsum")
	req.Header.Set("X-Title", "DownSum - YouTube Subtitle Summarizer")

	return c.base.Do(req)
}

// NewOpenRouterProvider creates a new OpenRouter provider instance
func NewOpenRouterProvider(cfg config.ProviderConfig) (*OpenRouterProvider, error) {
	if cfg.APIKey == "" {
		return nil, fmt.Errorf("OpenRouter API key is required")
	}

	if cfg.BaseURL == "" {
		cfg.BaseURL = "https://openrouter.ai/api/v1"
	}

	// Create OpenAI client config with OpenRouter base URL
	clientConfig := openai.DefaultConfig(cfg.APIKey)
	clientConfig.BaseURL = cfg.BaseURL

	// Use custom HTTP client with OpenRouter headers
	clientConfig.HTTPClient = &openRouterHTTPClient{
		base:   http.DefaultClient,
		apiKey: cfg.APIKey,
	}

	return &OpenRouterProvider{
		client: openai.NewClientWithConfig(clientConfig),
		config: cfg,
	}, nil
}

// GenerateCompletion generates a chat completion using OpenRouter's API
func (p *OpenRouterProvider) GenerateCompletion(ctx context.Context, req *CompletionRequest) (*CompletionResponse, error) {
	// Convert our generic messages to OpenAI's format
	messages := make([]openai.ChatCompletionMessage, len(req.Messages))
	for i, msg := range req.Messages {
		messages[i] = openai.ChatCompletionMessage{
			Role:    msg.Role,
			Content: msg.Content,
		}
	}

	// Create OpenAI-compatible request for OpenRouter
	openaiReq := openai.ChatCompletionRequest{
		Model:       req.Model,
		Messages:    messages,
		Temperature: float32(req.Temperature),
		MaxTokens:   req.MaxTokens,
	}

	// Call OpenRouter API (OpenAI-compatible)
	resp, err := p.client.CreateChatCompletion(ctx, openaiReq)
	if err != nil {
		return nil, fmt.Errorf("openrouter API error: %w", err)
	}

	// Check if we got a valid response
	if len(resp.Choices) == 0 {
		return nil, fmt.Errorf("no choices returned from OpenRouter")
	}

	// Convert to our generic response format
	return &CompletionResponse{
		Content:       resp.Choices[0].Message.Content,
		InputTokens:   resp.Usage.PromptTokens,
		OutputTokens:  resp.Usage.CompletionTokens,
		TotalTokens:   resp.Usage.TotalTokens,
		Model:         resp.Model,
		Provider:      "openrouter",
		FinishReason:  string(resp.Choices[0].FinishReason),
	}, nil
}

// GetModelInfo retrieves pricing and configuration for a specific model
func (p *OpenRouterProvider) GetModelInfo(modelName string) (*ModelInfo, error) {
	// Search for the model in config
	for _, model := range p.config.Models {
		if model.Name == modelName {
			return NewModelInfoFromConfig(model, "openrouter"), nil
		}
	}

	return nil, fmt.Errorf("model not found in configuration: %s", modelName)
}

// GetProviderName returns the name of the provider
func (p *OpenRouterProvider) GetProviderName() string {
	return "openrouter"
}
