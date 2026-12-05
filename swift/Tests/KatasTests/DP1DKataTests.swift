import Testing
@testable import Katas
import DS

@Suite(.disabled("Not started — delete this .disabled trait to begin"))
struct DP1DKataTests {

    @Test(arguments: [(0, 0), (1, 1), (2, 1), (10, 55), (50, 12_586_269_025)])
    func fib(n: Int, want: Int) {
        #expect(DP1DKata.fibMemo(n) == want)
        #expect(DP1DKata.fibTable(n) == want)
    }
}
