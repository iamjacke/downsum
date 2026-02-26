package retrieval

import (
	"context"
	"sort"
)

const rrfK = 60 // standard RRF constant

// DenseSearcher retrieves chunks using vector similarity for a given query.
type DenseSearcher interface {
	Search(ctx context.Context, query string, topK int) ([]RankedChunk, error)
}

// HybridSearch combines dense vector results with BM25 keyword results via
// Reciprocal Rank Fusion (RRF).
type HybridSearch struct {
	dense DenseSearcher
	bm25  *BM25Index
}

// NewHybridSearch constructs a HybridSearch from a dense retriever and a
// pre-built BM25 index.
func NewHybridSearch(dense DenseSearcher, bm25 *BM25Index) *HybridSearch {
	return &HybridSearch{dense: dense, bm25: bm25}
}

// Search runs both retrievers and fuses their results via RRF.
// topK controls the maximum number of results returned.
func (h *HybridSearch) Search(ctx context.Context, query string, topK int) ([]RankedChunk, error) {
	denseResults, err := h.dense.Search(ctx, query, topK*3)
	if err != nil {
		return nil, err
	}

	bm25Results := h.bm25.Search(query, topK*3)

	return RRFFuse(denseResults, bm25Results, topK), nil
}

// RRFFuse merges two ranked lists using Reciprocal Rank Fusion.
// Returns at most topK results sorted by combined RRF score descending.
// Either list may be nil or empty.
func RRFFuse(listA, listB []RankedChunk, topK int) []RankedChunk {
	scores := make(map[string]float64)
	chunkMap := make(map[string]Chunk)

	addList := func(list []RankedChunk) {
		for rank, rc := range list {
			id := rc.Chunk.ID
			scores[id] += 1.0 / float64(rrfK+rank+1)
			chunkMap[id] = rc.Chunk
		}
	}

	addList(listA)
	addList(listB)

	type scored struct {
		id    string
		score float64
	}
	ranked := make([]scored, 0, len(scores))
	for id, score := range scores {
		ranked = append(ranked, scored{id, score})
	}
	sort.Slice(ranked, func(i, j int) bool {
		return ranked[i].score > ranked[j].score
	})

	n := topK
	if n > len(ranked) {
		n = len(ranked)
	}
	result := make([]RankedChunk, n)
	for i := range result {
		result[i] = RankedChunk{
			Chunk: chunkMap[ranked[i].id],
			Score: ranked[i].score,
		}
	}
	return result
}
