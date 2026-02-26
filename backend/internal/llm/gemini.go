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

// GeminiLLMProvider implements Provider using the Google Gemini API.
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

	// Build conversation history.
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
	if req.SystemPrompt != "" {
		cfg.SystemInstruction = &genai.Content{
			Parts: []*genai.Part{genai.NewPartFromText(req.SystemPrompt)},
		}
	}
	if req.Temperature > 0 {
		temp := float32(req.Temperature)
		cfg.Temperature = &temp
	}
	if req.MaxTokens > 0 {
		cfg.MaxOutputTokens = int32(req.MaxTokens)
	}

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

// Name implements Provider.
func (p *GeminiLLMProvider) Name() string { return "gemini" }

// DefaultModel implements Provider.
func (p *GeminiLLMProvider) DefaultModel() string { return p.model }
