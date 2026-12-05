import Testing
@testable import Katas
import DS

@Suite(.disabled("Not started — delete this .disabled trait to begin"))
struct BitsKataTests {

    @Test func bits() {
        #expect(BitsKata.isSet(0b1010, 1))
        #expect(!BitsKata.isSet(0b1010, 0))
        #expect(BitsKata.isSet(1 << 31, 31))
        #expect(BitsKata.popCount(0) == 0)
        #expect(BitsKata.popCount(0b1011) == 3)
        #expect(BitsKata.popCount(UInt32.max) == 32)
        #expect(BitsKata.isPowerOfTwo(64))
        #expect(!BitsKata.isPowerOfTwo(0))
        #expect(!BitsKata.isPowerOfTwo(12))
        #expect(BitsKata.singleOdd([4, 1, 2, 1, 2]) == 4)
    }
}
