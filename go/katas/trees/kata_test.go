package trees

import (
	"slices"
	"testing"

	"gym/go/ds"
)

// Flip to true when you start this kata. Every test below is skipped until you do.
const begun = false

func start(t *testing.T) {
	t.Helper()
	if !begun {
		t.Skip("kata not started: set begun = true at the top of kata_test.go")
	}
}

//	   1
//	  / \
//	 2   3
//	/ \   \
//
// 4   5   6
func sample() *ds.TreeNode { return ds.TreeFrom(1, 2, 3, 4, 5, nil, 6) }

func TestPreorder(t *testing.T) {
	start(t)
	if got := Preorder(sample()); !slices.Equal(got, []int{1, 2, 4, 5, 3, 6}) {
		t.Errorf("got %v", got)
	}
	if got := Preorder(nil); len(got) != 0 {
		t.Errorf("nil tree: got %v", got)
	}
}

func TestLevelOrder(t *testing.T) {
	start(t)
	if got := LevelOrder(sample()); !slices.Equal(got, []int{1, 2, 3, 4, 5, 6}) {
		t.Errorf("got %v", got)
	}
}

func TestMaxDepth(t *testing.T) {
	start(t)
	if MaxDepth(sample()) != 3 || MaxDepth(nil) != 0 || MaxDepth(ds.TreeFrom(1)) != 1 {
		t.Error("MaxDepth is wrong")
	}
}
