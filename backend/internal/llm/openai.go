package llm

import (
	"context"
	"fmt"

	goopenai "github.com/sashabaranov/go-openai"
	"go.uber.org/zap"
)

// OpenAILLMConfig holds configuration for the OpenAI LLM provider.
type OpenAILLMConfig struct {
	APIKey  string
	BaseURL string
	// Model is the default model (e.g., "gpt-4o", "gpt-4o-mini").
	Model string
}

// OpenAILLMProvider implements Provider using the OpenAI API.
type OpenAILLMProvider struct {
	client *goopenai.Client
	model  string
	logger *zap.Logger
}

// NewOpenAILLMProvider creates a new OpenAI LLM provider.
func NewOpenAILLMProvider(cfg OpenAILLMConfig, logger *zap.Logger) (*OpenAILLMProvider, error) {
	if cfg.APIKey == "" {
		return nil, fmt.Errorf("openai API key is required")
	}
	if cfg.Model == "" {
		cfg.Model = "gpt-4o-mini"
	}

	clientCfg := goopenai.DefaultConfig(cfg.APIKey)
	if cfg.BaseURL != "" {
		clientCfg.BaseURL = cfg.BaseURL
	}

	return &OpenAILLMProvider{
		client: goopenai.NewClientWithConfig(clientCfg),
		model:  cfg.Model,
		logger: logger,
	}, nil
}

// Complete implements Provider.
func (p *OpenAILLMProvider) Complete(ctx context.Context, req ChatRequest) (ChatResponse, error) {
	model := req.ModelOverride
	if model == "" {
		model = p.model
	}

	maxTokens := req.MaxTokens
	if maxTokens <= 0 {
		maxTokens = 2048
	}

	var messages []goopenai.ChatCompletionMessage
	if req.SystemPrompt != "" {
		messages = append(messages, goopenai.ChatCompletionMessage{
			Role:    goopenai.ChatMessageRoleSystem,
			Content: req.SystemPrompt,
		})
	}
	for _, msg := range req.Messages {
		role := goopenai.ChatMessageRoleUser
		if msg.Role == "assistant" {
			role = goopenai.ChatMessageRoleAssistant
		}
		messages = append(messages, goopenai.ChatCompletionMessage{
			Role:    role,
			Content: msg.Content,
		})
	}

	resp, err := p.client.CreateChatCompletion(ctx, goopenai.ChatCompletionRequest{
		Model:       model,
		Messages:    messages,
		Temperature: float32(req.Temperature),
		MaxTokens:   maxTokens,
	})
	if err != nil {
		return ChatResponse{}, fmt.Errorf("openai API error: %w", err)
	}

	if len(resp.Choices) == 0 {
		return ChatResponse{}, fmt.Errorf("openai returned no choices")
	}

	return ChatResponse{
		Content:      resp.Choices[0].Message.Content,
		InputTokens:  resp.Usage.PromptTokens,
		OutputTokens: resp.Usage.CompletionTokens,
		Model:        resp.Model,
		Provider:     "openai",
		FinishReason: string(resp.Choices[0].FinishReason),
	}, nil
}

// Name implements Provider.
func (p *OpenAILLMProvider) Name() string { return "openai" }

// DefaultModel implements Provider.
func (p *OpenAILLMProvider) DefaultModel() string { return p.model }
