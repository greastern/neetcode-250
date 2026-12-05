import Testing
@testable import DS

struct DSTests {
    @Test func listRoundTrip() {
        #expect(ListNode.from([1, 2, 3])?.values == [1, 2, 3])
        #expect(ListNode.from([]) == nil)
    }

    @Test func treeRoundTrip() {
        let input: [Int?] = [3, 9, 20, nil, nil, 15, 7]
        #expect(TreeNode.from(input)?.levelOrder == input)
        #expect(TreeNode.from([]) == nil)
    }
}
