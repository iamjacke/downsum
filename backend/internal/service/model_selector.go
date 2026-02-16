package service

import (
	"sort"

	"github.com/Jacke/downsum/internal/config"
	"go.uber.org/zap"
)

// RankedModel represents an AI model ranked by context length for auto-selection.
type RankedModel struct {
	Name          string
	ContextLength int
	Provider      string
	IsFree        bool
}

// ModelSelector picks the cheapest model whose context window fits the content
// in a single API call. Models are sorted ascending by context length so the
// smallest sufficient model is always chosen first.
type ModelSelector struct {
	models []RankedModel
	logger *zap.Logger
}

// NewModelSelector builds a ranked model list from the AI config.
// It collects models from all configured providers, marks free models
// (input_price == 0 && output_price == 0), and sorts ascending by context length.
func NewModelSelector(aiConfig *config.AIConfig, logger *zap.Logger) *ModelSelector {
	models := make([]RankedModel, 0, len(aiConfig.OpenAI.Models)+len(aiConfig.OpenRouter.Models))

	for _, m := range aiConfig.OpenAI.Models {
		models = append(models, RankedModel{
			Name:          m.Name,
			ContextLength: m.ContextLength,
			Provider:      "openai",
			IsFree:        m.InputPrice == 0 && m.OutputPrice == 0,
		})
	}

	for _, m := range aiConfig.OpenRouter.Models {
		models = append(models, RankedModel{
			Name:          m.Name,
			ContextLength: m.ContextLength,
			Provider:      "openrouter",
			IsFree:        m.InputPrice == 0 && m.OutputPrice == 0,
		})
	}

	// Sort ascending by context length so we pick the smallest sufficient model
	sort.Slice(models, func(i, j int) bool {
		return models[i].ContextLength < models[j].ContextLength
	})

	return &ModelSelector{
		models: models,
		logger: logger,
	}
}

// SelectModel returns the smallest model whose context window can fit the
// content plus prompt overhead plus max output tokens in a single API call.
//
// It prefers free models. If no single model can hold the content, it returns
// the largest available model (the caller should use chunking with it).
//
// Parameters:
//   - tokenCount: number of content tokens
//   - promptOverhead: number of tokens consumed by the prompt template
//   - maxOutputTokens: max_tokens reserved for the response
func (ms *ModelSelector) SelectModel(tokenCount int, promptOverhead int, maxOutputTokens int) *RankedModel {
	requiredContext := tokenCount + promptOverhead + maxOutputTokens

	// First pass: find the smallest free model that fits
	for i := range ms.models {
		m := &ms.models[i]
		if m.IsFree && m.ContextLength >= requiredContext {
			ms.logSelection("model auto-selected", m, requiredContext, tokenCount)

			return m
		}
	}

	// Second pass: any model that fits (including paid)
	for i := range ms.models {
		m := &ms.models[i]
		if m.ContextLength >= requiredContext {
			ms.logSelection("model auto-selected (paid)", m, requiredContext, tokenCount)

			return m
		}
	}

	// Nothing fits — return the largest model; caller will chunk
	if len(ms.models) > 0 {
		largest := &ms.models[len(ms.models)-1]
		ms.logSelection("no model fits, using largest for chunking", largest, requiredContext, tokenCount)

		return largest
	}

	return nil
}

func (ms *ModelSelector) logSelection(msg string, m *RankedModel, requiredContext int, tokenCount int) {
	ms.logger.Info(msg,
		zap.String("model", m.Name),
		zap.Int("context_length", m.ContextLength),
		zap.Int("required_context", requiredContext),
		zap.Int("content_tokens", tokenCount),
		zap.Bool("free", m.IsFree),
	)
}

// LargestContextLength returns the context length of the largest available model.
// This is used to determine the threshold above which chunking is required.
func (ms *ModelSelector) LargestContextLength() int {
	if len(ms.models) == 0 {
		return 0
	}

	return ms.models[len(ms.models)-1].ContextLength
}
