package ds

import (
	"reflect"
	"slices"
	"testing"
)

func TestListRoundTrip(t *testing.T) {
	if got := ListFrom(1, 2, 3).Slice(); !slices.Equal(got, []int{1, 2, 3}) {
		t.Fatalf("got %v", got)
	}
	var empty *ListNode
	if got := empty.Slice(); len(got) != 0 {
		t.Fatalf("nil list should be empty, got %v", got)
	}
}

func TestTreeRoundTrip(t *testing.T) {
	in := []any{3, 9, 20, nil, nil, 15, 7}
	if got := TreeFrom(in...).LevelOrder(); !reflect.DeepEqual(got, in) {
		t.Fatalf("got %v, want %v", got, in)
	}
	if TreeFrom() != nil || TreeFrom(nil) != nil {
		t.Fatal("empty input should give a nil tree")
	}
}
