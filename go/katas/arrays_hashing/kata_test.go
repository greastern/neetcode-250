package arrayshashing

import (
	"maps"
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

func TestCharCount(t *testing.T) {
	start(t)
	got := CharCount("hello")
	want := map[rune]int{'h': 1, 'e': 1, 'l': 2, 'o': 1}
	if !maps.Equal(got, want) {
		t.Fatalf("CharCount(hello) = %v, want %v", got, want)
	}
	if got := CharCount("héé"); got['é'] != 2 {
		t.Fatalf("non-ASCII: got %v — range over a string gives runes, not bytes", got)
	}
	if got := CharCount(""); len(got) != 0 {
		t.Fatalf("empty string: got %v", got)
	}
}

func TestDedupe(t *testing.T) {
	start(t)
	cases := []struct{ in, want []int }{
		{[]int{3, 1, 3, 2, 1}, []int{3, 1, 2}},
		{[]int{}, []int{}},
		{[]int{7, 7, 7}, []int{7}},
	}
	for _, c := range cases {
		if got := Dedupe(c.in); !slices.Equal(got, c.want) {
			t.Errorf("Dedupe(%v) = %v, want %v", c.in, got, c.want)
		}
	}
}

func TestFirstRepeat(t *testing.T) {
	start(t)
	if v, ok := FirstRepeat([]int{2, 5, 1, 5, 2}); !ok || v != 5 {
		t.Errorf("got %v,%v want 5,true", v, ok)
	}
	if _, ok := FirstRepeat([]int{1, 2, 3}); ok {
		t.Errorf("no repeats should return false")
	}
}
