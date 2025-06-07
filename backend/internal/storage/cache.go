package storage

import (
	"container/list"
	"sync"
	"time"

	"github.com/Jacke/downsub/internal/metrics"
)

// CacheEntry представляет элемент кэша с TTL
type CacheEntry struct {
	Key       string    // Ключ элемента
	Value     []byte    // Значение элемента
	Size      int64     // Размер в байтах
	ExpiresAt time.Time // Время истечения
}

// LRUCache реализует потокобезопасный LRU кэш с TTL
// Использует двусвязный список для LRU и map для быстрого доступа
type LRUCache struct {
	capacity    int64                    // Максимальное количество элементов
	maxSize     int64                    // Максимальный размер в байтах
	currentSize int64                    // Текущий размер в байтах
	list        *list.List               // Двусвязный список для LRU
	items       map[string]*list.Element // Map для быстрого доступа
	mu          sync.RWMutex             // Мьютекс для потокобезопасности
}

// NewLRUCache создает новый LRU кэш
// capacity - максимальное количество элементов
// maxSize - максимальный размер в байтах
func NewLRUCache(capacity int, maxSize int64) *LRUCache {
	cache := &LRUCache{
		capacity: int64(capacity),
		maxSize:  maxSize,
		list:     list.New(),
		items:    make(map[string]*list.Element),
	}
	go cache.startCleanup() // Запускаем фоновую очистку
	return cache
}

// Get возвращает значение из кэша
// Если элемент не найден или истек TTL, возвращает false
func (c *LRUCache) Get(key string) ([]byte, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if element, ok := c.items[key]; ok {
		entry := element.Value.(*CacheEntry)
		if time.Now().Before(entry.ExpiresAt) {
			c.list.MoveToFront(element) // Обновляем LRU
			metrics.CacheHits.WithLabelValues("lru").Inc()
			return entry.Value, true
		}
		// Удаляем истекший элемент
		c.removeElement(element)
	}
	metrics.CacheMisses.WithLabelValues("lru").Inc()
	return nil, false
}

// Set добавляет или обновляет значение в кэше
// Если элемент слишком большой или нет места, он не будет добавлен
func (c *LRUCache) Set(key string, value []byte, ttl time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()

	size := int64(len(value))
	if size > c.maxSize {
		return // Элемент слишком большой
	}

	// Удаляем старый элемент если есть
	if element, ok := c.items[key]; ok {
		c.removeElement(element)
	}

	// Освобождаем место если нужно
	for c.currentSize+size > c.maxSize || int64(c.list.Len()) >= c.capacity {
		if element := c.list.Back(); element != nil {
			c.removeElement(element)
		} else {
			break
		}
	}

	// Добавляем новый элемент
	entry := &CacheEntry{
		Key:       key,
		Value:     value,
		Size:      size,
		ExpiresAt: time.Now().Add(ttl),
	}
	element := c.list.PushFront(entry)
	c.items[key] = element
	c.currentSize += size

	// Обновляем метрики
	metrics.CacheSize.WithLabelValues("lru").Set(float64(c.currentSize))
}

// Remove удаляет элемент из кэша
func (c *LRUCache) Remove(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if element, ok := c.items[key]; ok {
		c.removeElement(element)
	}
}

// Clear очищает весь кэш
func (c *LRUCache) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.list = list.New()
	c.items = make(map[string]*list.Element)
	c.currentSize = 0
	metrics.CacheSize.WithLabelValues("lru").Set(0)
}

// removeElement удаляет элемент из кэша
// Должен вызываться с заблокированным мьютексом
func (c *LRUCache) removeElement(element *list.Element) {
	entry := element.Value.(*CacheEntry)
	c.list.Remove(element)
	delete(c.items, entry.Key)
	c.currentSize -= entry.Size
	metrics.CacheSize.WithLabelValues("lru").Set(float64(c.currentSize))
}

// startCleanup запускает фоновую очистку истекших элементов
func (c *LRUCache) startCleanup() {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		c.cleanup()
	}
}

// cleanup удаляет истекшие элементы
// Должен вызываться с заблокированным мьютексом
func (c *LRUCache) cleanup() {
	c.mu.Lock()
	defer c.mu.Unlock()

	now := time.Now()
	for element := c.list.Back(); element != nil; element = c.list.Back() {
		entry := element.Value.(*CacheEntry)
		if now.Before(entry.ExpiresAt) {
			break
		}
		c.removeElement(element)
	}
}
