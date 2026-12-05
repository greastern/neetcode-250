// Kata L0 · 2-D Dynamic Programming
// Goal: building a 2-D array with Array(repeating:count:) and filling it from base cases
// Run:  cd swift && swift test --filter DP2DKataTests   (delete the .disabled trait in the test file first)
// Stuck for 20+ minutes? Answers: swift/_answers/Katas/DP2DKata.swift — log the kata as "hint" if you peek.

public enum DP2DKata {
    /// Paths from top-left to bottom-right of an m x n grid moving only right or down.
    public static func gridPaths(_ m: Int, _ n: Int) -> Int {
        //stub: return 0
        var dp = Array(repeating: Array(repeating: 1, count: n), count: m)
        for r in 1..<max(m, 1) {
            for c in 1..<max(n, 1) {
                dp[r][c] = dp[r - 1][c] + dp[r][c - 1]
            }
        }
        return dp[m - 1][n - 1]
        //end
    }

    /// Same, but blocked[r][c] == true can't be entered.
    public static func pathsAvoiding(_ blocked: [[Bool]]) -> Int {
        //stub: return 0
        let m = blocked.count
        let n = blocked[0].count
        var dp = Array(repeating: Array(repeating: 0, count: n), count: m)
        for r in 0..<m {
            for c in 0..<n {
                if blocked[r][c] { continue }
                if r == 0 && c == 0 { dp[r][c] = 1; continue }
                if r > 0 { dp[r][c] += dp[r - 1][c] }
                if c > 0 { dp[r][c] += dp[r][c - 1] }
            }
        }
        return dp[m - 1][n - 1]
        //end
    }
}
