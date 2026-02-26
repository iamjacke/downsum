// Package reranker provides cross-encoder reranking for retrieved documents.
package reranker

import "context"

// Document is a retrieval candidate passed to the reranker.
type Document struct {
	ID      string  // chunk UUID as string
	Content string
	Score   float64 // initial retrieval score
}

// RankedDocument is a Document decorated with the reranker's cross-encoder score.
type RankedDocument struct {
	Document
	RerankScore float64
	Rank        int
}

// Reranker is the interface for cross-encoder reranking.
type Reranker interface {
	Rerank(ctx context.Context, query string, docs []Document, topK int) ([]RankedDocument, error)
}
