package heap

import (
	"container/heap"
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

func TestKSmallest(t *testing.T) {
	start(t)
	if got := KSmallest([]int{5, 1, 9, 3, 7, 1}, 3); !slices.Equal(got, []int{1, 1, 3}) {
		t.Errorf("got %v want [1 1 3]", got)
	}
	if got := KSmallest([]int{2}, 5); !slices.Equal(got, []int{2}) {
		t.Errorf("k larger than input: got %v", got)
	}
}

func TestHeapOrder(t *testing.T) {
	start(t)
	h := &IntMinHeap{}
	for _, v := range []int{4, 8, 2, 6} {
		heap.Push(h, v)
	}
	var got []int
	for h.Len() > 0 {
		got = append(got, heap.Pop(h).(int))
	}
	if !slices.Equal(got, []int{2, 4, 6, 8}) {
		t.Errorf("got %v", got)
	}
}
