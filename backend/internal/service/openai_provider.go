package service

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/Jacke/downsum/internal/config"
	"github.com/sashabaranov/go-openai"
)

// OpenAIProvider implements the AIProvider interface for OpenAI's API
type OpenAIProvider struct {
	client *openai.Client
	config config.ProviderConfig
}

// NewOpenAIProvider creates a new OpenAI provider instance
func NewOpenAIProvider(cfg config.ProviderConfig) (*OpenAIProvider, error) {
	if cfg.APIKey == "" {
		return nil, fmt.Errorf("OpenAI API key is required")
	}

	clientConfig := openai.DefaultConfig(cfg.APIKey)
	if cfg.BaseURL != "" {
		clientConfig.BaseURL = cfg.BaseURL
	}

	return &OpenAIProvider{
		client: openai.NewClientWithConfig(clientConfig),
		config: cfg,
	}, nil
}

// GenerateCompletion generates a chat completion using OpenAI's API
func (p *OpenAIProvider) GenerateCompletion(ctx context.Context, req *CompletionRequest) (*CompletionResponse, error) {
	// Convert our generic messages to OpenAI's format
	messages := make([]openai.ChatCompletionMessage, len(req.Messages))
	for i, msg := range req.Messages {
		messages[i] = openai.ChatCompletionMessage{
			Role:    msg.Role,
			Content: msg.Content,
		}
	}

	// Create OpenAI request
	openaiReq := openai.ChatCompletionRequest{
		Model:       req.Model,
		Messages:    messages,
		Temperature: float32(req.Temperature),
		MaxTokens:   req.MaxTokens,
	}

	// Call OpenAI API
	resp, err := p.client.CreateChatCompletion(ctx, openaiReq)
	if err != nil {
		return nil, fmt.Errorf("openai API error: %w", err)
	}

	// Check if we got a valid response
	if len(resp.Choices) == 0 {
		return nil, fmt.Errorf("no choices returned from OpenAI")
	}

	// Convert to our generic response format
	return &CompletionResponse{
		Content:       resp.Choices[0].Message.Content,
		InputTokens:   resp.Usage.PromptTokens,
		OutputTokens:  resp.Usage.CompletionTokens,
		TotalTokens:   resp.Usage.TotalTokens,
		Model:         resp.Model,
		Provider:      "openai",
		FinishReason:  string(resp.Choices[0].FinishReason),
	}, nil
}

// GetModelInfo retrieves pricing and configuration for a specific model
func (p *OpenAIProvider) GetModelInfo(modelName string) (*ModelInfo, error) {
	// Search for the model in config
	for _, model := range p.config.Models {
		if model.Name == modelName {
			return NewModelInfoFromConfig(model, "openai"), nil
		}
	}

	return nil, fmt.Errorf("model not found in configuration: %s", modelName)
}

// GetProviderName returns the name of the provider
func (p *OpenAIProvider) GetProviderName() string {
	return "openai"
}

// SupportsStreaming returns true as OpenAI supports streaming
func (p *OpenAIProvider) SupportsStreaming() bool {
	return true
}

// GenerateCompletionStream generates a streaming chat completion using OpenAI's API
func (p *OpenAIProvider) GenerateCompletionStream(ctx context.Context, req *CompletionRequest, chunks chan<- StreamChunk) error {
	defer close(chunks)

	// Convert our generic messages to OpenAI's format
	messages := make([]openai.ChatCompletionMessage, len(req.Messages))
	for i, msg := range req.Messages {
		messages[i] = openai.ChatCompletionMessage{
			Role:    msg.Role,
			Content: msg.Content,
		}
	}

	// Create OpenAI streaming request
	openaiReq := openai.ChatCompletionRequest{
		Model:       req.Model,
		Messages:    messages,
		Temperature: float32(req.Temperature),
		MaxTokens:   req.MaxTokens,
		Stream:      true,
	}

	// Create stream
	stream, err := p.client.CreateChatCompletionStream(ctx, openaiReq)
	if err != nil {
		chunks <- StreamChunk{Error: fmt.Errorf("openai stream error: %w", err)}
		return err
	}

	defer func() { _ = stream.Close() }()

	// Read from stream
	for {
		select {
		case <-ctx.Done():
			chunks <- StreamChunk{Error: ctx.Err(), Done: true}
			return ctx.Err()
		default:
		}

		response, err := stream.Recv()
		if err != nil {
			// Check if it's the end of stream
			if errors.Is(err, io.EOF) {
				chunks <- StreamChunk{Done: true}

				return nil
			}

			chunks <- StreamChunk{Error: fmt.Errorf("stream read error: %w", err), Done: true}

			return err
		}

		// Check for content
		if len(response.Choices) > 0 {
			choice := response.Choices[0]
			chunk := StreamChunk{
				Content: choice.Delta.Content,
			}

			// Check if this is the final chunk
			if choice.FinishReason != "" {
				chunk.Done = true
				chunk.FinishReason = string(choice.FinishReason)
			}

			chunks <- chunk

			if chunk.Done {
				return nil
			}
		}
	}
}

// Ensure OpenAIProvider implements StreamingAIProvider
var _ StreamingAIProvider = (*OpenAIProvider)(nil)
