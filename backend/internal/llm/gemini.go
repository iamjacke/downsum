package llm

import (
	"context"
	"fmt"
	"strings"

	"go.uber.org/zap"
	"google.golang.org/genai"
)

// GeminiLLMConfig holds configuration for the Gemini LLM provider.
type GeminiLLMConfig struct {
	APIKey string
	// Model is the default model (e.g., "gemini-2.0-flash", "gemini-1.5-pro").
	Model string
}

// GeminiLLMProvider implements Provider and StreamingProvider using the Google Gemini API.
type GeminiLLMProvider struct {
	client *genai.Client
	model  string
	logger *zap.Logger
}

// NewGeminiLLMProvider creates a new Gemini LLM provider.
func NewGeminiLLMProvider(cfg GeminiLLMConfig, logger *zap.Logger) (*GeminiLLMProvider, error) {
	if cfg.APIKey == "" {
		return nil, fmt.Errorf("gemini API key is required")
	}
	if cfg.Model == "" {
		cfg.Model = "gemini-2.0-flash"
	}

	ctx := context.Background()
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:  cfg.APIKey,
		Backend: genai.BackendGeminiAPI,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create Gemini client: %w", err)
	}

	return &GeminiLLMProvider{
		client: client,
		model:  cfg.Model,
		logger: logger,
	}, nil
}

// Complete implements Provider.
func (p *GeminiLLMProvider) Complete(ctx context.Context, req ChatRequest) (ChatResponse, error) {
	model := req.ModelOverride
	if model == "" {
		model = p.model
	}

	contents, cfg := p.buildGeminiRequest(req)

	resp, err := p.client.Models.GenerateContent(ctx, model, contents, cfg)
	if err != nil {
		return ChatResponse{}, fmt.Errorf("gemini API error: %w", err)
	}

	if resp == nil || len(resp.Candidates) == 0 {
		return ChatResponse{}, fmt.Errorf("gemini returned no candidates")
	}

	var sb strings.Builder
	for _, part := range resp.Candidates[0].Content.Parts {
		sb.WriteString(part.Text)
	}

	inputTokens := 0
	outputTokens := 0
	if resp.UsageMetadata != nil {
		inputTokens = int(resp.UsageMetadata.PromptTokenCount)
		outputTokens = int(resp.UsageMetadata.CandidatesTokenCount)
	}

	finishReason := ""
	if resp.Candidates[0].FinishReason != genai.FinishReasonUnspecified {
		finishReason = string(resp.Candidates[0].FinishReason)
	}

	return ChatResponse{
		Content:      sb.String(),
		InputTokens:  inputTokens,
		OutputTokens: outputTokens,
		Model:        model,
		Provider:     "gemini",
		FinishReason: finishReason,
	}, nil
}

// ChatStream implements StreamingProvider.
func (p *GeminiLLMProvider) ChatStream(ctx context.Context, req ChatRequest) (<-chan StreamChunk, error) {
	model := req.ModelOverride
	if model == "" {
		model = p.model
	}

	contents, cfg := p.buildGeminiRequest(req)

	ch := make(chan StreamChunk, 64)
	go func() {
		defer close(ch)
		for resp, err := range p.client.Models.GenerateContentStream(ctx, model, contents, cfg) {
			if err != nil {
				ch <- StreamChunk{Err: err}
				return
			}
			if resp != nil && len(resp.Candidates) > 0 && resp.Candidates[0].Content != nil {
				for _, part := range resp.Candidates[0].Content.Parts {
					if part.Text != "" {
						ch <- StreamChunk{Delta: part.Text}
					}
				}
			}
		}
		ch <- StreamChunk{Done: true}
	}()
	return ch, nil
}

// Name implements Provider.
func (p *GeminiLLMProvider) Name() string { return "gemini" }

// DefaultModel implements Provider.
func (p *GeminiLLMProvider) DefaultModel() string { return p.model }

// buildGeminiRequest constructs the common Gemini contents and config.
func (p *GeminiLLMProvider) buildGeminiRequest(req ChatRequest) ([]*genai.Content, *genai.GenerateContentConfig) {
	var contents []*genai.Content
	for _, msg := range req.Messages {
		role := "user"
		if msg.Role == "assistant" {
			role = "model"
		}
		contents = append(contents, &genai.Content{
			Role:  role,
			Parts: []*genai.Part{genai.NewPartFromText(msg.Content)},
		})
	}

	cfg := &genai.GenerateContentConfig{}
	systemText := req.SystemPrompt
	if req.DocsBlock != "" {
		systemText += "\n\n" + req.DocsBlock
	}
	if systemText != "" {
		cfg.SystemInstruction = &genai.Content{
			Parts: []*genai.Part{genai.NewPartFromText(systemText)},
		}
	}
	if req.Temperature > 0 {
		temp := float32(req.Temperature)
		cfg.Temperature = &temp
	}
	if req.MaxTokens > 0 {
		cfg.MaxOutputTokens = int32(req.MaxTokens)
	}

	return contents, cfg
}

// Compile-time check that GeminiLLMProvider implements StreamingProvider.
var _ StreamingProvider = (*GeminiLLMProvider)(nil)
