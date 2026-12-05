import Testing
@testable import InventoryKit

// INV-102: user edits their cart, taps Cancel, and the edits are still there.
@Suite(.disabled("INV-102 not started"))
struct INV102Tests {
    @Test func editingACopyLeavesTheOriginalAlone() {
        let original = Cart()
        original.add(sku: "A", unitPrice: Money(5), quantity: 1)
        let draft = original.copy()
        draft.setQuantity(9, for: "A")
        #expect(draft.quantity(of: "A") == 9)
        #expect(original.quantity(of: "A") == 1)
    }
}
