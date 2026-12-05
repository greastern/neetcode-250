// Kata L0 · Graphs
// Goal: adjacency lists, BFS distances, flood fill on a grid
// Run:  go test ./go/katas/graphs/      (flip `begun` to true in kata_test.go first)
// Stuck for 20+ minutes? Answers are in go/katas/_answers/graphs/ — log the kata as "hint" if you peek.
package graphs

// BuildAdj turns an undirected edge list over nodes 0..n-1 into an adjacency list.
// Neighbors appear in the order the edges are given.
func BuildAdj(n int, edges [][2]int) [][]int {
	//stub: return nil
	adj := make([][]int, n)
	for _, e := range edges {
		adj[e[0]] = append(adj[e[0]], e[1])
		adj[e[1]] = append(adj[e[1]], e[0])
	}
	return adj
	//end
}

// BFSDistances returns the number of edges from src to every node (-1 if unreachable).
func BFSDistances(adj [][]int, src int) []int {
	//stub: return nil
	dist := make([]int, len(adj))
	for i := range dist {
		dist[i] = -1
	}
	dist[src] = 0
	queue := []int{src}
	for len(queue) > 0 {
		u := queue[0]
		queue = queue[1:]
		for _, v := range adj[u] {
			if dist[v] == -1 {
				dist[v] = dist[u] + 1
				queue = append(queue, v)
			}
		}
	}
	return dist
	//end
}

// RegionSize returns how many '#' cells are connected (up/down/left/right) to (r, c),
// counting (r, c) itself. Returns 0 if (r, c) is '.'. Grid rows are strings.
func RegionSize(grid []string, r, c int) int {
	//stub: return -1
	if grid[r][c] != '#' {
		return 0
	}
	seen := map[[2]int]bool{{r, c}: true}
	stack := [][2]int{{r, c}}
	for len(stack) > 0 {
		cell := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			nr, nc := cell[0]+d[0], cell[1]+d[1]
			if nr < 0 || nc < 0 || nr >= len(grid) || nc >= len(grid[nr]) || grid[nr][nc] != '#' || seen[[2]int{nr, nc}] {
				continue
			}
			seen[[2]int{nr, nc}] = true
			stack = append(stack, [2]int{nr, nc})
		}
	}
	return len(seen)
	//end
}
