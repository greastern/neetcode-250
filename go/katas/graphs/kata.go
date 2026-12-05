// Kata L0 · Graphs
// Goal: adjacency lists, BFS distances, flood fill on a grid
// Run:  go test ./go/katas/graphs/      (flip `begun` to true in kata_test.go first)
// Stuck for 20+ minutes? Answers are in go/katas/_answers/graphs/ — log the kata as "hint" if you peek.
package graphs

// BuildAdj turns an undirected edge list over nodes 0..n-1 into an adjacency list.
// Neighbors appear in the order the edges are given.
func BuildAdj(n int, edges [][2]int) [][]int {
	// TODO: implement
	return nil
}

// BFSDistances returns the number of edges from src to every node (-1 if unreachable).
func BFSDistances(adj [][]int, src int) []int {
	// TODO: implement
	return nil
}

// RegionSize returns how many '#' cells are connected (up/down/left/right) to (r, c),
// counting (r, c) itself. Returns 0 if (r, c) is '.'. Grid rows are strings.
func RegionSize(grid []string, r, c int) int {
	// TODO: implement
	return -1
}
