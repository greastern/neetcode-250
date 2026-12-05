import Testing
@testable import Katas
import DS

@Suite(.disabled("Not started — delete this .disabled trait to begin"))
struct HeapKataTests {

    @Test func heapOrder() {
        var h = MinHeap<Int>()
        #expect(h.pop() == nil)
        for v in [4, 8, 2, 6, 2] { h.push(v) }
        #expect(h.peek() == 2)
        #expect(h.count == 5)
        var out: [Int] = []
        while let x = h.pop() { out.append(x) }
        #expect(out == [2, 2, 4, 6, 8])
        #expect(h.isEmpty)
    }

    @Test func kSmallest() {
        #expect(HeapKata.kSmallest([5, 1, 9, 3, 7, 1], 3) == [1, 1, 3])
        #expect(HeapKata.kSmallest([2], 5) == [2])
    }
}
