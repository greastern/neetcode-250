// Kata L0 · Advanced Graphs
// Goal: Dijkstra: a min-heap of (distance, node) and skipping stale entries
// Run:  go test ./go/katas/advanced_graphs/      (flip `begun` to true in kata_test.go first)
// Stuck for 20+ minutes? Answers are in go/katas/_answers/advanced_graphs/ — log the kata as "hint" if you peek.
package advancedgraphs

import "container/heap"

var _ = heap.Init // delete this line once your code uses container/heap

// ShortestPaths returns the cheapest distance from src to every node 0..n-1 over directed
// weighted edges {from, to, weight} (weights >= 0). Unreachable nodes get -1.
// Reuse what you built in the heap kata: a heap of [2]int{dist, node}.
func ShortestPaths(n int, edges [][3]int, src int) []int {
	// TODO: implement
	return nil
}

// stub:
type distHeap [][2]int

func (h distHeap) Len() int           { return len(h) }
func (h distHeap) Less(i, j int) bool { return h[i][0] < h[j][0] }
func (h distHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *distHeap) Push(x any)        { *h = append(*h, x.([2]int)) }
func (h *distHeap) Pop() any {
	old := *h
	x := old[len(old)-1]
	*h = old[:len(old)-1]
	return x
}
