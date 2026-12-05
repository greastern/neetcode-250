package backtracking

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

func TestBinaryStrings(t *testing.T) {
	start(t)
	if got := BinaryStrings(2); !slices.Equal(got, []string{"00", "01", "10", "11"}) {
		t.Errorf("got %v", got)
	}
	if got := BinaryStrings(4); len(got) != 16 {
		t.Errorf("n=4 should give 16 strings, got %d", len(got))
	}
	if got := BinaryStrings(0); !slices.Equal(got, []string{""}) {
		t.Errorf("n=0 should give one empty string, got %q", got)
	}
}

func TestNoAdjacentOnes(t *testing.T) {
	start(t)
	if got := NoAdjacentOnes(3); !slices.Equal(got, []string{"000", "001", "010", "100", "101"}) {
		t.Errorf("got %v", got)
	}
}
