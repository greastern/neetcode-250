// Kata L0 · 1-D Dynamic Programming
// Goal: the same answer top-down (memo) and bottom-up (table)
// Run:  cd swift && swift test --filter DP1DKataTests   (delete the .disabled trait in the test file first)
// Stuck for 20+ minutes? Answers: swift/_answers/Katas/DP1DKata.swift — log the kata as "hint" if you peek.

public enum DP1DKata {
    /// Fib(0) = 0, Fib(1) = 1. Recursion plus a [Int: Int] memo.
    public static func fibMemo(_ n: Int) -> Int {
        //stub: return -1
        var memo: [Int: Int] = [:]
        func f(_ k: Int) -> Int {
            if k < 2 { return k }
            if let v = memo[k] { return v }
            let v = f(k - 1) + f(k - 2)
            memo[k] = v
            return v
        }
        return f(n)
        //end
    }

    /// Same answer bottom-up with two variables.
    public static func fibTable(_ n: Int) -> Int {
        //stub: return -1
        var a = 0
        var b = 1
        for _ in 0..<n {
            (a, b) = (b, a + b)
        }
        return a
        //end
    }
}
