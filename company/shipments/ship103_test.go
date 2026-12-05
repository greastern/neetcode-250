package shipments

import (
	"sync"
	"testing"
)

// SHIP-103: data race. Run with the race detector:  go test -race ./company/shipments/
const ship103Started = false

func TestSHIP103_ConcurrentCreateAndCount(t *testing.T) {
	startTicket(t, ship103Started, "SHIP-103")
	s := NewStore()
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(2)
		go func() { defer wg.Done(); s.Create("NWK", "CHI", 1) }()
		go func() { defer wg.Done(); _ = s.Count() }()
	}
	wg.Wait()
	if s.Count() != 50 {
		t.Fatalf("count = %d, want 50", s.Count())
	}
}
