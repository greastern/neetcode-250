// Kata L0 · Binary Search
// Goal: one loop template you trust, used two ways
// Run:  cd swift && swift test --filter BinarySearchKataTests   (delete the .disabled trait in the test file first)
// Stuck for 20+ minutes? Answers: swift/_answers/Katas/BinarySearchKata.swift — log the kata as "hint" if you peek.

public enum BinarySearchKata {
    /// First index i with sorted[i] >= target, or sorted.count if none. Loop while lo < hi.
    public static func lowerBound(_ sorted: [Int], _ target: Int) -> Int {
        // TODO: implement
        return -1
    }

    /// Is target in sorted? Build it on lowerBound.
    public static func contains(_ sorted: [Int], _ target: Int) -> Bool {
        // TODO: implement
        return false
    }

    /// Smallest x in lo...hi where ok(x) is true (ok is false...false, true...true), or hi + 1.
    /// "Binary search on the answer": the trick behind Koko Eating Bananas.
    public static func firstTrue(_ lo: Int, _ hi: Int, _ ok: (Int) -> Bool) -> Int {
        // TODO: implement
        return -1
    }
}
