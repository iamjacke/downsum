package service

import (
	"context"
	"fmt"
	"sync"

	"github.com/Jacke/downsum/internal/config"
	"go.uber.org/zap"
)

// ProviderFactory creates AI provider instances based on configuration
// With resilience features (circuit breaker + retry) enabled by default
type ProviderFactory struct {
	config *config.AIConfig
	logger *zap.Logger

	// Cached providers to avoid recreating them
	providers map[string]AIProvider
	mu        sync.RWMutex

	// Resilience configuration
	resilienceEnabled bool
	resilientConfig   ResilientProviderConfig
	circuitBreakers   map[string]*CircuitBreaker
}

// NewProviderFactory creates a new provider factory instance
// By default, resilience (circuit breaker + retry) is enabled
func NewProviderFactory(cfg *config.AIConfig, logger *zap.Logger) *ProviderFactory {
	return &ProviderFactory{
		config:            cfg,
		logger:            logger,
		providers:         make(map[string]AIProvider),
		resilienceEnabled: true, // Resilience enabled by default
		resilientConfig:   DefaultResilientProviderConfig(),
		circuitBreakers:   make(map[string]*CircuitBreaker),
	}
}

// WithResilience sets the resilience configuration
func (f *ProviderFactory) WithResilience(enabled bool, config ResilientProviderConfig) *ProviderFactory {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.resilienceEnabled = enabled
	f.resilientConfig = config

	return f
}

// DisableResilience disables circuit breaker and retry logic
func (f *ProviderFactory) DisableResilience() *ProviderFactory {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.resilienceEnabled = false

	return f
}

// GetCircuitBreakerStats returns stats for all circuit breakers
func (f *ProviderFactory) GetCircuitBreakerStats() map[string]CircuitBreakerStats {
	f.mu.RLock()
	defer f.mu.RUnlock()

	stats := make(map[string]CircuitBreakerStats)
	for name, cb := range f.circuitBreakers {
		stats[name] = cb.Stats()
	}

	return stats
}

// ResetCircuitBreaker resets a specific provider's circuit breaker
func (f *ProviderFactory) ResetCircuitBreaker(providerName string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()

	if cb, exists := f.circuitBreakers[providerName]; exists {
		cb.Reset()
		return true
	}

	return false
}

// GetProvider returns a provider instance for the given provider name
// Providers are cached after first creation
// If resilience is enabled, providers are wrapped with circuit breaker and retry logic
func (f *ProviderFactory) GetProvider(providerName string) (AIProvider, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	// Check if provider is already cached
	if provider, exists := f.providers[providerName]; exists {
		return provider, nil
	}

	// Create new provider based on name
	var baseProvider AIProvider

	var err error

	switch providerName {
	case "openai":
		baseProvider, err = NewOpenAIProvider(f.config.OpenAI)
		if err != nil {
			return nil, fmt.Errorf("failed to create OpenAI provider: %w", err)
		}

	case "openrouter":
		baseProvider, err = NewOpenRouterProvider(f.config.OpenRouter, f.logger)
		if err != nil {
			return nil, fmt.Errorf("failed to create OpenRouter provider: %w", err)
		}

	default:
		return nil, fmt.Errorf("unknown AI provider: %s (supported: openai, openrouter)", providerName)
	}

	// Wrap with resilience if enabled
	provider := baseProvider

	if f.resilienceEnabled {
		// Determine fallback provider
		fallbackName := f.determineFallback(providerName)

		// Create circuit breaker for this provider
		cb := NewCircuitBreaker(providerName, f.resilientConfig.CircuitBreaker, f.logger)
		f.circuitBreakers[providerName] = cb

		// Create resilient wrapper
		resilientProvider := &resilientProviderWrapper{
			primary:        baseProvider,
			circuitBreaker: cb,
			retryConfig:    f.resilientConfig.Retry,
			logger:         f.logger,
			factory:        f,
			fallbackName:   fallbackName,
		}

		provider = resilientProvider

		f.logger.Info("created resilient AI provider",
			zap.String("provider", providerName),
			zap.String("fallback", fallbackName),
			zap.Int("max_retries", f.resilientConfig.Retry.MaxRetries),
			zap.Int("failure_threshold", f.resilientConfig.CircuitBreaker.FailureThreshold),
		)
	} else {
		f.logger.Info("created AI provider instance",
			zap.String("provider", providerName),
		)
	}

	// Cache the provider
	f.providers[providerName] = provider

	return provider, nil
}

// determineFallback returns the fallback provider name for a given provider
func (f *ProviderFactory) determineFallback(providerName string) string {
	switch providerName {
	case "openai":
		if f.config.OpenRouter.APIKey != "" {
			return "openrouter"
		}
	case "openrouter":
		if f.config.OpenAI.APIKey != "" {
			return "openai"
		}
	}

	return ""
}

