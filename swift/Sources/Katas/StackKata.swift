// Kata L0 · Stack
// Goal: generic structs, mutating methods, and a queue that is O(1) per operation
// Run:  cd swift && swift test --filter StackKataTests   (delete the .disabled trait in the test file first)
// Stuck for 20+ minutes? Answers: swift/_answers/Katas/StackKata.swift — log the kata as "hint" if you peek.

/// LIFO stack backed by an array.
public struct Stack<Element> {
    private var items: [Element] = []
    public init() {}

    public mutating func push(_ x: Element) {
        // TODO: implement
    }

    public mutating func pop() -> Element? {
        // TODO: implement
        return nil
    }

    public func peek() -> Element? {
        // TODO: implement
        return nil
    }

    public var count: Int {
        // TODO: implement
        return 0
    }
}

/// FIFO queue (you need this for BFS). Array.removeFirst() is O(n), so in an interview
/// either keep a head index like this, or say out loud that you know removeFirst is O(n).
public struct Queue<Element> {
    private var items: [Element] = []
    private var head = 0
    public init() {}

    public mutating func enqueue(_ x: Element) {
        // TODO: implement
    }

    public mutating func dequeue() -> Element? {
        // TODO: implement
        return nil
    }

    public var count: Int {
        // TODO: implement
        return 0
    }
}
