package reranker

import "context"

// highConfidenceThreshold is the initial retrieval score above which
// AdaptiveReranker skips the expensive cross-encoder call.
// A score of 0.95 or higher indicates the vector search is already highly
// confident, making reranking unlikely to change the top result.
const highConfidenceThreshold = 0.95

// AdaptiveReranker wraps a Reranker and short-circuits the cross-encoder call
// when the top retrieval candidate already has a very high similarity score.
// This trades a small accuracy risk for significant latency and cost savings
// in the common case where the top document is an obvious match.
type AdaptiveReranker struct {
	primary   Reranker
	threshold float64
}

// NewAdaptiveReranker wraps primary with adaptive skip logic using the default
// high-confidence threshold (0.95).
func NewAdaptiveReranker(primary Reranker) *AdaptiveReranker {
	return &AdaptiveReranker{primary: primary, threshold: highConfidenceThreshold}
}

// Rerank returns the top topK documents, either from a fast pass-through (when
// docs[0].Score > threshold) or from the underlying cross-encoder reranker.
//
// When the pass-through path is taken, RerankScore is set to the original
// retrieval Score so callers always have a valid RerankScore field.
func (a *AdaptiveReranker) Rerank(ctx context.Context, query string, docs []Document, topK int) ([]RankedDocument, error) {
	if len(docs) == 0 {
		return nil, nil
	}

	// Fast path: top candidate already above the confidence threshold.
	if docs[0].Score > a.threshold {
		n := topK
		if n > len(docs) {
			n = len(docs)
		}
		ranked := make([]RankedDocument, n)
		for i := range ranked {
			ranked[i] = RankedDocument{
				Document:    docs[i],
				RerankScore: docs[i].Score,
				Rank:        i + 1,
			}
		}
		return ranked, nil
	}

	// Slow path: delegate to the cross-encoder reranker.
	return a.primary.Rerank(ctx, query, docs, topK)
}
