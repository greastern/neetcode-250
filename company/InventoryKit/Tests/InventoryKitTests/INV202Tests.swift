import Testing
@testable import InventoryKit

// INV-202: balances drift under load. Make StockLedger safe for concurrent use.
@Suite(.disabled("INV-202 not started"))
struct INV202Tests {
    @Test func thousandConcurrentUpdates() async {
        let ledger = StockLedger()
        await withTaskGroup(of: Void.self) { group in
            for _ in 0..<1000 {
                group.addTask { await ledger.apply(1, to: "A") }
            }
        }
        #expect(await ledger.balance(of: "A") == 1000)
    }
}
