import Testing
@testable import Katas
import DS

@Suite(.disabled("Not started — delete this .disabled trait to begin"))
struct IntervalsKataTests {

    @Test func sortedByStart() {
        #expect(IntervalsKata.sortedByStart([[5, 6], [1, 9], [1, 2], [3, 4]]) == [[1, 2], [1, 9], [3, 4], [5, 6]])
    }

    @Test func overlap() {
        #expect(IntervalsKata.overlap([1, 3], [3, 5]))
        #expect(!IntervalsKata.overlap([1, 2], [3, 4]))
        #expect(IntervalsKata.overlap([1, 10], [2, 3]))
        #expect(!IntervalsKata.overlap([5, 6], [1, 2]))
    }

    @Test func canAttendAll() {
        #expect(IntervalsKata.canAttendAll([[5, 8], [1, 3], [3, 5]]))
        #expect(!IntervalsKata.canAttendAll([[0, 30], [5, 10]]))
        #expect(IntervalsKata.canAttendAll([]))
    }
}
