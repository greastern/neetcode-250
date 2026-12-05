package lru

import "testing"

const ship302Started = false

func TestSHIP302_LRU(t *testing.T) {
	if !ship302Started {
		t.Skip("SHIP-302 not started")
	}
	c := New[string, int](2)
	c.Put("a", 1)
	c.Put("b", 2)
	if v, ok := c.Get("a"); !ok || v != 1 { // a is now most recent
		t.Fatalf("Get(a) = %v,%v", v, ok)
	}
	c.Put("c", 3) // evicts b
	if _, ok := c.Get("b"); ok {
		t.Fatal("b should have been evicted")
	}
	c.Put("a", 10) // update, no eviction
	if v, _ := c.Get("a"); v != 10 || c.Len() != 2 {
		t.Fatalf("update failed: a=%d len=%d", v, c.Len())
	}
	if _, ok := c.Get("c"); !ok {
		t.Fatal("c should still be there")
	}
}