// getBaseProvider returns the base (unwrapped) provider for fallback purposes
func (f *ProviderFactory) getBaseProvider(providerName string) (AIProvider, error) {
	switch providerName {
	case "openai":
		return NewOpenAIProvider(f.config.OpenAI)
	case "openrouter":
		return NewOpenRouterProvider(f.config.OpenRouter, f.logger)
	default:
		return nil, fmt.Errorf("unknown AI provider: %s", providerName)
	}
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
	models := make([]ModelInfo, 0, len(f.config.OpenAI.Models)+len(f.config.OpenRouter.Models))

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

// ============================================================================
// resilientProviderWrapper - internal wrapper with circuit breaker + retry
// ============================================================================

// resilientProviderWrapper wraps an AI provider with resilience features
type resilientProviderWrapper struct {
	primary        AIProvider
	fallback       AIProvider
	circuitBreaker *CircuitBreaker
	retryConfig    RetryConfig
	logger         *zap.Logger
	factory        *ProviderFactory
	fallbackName   string
}

// Ensure resilientProviderWrapper implements AIProvider
var _ AIProvider = (*resilientProviderWrapper)(nil)

// GenerateCompletion implements AIProvider with resilience
func (w *resilientProviderWrapper) GenerateCompletion(ctx context.Context, req *CompletionRequest) (*CompletionResponse, error) {
	// Check circuit breaker first
	if err := w.circuitBreaker.Allow(); err != nil {
		w.logger.Warn("circuit breaker open, trying fallback",
			zap.String("primary", w.primary.GetProviderName()),
			zap.String("fallback", w.fallbackName),
		)

		// Try fallback if available
		if w.fallbackName != "" {
			return w.tryFallback(ctx, req)
		}

		return nil, fmt.Errorf("circuit breaker open for %s and no fallback configured: %w",
			w.primary.GetProviderName(), err)
	}

	var (
		response *CompletionResponse
		lastErr  error
	)

	// Execute with retry
	err := ExecuteWithRetry(ctx, func(ctx context.Context) error {
		var err error

		response, err = w.primary.GenerateCompletion(ctx, req)

		return err
	}, w.retryConfig, w.logger, "generate_completion_"+w.primary.GetProviderName())
	if err != nil {
		lastErr = err

		w.circuitBreaker.RecordFailure()

		// Try fallback on failure if circuit opens
		if w.fallbackName != "" && w.circuitBreaker.State() == CircuitOpen {
			w.logger.Info("primary provider failed, trying fallback",
				zap.String("primary", w.primary.GetProviderName()),
				zap.String("fallback", w.fallbackName),
				zap.Error(err),
			)

			return w.tryFallback(ctx, req)
		}

		return nil, lastErr
	}

	w.circuitBreaker.RecordSuccess()

	return response, nil
}

// tryFallback attempts to use the fallback provider
func (w *resilientProviderWrapper) tryFallback(ctx context.Context, req *CompletionRequest) (*CompletionResponse, error) {
	if w.fallback == nil && w.factory != nil && w.fallbackName != "" {
		// Lazy load fallback provider (get base provider to avoid recursive wrapping)
		fallback, err := w.factory.getBaseProvider(w.fallbackName)
		if err != nil {
			return nil, fmt.Errorf("failed to get fallback provider %s: %w", w.fallbackName, err)
		}

		w.fallback = fallback
	}

	if w.fallback == nil {
		return nil, fmt.Errorf("no fallback provider available")
	}

	w.logger.Info("using fallback provider",
		zap.String("fallback", w.fallback.GetProviderName()),
	)

	// Execute fallback with retry (but no circuit breaker - it's already the fallback)
	var response *CompletionResponse

	err := ExecuteWithRetry(ctx, func(ctx context.Context) error {
		var err error

		response, err = w.fallback.GenerateCompletion(ctx, req)

		return err
	}, w.retryConfig, w.logger, "generate_completion_fallback_"+w.fallbackName)
	if err != nil {
		return nil, fmt.Errorf("fallback provider also failed: %w", err)
	}

	return response, nil
}

// GenerateCompletionStream delegates streaming to the primary provider.
// If the primary doesn't support streaming, it falls back to a non-streaming
// call and sends the full response as a single chunk.
func (w *resilientProviderWrapper) GenerateCompletionStream(ctx context.Context, req *CompletionRequest, chunks chan<- StreamChunk) error {
	if sp, ok := w.primary.(StreamingAIProvider); ok && sp.SupportsStreaming() {
		return sp.GenerateCompletionStream(ctx, req, chunks)
	}

	// Fallback: non-streaming call, send result as single chunk
	defer close(chunks)

	resp, err := w.GenerateCompletion(ctx, req)
	if err != nil {
		chunks <- StreamChunk{Error: err, Done: true}
		return err
	}

	chunks <- StreamChunk{
		Content:      resp.Content,
		Done:         true,
		FinishReason: resp.FinishReason,
		InputTokens:  resp.InputTokens,
		OutputTokens: resp.OutputTokens,
	}

	return nil
}

// SupportsStreaming returns true if the underlying primary provider supports streaming.
func (w *resilientProviderWrapper) SupportsStreaming() bool {
	if sp, ok := w.primary.(StreamingAIProvider); ok {
		return sp.SupportsStreaming()
	}

	return false
}

// Ensure resilientProviderWrapper implements StreamingAIProvider
var _ StreamingAIProvider = (*resilientProviderWrapper)(nil)

// GetModelInfo returns model info from the primary provider
func (w *resilientProviderWrapper) GetModelInfo(modelName string) (*ModelInfo, error) {
	return w.primary.GetModelInfo(modelName)
}

// GetProviderName returns the primary provider name
func (w *resilientProviderWrapper) GetProviderName() string {
	return w.primary.GetProviderName()
}
