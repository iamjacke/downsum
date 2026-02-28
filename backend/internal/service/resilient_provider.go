package service

import (
	"context"
	"fmt"

	"go.uber.org/zap"
)

// ResilientProviderConfig holds configuration for the resilient provider
type ResilientProviderConfig struct {
	CircuitBreaker CircuitBreakerConfig
	Retry          RetryConfig
	// FallbackProvider is used when primary provider's circuit is open
	FallbackProviderName string
}

// DefaultResilientProviderConfig returns sensible defaults
func DefaultResilientProviderConfig() ResilientProviderConfig {
	return ResilientProviderConfig{
		CircuitBreaker:       DefaultCircuitBreakerConfig(),
		Retry:                DefaultRetryConfig(),
		FallbackProviderName: "",
	}
}

// ResilientProvider wraps an AI provider with circuit breaker and retry logic
type ResilientProvider struct {
	primary         AIProvider
	fallback        AIProvider
	circuitBreaker  *CircuitBreaker
	retryConfig     RetryConfig
	logger          *zap.Logger
	providerFactory *ProviderFactory
	fallbackName    string
}

// NewResilientProvider creates a new resilient provider wrapper
func NewResilientProvider(
	primary AIProvider,
	config ResilientProviderConfig,
	providerFactory *ProviderFactory,
	logger *zap.Logger,
) *ResilientProvider {
	cb := NewCircuitBreaker(
		primary.GetProviderName(),
		config.CircuitBreaker,
		logger,
	)

	return &ResilientProvider{
		primary:         primary,
		circuitBreaker:  cb,
		retryConfig:     config.Retry,
		logger:          logger,
		providerFactory: providerFactory,
		fallbackName:    config.FallbackProviderName,
	}
}

// GenerateCompletion generates a completion with resilience features
func (rp *ResilientProvider) GenerateCompletion(ctx context.Context, req *CompletionRequest) (*CompletionResponse, error) {
	// Check circuit breaker
	if err := rp.circuitBreaker.Allow(); err != nil {
		rp.logger.Warn("circuit breaker open, trying fallback",
			zap.String("primary", rp.primary.GetProviderName()),
			zap.String("fallback", rp.fallbackName),
		)

		// Try fallback if available
		if rp.fallbackName != "" {
			return rp.tryFallback(ctx, req)
		}

		return nil, fmt.Errorf("circuit breaker open for %s and no fallback configured: %w",
			rp.primary.GetProviderName(), err)
	}

	var (
		response *CompletionResponse
		lastErr  error
	)

	// Execute with retry
	err := ExecuteWithRetry(ctx, func(ctx context.Context) error {
		var err error

		response, err = rp.primary.GenerateCompletion(ctx, req)

		return err
	}, rp.retryConfig, rp.logger, "generate_completion")
	if err != nil {
		lastErr = err

		rp.circuitBreaker.RecordFailure()

		// Try fallback on failure
		if rp.fallbackName != "" && rp.circuitBreaker.State() == CircuitOpen {
			rp.logger.Info("primary provider failed, trying fallback",
				zap.String("primary", rp.primary.GetProviderName()),
				zap.String("fallback", rp.fallbackName),
				zap.Error(err),
			)

			return rp.tryFallback(ctx, req)
		}

		return nil, lastErr
	}

	rp.circuitBreaker.RecordSuccess()

	return response, nil
}

// tryFallback attempts to use the fallback provider
func (rp *ResilientProvider) tryFallback(ctx context.Context, req *CompletionRequest) (*CompletionResponse, error) {
	if rp.fallback == nil && rp.providerFactory != nil {
		// Lazy load fallback provider
		fallback, err := rp.providerFactory.GetProvider(rp.fallbackName)
		if err != nil {
			return nil, fmt.Errorf("failed to get fallback provider %s: %w", rp.fallbackName, err)
		}

		rp.fallback = fallback
	}

	if rp.fallback == nil {
		return nil, fmt.Errorf("no fallback provider available")
	}

	rp.logger.Info("using fallback provider",
		zap.String("fallback", rp.fallback.GetProviderName()),
	)

	// Execute fallback with retry (but no circuit breaker - it's already the fallback)
	var response *CompletionResponse

	err := ExecuteWithRetry(ctx, func(ctx context.Context) error {
		var err error

		response, err = rp.fallback.GenerateCompletion(ctx, req)

		return err
	}, rp.retryConfig, rp.logger, "generate_completion_fallback")
	if err != nil {
		return nil, fmt.Errorf("fallback provider also failed: %w", err)
	}

	return response, nil
}

