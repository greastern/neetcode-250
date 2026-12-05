// Kata L0 · Heap / Priority Queue
// Goal: writing a binary min-heap from memory (Swift has none built in, and LeetCode does not allow swift-collections)
// Run:  cd swift && swift test --filter HeapKataTests   (delete the .disabled trait in the test file first)
// Stuck for 20+ minutes? Answers: swift/_answers/Katas/HeapKata.swift — log the kata as "hint" if you peek.

/// Binary min-heap stored in an array. Parent of i is (i - 1) / 2; children are 2i + 1 and 2i + 2.
/// Need a max-heap? Push negated numbers, or wrap values in a struct with a reversed `<`.
public struct MinHeap<Element: Comparable> {
    private var items: [Element] = []

    public init() {}
    public init(_ values: [Element]) {
        for v in values { push(v) }
    }

    public var count: Int {
        //stub: return 0
        items.count
        //end
    }

    public var isEmpty: Bool {
        //stub: return true
        items.isEmpty
        //end
    }

    public func peek() -> Element? {
        //stub: return nil
        items.first
        //end
    }

    public mutating func push(_ x: Element) {
        //stub:
        items.append(x)
        var child = items.count - 1
        while child > 0 {
            let parent = (child - 1) / 2
            if items[child] < items[parent] {
                items.swapAt(child, parent)
                child = parent
            } else {
                break
            }
        }
        //end
    }

    public mutating func pop() -> Element? {
        //stub: return nil
        guard !items.isEmpty else { return nil }
        items.swapAt(0, items.count - 1)
        let top = items.removeLast()
        var parent = 0
        while true {
            let l = 2 * parent + 1
            let r = l + 1
            var smallest = parent
            if l < items.count && items[l] < items[smallest] { smallest = l }
            if r < items.count && items[r] < items[smallest] { smallest = r }
            if smallest == parent { break }
            items.swapAt(parent, smallest)
            parent = smallest
        }
        return top
        //end
    }
}

public enum HeapKata {
    /// The k smallest values in ascending order, using your MinHeap.
    public static func kSmallest(_ nums: [Int], _ k: Int) -> [Int] {
        //stub: return []
        var heap = MinHeap(nums)
        var out: [Int] = []
        while out.count < k, let x = heap.pop() {
            out.append(x)
        }
        return out
        //end
    }
}
