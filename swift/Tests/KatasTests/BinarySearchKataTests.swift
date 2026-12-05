import Testing
@testable import Katas
import DS

@Suite(.disabled("Not started — delete this .disabled trait to begin"))
struct BinarySearchKataTests {

    @Test func lowerBound() {
        let a = [1, 3, 3, 5, 8]
        #expect(BinarySearchKata.lowerBound(a, 0) == 0)
        #expect(BinarySearchKata.lowerBound(a, 3) == 1)
        #expect(BinarySearchKata.lowerBound(a, 4) == 3)
        #expect(BinarySearchKata.lowerBound(a, 9) == 5)
        #expect(BinarySearchKata.lowerBound([], 5) == 0)
    }

    @Test func contains() {
        #expect(BinarySearchKata.contains([2, 4, 6], 4))
        #expect(!BinarySearchKata.contains([2, 4, 6], 5))
        #expect(!BinarySearchKata.contains([], 1))
    }

    @Test func firstTrue() {
        #expect(BinarySearchKata.firstTrue(0, 100) { $0 * $0 >= 50 } == 8)
        #expect(BinarySearchKata.firstTrue(1, 10) { _ in false } == 11)
        #expect(BinarySearchKata.firstTrue(1, 10) { _ in true } == 1)
    }
}
