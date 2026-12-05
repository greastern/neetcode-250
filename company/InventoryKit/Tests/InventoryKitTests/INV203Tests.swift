import Testing
@testable import InventoryKit

// INV-203: the morning report needs the k lowest-stock SKUs.
@Suite(.disabled("INV-203 not started"))
struct INV203Tests {
    @Test func lowestK() {
        let balances = ["A": 5, "B": 1, "C": 9, "D": 1, "E": 3]
        #expect(LowStock.lowest(3, in: balances) == ["B", "D", "E"])
        #expect(LowStock.lowest(10, in: balances).count == 5)
        #expect(LowStock.lowest(0, in: balances) == [])
    }
}
