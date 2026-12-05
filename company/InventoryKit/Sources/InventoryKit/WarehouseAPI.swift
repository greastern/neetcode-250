import Foundation

/// One row from the warehouse system's REST API. The API sends snake_case keys and ISO-8601
/// dates, for example:
///
///     {"sku": "A-100", "display_name": "Pallet jack", "unit_price_cents": 129900,
///      "on_hand": 4, "last_counted_at": "2026-11-30T10:00:00Z"}
public struct WarehouseItem: Decodable, Equatable, Sendable {
    public let sku: String
    public let displayName: String
    public let unitPriceCents: Int
    public let onHand: Int
    public let lastCountedAt: Date
}

public enum WarehouseAPI {
    /// Decodes a JSON array of items.
    public static func decodeItems(_ data: Data) throws -> [WarehouseItem] {
        try JSONDecoder().decode([WarehouseItem].self, from: data)
    }
}
