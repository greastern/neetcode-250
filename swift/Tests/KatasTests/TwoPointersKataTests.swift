import Testing
@testable import Katas
import DS

@Suite(.disabled("Not started — delete this .disabled trait to begin"))
struct TwoPointersKataTests {

    @Test func reverse() {
        var even = [1, 2, 3, 4]
        TwoPointersKata.reverse(&even)
        #expect(even == [4, 3, 2, 1])
        var odd = [1, 2, 3]
        TwoPointersKata.reverse(&odd)
        #expect(odd == [3, 2, 1])
        var empty: [Int] = []
        TwoPointersKata.reverse(&empty)
        #expect(empty == [])
    }

    @Test func isPalindrome() {
        #expect(TwoPointersKata.isPalindrome("racecar"))
        #expect(TwoPointersKata.isPalindrome("abba"))
        #expect(TwoPointersKata.isPalindrome(""))
        #expect(!TwoPointersKata.isPalindrome("abca"))
    }

    @Test func pairWithSum() {
        let pair = TwoPointersKata.pairWithSum([1, 3, 4, 6, 8], 10)
        #expect(pair?.0 == 2)
        #expect(pair?.1 == 3)
        #expect(TwoPointersKata.pairWithSum([1, 2], 10) == nil)
        #expect(TwoPointersKata.pairWithSum([5], 10) == nil)
    }
}
