package service

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestEmbeddingCache_BasicOperations(t *testing.T) {
	logger := zap.NewNop()
	cache := NewEmbeddingCache(100, time.Hour, logger)

	defer cache.Close()

	// Test Set and Get
	text := "hello world"
	embedding := []float32{0.1, 0.2, 0.3, 0.4, 0.5}

	cache.Set(text, embedding)

	got, ok := cache.Get(text)
	require.True(t, ok, "should find cached embedding")
	assert.Equal(t, embedding, got)

	// Test miss
	_, ok = cache.Get("not cached")
	assert.False(t, ok, "should not find uncached embedding")
}

func TestEmbeddingCache_TTLExpiration(t *testing.T) {
	logger := zap.NewNop()
	cache := NewEmbeddingCache(100, 50*time.Millisecond, logger)

	defer cache.Close()

	text := "test text"
	embedding := []float32{1.0, 2.0, 3.0}

	cache.Set(text, embedding)

	// Should be found immediately
	_, ok := cache.Get(text)
	require.True(t, ok, "should find cached embedding immediately")

	// Wait for expiration
	time.Sleep(100 * time.Millisecond)

	// Should be expired
	_, ok = cache.Get(text)
	assert.False(t, ok, "should not find expired embedding")
}

func TestEmbeddingCache_MaxSize(t *testing.T) {
	logger := zap.NewNop()

	cache := NewEmbeddingCache(3, time.Hour, logger)

	defer cache.Close()

	// Add 4 items to a cache with max size 3
	for i := 0; i < 4; i++ {
		cache.Set(string(rune('a'+i)), []float32{float32(i)})
	}

	// At least one should be evicted
	found := 0

	for i := 0; i < 4; i++ {
		if _, ok := cache.Get(string(rune('a' + i))); ok {
			found++
		}
	}

	assert.LessOrEqual(t, found, 3, "should have at most 3 items due to max size")
}

func TestEmbeddingCache_GetMulti(t *testing.T) {
	logger := zap.NewNop()
	cache := NewEmbeddingCache(100, time.Hour, logger)

	defer cache.Close()

	// Cache some embeddings
	cache.Set("text1", []float32{1.0})
	cache.Set("text2", []float32{2.0})

	texts := []string{"text1", "text2", "text3"}
	embeddings, missing := cache.GetMulti(texts)

	assert.Len(t, embeddings, 3)
	assert.Equal(t, []float32{1.0}, embeddings[0])
	assert.Equal(t, []float32{2.0}, embeddings[1])
	assert.Nil(t, embeddings[2])
	assert.Equal(t, []int{2}, missing)
}

func TestEmbeddingCache_SetMulti(t *testing.T) {
	logger := zap.NewNop()
	cache := NewEmbeddingCache(100, time.Hour, logger)

	defer cache.Close()

	texts := []string{"a", "b", "c"}
	embeddings := [][]float32{{1.0}, {2.0}, {3.0}}

	cache.SetMulti(texts, embeddings)

	for i, text := range texts {
		got, ok := cache.Get(text)
		require.True(t, ok)
		assert.Equal(t, embeddings[i], got)
	}
}

func TestEmbeddingCache_Stats(t *testing.T) {
	logger := zap.NewNop()
	cache := NewEmbeddingCache(100, time.Hour, logger)

	defer cache.Close()

	// Initial stats
	hits, misses, size, hitRate := cache.Stats()
	assert.Equal(t, int64(0), hits)
	assert.Equal(t, int64(0), misses)
	assert.Equal(t, 0, size)
	assert.Equal(t, float64(0), hitRate)

	// Add and access
	cache.Set("test", []float32{1.0})
	cache.Get("test")      // hit
	cache.Get("test")      // hit
	cache.Get("not found") // miss

	hits, misses, size, hitRate = cache.Stats()
	assert.Equal(t, int64(2), hits)
	assert.Equal(t, int64(1), misses)
	assert.Equal(t, 1, size)
	assert.InDelta(t, 0.666, hitRate, 0.01)
}

func TestEmbeddingCache_Clear(t *testing.T) {
	logger := zap.NewNop()
	cache := NewEmbeddingCache(100, time.Hour, logger)

	defer cache.Close()

	cache.Set("test1", []float32{1.0})
	cache.Set("test2", []float32{2.0})

	cache.Clear()

	_, _, size, _ := cache.Stats()
	assert.Equal(t, 0, size)

	_, ok := cache.Get("test1")
	assert.False(t, ok)
}

func TestFloat32SliceConversion(t *testing.T) {
	original := []float32{1.5, -2.3, 0.0, 100.123, -0.001}

	bytes := Float32SliceToBytes(original)
	assert.Len(t, bytes, len(original)*4)

	restored := BytesToFloat32Slice(bytes)
	assert.Equal(t, original, restored)
}

func TestBytesToFloat32Slice_InvalidLength(t *testing.T) {
	// Length not divisible by 4
	result := BytesToFloat32Slice([]byte{1, 2, 3})
	assert.Nil(t, result)
}
