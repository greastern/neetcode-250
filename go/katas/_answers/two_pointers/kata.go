// Kata L0 · Two Pointers
// Goal: index arithmetic, swapping in place, strings as bytes
// Run:  go test ./go/katas/two_pointers/      (flip `begun` to true in kata_test.go first)
// Stuck for 20+ minutes? Answers are in go/katas/_answers/two_pointers/ — log the kata as "hint" if you peek.
package twopointers

// Reverse reverses nums in place. Use two indexes moving toward each other.
func Reverse(nums []int) {
	//stub:
	for l, r := 0, len(nums)-1; l < r; l, r = l+1, r-1 {
		nums[l], nums[r] = nums[r], nums[l]
	}
	//end
}

// IsPalindrome reports whether s reads the same both ways (exact characters, ASCII input).
// s[i] is a byte in Go; that's fine for ASCII.
func IsPalindrome(s string) bool {
	//stub: return false
	for l, r := 0, len(s)-1; l < r; l, r = l+1, r-1 {
		if s[l] != s[r] {
			return false
		}
	}
	return true
	//end
}

// PairWithSum takes a sorted slice and returns the indexes of two different elements that add
// up to target, or -1, -1. Must be O(n): start at both ends and move one side each step.
func PairWithSum(sorted []int, target int) (int, int) {
	//stub: return -1, -1
	l, r := 0, len(sorted)-1
	for l < r {
		sum := sorted[l] + sorted[r]
		switch {
		case sum == target:
			return l, r
		case sum < target:
			l++
		default:
			r--
		}
	}
	return -1, -1
	//end
}
