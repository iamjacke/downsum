package reranker_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/Jacke/downsum/internal/reranker"
)

func voyageAPIKey(t *testing.T) string {
	t.Helper()

	key := os.Getenv("VOYAGE_API_KEY")
	if key == "" {
		t.Skip("VOYAGE_API_KEY not set — skipping Voyage integration test")
	}

	return key
}

// TestVoyageReranker_Basic verifies that the Voyage reranker returns
// documents ordered by relevance to the query.
func TestVoyageReranker_Basic(t *testing.T) {
	apiKey := voyageAPIKey(t)

	r := reranker.NewVoyageReranker(reranker.VoyageRerankerConfig{
		APIKey: apiKey,
		Model:  "rerank-2",
	})

	docs := []reranker.Document{
		{ID: "weather", Content: "The forecast calls for sunny skies and temperatures around 25°C."},
		{ID: "go-lang", Content: "Go is a compiled, statically typed language designed at Google."},
		{ID: "cooking", Content: "Preheat the oven to 180°C and bake for 25 minutes."},
		{ID: "go-conc", Content: "Goroutines and channels make concurrent programming easy in Go."},
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	ranked, err := r.Rerank(ctx, "How does Go handle concurrency?", docs, 3)
	if err != nil {
		t.Fatalf("Rerank: %v", err)
	}

	if len(ranked) == 0 {
		t.Fatal("expected at least 1 ranked result")
	}

	if len(ranked) > 3 {
		t.Errorf("asked for top 3, got %d", len(ranked))
	}

	// The top result should be about Go concurrency.
	top := ranked[0]
	t.Logf("top result: id=%s score=%.4f content=%q", top.ID, top.RerankScore, top.Content[:50])

	if top.ID != "go-conc" && top.ID != "go-lang" {
		t.Errorf("expected a Go-related doc at top, got %q", top.ID)
	}

	// Scores should be in descending order.
	for i := 1; i < len(ranked); i++ {
		if ranked[i].RerankScore > ranked[i-1].RerankScore {
			t.Errorf("results not in descending order: [%d]=%.4f > [%d]=%.4f",
				i, ranked[i].RerankScore, i-1, ranked[i-1].RerankScore)
		}
	}

	// Log all results for inspection.
	for i, rd := range ranked {
		t.Logf("  [%d] id=%s rank=%d score=%.4f", i, rd.ID, rd.Rank, rd.RerankScore)
	}
}

// TestVoyageReranker_EmptyDocs verifies nil return for empty input.
func TestVoyageReranker_EmptyDocs(t *testing.T) {
	apiKey := voyageAPIKey(t)

	r := reranker.NewVoyageReranker(reranker.VoyageRerankerConfig{
		APIKey: apiKey,
		Model:  "rerank-2",
	})

	ranked, err := r.Rerank(context.Background(), "any query", nil, 5)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if ranked != nil {
		t.Errorf("expected nil for empty docs; got %d results", len(ranked))
	}
}

// TestVoyageReranker_SingleDoc verifies single-document reranking.
func TestVoyageReranker_SingleDoc(t *testing.T) {
	apiKey := voyageAPIKey(t)

	r := reranker.NewVoyageReranker(reranker.VoyageRerankerConfig{
		APIKey: apiKey,
		Model:  "rerank-2",
	})

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	docs := []reranker.Document{
		{ID: "only", Content: "Go channels provide safe communication between goroutines."},
	}

	ranked, err := r.Rerank(ctx, "concurrency in Go", docs, 1)
	if err != nil {
		t.Fatalf("Rerank single doc: %v", err)
	}

	if len(ranked) != 1 {
		t.Fatalf("expected 1 result; got %d", len(ranked))
	}

	if ranked[0].ID != "only" {
		t.Errorf("wrong document returned: %q", ranked[0].ID)
	}

	t.Logf("single doc score=%.4f", ranked[0].RerankScore)
}
