package slidingwindow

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

func TestMaxWindowSum(t *testing.T) {
	start(t)
	cases := []struct {
		nums []int
		k    int
		want int
	}{
		{[]int{1, 4, 2, 10, 2, 3, 1, 0, 20}, 4, 24},
		{[]int{-3, -1, -2}, 1, -1},
		{[]int{5}, 1, 5},
		{[]int{2, 2, 2}, 3, 6},
	}
	for _, c := range cases {
		if got := MaxWindowSum(c.nums, c.k); got != c.want {
			t.Errorf("MaxWindowSum(%v, %d) = %d, want %d", c.nums, c.k, got, c.want)
		}
	}
}

func TestCountWindowsAtLeast(t *testing.T) {
	start(t)
	if got := CountWindowsAtLeast([]int{2, 2, 2, 2, 5, 5, 5, 8}, 3, 4); got != 3 {
		t.Errorf("got %d, want 3", got)
	}
	if got := CountWindowsAtLeast([]int{1, 1}, 2, 5); got != 0 {
		t.Errorf("got %d, want 0", got)
	}
}
