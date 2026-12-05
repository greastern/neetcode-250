package advancedgraphs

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

func TestShortestPaths(t *testing.T) {
	start(t)
	// 0 -> 1 (4), 0 -> 2 (1), 2 -> 1 (2), 1 -> 3 (1); node 4 unreachable
	edges := [][3]int{{0, 1, 4}, {0, 2, 1}, {2, 1, 2}, {1, 3, 1}}
	if got := ShortestPaths(5, edges, 0); !slices.Equal(got, []int{0, 3, 1, 4, -1}) {
		t.Errorf("got %v want [0 3 1 4 -1]", got)
	}
	if got := ShortestPaths(1, nil, 0); !slices.Equal(got, []int{0}) {
		t.Errorf("single node: got %v", got)
	}
}
