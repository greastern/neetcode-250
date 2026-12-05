import Foundation
import Testing
@testable import InventoryKit

// INV-201: the decoder fails on real API responses.
@Suite(.disabled("INV-201 not started"))
struct INV201Tests {
    @Test func decodesTheRealPayload() throws {
        let json = """
        [{"sku": "A-100", "display_name": "Pallet jack", "unit_price_cents": 129900,
          "on_hand": 4, "last_counted_at": "2026-11-30T10:00:00Z"}]
        """
        let items = try WarehouseAPI.decodeItems(Data(json.utf8))
        #expect(items.count == 1)
        #expect(items.first?.displayName == "Pallet jack")
        #expect(items.first?.unitPriceCents == 129_900)
        #expect(items.first?.lastCountedAt == Date(timeIntervalSince1970: 1_796_032_800))
    }
}
