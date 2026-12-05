import Testing
@testable import Katas
import DS

@Suite(.disabled("Not started — delete this .disabled trait to begin"))
struct DP2DKataTests {

    @Test func gridPaths() {
        #expect(DP2DKata.gridPaths(1, 1) == 1)
        #expect(DP2DKata.gridPaths(3, 7) == 28)
        #expect(DP2DKata.gridPaths(3, 2) == 3)
    }

    @Test func pathsAvoiding() {
        let b = [[false, false, false], [false, true, false], [false, false, false]]
        #expect(DP2DKata.pathsAvoiding(b) == 2)
        #expect(DP2DKata.pathsAvoiding([[true]]) == 0)
    }
}
