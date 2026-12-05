package bits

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

func TestBits(t *testing.T) {
	start(t)
	if !IsSet(0b1010, 1) || IsSet(0b1010, 0) || !IsSet(1<<31, 31) {
		t.Error("IsSet is wrong")
	}
	for n, want := range map[uint32]int{0: 0, 1: 1, 0b1011: 3, 0xFFFFFFFF: 32} {
		if got := PopCount(n); got != want {
			t.Errorf("PopCount(%b) = %d want %d", n, got, want)
		}
	}
	for n, want := range map[int]bool{1: true, 2: true, 64: true, 0: false, -8: false, 12: false} {
		if got := IsPowerOfTwo(n); got != want {
			t.Errorf("IsPowerOfTwo(%d) = %v want %v", n, got, want)
		}
	}
	if got := SingleOdd([]int{4, 1, 2, 1, 2}); got != 4 {
		t.Errorf("SingleOdd = %d want 4", got)
	}
}
