// Kata L0 · Arrays & Hashing
// Goal: Dictionary with default values, Set, iterating Characters
// Run:  cd swift && swift test --filter ArraysHashingKataTests   (delete the .disabled trait in the test file first)
// Stuck for 20+ minutes? Answers: swift/_answers/Katas/ArraysHashingKata.swift — log the kata as "hint" if you peek.

public enum ArraysHashingKata {
    /// How many times each character appears in s. Try `counts[ch, default: 0] += 1`.
    public static func charCount(_ s: String) -> [Character: Int] {
        // TODO: implement
        return [:]
    }

    /// nums with duplicates removed, first occurrences kept in order.
    public static func dedupe(_ nums: [Int]) -> [Int] {
        // TODO: implement
        return []
    }

    /// The first value seen a second time scanning left to right, or nil.
    /// Hint: Set.insert returns (inserted: Bool, memberAfterInsert: Element).
    public static func firstRepeat(_ nums: [Int]) -> Int? {
        // TODO: implement
        return nil
    }
}
