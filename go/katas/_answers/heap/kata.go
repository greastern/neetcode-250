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
	//stub: return 0
	return len(h)
	//end
}

func (h IntMinHeap) Less(i, j int) bool {
	//stub: return false
	return h[i] < h[j]
	//end
}

func (h IntMinHeap) Swap(i, j int) {
	//stub:
	h[i], h[j] = h[j], h[i]
	//end
}

// Push is called by heap.Push. Append x (it arrives as any; convert with x.(int)).
func (h *IntMinHeap) Push(x any) {
	//stub:
	*h = append(*h, x.(int))
	//end
}

// Pop is called by heap.Pop. Remove and return the LAST element; heap.Pop already
// swapped the minimum there.
func (h *IntMinHeap) Pop() any {
	//stub: return nil
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[:n-1]
	return x
	//end
}

// KSmallest returns the k smallest values of nums in ascending order using heap.Init,
// heap.Push and heap.Pop. Never call h.Push / h.Pop directly — always go through heap.
func KSmallest(nums []int, k int) []int {
	//stub: return nil
	h := IntMinHeap{}
	heap.Init(&h)
	for _, n := range nums {
		heap.Push(&h, n)
	}
	out := []int{}
	for i := 0; i < k && h.Len() > 0; i++ {
		out = append(out, heap.Pop(&h).(int))
	}
	return out
	//end
}

var _ heap.Interface = (*IntMinHeap)(nil) // compile-time check that the interface is satisfied
