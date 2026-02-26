// Package citation resolves chunk IDs into full Citation objects for RAG responses.
package citation

import (
	"context"
	"fmt"
)

// Citation represents a cited source chunk in an LLM response.
type Citation struct {
	// ChunkID is the unique identifier of the chunk.
	ChunkID string
	// SourceID is the parent source (subtitle / notebook source) identifier.
	SourceID string
	// Title is the human-readable title of the source.
	Title string
	// CharStart is the character offset within the source where the chunk starts.
	CharStart int
	// CharEnd is the character offset within the source where the chunk ends.
	CharEnd int
	// Snippet is a short preview of the chunk content (up to 200 chars).
	Snippet string
	// Score is the relevance score from retrieval (optional, may be 0).
	Score float64
}

// Chunk is the minimal chunk representation required by the Resolver.
type Chunk struct {
	ID       string
	SourceID string
	Content  string
}

// Source is metadata about a source document.
type Source struct {
	ID    string
	Title string
}

// Fetcher provides access to chunk content and source metadata.
type Fetcher interface {
	// GetChunksByIDs fetches multiple chunks by their IDs.
	GetChunksByIDs(ctx context.Context, ids []string) ([]Chunk, error)
	// GetSourceTitle fetches the human-readable title for a source ID.
	// If the title cannot be found, implementations should return the sourceID itself.
	GetSourceTitle(ctx context.Context, sourceID string) (string, error)
}

// Resolver resolves chunk IDs into Citation objects.
type Resolver struct {
	fetcher Fetcher
}

// NewResolver creates a new Resolver backed by the given Fetcher.
func NewResolver(fetcher Fetcher) *Resolver {
	return &Resolver{fetcher: fetcher}
}

const snippetMaxChars = 200

// Resolve fetches full chunk data for the given IDs and constructs Citations.
// Chunks are resolved in parallel with the source title lookup.
// If a chunk cannot be fetched it is silently skipped.
func (r *Resolver) Resolve(ctx context.Context, chunkIDs []string, scores map[string]float64) ([]Citation, error) {
	if len(chunkIDs) == 0 {
		return nil, nil
	}

	chunks, err := r.fetcher.GetChunksByIDs(ctx, chunkIDs)
	if err != nil {
		return nil, fmt.Errorf("citation.Resolve: fetch chunks: %w", err)
	}

	// Gather unique source IDs.
	sourceIDs := make(map[string]struct{}, len(chunks))
	for _, ch := range chunks {
		if ch.SourceID != "" {
			sourceIDs[ch.SourceID] = struct{}{}
		}
	}

	// Fetch titles for all sources.
	titles := make(map[string]string, len(sourceIDs))
	for sid := range sourceIDs {
		title, err := r.fetcher.GetSourceTitle(ctx, sid)
		if err != nil {
			title = sid // fallback to ID
		}
		titles[sid] = title
	}

	citations := make([]Citation, 0, len(chunks))
	for _, ch := range chunks {
		snippet := ch.Content
		if len(snippet) > snippetMaxChars {
			snippet = snippet[:snippetMaxChars] + "…"
		}

		score := 0.0
		if scores != nil {
			score = scores[ch.ID]
		}

		citations = append(citations, Citation{
			ChunkID:  ch.ID,
			SourceID: ch.SourceID,
			Title:    titles[ch.SourceID],
			Snippet:  snippet,
			Score:    score,
		})
	}

	return citations, nil
}
