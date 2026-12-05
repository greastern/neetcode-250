// Kata L0 · Binary Search
// Goal: one loop template you trust, used two ways
// Run:  go test ./go/katas/binary_search/      (flip `begun` to true in kata_test.go first)
// Stuck for 20+ minutes? Answers are in go/katas/_answers/binary_search/ — log the kata as "hint" if you peek.
package binarysearch

// LowerBound returns the first index i with sorted[i] >= target, or len(sorted) if none.
// Use lo, hi := 0, len(sorted) and loop while lo < hi.
func LowerBound(sorted []int, target int) int {
	//stub: return -1
	lo, hi := 0, len(sorted)
	for lo < hi {
		mid := lo + (hi-lo)/2
		if sorted[mid] < target {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	return lo
	//end
}

// Contains reports whether target is in sorted. Build it on LowerBound.
func Contains(sorted []int, target int) bool {
	//stub: return false
	i := LowerBound(sorted, target)
	return i < len(sorted) && sorted[i] == target
	//end
}

// FirstTrue returns the smallest x in [lo, hi] for which ok(x) is true, or hi+1 if none is.
// ok must be false...false,true...true across the range. This is "binary search on the
// answer", the trick behind Koko Eating Bananas and Ship Packages Within D Days.
func FirstTrue(lo, hi int, ok func(int) bool) int {
	//stub: return -1
	hi++
	for lo < hi {
		mid := lo + (hi-lo)/2
		if ok(mid) {
			hi = mid
		} else {
			lo = mid + 1
		}
	}
	return lo
	//end
}
