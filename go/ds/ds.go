// Package ds holds the shared LeetCode data structures (ListNode, TreeNode) and
// builders so tests can write inputs the way LeetCode shows them.
//
//	ds.ListFrom(1, 2, 3)                      // 1 -> 2 -> 3
//	ds.TreeFrom(3, 9, 20, nil, nil, 15, 7)    // LeetCode's [3,9,20,null,null,15,7]
package ds

// ListNode matches LeetCode's Go definition.
type ListNode struct {
	Val  int
	Next *ListNode
}

// ListFrom builds a linked list from values. ListFrom() returns nil.
func ListFrom(vals ...int) *ListNode {
	dummy := &ListNode{}
	cur := dummy
	for _, v := range vals {
		cur.Next = &ListNode{Val: v}
		cur = cur.Next
	}
	return dummy.Next
}

// Slice returns the list's values. It is safe to call on a nil list.
// It stops after 10,000 nodes so an accidental cycle fails a test instead of hanging it.
func (l *ListNode) Slice() []int {
	out := []int{}
	for n := l; n != nil && len(out) < 10000; n = n.Next {
		out = append(out, n.Val)
	}
	return out
}

// TreeNode matches LeetCode's Go definition.
type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

// TreeFrom builds a tree from LeetCode's level-order format. Use nil for a missing node.
func TreeFrom(vals ...any) *TreeNode {
	if len(vals) == 0 || vals[0] == nil {
		return nil
	}
	root := &TreeNode{Val: vals[0].(int)}
	queue := []*TreeNode{root}
	i := 1
	for len(queue) > 0 && i < len(vals) {
		node := queue[0]
		queue = queue[1:]
		if i < len(vals) && vals[i] != nil {
			node.Left = &TreeNode{Val: vals[i].(int)}
			queue = append(queue, node.Left)
		}
		i++
		if i < len(vals) && vals[i] != nil {
			node.Right = &TreeNode{Val: vals[i].(int)}
			queue = append(queue, node.Right)
		}
		i++
	}
	return root
}

// LevelOrder returns the tree in LeetCode's format (nil for gaps, trailing nils trimmed).
func (t *TreeNode) LevelOrder() []any {
	out := []any{}
	queue := []*TreeNode{t}
	for len(queue) > 0 {
		n := queue[0]
		queue = queue[1:]
		if n == nil {
			out = append(out, nil)
			continue
		}
		out = append(out, n.Val)
		queue = append(queue, n.Left, n.Right)
	}
	for len(out) > 0 && out[len(out)-1] == nil {
		out = out[:len(out)-1]
	}
	return out
}
