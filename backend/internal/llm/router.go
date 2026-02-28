package llm

import (
	"context"
	"fmt"

	"go.uber.org/zap"
)

// TierFree, TierPro, TierEnterprise are the known user tiers.
const (
	TierFree       = "free"
	TierPro        = "pro"
	TierEnterprise = "enterprise"
)

// TierRules maps user tiers to provider names.
type TierRules struct {
	// Free maps to a cheaper/free provider (default: "openai").
	Free string
	// Pro maps to a high-quality provider (default: "anthropic").
	Pro string
	// Enterprise maps to the best provider (default: "anthropic").
	Enterprise string
}

// DefaultTierRules returns sensible routing defaults.
func DefaultTierRules() TierRules {
	return TierRules{
		Free:       "openai",
		Pro:        "anthropic",
		Enterprise: "anthropic",
	}
}

// Router routes LLM requests to the appropriate provider based on user tier.
type Router struct {
	providers map[string]Provider
	rules     TierRules
	logger    *zap.Logger
}

// RouterConfig holds the configuration for creating a Router.
type RouterConfig struct {
	Rules TierRules
	// Anthropic provider config (optional).
	Anthropic *AnthropicConfig
	// OpenAI provider config (optional).
	OpenAI *OpenAILLMConfig
	// Gemini provider config (optional).
	Gemini *GeminiLLMConfig
}

// NewRouter creates a new LLM Router with the given configuration.
// Only providers with non-nil config and non-empty API keys are registered.
func NewRouter(cfg RouterConfig, logger *zap.Logger) (*Router, error) {
	r := &Router{
		providers: make(map[string]Provider),
		rules:     cfg.Rules,
		logger:    logger,
	}

	// Register Anthropic provider if configured.
	if cfg.Anthropic != nil && cfg.Anthropic.APIKey != "" {
		p, err := NewAnthropicProvider(*cfg.Anthropic, logger)
		if err != nil {
			return nil, fmt.Errorf("failed to create anthropic provider: %w", err)
		}
		r.providers["anthropic"] = p
		logger.Info("LLM router: registered anthropic provider", zap.String("model", p.DefaultModel()))
	}

	// Register OpenAI provider if configured.
	if cfg.OpenAI != nil && cfg.OpenAI.APIKey != "" {
		p, err := NewOpenAILLMProvider(*cfg.OpenAI, logger)
		if err != nil {
			return nil, fmt.Errorf("failed to create openai llm provider: %w", err)
		}
		r.providers["openai"] = p
		logger.Info("LLM router: registered openai provider", zap.String("model", p.DefaultModel()))
	}

	// Register Gemini provider if configured.
	if cfg.Gemini != nil && cfg.Gemini.APIKey != "" {
		p, err := NewGeminiLLMProvider(*cfg.Gemini, logger)
		if err != nil {
			return nil, fmt.Errorf("failed to create gemini llm provider: %w", err)
		}
		r.providers["gemini"] = p
		logger.Info("LLM router: registered gemini provider", zap.String("model", p.DefaultModel()))
	}

	if len(r.providers) == 0 {
		return nil, fmt.Errorf("no LLM providers configured")
	}

	return r, nil
}

// Route returns the Provider for the given routing request.
// Uses selectProvider which considers tier, query type, and context size.
func (r *Router) Route(req RoutingRequest) (Provider, error) {
	p := r.selectProvider(req)
	if p == nil {
		return nil, fmt.Errorf("no LLM providers available for tier %q", req.Tier)
	}
	return p, nil
}

// RouteWithFallback returns a primary and fallback provider.
func (r *Router) RouteWithFallback(req RoutingRequest) (primary Provider, fallback Provider) {
	primary = r.selectProvider(req)
	for _, p := range r.providers {
		if p.Name() != primary.Name() {
			fallback = p
			break
		}
	}
	return
}

// selectProvider picks the best provider based on tier, query type, and context size.
func (r *Router) selectProvider(req RoutingRequest) Provider {
	// Rule 1: Free tier → cheapest (gemini if available, else openai)
	if req.Tier == TierFree {
		if p, ok := r.providers["gemini"]; ok {
			return p
		}
		return r.anyProvider()
	}
	// Rule 2: Large context (>80k tokens) → gemini (1M window)
	if req.ContextTokens > 80_000 {
		if p, ok := r.providers["gemini"]; ok {
			return p
		}
	}
	// Rule 3: Code/Math/Reasoning → openai
	switch req.QueryType {
	case QueryTypeCode, QueryTypeMath, QueryTypeReasoning:
		if p, ok := r.providers["openai"]; ok {
			return p
		}
	}
	// Rule 4: Default → anthropic (best grounding quality)
	if p, ok := r.providers["anthropic"]; ok {
		return p
	}
	// Final fallback: use tier-based rules
	target := r.providerForTier(req.Tier)
	if p, ok := r.providers[target]; ok {
		return p
	}
	return r.anyProvider()
}

// anyProvider returns any available provider.
func (r *Router) anyProvider() Provider {
	for _, p := range r.providers {
		return p
	}
	return nil
}

// Complete routes a chat request based on tier and executes the completion.
func (r *Router) Complete(ctx context.Context, routingReq RoutingRequest, chatReq ChatRequest) (ChatResponse, error) {
	provider, err := r.Route(routingReq)
	if err != nil {
		return ChatResponse{}, err
	}

	if routingReq.ModelOverride != "" {
		chatReq.ModelOverride = routingReq.ModelOverride
	}

	return provider.Complete(ctx, chatReq)
}

// HasProvider returns true if the named provider is registered.
func (r *Router) HasProvider(name string) bool {
	_, ok := r.providers[name]
	return ok
}

// providerForTier resolves the preferred provider name for a given tier.
func (r *Router) providerForTier(tier string) string {
	switch tier {
	case TierPro:
		return r.rules.Pro
	case TierEnterprise:
		return r.rules.Enterprise
	default: // TierFree or unknown
		return r.rules.Free
	}
}
