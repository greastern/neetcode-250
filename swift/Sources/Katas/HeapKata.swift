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
        // TODO: implement
        return 0
    }

    public var isEmpty: Bool {
        // TODO: implement
        return true
    }

    public func peek() -> Element? {
        // TODO: implement
        return nil
    }

    public mutating func push(_ x: Element) {
        // TODO: implement
    }

    public mutating func pop() -> Element? {
        // TODO: implement
        return nil
    }
}

public enum HeapKata {
    /// The k smallest values in ascending order, using your MinHeap.
    public static func kSmallest(_ nums: [Int], _ k: Int) -> [Int] {
        // TODO: implement
        return []
    }
}
