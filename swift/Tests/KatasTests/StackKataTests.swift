import Testing
@testable import Katas
import DS

@Suite(.disabled("Not started — delete this .disabled trait to begin"))
struct StackKataTests {

    @Test func stack() {
        var s = Stack<String>()
        #expect(s.pop() == nil)
        s.push("a")
        s.push("b")
        #expect(s.peek() == "b")
        #expect(s.count == 2)
        #expect(s.pop() == "b")
        #expect(s.pop() == "a")
        #expect(s.count == 0)
    }

    @Test func queue() {
        var q = Queue<Int>()
        for i in 1...100 { q.enqueue(i) }
        for want in 1...100 { #expect(q.dequeue() == want) }
        #expect(q.dequeue() == nil)
        #expect(q.count == 0)
    }
}
