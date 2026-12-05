package greedy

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

func TestMinCoins(t *testing.T) {
	start(t)
	for amount, want := range map[int]int{0: 0, 41: 4, 99: 9, 30: 2} {
		if got := MinCoins(amount); got != want {
			t.Errorf("MinCoins(%d) = %d want %d", amount, got, want)
		}
	}
}

func TestContentChildren(t *testing.T) {
	start(t)
	if got := ContentChildren([]int{1, 2, 3}, []int{1, 1}); got != 1 {
		t.Errorf("got %d want 1", got)
	}
	if got := ContentChildren([]int{1, 2}, []int{3, 1, 2}); got != 2 {
		t.Errorf("got %d want 2", got)
	}
}
