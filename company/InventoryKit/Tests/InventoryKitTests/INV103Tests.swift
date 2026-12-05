import Testing
@testable import InventoryKit

// INV-103: a typo'd SKU showed as "0 in stock" and a buyer reordered 400 units we already had.
@Suite(.disabled("INV-103 not started"))
struct INV103Tests {
    @Test func unknownSKUThrows() {
        let inv = Inventory(catalog: ["A"])
        #expect(throws: InventoryError.unknownSKU("NOPE")) {
            _ = try inv.quantity(of: "NOPE")
        }
    }

    @Test func knownSKUWithNoStockIsZero() throws {
        let inv = Inventory(catalog: ["A"])
        #expect(try inv.quantity(of: "A") == 0)
    }
}
