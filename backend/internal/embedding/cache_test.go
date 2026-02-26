package embedding_test

import (
	"context"
	"testing"

	"github.com/Jacke/downsum/internal/embedding"
	"go.uber.org/zap"
)

// stubProvider is a minimal Provider for testing.
type stubProvider struct {
	dims  int
	calls int
}

func (s *stubProvider) GenerateEmbedding(_ context.Context, text string) ([]float32, error) {
	s.calls++
	// Return a predictable embedding: first 3 elements = len(text), 1.0, 2.0
	return []float32{float32(len(text)), 1.0, 2.0}, nil
}

func (s *stubProvider) GenerateEmbeddings(ctx context.Context, texts []string) ([][]float32, error) {
	results := make([][]float32, len(texts))
	for i, t := range texts {
		emb, err := s.GenerateEmbedding(ctx, t)
		if err != nil {
			return nil, err
		}
		results[i] = emb
	}
	return results, nil
}

func (s *stubProvider) GetDimensions() int    { return s.dims }
func (s *stubProvider) GetModel() string       { return "stub-model" }
func (s *stubProvider) GetProviderName() string { return "stub" }

// TestCachedProviderNoRedis verifies that CachedProvider without Redis
// falls through to the inner provider transparently.
func TestCachedProviderNoRedis(t *testing.T) {
	inner := &stubProvider{dims: 3}
	logger := zap.NewNop()

	cached := embedding.NewCachedProvider(inner, nil, logger)

	ctx := context.Background()
	emb, err := cached.GenerateEmbedding(ctx, "hello")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(emb) != 3 {
		t.Errorf("expected 3-dim embedding, got %d", len(emb))
	}
	if inner.calls != 1 {
		t.Errorf("expected 1 call, got %d", inner.calls)
	}

	// Second call should also hit inner (no caching without Redis).
	_, err = cached.GenerateEmbedding(ctx, "hello")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if inner.calls != 2 {
		t.Errorf("expected 2 calls, got %d", inner.calls)
	}
}

// TestSerializeDeserializeRoundtrip tests the internal serialization indirectly
// by running through the CachedProvider with a nil Redis (no serialization happens).
func TestCachedProviderBatchNoRedis(t *testing.T) {
	inner := &stubProvider{dims: 3}
	logger := zap.NewNop()
	cached := embedding.NewCachedProvider(inner, nil, logger)

	ctx := context.Background()
	texts := []string{"hello", "world", "foo"}
	results, err := cached.GenerateEmbeddings(ctx, texts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(results) != len(texts) {
		t.Errorf("expected %d results, got %d", len(texts), len(results))
	}
	for i, emb := range results {
		if len(emb) != 3 {
			t.Errorf("result[%d]: expected 3-dim, got %d", i, len(emb))
		}
	}
}
