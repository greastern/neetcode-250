// Kata L0 · Stack
// Goal: generic structs, mutating methods, and a queue that is O(1) per operation
// Run:  cd swift && swift test --filter StackKataTests   (delete the .disabled trait in the test file first)
// Stuck for 20+ minutes? Answers: swift/_answers/Katas/StackKata.swift — log the kata as "hint" if you peek.

/// LIFO stack backed by an array.
public struct Stack<Element> {
    private var items: [Element] = []
    public init() {}

    public mutating func push(_ x: Element) {
        //stub:
        items.append(x)
        //end
    }

    public mutating func pop() -> Element? {
        //stub: return nil
        items.popLast()
        //end
    }

    public func peek() -> Element? {
        //stub: return nil
        items.last
        //end
    }

    public var count: Int {
        //stub: return 0
        items.count
        //end
    }
}

/// FIFO queue (you need this for BFS). Array.removeFirst() is O(n), so in an interview
/// either keep a head index like this, or say out loud that you know removeFirst is O(n).
public struct Queue<Element> {
    private var items: [Element] = []
    private var head = 0
    public init() {}

    public mutating func enqueue(_ x: Element) {
        //stub:
        items.append(x)
        //end
    }

    public mutating func dequeue() -> Element? {
        //stub: return nil
        guard head < items.count else { return nil }
        let x = items[head]
        head += 1
        if head > 32 && head * 2 > items.count { // reclaim space now and then
            items.removeFirst(head)
            head = 0
        }
        return x
        //end
    }

    public var count: Int {
        //stub: return 0
        items.count - head
        //end
    }
}
