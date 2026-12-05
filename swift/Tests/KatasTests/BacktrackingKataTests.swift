import Testing
@testable import Katas
import DS

@Suite(.disabled("Not started — delete this .disabled trait to begin"))
struct BacktrackingKataTests {

    @Test func binaryStrings() {
        #expect(BacktrackingKata.binaryStrings(2) == ["00", "01", "10", "11"])
        #expect(BacktrackingKata.binaryStrings(4).count == 16)
        #expect(BacktrackingKata.binaryStrings(0) == [""])
    }

    @Test func noAdjacentOnes() {
        #expect(BacktrackingKata.noAdjacentOnes(3) == ["000", "001", "010", "100", "101"])
    }
}
