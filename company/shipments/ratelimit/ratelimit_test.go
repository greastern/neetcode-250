package ratelimit

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

const ship301Started = false

type fakeClock struct{ t time.Time }

func (c *fakeClock) now() time.Time          { return c.t }
func (c *fakeClock) advance(d time.Duration) { c.t = c.t.Add(d) }

func TestSHIP301_BurstThenRefill(t *testing.T) {
	if !ship301Started {
		t.Skip("SHIP-301 not started")
	}
	clock := &fakeClock{t: time.Unix(0, 0)}
	b := NewTokenBucket(2, 3, clock.now) // 2/sec, burst 3
	for i := 0; i < 3; i++ {
		if !b.Allow() {
			t.Fatalf("request %d of the burst was rejected", i+1)
		}
	}
	if b.Allow() {
		t.Fatal("4th request should be rejected: bucket is empty")
	}
	clock.advance(500 * time.Millisecond) // +1 token
	if !b.Allow() || b.Allow() {
		t.Fatal("after 0.5s exactly one more request should pass")
	}
	clock.advance(10 * time.Second) // refills, but never above burst
	n := 0
	for b.Allow() {
		n++
	}
	if n != 3 {
		t.Fatalf("after a long idle period %d requests passed, want burst of 3", n)
	}
}

func TestSHIP301_MiddlewarePerClient(t *testing.T) {
	if !ship301Started {
		t.Skip("SHIP-301 not started")
	}
	clock := &fakeClock{t: time.Unix(0, 0)}
	h := Middleware(func(string) *TokenBucket { return NewTokenBucket(1, 1, clock.now) },
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) }))
	call := func(client string) int {
		req := httptest.NewRequest("GET", "/shipments", nil)
		req.Header.Set("X-Client-ID", client)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec.Code
	}
	if call("a") != 200 || call("a") != 429 {
		t.Fatal("client a: first request ok, second limited")
	}
	if call("b") != 200 {
		t.Fatal("client b has its own bucket")
	}
}
