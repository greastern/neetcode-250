// Kata L0 · Two Pointers
// Goal: inout parameters, swapAt, and turning a String into [Character] for indexing
// Run:  cd swift && swift test --filter TwoPointersKataTests   (delete the .disabled trait in the test file first)
// Stuck for 20+ minutes? Answers: swift/_answers/Katas/TwoPointersKata.swift — log the kata as "hint" if you peek.

public enum TwoPointersKata {
    /// Reverse nums in place with two indexes moving toward each other.
    public static func reverse(_ nums: inout [Int]) {
        // TODO: implement
    }

    /// Does s read the same both ways (exact characters)?
    /// Swift Strings can't be indexed by Int: convert once with `let chars = Array(s)`.
    public static func isPalindrome(_ s: String) -> Bool {
        // TODO: implement
        return false
    }

    /// Indexes of two different elements of a sorted array that add up to target, or nil. O(n).
    public static func pairWithSum(_ sorted: [Int], _ target: Int) -> (Int, Int)? {
        // TODO: implement
        return nil
    }
}
