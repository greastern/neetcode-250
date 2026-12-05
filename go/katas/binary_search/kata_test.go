package binarysearch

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

func TestLowerBound(t *testing.T) {
	start(t)
	a := []int{1, 3, 3, 5, 8}
	for target, want := range map[int]int{0: 0, 1: 0, 3: 1, 4: 3, 8: 4, 9: 5} {
		if got := LowerBound(a, target); got != want {
			t.Errorf("LowerBound(%v, %d) = %d, want %d", a, target, got, want)
		}
	}
	if got := LowerBound(nil, 5); got != 0 {
		t.Errorf("empty slice: got %d want 0", got)
	}
}

func TestContains(t *testing.T) {
	start(t)
	a := []int{2, 4, 6}
	if !Contains(a, 4) || Contains(a, 5) || Contains(a, 7) || Contains(nil, 1) {
		t.Error("Contains is wrong")
	}
}

func TestFirstTrue(t *testing.T) {
	start(t)
	// smallest x with x*x >= 50 is 8
	if got := FirstTrue(0, 100, func(x int) bool { return x*x >= 50 }); got != 8 {
		t.Errorf("got %d want 8", got)
	}
	if got := FirstTrue(1, 10, func(int) bool { return false }); got != 11 {
		t.Errorf("none true: got %d want 11", got)
	}
	if got := FirstTrue(1, 10, func(int) bool { return true }); got != 1 {
		t.Errorf("all true: got %d want 1", got)
	}
}
