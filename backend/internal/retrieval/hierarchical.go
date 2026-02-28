package retrieval

import (
	"context"
	"fmt"
	"maps"
)

// EmbeddingProvider generates embedding vectors for text queries.
type EmbeddingProvider interface {
	GenerateEmbedding(ctx context.Context, text string) ([]float32, error)
}

// VectorSearchResult is a single result from a vector similarity search.
type VectorSearchResult struct {
	ID       string
	Score    float32
	Metadata map[string]any
}

// VectorSearcher performs approximate nearest-neighbour search.
// The filter map is passed directly to the underlying vector store (e.g. Qdrant).
// downsum's storage.VectorStore satisfies this interface via qdrantVectorSearchAdapter.
type VectorSearcher interface {
	Search(ctx context.Context, query []float32, topK int, filter map[string]any) ([]VectorSearchResult, error)
	// SearchWithShouldFilter performs search with an OR filter on a key.
	// baseFilter provides Must (AND) conditions; shouldKey/shouldValues provide
	// the Should (OR) conditions nested inside a Must block.
	SearchWithShouldFilter(ctx context.Context, query []float32, topK int,
		baseFilter map[string]any, shouldKey string, shouldValues []string) ([]VectorSearchResult, error)
}

// HierarchicalRetriever implements the L1 → L2 → L3 retrieval cascade.
//
// L1: search section-level chunks (level=1, top 20)
// L2: search paragraph-level chunks (level=2, top 30)
// L3: search sentence-level chunks (level=3, top 50)
//
// Chunks must be stored in the vector store with a "level" metadata field
// (1, 2, or 3) matching the values produced by pkg/chunker.
//
// If L2 returns no results, L1 results are promoted. If L3 returns no results,
// L2 results are promoted. This ensures the caller always receives the best
// available match even when deeper levels are sparsely populated.
type HierarchicalRetriever struct {
	store    VectorSearcher
	embedder EmbeddingProvider
}

// NewHierarchicalRetriever constructs a HierarchicalRetriever backed by the
// given vector store and embedding provider.
func NewHierarchicalRetriever(store VectorSearcher, embedder EmbeddingProvider) *HierarchicalRetriever {
	return &HierarchicalRetriever{store: store, embedder: embedder}
}

// Retrieve runs the full L1→L2→L3 cascade for the given source namespace and
// returns the final ranked chunks.
//
// sourceFilter is an optional additional filter (e.g. {"notebook_id": "abc"})
// that is merged with the level filter for each stage.
//
// Inter-level scoping: L2 is scoped to the top-8 content_ids from L1; L3 is
// scoped to the top-12 chunk IDs (by score) from L2, matched via parent_id.
// This avoids surfacing unrelated fine-grained chunks from the full corpus.
func (r *HierarchicalRetriever) Retrieve(ctx context.Context, query string, sourceFilter map[string]any) ([]RankedChunk, error) {
	queryVec, err := r.embedder.GenerateEmbedding(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("hierarchical.Retrieve: embed query: %w", err)
	}

	// L1: search section-level chunks.
	l1Results, err := r.store.Search(ctx, queryVec, 20, mergeFilter(sourceFilter, map[string]any{"level": 1}))
	if err != nil {
		return nil, fmt.Errorf("hierarchical.Retrieve: L1 search: %w", err)
	}
	if len(l1Results) == 0 {
		return nil, nil
	}

	// Extract top-8 unique content_ids from L1 for scoped L2 search.
	topContentIDs := topNUniqueValues(l1Results, "content_id", 8)

	// L2: search paragraph-level chunks, scoped to top L1 content_ids.
	l2Filter := mergeFilter(sourceFilter, map[string]any{"level": 2})
	var l2Results []VectorSearchResult
	if len(topContentIDs) > 0 {
		l2Results, err = r.store.SearchWithShouldFilter(ctx, queryVec, 30, l2Filter, "content_id", topContentIDs)
	} else {
		l2Results, err = r.store.Search(ctx, queryVec, 30, l2Filter)
	}
	if err != nil {
		return nil, fmt.Errorf("hierarchical.Retrieve: L2 search: %w", err)
	}
	if len(l2Results) == 0 {
		// Promote L1 results when the paragraph level is empty.
		return searchResultsToRanked(l1Results), nil
	}

	// Extract top-12 chunk IDs from L2 (by descending score) for scoped L3 search.
	topChunkIDs := topNIDs(l2Results, 12)

	// L3: search sentence-level chunks, scoped to top L2 chunk IDs via parent_id.
	l3Filter := mergeFilter(sourceFilter, map[string]any{"level": 3})
	var l3Results []VectorSearchResult
	if len(topChunkIDs) > 0 {
		l3Results, err = r.store.SearchWithShouldFilter(ctx, queryVec, 50, l3Filter, "parent_id", topChunkIDs)
	} else {
		l3Results, err = r.store.Search(ctx, queryVec, 50, l3Filter)
	}
	if err != nil {
		return nil, fmt.Errorf("hierarchical.Retrieve: L3 search: %w", err)
	}
	if len(l3Results) == 0 {
		// Promote L2 results when the sentence level is empty.
		return searchResultsToRanked(l2Results), nil
	}

	return searchResultsToRanked(l3Results), nil
}

