// Kata L0 · 2-D Dynamic Programming
// Goal: allocating a 2-D slice and filling it row by row from base cases
// Run:  go test ./go/katas/dp_2d/      (flip `begun` to true in kata_test.go first)
// Stuck for 20+ minutes? Answers are in go/katas/_answers/dp_2d/ — log the kata as "hint" if you peek.
package dp2d

// GridPaths counts paths from the top-left to the bottom-right of an m x n grid moving only
// right or down. Make a [][]int table; the first row and column are all 1.
func GridPaths(m, n int) int {
	// TODO: implement
	return 0
}

// PathsAvoiding is GridPaths where blocked[r][c] == true cells can't be entered.
func PathsAvoiding(blocked [][]bool) int {
	// TODO: implement
	return 0
}
