package dp2d

import (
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

func TestGridPaths(t *testing.T) {
	start(t)
	cases := [][3]int{{1, 1, 1}, {2, 2, 2}, {3, 7, 28}, {3, 2, 3}}
	for _, c := range cases {
		if got := GridPaths(c[0], c[1]); got != c[2] {
			t.Errorf("GridPaths(%d,%d) = %d want %d", c[0], c[1], got, c[2])
		}
	}
}

func TestPathsAvoiding(t *testing.T) {
	start(t)
	b := [][]bool{
		{false, false, false},
		{false, true, false},
		{false, false, false},
	}
	if got := PathsAvoiding(b); got != 2 {
		t.Errorf("got %d want 2", got)
	}
	if got := PathsAvoiding([][]bool{{true}}); got != 0 {
		t.Errorf("blocked start: got %d want 0", got)
	}
}