// topNUniqueValues extracts up to n unique non-empty string values for the
// given metadata key, preserving the order of first occurrence (i.e. score order).
func topNUniqueValues(results []VectorSearchResult, key string, n int) []string {
	seen := make(map[string]struct{}, n)
	values := make([]string, 0, n)
	for _, r := range results {
		if r.Metadata == nil {
			continue
		}
		raw, ok := r.Metadata[key]
		if !ok {
			continue
		}
		s, ok := raw.(string)
		if !ok || s == "" {
			continue
		}
		if _, exists := seen[s]; exists {
			continue
		}
		seen[s] = struct{}{}
		values = append(values, s)
		if len(values) >= n {
			break
		}
	}
	return values
}

// topNIDs returns the IDs of the top n results (preserving score-descending order).
// If there are fewer than n results all IDs are returned.
func topNIDs(results []VectorSearchResult, n int) []string {
	if len(results) < n {
		n = len(results)
	}
	ids := make([]string, n)
	for i := 0; i < n; i++ {
		ids[i] = results[i].ID
	}
	return ids
}

// mergeFilter creates a new filter map that combines base and extra filters.
// Values in extra override values in base on key collision.
func mergeFilter(base, extra map[string]any) map[string]any {
	merged := make(map[string]any, len(base)+len(extra))
	maps.Copy(merged, base)
	maps.Copy(merged, extra)
	return merged
}

// searchResultsToRanked converts VectorSearchResults into RankedChunks,
// extracting metadata fields where available.
func searchResultsToRanked(results []VectorSearchResult) []RankedChunk {
	chunks := make([]RankedChunk, len(results))
	for i, res := range results {
		ch := Chunk{ID: res.ID}

		// Extract metadata fields if present.
		if res.Metadata != nil {
			if v, ok := res.Metadata["source_id"]; ok {
				ch.SourceID, _ = v.(string)
			}
			if v, ok := res.Metadata["level"]; ok {
				switch lv := v.(type) {
				case int:
					ch.Level = lv
				case int64:
					ch.Level = int(lv)
				case float64:
					ch.Level = int(lv)
				}
			}
			if v, ok := res.Metadata["char_start"]; ok {
				switch cs := v.(type) {
				case int:
					ch.CharStart = cs
				case int64:
					ch.CharStart = int(cs)
				case float64:
					ch.CharStart = int(cs)
				}
			}
			if v, ok := res.Metadata["char_end"]; ok {
				switch ce := v.(type) {
				case int:
					ch.CharEnd = ce
				case int64:
					ch.CharEnd = int(ce)
				case float64:
					ch.CharEnd = int(ce)
				}
			}
			if v, ok := res.Metadata["content"]; ok {
				ch.Content, _ = v.(string)
			}
		}

		chunks[i] = RankedChunk{
			Chunk: ch,
			Score: float64(res.Score),
		}
	}
	return chunks
}
