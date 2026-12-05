// Kata L0 · Linked List
// Goal: pointers, nil checks, the slow/fast pointer trick
// Run:  go test ./go/katas/linked_list/      (flip `begun` to true in kata_test.go first)
// Stuck for 20+ minutes? Answers are in go/katas/_answers/linked_list/ — log the kata as "hint" if you peek.
package linkedlist

import "gym/go/ds"

// Length counts the nodes.
func Length(head *ds.ListNode) int {
	//stub: return 0
	n := 0
	for cur := head; cur != nil; cur = cur.Next {
		n++
	}
	return n
	//end
}

// Nth returns the value at 0-based index i; ok is false if the list is too short.
func Nth(head *ds.ListNode, i int) (int, bool) {
	//stub: return 0, false
	cur := head
	for ; cur != nil && i > 0; i-- {
		cur = cur.Next
	}
	if cur == nil || i < 0 {
		return 0, false
	}
	return cur.Val, true
	//end
}

// Middle returns the middle node (the second middle for even lengths) in one pass:
// move slow one step and fast two steps until fast runs out.
func Middle(head *ds.ListNode) *ds.ListNode {
	//stub: return nil
	slow, fast := head, head
	for fast != nil && fast.Next != nil {
		slow, fast = slow.Next, fast.Next.Next
	}
	return slow
	//end
}

// PushFront returns a new head with v in front of head.
func PushFront(head *ds.ListNode, v int) *ds.ListNode {
	//stub: return nil
	return &ds.ListNode{Val: v, Next: head}
	//end
}
