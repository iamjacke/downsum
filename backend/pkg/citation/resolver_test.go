package citation_test

import (
	"context"
	"testing"

	"github.com/Jacke/downsum/pkg/citation"
)

type stubFetcher struct {
	chunks []citation.Chunk
	titles map[string]string
}

func (s *stubFetcher) GetChunksByIDs(_ context.Context, ids []string) ([]citation.Chunk, error) {
	var result []citation.Chunk
	idSet := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		idSet[id] = struct{}{}
	}
	for _, ch := range s.chunks {
		if _, ok := idSet[ch.ID]; ok {
			result = append(result, ch)
		}
	}
	return result, nil
}

func (s *stubFetcher) GetSourceTitle(_ context.Context, sourceID string) (string, error) {
	if t, ok := s.titles[sourceID]; ok {
		return t, nil
	}
	return sourceID, nil
}

func TestResolve(t *testing.T) {
	fetcher := &stubFetcher{
		chunks: []citation.Chunk{
			{ID: "c1", SourceID: "s1", Content: "Hello world"},
			{ID: "c2", SourceID: "s1", Content: "Another chunk"},
		},
		titles: map[string]string{"s1": "My Video"},
	}

	resolver := citation.NewResolver(fetcher)
	ctx := context.Background()

	cits, err := resolver.Resolve(ctx, []string{"c1", "c2"}, map[string]float64{"c1": 0.9, "c2": 0.7})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(cits) != 2 {
		t.Fatalf("expected 2 citations, got %d", len(cits))
	}
	for _, c := range cits {
		if c.Title != "My Video" {
			t.Errorf("expected title 'My Video', got %q", c.Title)
		}
		if c.SourceID != "s1" {
			t.Errorf("expected source ID 's1', got %q", c.SourceID)
		}
	}
}

func TestResolveEmpty(t *testing.T) {
	fetcher := &stubFetcher{}
	resolver := citation.NewResolver(fetcher)
	cits, err := resolver.Resolve(context.Background(), nil, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(cits) != 0 {
		t.Errorf("expected 0 citations, got %d", len(cits))
	}
}

func TestResolveSnippetTruncation(t *testing.T) {
	longContent := make([]byte, 300)
	for i := range longContent {
		longContent[i] = 'a'
	}

	fetcher := &stubFetcher{
		chunks: []citation.Chunk{
			{ID: "c1", SourceID: "s1", Content: string(longContent)},
		},
	}
	resolver := citation.NewResolver(fetcher)
	cits, err := resolver.Resolve(context.Background(), []string{"c1"}, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(cits) == 0 {
		t.Fatal("expected at least one citation")
	}
	// Snippet should be truncated to 200 chars + ellipsis
	if len([]rune(cits[0].Snippet)) > 205 {
		t.Errorf("snippet too long: %d chars", len(cits[0].Snippet))
	}
}
