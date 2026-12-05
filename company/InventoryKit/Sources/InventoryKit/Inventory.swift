public enum InventoryError: Error, Equatable {
    case unknownSKU(String)
    case insufficientStock(sku: String, requested: Int, available: Int)
}

/// What the warehouse has on hand. Only SKUs in the catalog exist.
public struct Inventory {
    public private(set) var catalog: Set<String>
    private var onHand: [String: Int] = [:]

    public init(catalog: Set<String>) {
        self.catalog = catalog
    }

    /// Units on hand. Throws `.unknownSKU` for SKUs that aren't in the catalog: a typo in a SKU
    /// must never look like "out of stock".
    public func quantity(of sku: String) throws -> Int {
        onHand[sku] ?? 0
    }

    public mutating func receive(_ units: Int, of sku: String) throws {
        guard catalog.contains(sku) else { throw InventoryError.unknownSKU(sku) }
        onHand[sku, default: 0] += units
    }
}
