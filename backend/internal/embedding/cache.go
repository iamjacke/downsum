package embedding

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math"
	"time"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

const (
	// defaultCacheTTL is the default time-to-live for cached embeddings.
	defaultCacheTTL = 24 * time.Hour
)

// CachedProvider wraps a Provider with a Redis-backed cache.
// Cache misses are transparent — if Redis is unavailable or the key is not
// found, the underlying provider is called and the result is cached best-effort.
//
// Key format: emb:{modelName}:{sha256hex(text)}
// Value: little-endian float32 array (4 bytes per element)
type CachedProvider struct {
	inner  Provider
	redis  *redis.Client
	ttl    time.Duration
	logger *zap.Logger
}

// NewCachedProvider wraps inner with a Redis cache.
// If redisClient is nil the provider falls through to inner without caching.
func NewCachedProvider(inner Provider, redisClient *redis.Client, logger *zap.Logger) *CachedProvider {
	ttl := defaultCacheTTL
	return &CachedProvider{
		inner:  inner,
		redis:  redisClient,
		ttl:    ttl,
		logger: logger,
	}
}

// GenerateEmbedding returns a cached embedding or calls the inner provider.
func (c *CachedProvider) GenerateEmbedding(ctx context.Context, text string) ([]float32, error) {
	if c.redis == nil {
		return c.inner.GenerateEmbedding(ctx, text)
	}

	key := c.cacheKey(text)

	// Try cache read.
	if cached, err := c.get(ctx, key); err == nil {
		c.logger.Debug("embedding cache hit", zap.String("key", key))
		return cached, nil
	}

	// Cache miss — generate.
	embedding, err := c.inner.GenerateEmbedding(ctx, text)
	if err != nil {
		return nil, err
	}

	// Store best-effort (never break on cache write failure).
	c.set(ctx, key, embedding)
	return embedding, nil
}

// GenerateEmbeddings generates embeddings for multiple texts using the cache
// where possible.
func (c *CachedProvider) GenerateEmbeddings(ctx context.Context, texts []string) ([][]float32, error) {
	if c.redis == nil {
		return c.inner.GenerateEmbeddings(ctx, texts)
	}

	results := make([][]float32, len(texts))
	var missIdx []int

	for i, text := range texts {
		key := c.cacheKey(text)
		if cached, err := c.get(ctx, key); err == nil {
			results[i] = cached
		} else {
			missIdx = append(missIdx, i)
		}
	}

	if len(missIdx) == 0 {
		return results, nil
	}

	// Fetch missing texts.
	missingTexts := make([]string, len(missIdx))
	for i, idx := range missIdx {
		missingTexts[i] = texts[idx]
	}

	newEmbeddings, err := c.inner.GenerateEmbeddings(ctx, missingTexts)
	if err != nil {
		return nil, err
	}

	for i, idx := range missIdx {
		results[idx] = newEmbeddings[i]
		c.set(ctx, c.cacheKey(texts[idx]), newEmbeddings[i])
	}

	return results, nil
}

func (c *CachedProvider) GetDimensions() int    { return c.inner.GetDimensions() }
func (c *CachedProvider) GetModel() string       { return c.inner.GetModel() }
func (c *CachedProvider) GetProviderName() string { return c.inner.GetProviderName() }

// ─── helpers ──────────────────────────────────────────────────────────────────

func (c *CachedProvider) cacheKey(text string) string {
	h := sha256.Sum256([]byte(text))
	return fmt.Sprintf("emb:%s:%x", c.inner.GetModel(), h)
}

func (c *CachedProvider) get(ctx context.Context, key string) ([]float32, error) {
	data, err := c.redis.Get(ctx, key).Bytes()
	if err != nil {
		return nil, err // includes redis.Nil (cache miss)
	}
	return deserializeEmbedding(data)
}

func (c *CachedProvider) set(ctx context.Context, key string, embedding []float32) {
	data := serializeEmbedding(embedding)
	if err := c.redis.Set(ctx, key, data, c.ttl).Err(); err != nil {
		c.logger.Warn("failed to cache embedding", zap.String("key", key), zap.Error(err))
	}
}

// serializeEmbedding encodes a float32 slice as little-endian bytes.
// Uses math.Float32bits for safe bit-casting without unsafe.
func serializeEmbedding(v []float32) []byte {
	buf := make([]byte, len(v)*4)
	for i, f := range v {
		binary.LittleEndian.PutUint32(buf[i*4:], math.Float32bits(f))
	}
	return buf
}

// deserializeEmbedding decodes little-endian bytes into a float32 slice.
func deserializeEmbedding(data []byte) ([]float32, error) {
	if len(data)%4 != 0 {
		return nil, fmt.Errorf("invalid embedding bytes: length %d is not a multiple of 4", len(data))
	}
	result := make([]float32, len(data)/4)
	r := bytes.NewReader(data)
	if err := binary.Read(r, binary.LittleEndian, result); err != nil {
		return nil, fmt.Errorf("deserialize embedding: %w", err)
	}
	return result, nil
}
