package routing

import (
	"slices"
	"testing"
)

const ship401Started = false

func TestSHIP401_FastestRoute(t *testing.T) {
	if !ship401Started {
		t.Skip("SHIP-401 not started")
	}
	legs := []Leg{
		{"NWK", "CHI", 14}, {"NWK", "PIT", 6}, {"PIT", "CHI", 7}, {"CHI", "DEN", 15},
		{"PIT", "DEN", 30}, {"DEN", "SLC", 8}, {"ATL", "NWK", 13},
	}
	h, path, ok := FastestRoute(legs, "NWK", "DEN")
	if !ok || h != 28 || !slices.Equal(path, []string{"NWK", "PIT", "CHI", "DEN"}) {
		t.Fatalf("got %d %v %v, want 28 [NWK PIT CHI DEN] true", h, path, ok)
	}
	if _, _, ok := FastestRoute(legs, "SLC", "NWK"); ok {
		t.Fatal("legs are one-way: SLC can't reach NWK")
	}
	if h, p, ok := FastestRoute(legs, "CHI", "CHI"); !ok || h != 0 || !slices.Equal(p, []string{"CHI"}) {
		t.Fatalf("same hub: got %d %v %v", h, p, ok)
	}
}
