// Kata L0 · Sliding Window
// Goal: keep a running sum: add the element entering, subtract the one leaving
// Run:  go test ./go/katas/sliding_window/      (flip `begun` to true in kata_test.go first)
// Stuck for 20+ minutes? Answers are in go/katas/_answers/sliding_window/ — log the kata as "hint" if you peek.
package slidingwindow

// MaxWindowSum returns the largest sum of any k consecutive elements. 1 <= k <= len(nums).
// O(n): don't re-add the whole window each step.
func MaxWindowSum(nums []int, k int) int {
	//stub: return 0
	sum := 0
	for i := 0; i < k; i++ {
		sum += nums[i]
	}
	best := sum
	for i := k; i < len(nums); i++ {
		sum += nums[i] - nums[i-k]
		best = max(best, sum)
	}
	return best
	//end
}

// CountWindowsAtLeast counts windows of size k whose average is at least threshold.
func CountWindowsAtLeast(nums []int, k, threshold int) int {
	//stub: return 0
	count, sum := 0, 0
	for i, n := range nums {
		sum += n
		if i >= k {
			sum -= nums[i-k]
		}
		if i >= k-1 && sum >= threshold*k {
			count++
		}
	}
	return count
	//end
}
