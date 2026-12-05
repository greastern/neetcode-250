import Testing
@testable import Katas
import DS

@Suite(.disabled("Not started — delete this .disabled trait to begin"))
struct GraphsKataTests {

    @Test func adjacencyAndBFS() {
        let adj = GraphsKata.buildAdj(4, [[0, 1], [1, 2]])
        #expect(adj.count == 4 && adj[1] == [0, 2])
        #expect(GraphsKata.bfsDistances(adj, 0) == [0, 1, 2, -1])
    }

    @Test func regionSize() {
        let grid = ["##..", ".#..", "...#"]
        #expect(GraphsKata.regionSize(grid, 0, 0) == 3)
        #expect(GraphsKata.regionSize(grid, 2, 3) == 1)
        #expect(GraphsKata.regionSize(grid, 0, 3) == 0)
    }
}
