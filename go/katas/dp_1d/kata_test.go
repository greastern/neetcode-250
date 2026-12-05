package dp1d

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

func TestFib(t *testing.T) {
	start(t)
	for n, want := range map[int]int{0: 0, 1: 1, 2: 1, 10: 55, 50: 12586269025} {
		if got := FibMemo(n); got != want {
			t.Errorf("FibMemo(%d) = %d want %d", n, got, want)
		}
		if got := FibTable(n); got != want {
			t.Errorf("FibTable(%d) = %d want %d", n, got, want)
		}
	}
}
