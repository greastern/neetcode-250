// Kata L0 · Intervals
// Goal: sorted(by:) with a custom comparison, and a reliable overlap test
// Run:  cd swift && swift test --filter IntervalsKataTests   (delete the .disabled trait in the test file first)
// Stuck for 20+ minutes? Answers: swift/_answers/Katas/IntervalsKata.swift — log the kata as "hint" if you peek.

public enum IntervalsKata {
    /// Sorted by start, ties by end. Intervals are [start, end] like LeetCode's [[Int]].
    public static func sortedByStart(_ iv: [[Int]]) -> [[Int]] {
        // TODO: implement
        return []
    }

    /// Do closed intervals share a point? ([1,3] and [3,5] do; [1,2] and [3,4] don't.)
    public static func overlap(_ a: [Int], _ b: [Int]) -> Bool {
        // TODO: implement
        return false
    }

    /// Half-open meetings: [1,3) and [3,5) don't clash. Can one person attend them all?
    public static func canAttendAll(_ meetings: [[Int]]) -> Bool {
        // TODO: implement
        return false
    }
}
