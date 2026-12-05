// Kata L0 · Trees
// Goal: recursion with a base case, and BFS with a queue
// Run:  go test ./go/katas/trees/      (flip `begun` to true in kata_test.go first)
// Stuck for 20+ minutes? Answers are in go/katas/_answers/trees/ — log the kata as "hint" if you peek.
package trees

import "gym/go/ds"

// Preorder returns values in root, left, right order. Use recursion.
func Preorder(root *ds.TreeNode) []int {
	//stub: return nil
	out := []int{}
	var walk func(*ds.TreeNode)
	walk = func(n *ds.TreeNode) {
		if n == nil {
			return
		}
		out = append(out, n.Val)
		walk(n.Left)
		walk(n.Right)
	}
	walk(root)
	return out
	//end
}

// LevelOrder returns values level by level, left to right. Use a queue (a slice).
func LevelOrder(root *ds.TreeNode) []int {
	//stub: return nil
	out := []int{}
	if root == nil {
		return out
	}
	queue := []*ds.TreeNode{root}
	for len(queue) > 0 {
		n := queue[0]
		queue = queue[1:]
		out = append(out, n.Val)
		if n.Left != nil {
			queue = append(queue, n.Left)
		}
		if n.Right != nil {
			queue = append(queue, n.Right)
		}
	}
	return out
	//end
}

// MaxDepth returns the number of nodes on the longest root-to-leaf path.
func MaxDepth(root *ds.TreeNode) int {
	//stub: return -1
	if root == nil {
		return 0
	}
	return 1 + max(MaxDepth(root.Left), MaxDepth(root.Right))
	//end
}
