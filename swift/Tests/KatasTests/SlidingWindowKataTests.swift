import Testing
@testable import Katas
import DS

@Suite(.disabled("Not started — delete this .disabled trait to begin"))
struct SlidingWindowKataTests {

    @Test func maxWindowSum() {
        #expect(SlidingWindowKata.maxWindowSum([1, 4, 2, 10, 2, 3, 1, 0, 20], 4) == 24)
        #expect(SlidingWindowKata.maxWindowSum([-3, -1, -2], 1) == -1)
        #expect(SlidingWindowKata.maxWindowSum([2, 2, 2], 3) == 6)
    }

    @Test func countWindowsAtLeast() {
        #expect(SlidingWindowKata.countWindowsAtLeast([2, 2, 2, 2, 5, 5, 5, 8], 3, 4) == 3)
        #expect(SlidingWindowKata.countWindowsAtLeast([1, 1], 2, 5) == 0)
    }
}
