// Kata L0 · Intervals
// Goal: sort.Slice with a custom less function, and a reliable overlap test
// Run:  go test ./go/katas/intervals/      (flip `begun` to true in kata_test.go first)
// Stuck for 20+ minutes? Answers are in go/katas/_answers/intervals/ — log the kata as "hint" if you peek.
package intervals

import "sort"

var _ = sort.Slice // delete this line once your code uses sort

// SortByStart sorts intervals by start, breaking ties by end, in place.
func SortByStart(iv [][2]int) {
	// TODO: implement
}

// Overlap reports whether closed intervals a and b share at least one point
// ([1,3] and [3,5] overlap; [1,2] and [3,4] don't).
func Overlap(a, b [2]int) bool {
	// TODO: implement
	return false
}

// CanAttendAll reports whether no two meetings overlap. Meetings are half-open here:
// [1,3) and [3,5) don't clash. Sort, then compare neighbours.
func CanAttendAll(meetings [][2]int) bool {
	// TODO: implement
	return false
}
