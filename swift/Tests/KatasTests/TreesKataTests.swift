import Testing
@testable import Katas
import DS

@Suite(.disabled("Not started — delete this .disabled trait to begin"))
struct TreesKataTests {

    //      1
    //     / \
    //    2   3
    //   / \   \
    //  4   5   6
    var sample: TreeNode? { TreeNode.from([1, 2, 3, 4, 5, nil, 6]) }

    @Test func preorder() {
        #expect(TreesKata.preorder(sample) == [1, 2, 4, 5, 3, 6])
        #expect(TreesKata.preorder(nil) == [])
    }

    @Test func levelOrder() {
        #expect(TreesKata.levelOrder(sample) == [1, 2, 3, 4, 5, 6])
    }

    @Test func maxDepth() {
        #expect(TreesKata.maxDepth(sample) == 3)
        #expect(TreesKata.maxDepth(nil) == 0)
        #expect(TreesKata.maxDepth(TreeNode(1)) == 1)
    }
}
