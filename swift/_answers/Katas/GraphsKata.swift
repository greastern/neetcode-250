// Kata L0 · Graphs
// Goal: adjacency lists, BFS distances, flood fill on a grid of Characters
// Run:  cd swift && swift test --filter GraphsKataTests   (delete the .disabled trait in the test file first)
// Stuck for 20+ minutes? Answers: swift/_answers/Katas/GraphsKata.swift — log the kata as "hint" if you peek.

public enum GraphsKata {
    /// Undirected edges over nodes 0..<n (LeetCode passes edges as [[Int]]). Neighbours in edge order.
    public static func buildAdj(_ n: Int, _ edges: [[Int]]) -> [[Int]] {
        //stub: return []
        var adj = Array(repeating: [Int](), count: n)
        for e in edges {
            adj[e[0]].append(e[1])
            adj[e[1]].append(e[0])
        }
        return adj
        //end
    }

    /// Edges from src to every node, -1 if unreachable.
    public static func bfsDistances(_ adj: [[Int]], _ src: Int) -> [Int] {
        //stub: return []
        var dist = Array(repeating: -1, count: adj.count)
        dist[src] = 0
        var queue = [src]
        var head = 0
        while head < queue.count {
            let u = queue[head]
            head += 1
            for v in adj[u] where dist[v] == -1 {
                dist[v] = dist[u] + 1
                queue.append(v)
            }
        }
        return dist
        //end
    }

    /// How many "#" cells connect (up/down/left/right) to (r, c), including it. 0 if it's ".".
    /// Convert first: let g = grid.map { Array($0) }
    public static func regionSize(_ grid: [String], _ r: Int, _ c: Int) -> Int {
        //stub: return -1
        let g = grid.map { Array($0) }
        guard g[r][c] == "#" else { return 0 }
        var seen: Set<[Int]> = [[r, c]]
        var stack = [[r, c]]
        while let cell = stack.popLast() {
            for (dr, dc) in [(1, 0), (-1, 0), (0, 1), (0, -1)] {
                let nr = cell[0] + dr
                let nc = cell[1] + dc
                guard nr >= 0, nc >= 0, nr < g.count, nc < g[nr].count,
                      g[nr][nc] == "#", !seen.contains([nr, nc]) else { continue }
                seen.insert([nr, nc])
                stack.append([nr, nc])
            }
        }
        return seen.count
        //end
    }
}
