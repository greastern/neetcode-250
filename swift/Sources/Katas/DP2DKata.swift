// Kata L0 · 2-D Dynamic Programming
// Goal: building a 2-D array with Array(repeating:count:) and filling it from base cases
// Run:  cd swift && swift test --filter DP2DKataTests   (delete the .disabled trait in the test file first)
// Stuck for 20+ minutes? Answers: swift/_answers/Katas/DP2DKata.swift — log the kata as "hint" if you peek.

public enum DP2DKata {
    /// Paths from top-left to bottom-right of an m x n grid moving only right or down.
    public static func gridPaths(_ m: Int, _ n: Int) -> Int {
        // TODO: implement
        return 0
    }

    /// Same, but blocked[r][c] == true can't be entered.
    public static func pathsAvoiding(_ blocked: [[Bool]]) -> Int {
        // TODO: implement
        return 0
    }
}
