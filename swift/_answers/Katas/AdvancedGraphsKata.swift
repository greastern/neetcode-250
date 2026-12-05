// Kata L0 · Advanced Graphs
// Goal: Dijkstra with your MinHeap and a small Comparable struct
// Run:  cd swift && swift test --filter AdvancedGraphsKataTests   (delete the .disabled trait in the test file first)
// Stuck for 20+ minutes? Answers: swift/_answers/Katas/AdvancedGraphsKata.swift — log the kata as "hint" if you peek.

public enum AdvancedGraphsKata {
    /// Cheapest distance from src to every node over directed edges [from, to, weight]
    /// (weights >= 0). Unreachable nodes get -1. Use your MinHeap from the heap kata with a
    /// struct like `struct Entry: Comparable { let dist: Int; let node: Int }`.
    public static func shortestPaths(_ n: Int, _ edges: [[Int]], _ src: Int) -> [Int] {
        //stub: return []
        var adj = Array(repeating: [(to: Int, w: Int)](), count: n)
        for e in edges { adj[e[0]].append((to: e[1], w: e[2])) }
        var dist = Array(repeating: -1, count: n)
        var heap = MinHeap<Entry>()
        heap.push(Entry(dist: 0, node: src))
        while let top = heap.pop() {
            if dist[top.node] != -1 { continue } // stale entry, already settled
            dist[top.node] = top.dist
            for e in adj[top.node] where dist[e.to] == -1 {
                heap.push(Entry(dist: top.dist + e.w, node: e.to))
            }
        }
        return dist
        //end
    }
}

//stub:
private struct Entry: Comparable {
    let dist: Int
    let node: Int
    static func < (a: Entry, b: Entry) -> Bool { a.dist < b.dist }
}
//end
