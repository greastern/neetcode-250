// Kata L0 · Backtracking
// Goal: choose → explore → un-choose, and pruning a branch early
// Run:  go test ./go/katas/backtracking/      (flip `begun` to true in kata_test.go first)
// Stuck for 20+ minutes? Answers are in go/katas/_answers/backtracking/ — log the kata as "hint" if you peek.
package backtracking

// BinaryStrings returns every string of n characters made of '0' and '1', in sorted order.
// Build it with a recursive helper that appends a choice, recurses, then removes the choice.
func BinaryStrings(n int) []string {
	// TODO: implement
	return nil
}

// NoAdjacentOnes is BinaryStrings but skips any string with "11" in it. Don't generate and
// filter: refuse to place a '1' right after a '1' (that's pruning).
func NoAdjacentOnes(n int) []string {
	// TODO: implement
	return nil
}
