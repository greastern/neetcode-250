// Kata L0 · Linked List
// Goal: optionals and optional chaining while walking references
// Run:  cd swift && swift test --filter LinkedListKataTests   (delete the .disabled trait in the test file first)
// Stuck for 20+ minutes? Answers: swift/_answers/Katas/LinkedListKata.swift — log the kata as "hint" if you peek.

import DS

public enum LinkedListKata {
    public static func length(_ head: ListNode?) -> Int {
        //stub: return 0
        var n = 0
        var cur = head
        while let node = cur {
            n += 1
            cur = node.next
        }
        return n
        //end
    }

    /// Value at 0-based index i, or nil if the list is too short.
    public static func nth(_ head: ListNode?, _ i: Int) -> Int? {
        //stub: return nil
        guard i >= 0 else { return nil }
        var cur = head
        for _ in 0..<i { cur = cur?.next }
        return cur?.val
        //end
    }

    /// Middle node (second middle for even lengths), one pass, slow/fast pointers.
    public static func middle(_ head: ListNode?) -> ListNode? {
        //stub: return nil
        var slow = head
        var fast = head
        while let f = fast, let after = f.next {
            slow = slow?.next
            fast = after.next
        }
        return slow
        //end
    }

    /// A new head with v in front of head.
    public static func pushFront(_ head: ListNode?, _ v: Int) -> ListNode {
        //stub: return ListNode(0)
        ListNode(v, head)
        //end
    }
}
