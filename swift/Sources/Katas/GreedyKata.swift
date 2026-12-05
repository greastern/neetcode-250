// Kata L0 · Greedy
// Goal: sorted(), then the best local choice
// Run:  cd swift && swift test --filter GreedyKataTests   (delete the .disabled trait in the test file first)
// Stuck for 20+ minutes? Answers: swift/_answers/Katas/GreedyKata.swift — log the kata as "hint" if you peek.

public enum GreedyKata {
    /// Fewest US coins (25, 10, 5, 1) that make amount. Greedy works for these coins but NOT
    /// for every coin set — that's why Coin Change (LeetCode 322) needs DP.
    public static func minCoins(_ amount: Int) -> Int {
        // TODO: implement
        return -1
    }

    /// Child i is happy with a cookie of size >= greed[i]; one cookie per child. Most happy children?
    public static func contentChildren(_ greed: [Int], _ cookies: [Int]) -> Int {
        // TODO: implement
        return -1
    }
}
