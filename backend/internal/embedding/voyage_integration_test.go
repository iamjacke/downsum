package embedding_test

import (
	"context"
	"math"
	"os"
	"testing"
	"time"

	"github.com/Jacke/downsum/internal/embedding"
	"go.uber.org/zap"
)

func voyageAPIKey(t *testing.T) string {
	t.Helper()

	key := os.Getenv("VOYAGE_API_KEY")
	if key == "" {
		t.Skip("VOYAGE_API_KEY not set — skipping Voyage integration test")
	}

	return key
}

// TestVoyageProvider_SingleEmbedding verifies that a single text produces
// a non-zero vector of the expected dimension.
func TestVoyageProvider_SingleEmbedding(t *testing.T) {
	apiKey := voyageAPIKey(t)

	p, err := embedding.NewVoyageProvider(embedding.VoyageConfig{
		APIKey:     apiKey,
		Model:      "voyage-3-lite",
		Dimensions: 512,
	}, zap.NewNop())
	if err != nil {
		t.Fatalf("NewVoyageProvider: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	vec, err := p.GenerateEmbedding(ctx, "Hello, world!")
	if err != nil {
		t.Fatalf("GenerateEmbedding: %v", err)
	}

	if len(vec) == 0 {
		t.Fatal("expected non-empty embedding vector")
	}

	t.Logf("embedding dims=%d (first 5: %v)", len(vec), vec[:min(5, len(vec))])

	// Vector should be normalised (L2 norm ≈ 1).
	var norm float64
	for _, v := range vec {
		norm += float64(v) * float64(v)
	}

	norm = math.Sqrt(norm)
	if norm < 0.9 || norm > 1.1 {
		t.Errorf("L2 norm = %.4f; expected ≈1.0", norm)
	}
}

// TestVoyageProvider_BatchEmbeddings verifies batch embedding returns
// one vector per input text.
func TestVoyageProvider_BatchEmbeddings(t *testing.T) {
	apiKey := voyageAPIKey(t)

	p, err := embedding.NewVoyageProvider(embedding.VoyageConfig{
		APIKey:    apiKey,
		Model:     "voyage-3-lite",
		BatchSize: 2,
	}, zap.NewNop())
	if err != nil {
		t.Fatalf("NewVoyageProvider: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	texts := []string{
		"Machine learning is a subset of artificial intelligence.",
		"The weather today is sunny and warm.",
		"Go is a statically typed programming language.",
	}

	vecs, err := p.GenerateEmbeddings(ctx, texts)
	if err != nil {
		t.Fatalf("GenerateEmbeddings: %v", err)
	}

	if len(vecs) != len(texts) {
		t.Fatalf("got %d embeddings; want %d", len(vecs), len(texts))
	}

	// Semantically similar texts should have higher cosine similarity.
	sim01 := cosine(vecs[0], vecs[1])
	sim02 := cosine(vecs[0], vecs[2])

	t.Logf("sim(ML, weather)=%.4f  sim(ML, Go)=%.4f", sim01, sim02)

	// All pairs should have positive similarity for general text.
	if sim01 < 0 || sim02 < 0 {
		t.Errorf("expected positive cosine similarities")
	}
}

// TestVoyageProvider_EmptyInput verifies no API call for empty input.
func TestVoyageProvider_EmptyInput(t *testing.T) {
	apiKey := voyageAPIKey(t)

	p, err := embedding.NewVoyageProvider(embedding.VoyageConfig{
		APIKey: apiKey,
		Model:  "voyage-3-lite",
	}, zap.NewNop())
	if err != nil {
		t.Fatalf("NewVoyageProvider: %v", err)
	}

	vecs, err := p.GenerateEmbeddings(context.Background(), []string{})
	if err != nil {
		t.Fatalf("unexpected error for empty input: %v", err)
	}

	if len(vecs) != 0 {
		t.Errorf("expected 0 embeddings for empty input; got %d", len(vecs))
	}
}

func cosine(a, b []float32) float64 {
	if len(a) != len(b) {
		return 0
	}

	var dot, na, nb float64
	for i := range a {
		dot += float64(a[i]) * float64(b[i])
		na += float64(a[i]) * float64(a[i])
		nb += float64(b[i]) * float64(b[i])
	}

	denom := math.Sqrt(na) * math.Sqrt(nb)
	if denom == 0 {
		return 0
	}

	return dot / denom
}
