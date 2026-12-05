package twopointers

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

func TestReverse(t *testing.T) {
	start(t)
	for _, c := range []struct{ in, want []int }{
		{[]int{1, 2, 3, 4}, []int{4, 3, 2, 1}},
		{[]int{1, 2, 3}, []int{3, 2, 1}},
		{[]int{}, []int{}},
	} {
		got := slices.Clone(c.in)
		Reverse(got)
		if !slices.Equal(got, c.want) {
			t.Errorf("Reverse(%v) = %v, want %v", c.in, got, c.want)
		}
	}
}

func TestIsPalindrome(t *testing.T) {
	start(t)
	for s, want := range map[string]bool{"racecar": true, "abba": true, "": true, "a": true, "ab": false, "abca": false} {
		if got := IsPalindrome(s); got != want {
			t.Errorf("IsPalindrome(%q) = %v, want %v", s, got, want)
		}
	}
}

func TestPairWithSum(t *testing.T) {
	start(t)
	if l, r := PairWithSum([]int{1, 3, 4, 6, 8}, 10); l != 2 || r != 3 {
		t.Errorf("got %d,%d want 2,3", l, r)
	}
	if l, r := PairWithSum([]int{1, 2}, 10); l != -1 || r != -1 {
		t.Errorf("no pair: got %d,%d", l, r)
	}
	if l, r := PairWithSum([]int{5}, 10); l != -1 || r != -1 {
		t.Errorf("one element can't pair with itself: got %d,%d", l, r)
	}
}
