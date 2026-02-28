package llm

import (
	"context"
	"fmt"
	"strings"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
	"go.uber.org/zap"
)

// AnthropicConfig holds configuration for the Anthropic provider.
type AnthropicConfig struct {
	APIKey string
	// Model is the default model to use (e.g., "claude-sonnet-4-6").
	Model string
}

// AnthropicProvider implements Provider and StreamingProvider using the Anthropic API.
type AnthropicProvider struct {
	client anthropic.Client
	model  string
	logger *zap.Logger
}

// NewAnthropicProvider creates a new Anthropic provider.
func NewAnthropicProvider(cfg AnthropicConfig, logger *zap.Logger) (*AnthropicProvider, error) {
	if cfg.APIKey == "" {
		return nil, fmt.Errorf("anthropic API key is required")
	}
	if cfg.Model == "" {
		cfg.Model = "claude-sonnet-4-6"
	}

	client := anthropic.NewClient(
		option.WithAPIKey(cfg.APIKey),
	)

	return &AnthropicProvider{
		client: client,
		model:  cfg.Model,
		logger: logger,
	}, nil
}

// Complete implements Provider.
func (p *AnthropicProvider) Complete(ctx context.Context, req ChatRequest) (ChatResponse, error) {
	model := req.ModelOverride
	if model == "" {
		model = p.model
	}

	maxTokens := req.MaxTokens
	if maxTokens <= 0 {
		maxTokens = 2048
	}

	params := anthropic.MessageNewParams{
		Model:     anthropic.Model(model),
		MaxTokens: int64(maxTokens),
		Messages:  p.buildMessages(req),
		System:    p.buildSystemBlocks(req),
	}

	if req.Temperature > 0 {
		params.Temperature = anthropic.Float(req.Temperature)
	}

	message, err := p.client.Messages.New(ctx, params)
	if err != nil {
		return ChatResponse{}, fmt.Errorf("anthropic API error: %w", err)
	}

	// Extract text content from response.
	var sb strings.Builder
	for _, block := range message.Content {
		if block.Type == "text" {
			sb.WriteString(block.Text)
		}
	}

	return ChatResponse{
		Content:      sb.String(),
		InputTokens:  int(message.Usage.InputTokens),
		OutputTokens: int(message.Usage.OutputTokens),
		CachedTokens: int(message.Usage.CacheReadInputTokens),
		Model:        string(message.Model),
		Provider:     "anthropic",
		FinishReason: string(message.StopReason),
	}, nil
}

// ChatStream implements StreamingProvider.
func (p *AnthropicProvider) ChatStream(ctx context.Context, req ChatRequest) (<-chan StreamChunk, error) {
	model := req.ModelOverride
	if model == "" {
		model = p.model
	}
	maxTokens := req.MaxTokens
	if maxTokens <= 0 {
		maxTokens = 2048
	}

	params := anthropic.MessageNewParams{
		Model:     anthropic.Model(model),
		MaxTokens: int64(maxTokens),
		Messages:  p.buildMessages(req),
		System:    p.buildSystemBlocks(req),
	}
	if req.Temperature > 0 {
		params.Temperature = anthropic.Float(req.Temperature)
	}

	ch := make(chan StreamChunk, 64)
	go func() {
		defer close(ch)
		stream := p.client.Messages.NewStreaming(ctx, params)
		for stream.Next() {
			evt := stream.Current()
			if evt.Type == "content_block_delta" {
				// Delta text is in the flattened union field
				if evt.Delta.Text != "" {
					ch <- StreamChunk{Delta: evt.Delta.Text}
				}
			}
		}
		if err := stream.Err(); err != nil {
			ch <- StreamChunk{Err: err}
			return
		}
		ch <- StreamChunk{Done: true}
	}()
	return ch, nil
}

// Name implements Provider.
func (p *AnthropicProvider) Name() string { return "anthropic" }

// DefaultModel implements Provider.
func (p *AnthropicProvider) DefaultModel() string { return p.model }

// buildSystemBlocks constructs system blocks with optional cache_control.
func (p *AnthropicProvider) buildSystemBlocks(req ChatRequest) []anthropic.TextBlockParam {
	if !req.UseCache || req.DocsBlock == "" {
		text := req.SystemPrompt
		if req.DocsBlock != "" {
			text += "\n\n" + req.DocsBlock
		}
		if text == "" {
			return nil
		}
		return []anthropic.TextBlockParam{
			{Text: text},
		}
	}
	// With caching: separate system instruction and docs block with cache breakpoints.
	blocks := []anthropic.TextBlockParam{
		{
			Text:         req.SystemPrompt,
			CacheControl: anthropic.NewCacheControlEphemeralParam(),
		},
	}
	if req.DocsBlock != "" {
		blocks = append(blocks, anthropic.TextBlockParam{
			Text:         req.DocsBlock,
			CacheControl: anthropic.NewCacheControlEphemeralParam(),
		})
	}
	return blocks
}

// buildMessages converts ChatRequest.Messages into Anthropic message params.
func (p *AnthropicProvider) buildMessages(req ChatRequest) []anthropic.MessageParam {
	var messages []anthropic.MessageParam
	for _, msg := range req.Messages {
		switch msg.Role {
		case "user":
			messages = append(messages, anthropic.NewUserMessage(
				anthropic.NewTextBlock(msg.Content),
			))
		case "assistant":
			messages = append(messages, anthropic.NewAssistantMessage(
				anthropic.NewTextBlock(msg.Content),
			))
		}
	}
	return messages
}

// Compile-time check that AnthropicProvider implements StreamingProvider.
var _ StreamingProvider = (*AnthropicProvider)(nil)
