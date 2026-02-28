package storage

import (
	"context"
)

// VectorItem represents an item to be stored in the vector database
type VectorItem struct {
	ID       string                 `json:"id"`
	Vector   []float32              `json:"vector"`
	Metadata map[string]interface{} `json:"metadata"`
}

// SearchResult represents a search result from the vector database
type SearchResult struct {
	ID       string                 `json:"id"`
	Score    float32                `json:"score"`
	Metadata map[string]interface{} `json:"metadata"`
}

// VectorStore defines the interface for vector database operations
type VectorStore interface {
	// Initialize creates the collection if it doesn't exist
	Initialize(ctx context.Context) error

	// Upsert stores or updates a single vector
	Upsert(ctx context.Context, item VectorItem) error

	// BatchUpsert stores or updates multiple vectors
	BatchUpsert(ctx context.Context, items []VectorItem) error

	// Delete removes a vector by ID
	Delete(ctx context.Context, id string) error

	// DeleteByFilter removes vectors matching a filter
	DeleteByFilter(ctx context.Context, filter map[string]interface{}) error

	// Search performs a similarity search
	Search(ctx context.Context, query []float32, topK int, filter map[string]interface{}) ([]SearchResult, error)

	// SearchWithShouldFilter performs similarity search with an OR filter on a key.
	// The baseFilter contains Must conditions, and shouldKey/shouldValues create
	// OR (Should) conditions for the given key.
	SearchWithShouldFilter(ctx context.Context, query []float32, topK int,
		baseFilter map[string]interface{}, shouldKey string, shouldValues []string) ([]SearchResult, error)

	// Get retrieves a vector by ID
	Get(ctx context.Context, id string) (*VectorItem, error)

	// Close closes the connection to the vector database
	Close() error
}
