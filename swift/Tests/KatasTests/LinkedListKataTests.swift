import Testing
@testable import Katas
import DS

@Suite(.disabled("Not started — delete this .disabled trait to begin"))
struct LinkedListKataTests {

    @Test func length() {
        #expect(LinkedListKata.length(ListNode.from([1, 2, 3])) == 3)
        #expect(LinkedListKata.length(nil) == 0)
    }

    @Test func nth() {
        let l = ListNode.from([10, 20, 30])
        #expect(LinkedListKata.nth(l, 2) == 30)
        #expect(LinkedListKata.nth(l, 3) == nil)
        #expect(LinkedListKata.nth(nil, 0) == nil)
    }

    @Test func middle() {
        #expect(LinkedListKata.middle(ListNode.from([1, 2, 3, 4, 5]))?.val == 3)
        #expect(LinkedListKata.middle(ListNode.from([1, 2, 3, 4]))?.val == 3)
        #expect(LinkedListKata.middle(nil) == nil)
    }

    @Test func pushFront() {
        #expect(LinkedListKata.pushFront(ListNode.from([2, 3]), 1).values == [1, 2, 3])
    }
}
