import Testing
@testable import InventoryKit

// INV-101: a customer was charged $3.38 for a $3.39 cart. Delete the .disabled trait to start.
@Suite(.disabled("INV-101 not started"))
struct INV101Tests {
    @Test func centsAreExact() {
        #expect(Money(0.29).cents == 29)
        #expect(Money(1.15).cents == 115)
    }

    @Test func cartTotalIsExact() {
        let cart = Cart()
        cart.add(sku: "A", unitPrice: Money(1.13), quantity: 3)
        #expect(cart.total.cents == 339)
    }
}
