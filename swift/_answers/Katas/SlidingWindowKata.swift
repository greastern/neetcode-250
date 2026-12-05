// Kata L0 · Sliding Window
// Goal: a running sum: add what enters the window, subtract what leaves
// Run:  cd swift && swift test --filter SlidingWindowKataTests   (delete the .disabled trait in the test file first)
// Stuck for 20+ minutes? Answers: swift/_answers/Katas/SlidingWindowKata.swift — log the kata as "hint" if you peek.

public enum SlidingWindowKata {
    /// Largest sum of any k consecutive elements. 1 <= k <= nums.count. O(n).
    public static func maxWindowSum(_ nums: [Int], _ k: Int) -> Int {
        //stub: return 0
        var sum = nums[0..<k].reduce(0, +)
        var best = sum
        for i in k..<nums.count {
            sum += nums[i] - nums[i - k]
            best = max(best, sum)
        }
        return best
        //end
    }

    /// How many windows of size k have an average of at least threshold.
    public static func countWindowsAtLeast(_ nums: [Int], _ k: Int, _ threshold: Int) -> Int {
        //stub: return 0
        var count = 0
        var sum = 0
        for (i, n) in nums.enumerated() {
            sum += n
            if i >= k { sum -= nums[i - k] }
            if i >= k - 1 && sum >= threshold * k { count += 1 }
        }
        return count
        //end
    }
}
