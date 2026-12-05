// Kata L0 · Graphs
// Goal: adjacency lists, BFS distances, flood fill on a grid of Characters
// Run:  cd swift && swift test --filter GraphsKataTests   (delete the .disabled trait in the test file first)
// Stuck for 20+ minutes? Answers: swift/_answers/Katas/GraphsKata.swift — log the kata as "hint" if you peek.

public enum GraphsKata {
    /// Undirected edges over nodes 0..<n (LeetCode passes edges as [[Int]]). Neighbours in edge order.
    public static func buildAdj(_ n: Int, _ edges: [[Int]]) -> [[Int]] {
        // TODO: implement
        return []
    }

    /// Edges from src to every node, -1 if unreachable.
    public static func bfsDistances(_ adj: [[Int]], _ src: Int) -> [Int] {
        // TODO: implement
        return []
    }

    /// How many "#" cells connect (up/down/left/right) to (r, c), including it. 0 if it's ".".
    /// Convert first: let g = grid.map { Array($0) }
    public static func regionSize(_ grid: [String], _ r: Int, _ c: Int) -> Int {
        // TODO: implement
        return -1
    }
}
