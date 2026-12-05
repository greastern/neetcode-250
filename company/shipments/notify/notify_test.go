package notify

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

const ship402Started = false

func feed(n int) <-chan Event {
	ch := make(chan Event, n)
	for i := 0; i < n; i++ {
		ch <- Event{ShipmentID: string(rune('A' + i%26)), Status: "DELIVERED"}
	}
	close(ch)
	return ch
}

func TestSHIP402_DeliversEverythingConcurrently(t *testing.T) {
	if !ship402Started {
		t.Skip("SHIP-402 not started")
	}
	var inFlight, peak int64
	d := Dispatcher{Workers: 4, MaxRetries: 0, Backoff: func(int) time.Duration { return 0 },
		Send: func(ctx context.Context, e Event) error {
			n := atomic.AddInt64(&inFlight, 1)
			for {
				p := atomic.LoadInt64(&peak)
				if n <= p || atomic.CompareAndSwapInt64(&peak, p, n) {
					break
				}
			}
			time.Sleep(10 * time.Millisecond)
			atomic.AddInt64(&inFlight, -1)
			return nil
		}}
	start := time.Now()
	st := d.Run(context.Background(), feed(20))
	if st.Delivered != 20 || st.Failed != 0 {
		t.Fatalf("stats %+v", st)
	}
	if peak > 4 || peak < 2 {
		t.Fatalf("peak concurrency %d, want 2..4", peak)
	}
	if time.Since(start) > 150*time.Millisecond {
		t.Fatalf("took %v: is it really running in parallel?", time.Since(start))
	}
}

func TestSHIP402_RetriesThenGivesUp(t *testing.T) {
	if !ship402Started {
		t.Skip("SHIP-402 not started")
	}
	var mu sync.Mutex
	calls := map[string]int{}
	var backoffs []int
	d := Dispatcher{Workers: 1, MaxRetries: 2,
		Backoff: func(n int) time.Duration {
			mu.Lock()
			backoffs = append(backoffs, n)
			mu.Unlock()
			return time.Millisecond
		},
		Send: func(ctx context.Context, e Event) error {
			mu.Lock()
			defer mu.Unlock()
			calls[e.ShipmentID]++
			if e.ShipmentID == "A" && calls["A"] < 3 {
				return errors.New("503") // succeeds on the 3rd try
			}
			if e.ShipmentID == "B" {
				return errors.New("always down")
			}
			return nil
		}}
	ch := make(chan Event, 2)
	ch <- Event{ShipmentID: "A"}
	ch <- Event{ShipmentID: "B"}
	close(ch)
	st := d.Run(context.Background(), ch)
	if st.Delivered != 1 || st.Failed != 1 {
		t.Fatalf("stats %+v, want 1 delivered 1 failed", st)
	}
	if calls["A"] != 3 || calls["B"] != 3 {
		t.Fatalf("calls %v, want A:3 B:3 (1 try + 2 retries)", calls)
	}
	if len(backoffs) != 4 || backoffs[0] != 1 || backoffs[1] != 2 {
		t.Fatalf("backoff attempts %v, want [1 2 1 2]", backoffs)
	}
}

func TestSHIP402_StopsOnCancel(t *testing.T) {
	if !ship402Started {
		t.Skip("SHIP-402 not started")
	}
	ctx, cancel := context.WithCancel(context.Background())
	events := make(chan Event) // never closed
	d := Dispatcher{Workers: 3, MaxRetries: 5, Backoff: func(int) time.Duration { return time.Hour },
		Send: func(ctx context.Context, e Event) error { return errors.New("down") }}
	done := make(chan Stats)
	go func() { done <- d.Run(ctx, events) }()
	select {
	case events <- Event{ShipmentID: "A"}: // will be stuck in a 1-hour backoff
	case <-time.After(time.Second):
		t.Fatal("Run never read from the events channel")
	}
	time.Sleep(20 * time.Millisecond)
	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Run did not return within 1s of cancel")
	}
}
