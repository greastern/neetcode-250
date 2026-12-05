public enum LowStock {
    /// The k SKUs with the lowest balances, lowest first; ties broken by SKU (A before B).
    /// Must be better than sorting everything when k is small: O(n log k).
    public static func lowest(_ k: Int, in balances: [String: Int]) -> [String] {
        // TODO: INV-203
        return []
    }
}
