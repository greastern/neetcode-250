// Kata L0 · Arrays & Hashing
// Goal: Dictionary with default values, Set, iterating Characters
// Run:  cd swift && swift test --filter ArraysHashingKataTests   (delete the .disabled trait in the test file first)
// Stuck for 20+ minutes? Answers: swift/_answers/Katas/ArraysHashingKata.swift — log the kata as "hint" if you peek.

public enum ArraysHashingKata {
    /// How many times each character appears in s. Try `counts[ch, default: 0] += 1`.
    public static func charCount(_ s: String) -> [Character: Int] {
        //stub: return [:]
        var counts: [Character: Int] = [:]
        for ch in s {
            counts[ch, default: 0] += 1
        }
        return counts
        //end
    }

    /// nums with duplicates removed, first occurrences kept in order.
    public static func dedupe(_ nums: [Int]) -> [Int] {
        //stub: return []
        var seen = Set<Int>()
        var out: [Int] = []
        for n in nums where !seen.contains(n) {
            seen.insert(n)
            out.append(n)
        }
        return out
        //end
    }

    /// The first value seen a second time scanning left to right, or nil.
    /// Hint: Set.insert returns (inserted: Bool, memberAfterInsert: Element).
    public static func firstRepeat(_ nums: [Int]) -> Int? {
        //stub: return nil
        var seen = Set<Int>()
        for n in nums {
            if !seen.insert(n).inserted {
                return n
            }
        }
        return nil
        //end
    }
}
