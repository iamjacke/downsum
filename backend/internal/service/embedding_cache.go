package service

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"math"
	"sync"
	"time"

	"go.uber.org/zap"
)

// EmbeddingCache provides in-memory caching for embeddings
type EmbeddingCache struct {
	cache      map[string]*embeddingCacheEntry
	mu         sync.RWMutex
	maxSize    int
	ttl        time.Duration
	hits       int64
	misses     int64
	logger     *zap.Logger
	cleanupDone chan struct{}
}

type embeddingCacheEntry struct {
	embedding []float32
	expiresAt time.Time
	size      int
}

// NewEmbeddingCache creates a new embedding cache
func NewEmbeddingCache(maxSize int, ttl time.Duration, logger *zap.Logger) *EmbeddingCache {
	if maxSize <= 0 {
		maxSize = 10000 // Default: 10k embeddings
	}

	if ttl <= 0 { //nolint:wsl_v5
		ttl = 24 * time.Hour // Default: 24 hours
	}

	ec := &EmbeddingCache{
		cache:       make(map[string]*embeddingCacheEntry),
		maxSize:     maxSize,
		ttl:         ttl,
		logger:      logger,
		cleanupDone: make(chan struct{}),
	}

	go ec.cleanupLoop()

	return ec
}

// Get retrieves an embedding from cache by text hash
func (ec *EmbeddingCache) Get(text string) ([]float32, bool) {
	key := ec.hashText(text)

	ec.mu.RLock()
	entry, ok := ec.cache[key]
	ec.mu.RUnlock()

	if !ok {
		ec.mu.Lock()
		ec.misses++
		ec.mu.Unlock()

		return nil, false
	}

	if time.Now().After(entry.expiresAt) {
		ec.mu.Lock()
		delete(ec.cache, key)
		ec.misses++
		ec.mu.Unlock()

		return nil, false
	}

	ec.mu.Lock()
	ec.hits++
	ec.mu.Unlock()

	return entry.embedding, true
}

// Set stores an embedding in cache
func (ec *EmbeddingCache) Set(text string, embedding []float32) {
	key := ec.hashText(text)

	ec.mu.Lock()
	defer ec.mu.Unlock()

	// Evict if at capacity (simple FIFO eviction)
	if len(ec.cache) >= ec.maxSize {
		ec.evictOldest()
	}

	ec.cache[key] = &embeddingCacheEntry{
		embedding: embedding,
		expiresAt: time.Now().Add(ec.ttl),
		size:      len(embedding) * 4, // float32 = 4 bytes
	}
}

// GetMulti retrieves multiple embeddings, returning found embeddings and missing indices
func (ec *EmbeddingCache) GetMulti(texts []string) (embeddings [][]float32, missing []int) {
	embeddings = make([][]float32, len(texts))

	for i, text := range texts {
		if emb, ok := ec.Get(text); ok {
			embeddings[i] = emb
		} else {
			missing = append(missing, i)
		}
	}

	return embeddings, missing
}

// SetMulti stores multiple embeddings
func (ec *EmbeddingCache) SetMulti(texts []string, embeddings [][]float32) {
	if len(texts) != len(embeddings) {
		return
	}

	for i, text := range texts {
		if len(embeddings[i]) > 0 {
			ec.Set(text, embeddings[i])
		}
	}
}

// Stats returns cache statistics
func (ec *EmbeddingCache) Stats() (hits, misses int64, size int, hitRate float64) {
	ec.mu.RLock()
	defer ec.mu.RUnlock()

	hits = ec.hits
	misses = ec.misses
	size = len(ec.cache)

	total := hits + misses
	if total > 0 {
		hitRate = float64(hits) / float64(total)
	}

	return
}

// Clear clears the cache
func (ec *EmbeddingCache) Clear() {
	ec.mu.Lock()
	defer ec.mu.Unlock()

	ec.cache = make(map[string]*embeddingCacheEntry)
	ec.hits = 0
	ec.misses = 0
}

// Close stops the cleanup goroutine
func (ec *EmbeddingCache) Close() {
	close(ec.cleanupDone)
}

// hashText generates a SHA-256 hash of the text for cache key
func (ec *EmbeddingCache) hashText(text string) string {
	hash := sha256.Sum256([]byte(text))
	return hex.EncodeToString(hash[:])
}

// evictOldest removes the oldest entry (simple FIFO)
func (ec *EmbeddingCache) evictOldest() {
	var oldestKey string

	var oldestTime time.Time

	for key, entry := range ec.cache {
		// Find expired first
		if time.Now().After(entry.expiresAt) {
			delete(ec.cache, key)
			return
		}

		if oldestKey == "" || entry.expiresAt.Before(oldestTime) {
			oldestKey = key
			oldestTime = entry.expiresAt
		}
	}

	if oldestKey != "" {
		delete(ec.cache, oldestKey)
	}
}

// cleanupLoop periodically removes expired entries
func (ec *EmbeddingCache) cleanupLoop() {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			ec.cleanup()
		case <-ec.cleanupDone:
			return
		}
	}
}

// cleanup removes expired entries
func (ec *EmbeddingCache) cleanup() {
	ec.mu.Lock()
	defer ec.mu.Unlock()

	now := time.Now()
	expired := 0

	for key, entry := range ec.cache {
		if now.After(entry.expiresAt) {
			delete(ec.cache, key)

			expired++
		}
	}

	if expired > 0 {
		ec.logger.Debug("embedding cache cleanup",
			zap.Int("expired", expired),
			zap.Int("remaining", len(ec.cache)),
		)
	}
}

// ============================================================================
// Utility: Float32 <-> Bytes conversion for persistent storage
// ============================================================================

// Float32SliceToBytes converts []float32 to []byte for storage
func Float32SliceToBytes(floats []float32) []byte {
	bytes := make([]byte, len(floats)*4)
	for i, f := range floats {
		bits := math.Float32bits(f)
		binary.LittleEndian.PutUint32(bytes[i*4:], bits)
	}

	return bytes
}

// BytesToFloat32Slice converts []byte back to []float32
func BytesToFloat32Slice(bytes []byte) []float32 {
	if len(bytes)%4 != 0 {
		return nil
	}

	floats := make([]float32, len(bytes)/4)
	for i := range floats {
		bits := binary.LittleEndian.Uint32(bytes[i*4:])
		floats[i] = math.Float32frombits(bits)
	}

	return floats
}
