import Testing
@testable import InventoryKit

// Existing behaviour. These must keep passing on every ticket.
struct ExistingTests {
    @Test func addMergesLines() {
        let cart = Cart()
        cart.add(sku: "A", unitPrice: Money(2), quantity: 1)
        cart.add(sku: "A", unitPrice: Money(2), quantity: 2)
        #expect(cart.quantity(of: "A") == 3)
        #expect(cart.lines.count == 1)
    }

    @Test func receiveRejectsUnknownSKU() {
        #expect(throws: InventoryError.unknownSKU("B")) {
            var inv = Inventory(catalog: ["A"])
            try inv.receive(5, of: "B")
        }
    }
}
