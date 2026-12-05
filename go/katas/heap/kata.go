// Kata L0 · Heap / Priority Queue
// Goal: implementing heap.Interface so container/heap can do the work
// Run:  go test ./go/katas/heap/      (flip `begun` to true in kata_test.go first)
// Stuck for 20+ minutes? Answers are in go/katas/_answers/heap/ — log the kata as "hint" if you peek.
package heap

import "container/heap"

// IntMinHeap is a min-heap of ints once it implements heap.Interface:
// Len, Less, Swap (value receiver) and Push, Pop (pointer receiver).
type IntMinHeap []int

func (h IntMinHeap) Len() int {
	// TODO: implement
	return 0
}

func (h IntMinHeap) Less(i, j int) bool {
	// TODO: implement
	return false
}

func (h IntMinHeap) Swap(i, j int) {
	// TODO: implement
}

// Push is called by heap.Push. Append x (it arrives as any; convert with x.(int)).
func (h *IntMinHeap) Push(x any) {
	// TODO: implement
}

// Pop is called by heap.Pop. Remove and return the LAST element; heap.Pop already
// swapped the minimum there.
func (h *IntMinHeap) Pop() any {
	// TODO: implement
	return nil
}

// KSmallest returns the k smallest values of nums in ascending order using heap.Init,
// heap.Push and heap.Pop. Never call h.Push / h.Pop directly — always go through heap.
func KSmallest(nums []int, k int) []int {
	// TODO: implement
	return nil
}

var _ heap.Interface = (*IntMinHeap)(nil) // compile-time check that the interface is satisfied
