package intervals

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

func TestSortByStart(t *testing.T) {
	start(t)
	iv := [][2]int{{5, 6}, {1, 9}, {1, 2}, {3, 4}}
	SortByStart(iv)
	want := [][2]int{{1, 2}, {1, 9}, {3, 4}, {5, 6}}
	if !slices.Equal(iv, want) {
		t.Errorf("got %v want %v", iv, want)
	}
}

func TestOverlap(t *testing.T) {
	start(t)
	cases := []struct {
		a, b [2]int
		want bool
	}{
		{[2]int{1, 3}, [2]int{3, 5}, true},
		{[2]int{1, 2}, [2]int{3, 4}, false},
		{[2]int{1, 10}, [2]int{2, 3}, true},
		{[2]int{5, 6}, [2]int{1, 2}, false},
	}
	for _, c := range cases {
		if got := Overlap(c.a, c.b); got != c.want {
			t.Errorf("Overlap(%v,%v) = %v want %v", c.a, c.b, got, c.want)
		}
	}
}

func TestCanAttendAll(t *testing.T) {
	start(t)
	if !CanAttendAll([][2]int{{5, 8}, {1, 3}, {3, 5}}) {
		t.Error("back-to-back meetings are fine")
	}
	if CanAttendAll([][2]int{{0, 30}, {5, 10}}) {
		t.Error("these clash")
	}
	if !CanAttendAll(nil) {
		t.Error("no meetings is fine")
	}
}
