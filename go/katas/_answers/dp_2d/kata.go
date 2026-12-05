// Kata L0 · 2-D Dynamic Programming
// Goal: allocating a 2-D slice and filling it row by row from base cases
// Run:  go test ./go/katas/dp_2d/      (flip `begun` to true in kata_test.go first)
// Stuck for 20+ minutes? Answers are in go/katas/_answers/dp_2d/ — log the kata as "hint" if you peek.
package dp2d

// GridPaths counts paths from the top-left to the bottom-right of an m x n grid moving only
// right or down. Make a [][]int table; the first row and column are all 1.
func GridPaths(m, n int) int {
	//stub: return 0
	dp := make([][]int, m)
	for r := range dp {
		dp[r] = make([]int, n)
		for c := range dp[r] {
			if r == 0 || c == 0 {
				dp[r][c] = 1
			} else {
				dp[r][c] = dp[r-1][c] + dp[r][c-1]
			}
		}
	}
	return dp[m-1][n-1]
	//end
}

// PathsAvoiding is GridPaths where blocked[r][c] == true cells can't be entered.
func PathsAvoiding(blocked [][]bool) int {
	//stub: return 0
	m, n := len(blocked), len(blocked[0])
	dp := make([][]int, m)
	for r := range dp {
		dp[r] = make([]int, n)
		for c := range dp[r] {
			switch {
			case blocked[r][c]:
				dp[r][c] = 0
			case r == 0 && c == 0:
				dp[r][c] = 1
			default:
				if r > 0 {
					dp[r][c] += dp[r-1][c]
				}
				if c > 0 {
					dp[r][c] += dp[r][c-1]
				}
			}
		}
	}
	return dp[m-1][n-1]
	//end
}
