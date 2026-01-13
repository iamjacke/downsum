package service

import (
	"fmt"

	"github.com/Jacke/downsum/internal/config"
	"go.uber.org/zap"
)

// ProviderFactory creates AI provider instances based on configuration
type ProviderFactory struct {
	config *config.AIConfig
	logger *zap.Logger
	// Cached providers to avoid recreating them
	providers map[string]AIProvider
}

// NewProviderFactory creates a new provider factory instance
func NewProviderFactory(cfg *config.AIConfig, logger *zap.Logger) *ProviderFactory {
	return &ProviderFactory{
		config:    cfg,
		logger:    logger,
		providers: make(map[string]AIProvider),
	}
}

// GetProvider returns a provider instance for the given provider name
// Providers are cached after first creation
func (f *ProviderFactory) GetProvider(providerName string) (AIProvider, error) {
	// Check if provider is already cached
	if provider, exists := f.providers[providerName]; exists {
		return provider, nil
	}

	// Create new provider based on name
	var provider AIProvider
	var err error

	switch providerName {
	case "openai":
		provider, err = NewOpenAIProvider(f.config.OpenAI)
		if err != nil {
			return nil, fmt.Errorf("failed to create OpenAI provider: %w", err)
		}

	case "openrouter":
		provider, err = NewOpenRouterProvider(f.config.OpenRouter, f.logger)
		if err != nil {
			return nil, fmt.Errorf("failed to create OpenRouter provider: %w", err)
		}

	default:
		return nil, fmt.Errorf("unknown AI provider: %s (supported: openai, openrouter)", providerName)
	}

	// Cache the provider
	f.providers[providerName] = provider

	f.logger.Info("created AI provider instance",
		zap.String("provider", providerName),
	)

	return provider, nil
}

// GetDefaultProvider returns the default provider as configured
func (f *ProviderFactory) GetDefaultProvider() (AIProvider, error) {
	if f.config.DefaultProvider == "" {
		return nil, fmt.Errorf("no default AI provider configured")
	}

	return f.GetProvider(f.config.DefaultProvider)
}

// GetProviderForModel attempts to find which provider has the specified model
// This is useful when only a model name is provided without a provider
func (f *ProviderFactory) GetProviderForModel(modelName string) (AIProvider, error) {
	// Check OpenAI models
	for _, model := range f.config.OpenAI.Models {
		if model.Name == modelName {
			return f.GetProvider("openai")
		}
	}

	// Check OpenRouter models
	for _, model := range f.config.OpenRouter.Models {
		if model.Name == modelName {
			return f.GetProvider("openrouter")
		}
	}

	// Model not found in any provider, return default
	f.logger.Warn("model not found in any provider, using default",
		zap.String("model", modelName),
		zap.String("default_provider", f.config.DefaultProvider),
	)

	return f.GetDefaultProvider()
}

// ListAvailableModels returns all available models across all providers
func (f *ProviderFactory) ListAvailableModels() []ModelInfo {
	var models []ModelInfo

	// Add OpenAI models
	for _, model := range f.config.OpenAI.Models {
		models = append(models, ModelInfo{
			Name:          model.Name,
			Provider:      "openai",
			InputPrice:    model.InputPrice,
			OutputPrice:   model.OutputPrice,
			ContextLength: model.ContextLength,
		})
	}

	// Add OpenRouter models
	for _, model := range f.config.OpenRouter.Models {
		models = append(models, ModelInfo{
			Name:          model.Name,
			Provider:      "openrouter",
			InputPrice:    model.InputPrice,
			OutputPrice:   model.OutputPrice,
			ContextLength: model.ContextLength,
		})
	}

	return models
}
