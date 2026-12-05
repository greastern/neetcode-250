// Kata L0 · Linked List
// Goal: optionals and optional chaining while walking references
// Run:  cd swift && swift test --filter LinkedListKataTests   (delete the .disabled trait in the test file first)
// Stuck for 20+ minutes? Answers: swift/_answers/Katas/LinkedListKata.swift — log the kata as "hint" if you peek.

import DS

public enum LinkedListKata {
    public static func length(_ head: ListNode?) -> Int {
        // TODO: implement
        return 0
    }

    /// Value at 0-based index i, or nil if the list is too short.
    public static func nth(_ head: ListNode?, _ i: Int) -> Int? {
        // TODO: implement
        return nil
    }

    /// Middle node (second middle for even lengths), one pass, slow/fast pointers.
    public static func middle(_ head: ListNode?) -> ListNode? {
        // TODO: implement
        return nil
    }

    /// A new head with v in front of head.
    public static func pushFront(_ head: ListNode?, _ v: Int) -> ListNode {
        // TODO: implement
        return ListNode(0)
    }
}
