// Kata L0 · Arrays & Hashing
// Goal: maps, the "comma ok" idiom, ranging over strings (runes)
// Run:  go test ./go/katas/arrays_hashing/      (flip `begun` to true in kata_test.go first)
// Stuck for 20+ minutes? Answers are in go/katas/_answers/arrays_hashing/ — log the kata as "hint" if you peek.
package arrayshashing

// CharCount returns how many times each character appears in s.
func CharCount(s string) map[rune]int {
	//stub: return nil
	m := make(map[rune]int)
	for _, r := range s {
		m[r]++
	}
	return m
	//end
}

// Dedupe removes duplicates from nums, keeping first occurrences in their original order.
func Dedupe(nums []int) []int {
	//stub: return nil
	seen := make(map[int]bool)
	out := []int{}
	for _, n := range nums {
		if !seen[n] {
			seen[n] = true
			out = append(out, n)
		}
	}
	return out
	//end
}

// FirstRepeat returns the first value seen a second time while scanning left to right.
// The bool is false when nothing repeats. Use the "comma ok" form: v, ok := m[key].
func FirstRepeat(nums []int) (int, bool) {
	//stub: return 0, false
	seen := map[int]struct{}{}
	for _, n := range nums {
		if _, ok := seen[n]; ok {
			return n, true
		}
		seen[n] = struct{}{}
	}
	return 0, false
	//end
}
