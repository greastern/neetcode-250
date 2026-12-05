import Testing
@testable import Katas
import DS

@Suite(.disabled("Not started — delete this .disabled trait to begin"))
struct GreedyKataTests {

    @Test func minCoins() {
        #expect(GreedyKata.minCoins(0) == 0)
        #expect(GreedyKata.minCoins(41) == 4)
        #expect(GreedyKata.minCoins(99) == 9)
    }

    @Test func contentChildren() {
        #expect(GreedyKata.contentChildren([1, 2, 3], [1, 1]) == 1)
        #expect(GreedyKata.contentChildren([1, 2], [3, 1, 2]) == 2)
    }
}
