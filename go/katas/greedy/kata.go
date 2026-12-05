// Kata L0 · Greedy
// Goal: sort first, then take the best local choice and never look back
// Run:  go test ./go/katas/greedy/      (flip `begun` to true in kata_test.go first)
// Stuck for 20+ minutes? Answers are in go/katas/_answers/greedy/ — log the kata as "hint" if you peek.
package greedy

import "sort"

var _ = sort.Ints // delete this line once your code uses sort

// MinCoins returns the fewest US coins (25, 10, 5, 1 cents) that make amount.
// Greedy works here because US coins are "canonical". It does NOT work for every coin set —
// that's why Coin Change (LeetCode 322) needs DP.
func MinCoins(amount int) int {
	// TODO: implement
	return -1
}

// ContentChildren: each child i is happy with a cookie of size >= greed[i]; each cookie goes
// to at most one child. Return the most happy children. Sort both, then match smallest first.
func ContentChildren(greed, cookies []int) int {
	// TODO: implement
	return -1
}