// GetModelInfo returns model info from the primary provider
func (rp *ResilientProvider) GetModelInfo(modelName string) (*ModelInfo, error) {
	return rp.primary.GetModelInfo(modelName)
}

// GetProviderName returns the primary provider name
func (rp *ResilientProvider) GetProviderName() string {
	return rp.primary.GetProviderName()
}

// CircuitBreakerStats returns the circuit breaker statistics
func (rp *ResilientProvider) CircuitBreakerStats() CircuitBreakerStats {
	return rp.circuitBreaker.Stats()
}

// ResetCircuitBreaker resets the circuit breaker to closed state
func (rp *ResilientProvider) ResetCircuitBreaker() {
	rp.circuitBreaker.Reset()
}

// ============================================================================
// ResilientProviderFactory wraps ProviderFactory with resilience
// ============================================================================

// ResilientProviderFactory creates resilient AI providers
type ResilientProviderFactory struct {
	innerFactory *ProviderFactory
	config       ResilientProviderConfig
	logger       *zap.Logger
	providers    map[string]*ResilientProvider
}

// NewResilientProviderFactory creates a new resilient provider factory
func NewResilientProviderFactory(
	innerFactory *ProviderFactory,
	config ResilientProviderConfig,
	logger *zap.Logger,
) *ResilientProviderFactory {
	return &ResilientProviderFactory{
		innerFactory: innerFactory,
		config:       config,
		logger:       logger,
		providers:    make(map[string]*ResilientProvider),
	}
}

// GetProvider returns a resilient provider for the given name
func (f *ResilientProviderFactory) GetProvider(providerName string) (AIProvider, error) {
	// Check cache
	if rp, exists := f.providers[providerName]; exists {
		return rp, nil
	}

	// Get underlying provider
	provider, err := f.innerFactory.GetProvider(providerName)
	if err != nil {
		return nil, err
	}

	// Determine fallback
	config := f.config
	if providerName == "openai" && config.FallbackProviderName == "" {
		config.FallbackProviderName = "openrouter"
	} else if providerName == "openrouter" && config.FallbackProviderName == "" {
		config.FallbackProviderName = "openai"
	}

	// Wrap with resilience
	resilientProvider := NewResilientProvider(provider, config, f.innerFactory, f.logger)
	f.providers[providerName] = resilientProvider

	f.logger.Info("created resilient AI provider",
		zap.String("provider", providerName),
		zap.String("fallback", config.FallbackProviderName),
	)

	return resilientProvider, nil
}

// GetDefaultProvider returns the resilient default provider
func (f *ResilientProviderFactory) GetDefaultProvider() (AIProvider, error) {
	provider, err := f.innerFactory.GetDefaultProvider()
	if err != nil {
		return nil, err
	}

	return f.GetProvider(provider.GetProviderName())
}

// GetProviderForModel returns a resilient provider for the given model
func (f *ResilientProviderFactory) GetProviderForModel(modelName string) (AIProvider, error) {
	provider, err := f.innerFactory.GetProviderForModel(modelName)
	if err != nil {
		return nil, err
	}

	return f.GetProvider(provider.GetProviderName())
}

// ListAvailableModels returns all available models
func (f *ResilientProviderFactory) ListAvailableModels() []ModelInfo {
	return f.innerFactory.ListAvailableModels()
}

// GetCircuitBreakerStats returns stats for all circuit breakers
func (f *ResilientProviderFactory) GetCircuitBreakerStats() map[string]CircuitBreakerStats {
	stats := make(map[string]CircuitBreakerStats)
	for name, rp := range f.providers {
		stats[name] = rp.CircuitBreakerStats()
	}

	return stats
}
