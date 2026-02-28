package source

import (
	"context"
	"fmt"
	"sync"
)

// Registry manages registered content sources.
type Registry struct {
	sources map[SourceType]Source
	mu      sync.RWMutex
}

// NewRegistry creates a new source registry.
func NewRegistry() *Registry {
	return &Registry{
		sources: make(map[SourceType]Source),
	}
}

// Register registers a source.
func (r *Registry) Register(source Source) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.sources[source.Type()] = source
}

// Get returns a source by type.
func (r *Registry) Get(sourceType SourceType) (Source, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	source, ok := r.sources[sourceType]
	if !ok {
		return nil, fmt.Errorf("source type not registered: %s", sourceType)
	}

	return source, nil
}

// GetAll returns all registered sources.
func (r *Registry) GetAll() []Source {
	r.mu.RLock()
	defer r.mu.RUnlock()

	sources := make([]Source, 0, len(r.sources))
	for _, s := range r.sources {
		sources = append(sources, s)
	}

	return sources
}

// DetectSourceType attempts to detect the source type from input.
func (r *Registry) DetectSourceType(input string) (SourceType, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	// Try each source's validation
	for sourceType, source := range r.sources {
		if err := source.Validate(input); err == nil {
			return sourceType, nil
		}
	}

	return "", fmt.Errorf("unable to detect source type for input: %s", input)
}

// Fetch fetches content using the appropriate source.
func (r *Registry) Fetch(ctx context.Context, sourceType SourceType, input string, opts FetchOptions) (*RawContent, error) {
	source, err := r.Get(sourceType)
	if err != nil {
		return nil, err
	}

	if err := source.Validate(input); err != nil {
		return nil, err
	}

	return source.Fetch(ctx, input, opts)
}

// Extract extracts content using the appropriate source.
func (r *Registry) Extract(ctx context.Context, raw *RawContent) (*ExtractedContent, error) {
	source, err := r.Get(raw.SourceType)
	if err != nil {
		return nil, err
	}

	return source.Extract(ctx, raw)
}

// IsAvailable checks if a source is available.
func (r *Registry) IsAvailable(ctx context.Context, sourceType SourceType, input string) (bool, error) {
	source, err := r.Get(sourceType)
	if err != nil {
		return false, err
	}

	return source.IsAvailable(ctx, input)
}

// DefaultRegistry creates a registry with all default sources.
// contentService can be nil for non-YouTube sources.
func DefaultRegistry(storagePath string, contentService ContentServicePort) *Registry {
	registry := NewRegistry()

	registry.Register(NewYouTubeSource(contentService))
	registry.Register(NewPDFSource(storagePath))
	registry.Register(NewTXTSource())
	registry.Register(NewURLSource())

	return registry
}
