package service

import (
	"context"
	"fmt"

	"github.com/Jacke/downsum/internal/llm"
)

// llmRouterAdapter wraps a llm.Router so it satisfies AIProvider.
// It routes based on the provided tier (default: "free").
type llmRouterAdapter struct {
	router *llm.Router
	tier   string
}

// newLLMRouterAdapter returns an AIProvider backed by the LLM router.
// tier controls which backend is selected (e.g. "free", "pro", "enterprise").
func newLLMRouterAdapter(r *llm.Router, tier string) AIProvider {
	if tier == "" {
		tier = "free"
	}

	return &llmRouterAdapter{router: r, tier: tier}
}

func (a *llmRouterAdapter) GenerateCompletion(ctx context.Context, req *CompletionRequest) (*CompletionResponse, error) {
	var systemPrompt string

	var convMessages []llm.Message

	for _, m := range req.Messages {
		if m.Role == "system" {
			systemPrompt = m.Content
		} else {
			convMessages = append(convMessages, llm.Message{Role: m.Role, Content: m.Content})
		}
	}

	chatReq := llm.ChatRequest{
		SystemPrompt:  systemPrompt,
		Messages:      convMessages,
		Temperature:   req.Temperature,
		MaxTokens:     req.MaxTokens,
		ModelOverride: req.Model,
	}

	routingReq := llm.RoutingRequest{
		Tier:          a.tier,
		ModelOverride: req.Model,
	}

	resp, err := a.router.Complete(ctx, routingReq, chatReq)
	if err != nil {
		return nil, fmt.Errorf("llm router: %w", err)
	}

	return &CompletionResponse{
		Content:      resp.Content,
		InputTokens:  resp.InputTokens,
		OutputTokens: resp.OutputTokens,
		TotalTokens:  resp.InputTokens + resp.OutputTokens,
		Model:        resp.Model,
		Provider:     resp.Provider,
		FinishReason: resp.FinishReason,
	}, nil
}

func (a *llmRouterAdapter) GetModelInfo(modelName string) (*ModelInfo, error) {
	return &ModelInfo{Name: modelName, Provider: "llm-router"}, nil
}

func (a *llmRouterAdapter) GetProviderName() string {
	return "llm-router"
}
