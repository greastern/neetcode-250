import Testing
@testable import Katas
import DS

@Suite(.disabled("Not started — delete this .disabled trait to begin"))
struct ArraysHashingKataTests {

    @Test func charCount() {
        #expect(ArraysHashingKata.charCount("hello") == ["h": 1, "e": 1, "l": 2, "o": 1])
        #expect(ArraysHashingKata.charCount("").isEmpty)
    }

    @Test func dedupe() {
        #expect(ArraysHashingKata.dedupe([3, 1, 3, 2, 1]) == [3, 1, 2])
        #expect(ArraysHashingKata.dedupe([]) == [])
        #expect(ArraysHashingKata.dedupe([7, 7, 7]) == [7])
    }

    @Test func firstRepeat() {
        #expect(ArraysHashingKata.firstRepeat([2, 5, 1, 5, 2]) == 5)
        #expect(ArraysHashingKata.firstRepeat([1, 2, 3]) == nil)
    }
}
