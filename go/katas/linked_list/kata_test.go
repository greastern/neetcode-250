package linkedlist

import (
	"slices"
	"testing"

	"gym/go/ds"
)

// Flip to true when you start this kata. Every test below is skipped until you do.
const begun = false

func start(t *testing.T) {
	t.Helper()
	if !begun {
		t.Skip("kata not started: set begun = true at the top of kata_test.go")
	}
}

func TestLength(t *testing.T) {
	start(t)
	if Length(ds.ListFrom(1, 2, 3)) != 3 || Length(nil) != 0 {
		t.Error("Length is wrong")
	}
}

func TestNth(t *testing.T) {
	start(t)
	l := ds.ListFrom(10, 20, 30)
	if v, ok := Nth(l, 2); !ok || v != 30 {
		t.Errorf("Nth(2) = %d,%v", v, ok)
	}
	if _, ok := Nth(l, 3); ok {
		t.Error("index 3 is past the end")
	}
	if _, ok := Nth(nil, 0); ok {
		t.Error("empty list")
	}
}

func TestMiddle(t *testing.T) {
	start(t)
	if m := Middle(ds.ListFrom(1, 2, 3, 4, 5)); m == nil || m.Val != 3 {
		t.Error("odd length: want 3")
	}
	if m := Middle(ds.ListFrom(1, 2, 3, 4)); m == nil || m.Val != 3 {
		t.Error("even length: want the second middle, 3")
	}
	if Middle(nil) != nil {
		t.Error("nil list")
	}
}

func TestPushFront(t *testing.T) {
	start(t)
	if got := PushFront(ds.ListFrom(2, 3), 1).Slice(); !slices.Equal(got, []int{1, 2, 3}) {
		t.Errorf("got %v", got)
	}
}
