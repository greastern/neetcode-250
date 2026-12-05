// Kata L0 · Binary Search
// Goal: one loop template you trust, used two ways
// Run:  cd swift && swift test --filter BinarySearchKataTests   (delete the .disabled trait in the test file first)
// Stuck for 20+ minutes? Answers: swift/_answers/Katas/BinarySearchKata.swift — log the kata as "hint" if you peek.

public enum BinarySearchKata {
    /// First index i with sorted[i] >= target, or sorted.count if none. Loop while lo < hi.
    public static func lowerBound(_ sorted: [Int], _ target: Int) -> Int {
        //stub: return -1
        var lo = 0
        var hi = sorted.count
        while lo < hi {
            let mid = lo + (hi - lo) / 2
            if sorted[mid] < target { lo = mid + 1 } else { hi = mid }
        }
        return lo
        //end
    }

    /// Is target in sorted? Build it on lowerBound.
    public static func contains(_ sorted: [Int], _ target: Int) -> Bool {
        //stub: return false
        let i = lowerBound(sorted, target)
        return i < sorted.count && sorted[i] == target
        //end
    }

    /// Smallest x in lo...hi where ok(x) is true (ok is false...false, true...true), or hi + 1.
    /// "Binary search on the answer": the trick behind Koko Eating Bananas.
    public static func firstTrue(_ lo: Int, _ hi: Int, _ ok: (Int) -> Bool) -> Int {
        //stub: return -1
        var lo = lo
        var hi = hi + 1
        while lo < hi {
            let mid = lo + (hi - lo) / 2
            if ok(mid) { hi = mid } else { lo = mid + 1 }
        }
        return lo
        //end
    }
}
