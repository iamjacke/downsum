// Package storage provides file storage functionality for the application.
package storage

import (
	"container/list"
	"context"
	"sync"
	"time"

	"github.com/Jacke/downsum/internal/metrics"
)

// CacheEntry represents a cache item with TTL (Time To Live).
// It stores the key, value, size, and expiration time for each cached item.
type CacheEntry struct {
	Key       string    // The unique identifier for the cache entry
	Value     []byte    // The actual data stored in the cache
	Size      int64     // Size of the value in bytes
	ExpiresAt time.Time // When the entry expires
}

// LRUCache implements a thread-safe LRU (Least Recently Used) cache with TTL.
// It uses a doubly-linked list for LRU ordering and a map for O(1) access.
// The cache automatically evicts items when they expire or when capacity limits are reached.
type LRUCache struct {
	capacity    int64                    // Maximum number of items in the cache
	maxSize     int64                    // Maximum total size in bytes
	currentSize int64                    // Current total size in bytes
	list        *list.List               // Doubly-linked list for LRU ordering
	items       map[string]*list.Element // Map for O(1) access to cache entries
	mu          sync.RWMutex             // Mutex for thread safety
	ctx         context.Context          // Context for lifecycle management
	cancel      context.CancelFunc       // Cancel function to stop cleanup goroutine
}

// NewLRUCache creates a new LRU cache with the specified capacity and size limits.
// It initializes the cache and starts a background cleanup goroutine.
//
// Parameters:
//   - capacity: Maximum number of items in the cache
//   - maxSize: Maximum total size in bytes
//
// Returns:
//   - *LRUCache: A new LRU cache instance
func NewLRUCache(capacity int, maxSize int64) *LRUCache {
	ctx, cancel := context.WithCancel(context.Background())

	cache := &LRUCache{
		capacity: int64(capacity),
		maxSize:  maxSize,
		list:     list.New(),
		items:    make(map[string]*list.Element),
		ctx:      ctx,
		cancel:   cancel,
	}

	go cache.startCleanup() // Start background cleanup

	return cache
}

// Get retrieves a value from the cache.
// If the item is found and not expired, it is moved to the front of the LRU list.
// If the item is expired, it is removed from the cache.
//
// Parameters:
//   - key: The key to look up
//
// Returns:
//   - []byte: The cached value, if found and not expired
//   - bool: True if the value was found and not expired, false otherwise
func (c *LRUCache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if element, ok := c.items[key]; ok {
		entry, ok := element.Value.(*CacheEntry)
		if !ok {
			// Corrupted entry - remove it and return miss
			c.removeElement(element)

			metrics.CacheMisses.WithLabelValues("lru").Inc()

			return nil, false
		}

		if time.Now().Before(entry.ExpiresAt) {
			c.list.MoveToFront(element) // Update LRU
			metrics.CacheHits.WithLabelValues("lru").Inc()

			return entry.Value, true
		}
		// Remove expired entry
		c.removeElement(element)
	}

	metrics.CacheMisses.WithLabelValues("lru").Inc()

	return nil, false
}

// Set adds or updates a value in the cache.
// If the item is too large or there isn't enough space, it won't be added.
// Existing items may be evicted to make space for the new item.
//
// Parameters:
//   - key: The key to store the value under
//   - value: The value to store
//   - ttl: Time-to-live duration for the cache entry
func (c *LRUCache) Set(key string, value []byte, ttl time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()

	size := int64(len(value))
	if size > c.maxSize {
		return // Item too large
	}

	// Remove old item if exists
	if element, ok := c.items[key]; ok {
		c.removeElement(element)
	}

	// Make space if needed
	for c.currentSize+size > c.maxSize || int64(c.list.Len()) >= c.capacity {
		if element := c.list.Back(); element != nil {
			c.removeElement(element)
		} else {
			break
		}
	}

	// Add new item
	entry := &CacheEntry{
		Key:       key,
		Value:     value,
		Size:      size,
		ExpiresAt: time.Now().Add(ttl),
	}
	element := c.list.PushFront(entry)
	c.items[key] = element
	c.currentSize += size

	// Update metrics
	metrics.CacheSize.WithLabelValues("lru").Set(float64(c.currentSize))
}

// Remove removes an item from the cache.
// If the item doesn't exist, this is a no-op.
//
// Parameters:
//   - key: The key of the item to remove
func (c *LRUCache) Remove(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if element, ok := c.items[key]; ok {
		c.removeElement(element)
	}
}

// Clear removes all items from the cache.
// This resets the cache to its initial state.
func (c *LRUCache) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.list = list.New()
	c.items = make(map[string]*list.Element)
	c.currentSize = 0

	metrics.CacheSize.WithLabelValues("lru").Set(0)
}

// removeElement removes an element from the cache.
// This is an internal method that should be called with the mutex locked.
//
// Parameters:
//   - element: The list element to remove
func (c *LRUCache) removeElement(element *list.Element) {
	entry, ok := element.Value.(*CacheEntry)
	if !ok {
		// Corrupted entry - just remove from list, can't update map/size
		c.list.Remove(element)
		return
	}

	c.list.Remove(element)
	delete(c.items, entry.Key)
	c.currentSize -= entry.Size
	metrics.CacheSize.WithLabelValues("lru").Set(float64(c.currentSize))
}

// startCleanup starts a background goroutine that periodically removes expired items.
// The cleanup runs every minute.
func (c *LRUCache) startCleanup() {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-c.ctx.Done():
			return
		case <-ticker.C:
			c.cleanup()
		}
	}
}

// Stop gracefully stops the cache cleanup goroutine.
// It should be called when the cache is no longer needed to prevent goroutine leaks.
func (c *LRUCache) Stop() {
	if c.cancel != nil {
		c.cancel()
	}
}

// cleanup removes expired items from the cache.
// This is an internal method that should be called with the mutex locked.
func (c *LRUCache) cleanup() {
	c.mu.Lock()
	defer c.mu.Unlock()

	now := time.Now()

	for element := c.list.Back(); element != nil; element = c.list.Back() {
		entry, ok := element.Value.(*CacheEntry)
		if !ok {
			// Corrupted entry - remove and continue
			c.removeElement(element)
			continue
		}

		if now.Before(entry.ExpiresAt) {
			break
		}

		c.removeElement(element)
	}
}
