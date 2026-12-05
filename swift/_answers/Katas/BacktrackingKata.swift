// Kata L0 · Backtracking
// Goal: a nested recursive function: choose, explore, un-choose, and pruning
// Run:  cd swift && swift test --filter BacktrackingKataTests   (delete the .disabled trait in the test file first)
// Stuck for 20+ minutes? Answers: swift/_answers/Katas/BacktrackingKata.swift — log the kata as "hint" if you peek.

public enum BacktrackingKata {
    /// Every n-character string of "0" and "1", in sorted order.
    public static func binaryStrings(_ n: Int) -> [String] {
        //stub: return []
        var out: [String] = []
        var cur: [Character] = []
        func build() {
            if cur.count == n {
                out.append(String(cur))
                return
            }
            for ch: Character in ["0", "1"] {
                cur.append(ch)
                build()
                cur.removeLast()
            }
        }
        build()
        return out
        //end
    }

    /// Same, but never place a "1" right after a "1" (prune instead of filtering at the end).
    public static func noAdjacentOnes(_ n: Int) -> [String] {
        //stub: return []
        var out: [String] = []
        var cur: [Character] = []
        func build() {
            if cur.count == n {
                out.append(String(cur))
                return
            }
            cur.append("0")
            build()
            cur.removeLast()
            if cur.last != "1" {
                cur.append("1")
                build()
                cur.removeLast()
            }
        }
        build()
        return out
        //end
    }
}
