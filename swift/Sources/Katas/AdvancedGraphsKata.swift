// Kata L0 · Advanced Graphs
// Goal: Dijkstra with your MinHeap and a small Comparable struct
// Run:  cd swift && swift test --filter AdvancedGraphsKataTests   (delete the .disabled trait in the test file first)
// Stuck for 20+ minutes? Answers: swift/_answers/Katas/AdvancedGraphsKata.swift — log the kata as "hint" if you peek.

public enum AdvancedGraphsKata {
    /// Cheapest distance from src to every node over directed edges [from, to, weight]
    /// (weights >= 0). Unreachable nodes get -1. Use your MinHeap from the heap kata with a
    /// struct like `struct Entry: Comparable { let dist: Int; let node: Int }`.
    public static func shortestPaths(_ n: Int, _ edges: [[Int]], _ src: Int) -> [Int] {
        // TODO: implement
        return []
    }
}

// TODO: implement
