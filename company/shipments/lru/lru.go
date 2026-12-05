// Package lru is SHIP-302. The carrier-rates API is slow (~800 ms) and rates change at most
// hourly. Put an LRU cache in front of it. Both operations must be O(1): a map plus a
// doubly linked list (container/list is fine here; in an interview, write your own).
package lru

// Cache is a fixed-capacity least-recently-used cache. Not safe for concurrent use;
// wrap it with a mutex where you need that (and explain why in the PR).
type Cache[K comparable, V any] struct {
	// TODO: fields
}

// New returns an empty cache holding at most capacity entries (capacity >= 1).
func New[K comparable, V any](capacity int) *Cache[K, V] {
	// TODO: implement
	return &Cache[K, V]{}
}

// Get returns the value and marks the key as most recently used.
func (c *Cache[K, V]) Get(key K) (V, bool) {
	// TODO: implement
	var zero V
	return zero, false
}

// Put inserts or updates key, evicting the least recently used entry if over capacity.
func (c *Cache[K, V]) Put(key K, value V) {
	// TODO: implement
}

// Len returns the number of entries.
func (c *Cache[K, V]) Len() int {
	// TODO: implement
	return 0
}
