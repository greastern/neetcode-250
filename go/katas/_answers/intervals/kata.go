// Kata L0 · Intervals
// Goal: sort.Slice with a custom less function, and a reliable overlap test
// Run:  go test ./go/katas/intervals/      (flip `begun` to true in kata_test.go first)
// Stuck for 20+ minutes? Answers are in go/katas/_answers/intervals/ — log the kata as "hint" if you peek.
package intervals

import "sort"

//stubonly: var _ = sort.Slice // delete this line once your code uses sort

// SortByStart sorts intervals by start, breaking ties by end, in place.
func SortByStart(iv [][2]int) {
	//stub:
	sort.Slice(iv, func(i, j int) bool {
		if iv[i][0] != iv[j][0] {
			return iv[i][0] < iv[j][0]
		}
		return iv[i][1] < iv[j][1]
	})
	//end
}

// Overlap reports whether closed intervals a and b share at least one point
// ([1,3] and [3,5] overlap; [1,2] and [3,4] don't).
func Overlap(a, b [2]int) bool {
	//stub: return false
	return a[0] <= b[1] && b[0] <= a[1]
	//end
}

// CanAttendAll reports whether no two meetings overlap. Meetings are half-open here:
// [1,3) and [3,5) don't clash. Sort, then compare neighbours.
func CanAttendAll(meetings [][2]int) bool {
	//stub: return false
	m := append([][2]int(nil), meetings...)
	SortByStart(m)
	for i := 1; i < len(m); i++ {
		if m[i][0] < m[i-1][1] {
			return false
		}
	}
	return true
	//end
}
