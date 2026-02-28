package storage

import (
	"testing"
	"time"
)

func TestLRUCache_SetGet(t *testing.T) {
	cache := NewLRUCache(2, 1024*1024)
	cache.Set("a", []byte("1"), time.Second)
	cache.Set("b", []byte("2"), time.Second)

	if v, ok := cache.Get("a"); !ok || string(v) != "1" {
		t.Errorf("expected '1', got %v", v)
	}

	if v, ok := cache.Get("b"); !ok || string(v) != "2" {
		t.Errorf("expected '2', got %v", v)
	}
}

func TestLRUCache_Evict(t *testing.T) {
	cache := NewLRUCache(2, 1024*1024)
	cache.Set("a", []byte("1"), time.Second)
	cache.Set("b", []byte("2"), time.Second)
	cache.Set("c", []byte("3"), time.Second) // will evict "a"

	if _, ok := cache.Get("a"); ok {
		t.Error("expected 'a' to be evicted")
	}

	if _, ok := cache.Get("b"); !ok {
		t.Error("expected 'b' to be present")
	}

	if _, ok := cache.Get("c"); !ok {
		t.Error("expected 'c' to be present")
	}
}

func TestLRUCache_TTL(t *testing.T) {
	cache := NewLRUCache(2, 1024*1024)
	cache.Set("a", []byte("1"), 10*time.Millisecond)
	time.Sleep(20 * time.Millisecond)

	if _, ok := cache.Get("a"); ok {
		t.Error("expected 'a' to expire")
	}
}

func TestLRUCache_RemoveClear(t *testing.T) {
	cache := NewLRUCache(2, 1024*1024)
	cache.Set("a", []byte("1"), time.Second)
	cache.Remove("a")

	if _, ok := cache.Get("a"); ok {
		t.Error("expected 'a' to be removed")
	}

	cache.Set("b", []byte("2"), time.Second)
	cache.Set("c", []byte("3"), time.Second)
	cache.Clear()

	if _, ok := cache.Get("b"); ok {
		t.Error("expected cache to be cleared")
	}

	if _, ok := cache.Get("c"); ok {
		t.Error("expected cache to be cleared")
	}
}
