package graphs

import (
	"slices"
	"testing"
)

// Flip to true when you start this kata. Every test below is skipped until you do.
const begun = false

func start(t *testing.T) {
	t.Helper()
	if !begun {
		t.Skip("kata not started: set begun = true at the top of kata_test.go")
	}
}

func TestBuildAdjAndBFS(t *testing.T) {
	start(t)
	// 0 - 1 - 2   3 (alone)
	adj := BuildAdj(4, [][2]int{{0, 1}, {1, 2}})
	if !slices.Equal(adj[1], []int{0, 2}) || len(adj[3]) != 0 {
		t.Fatalf("adjacency wrong: %v", adj)
	}
	if got := BFSDistances(adj, 0); !slices.Equal(got, []int{0, 1, 2, -1}) {
		t.Errorf("distances = %v, want [0 1 2 -1]", got)
	}
}

func TestRegionSize(t *testing.T) {
	start(t)
	grid := []string{
		"##..",
		".#..",
		"...#",
	}
	if got := RegionSize(grid, 0, 0); got != 3 {
		t.Errorf("got %d want 3", got)
	}
	if got := RegionSize(grid, 2, 3); got != 1 {
		t.Errorf("got %d want 1", got)
	}
	if got := RegionSize(grid, 0, 3); got != 0 {
		t.Errorf("water cell: got %d want 0", got)
	}
}
