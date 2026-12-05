// Kata L0 · Trees
// Goal: recursion with `guard let`, and BFS with a queue
// Run:  cd swift && swift test --filter TreesKataTests   (delete the .disabled trait in the test file first)
// Stuck for 20+ minutes? Answers: swift/_answers/Katas/TreesKata.swift — log the kata as "hint" if you peek.

import DS

public enum TreesKata {
    /// Root, left, right.
    public static func preorder(_ root: TreeNode?) -> [Int] {
        //stub: return []
        guard let root else { return [] }
        return [root.val] + preorder(root.left) + preorder(root.right)
        //end
    }

    /// Level by level, left to right.
    public static func levelOrder(_ root: TreeNode?) -> [Int] {
        //stub: return []
        guard let root else { return [] }
        var out: [Int] = []
        var queue = [root]
        var head = 0
        while head < queue.count {
            let node = queue[head]
            head += 1
            out.append(node.val)
            if let l = node.left { queue.append(l) }
            if let r = node.right { queue.append(r) }
        }
        return out
        //end
    }

    /// Nodes on the longest root-to-leaf path.
    public static func maxDepth(_ root: TreeNode?) -> Int {
        //stub: return -1
        guard let root else { return 0 }
        return 1 + max(maxDepth(root.left), maxDepth(root.right))
        //end
    }
}
