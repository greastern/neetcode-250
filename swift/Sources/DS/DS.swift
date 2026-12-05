// Shared LeetCode data structures, matching LeetCode's Swift definitions, plus builders
// so tests can write inputs the way LeetCode shows them:
//   ListNode.from([1, 2, 3])
//   TreeNode.from([3, 9, 20, nil, nil, 15, 7])

public class ListNode {
    public var val: Int
    public var next: ListNode?
    public init() { self.val = 0; self.next = nil }
    public init(_ val: Int) { self.val = val; self.next = nil }
    public init(_ val: Int, _ next: ListNode?) { self.val = val; self.next = next }

    /// Builds a list from values. Returns nil for an empty array.
    public static func from(_ values: [Int]) -> ListNode? {
        let dummy = ListNode()
        var tail = dummy
        for v in values {
            let node = ListNode(v)
            tail.next = node
            tail = node
        }
        return dummy.next
    }

    /// Values from this node to the end. Stops after 10,000 nodes so a cycle fails a test
    /// instead of hanging it.
    public var values: [Int] {
        var out: [Int] = []
        var cur: ListNode? = self
        while let node = cur, out.count < 10_000 {
            out.append(node.val)
            cur = node.next
        }
        return out
    }
}

public class TreeNode {
    public var val: Int
    public var left: TreeNode?
    public var right: TreeNode?
    public init() { self.val = 0; self.left = nil; self.right = nil }
    public init(_ val: Int) { self.val = val; self.left = nil; self.right = nil }
    public init(_ val: Int, _ left: TreeNode?, _ right: TreeNode?) {
        self.val = val
        self.left = left
        self.right = right
    }

    /// Builds a tree from LeetCode's level-order format (nil = missing node).
    public static func from(_ values: [Int?]) -> TreeNode? {
        guard let first = values.first, let rootValue = first else { return nil }
        let root = TreeNode(rootValue)
        var queue = [root]
        var head = 0
        var i = 1
        while head < queue.count && i < values.count {
            let node = queue[head]
            head += 1
            if i < values.count, let v = values[i] {
                let child = TreeNode(v)
                node.left = child
                queue.append(child)
            }
            i += 1
            if i < values.count, let v = values[i] {
                let child = TreeNode(v)
                node.right = child
                queue.append(child)
            }
            i += 1
        }
        return root
    }

    /// The tree in LeetCode's level-order format, trailing nils removed.
    public var levelOrder: [Int?] {
        var out: [Int?] = []
        var queue: [TreeNode?] = [self]
        var head = 0
        while head < queue.count {
            let node = queue[head]
            head += 1
            if let node {
                out.append(node.val)
                queue.append(node.left)
                queue.append(node.right)
            } else {
                out.append(nil)
            }
        }
        while let last = out.last, last == nil { out.removeLast() }
        return out
    }
}
