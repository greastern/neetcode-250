import Testing
@testable import Katas
import DS

@Suite(.disabled("Not started — delete this .disabled trait to begin"))
struct MathKataTests {

    @Test func math() {
        #expect(MathKata.gcd(12, 18) == 6)
        #expect(MathKata.gcd(7, 0) == 7)
        #expect(MathKata.gcd(17, 5) == 1)
        #expect(MathKata.digitSum(0) == 0)
        #expect(MathKata.digitSum(9875) == 29)
        let a = MathKata.rotatedPosition(0, 0, 3)
        #expect(a.0 == 0 && a.1 == 2)
        let b = MathKata.rotatedPosition(0, 2, 3)
        #expect(b.0 == 2 && b.1 == 2)
        let c = MathKata.rotatedPosition(1, 0, 3)
        #expect(c.0 == 0 && c.1 == 1)
    }
}
