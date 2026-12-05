// Kata L0 · Linked List
// Goal: pointers, nil checks, the slow/fast pointer trick
// Run:  go test ./go/katas/linked_list/      (flip `begun` to true in kata_test.go first)
// Stuck for 20+ minutes? Answers are in go/katas/_answers/linked_list/ — log the kata as "hint" if you peek.
package linkedlist

import "gym/go/ds"

// Length counts the nodes.
func Length(head *ds.ListNode) int {
	// TODO: implement
	return 0
}

// Nth returns the value at 0-based index i; ok is false if the list is too short.
func Nth(head *ds.ListNode, i int) (int, bool) {
	// TODO: implement
	return 0, false
}

// Middle returns the middle node (the second middle for even lengths) in one pass:
// move slow one step and fast two steps until fast runs out.
func Middle(head *ds.ListNode) *ds.ListNode {
	// TODO: implement
	return nil
}

// PushFront returns a new head with v in front of head.
func PushFront(head *ds.ListNode, v int) *ds.ListNode {
	// TODO: implement
	return nil
}
