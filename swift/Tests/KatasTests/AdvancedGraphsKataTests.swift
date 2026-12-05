import Testing
@testable import Katas
import DS

@Suite(.disabled("Not started — delete this .disabled trait to begin"))
struct AdvancedGraphsKataTests {

    @Test func shortestPaths() {
        let edges = [[0, 1, 4], [0, 2, 1], [2, 1, 2], [1, 3, 1]]
        #expect(AdvancedGraphsKata.shortestPaths(5, edges, 0) == [0, 3, 1, 4, -1])
        #expect(AdvancedGraphsKata.shortestPaths(1, [], 0) == [0])
    }
}
