// Package embedding provides a standalone embedding provider interface and
// implementations with optional Redis-backed caching.
package embedding

import "context"

// Provider is the canonical interface for generating text embeddings.
type Provider interface {
	// GenerateEmbedding generates an embedding vector for a single text.
	GenerateEmbedding(ctx context.Context, text string) ([]float32, error)
	// GenerateEmbeddings generates embeddings for multiple texts in a batch.
	GenerateEmbeddings(ctx context.Context, texts []string) ([][]float32, error)
	// GetDimensions returns the embedding dimensionality.
	GetDimensions() int
	// GetModel returns the model name used for embeddings.
	GetModel() string
	// GetProviderName returns a short label for the provider (e.g. "voyage").
	GetProviderName() string
}
