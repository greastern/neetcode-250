/// Running stock balances, updated from many tasks at once (scanners, the website, returns).
///
/// Someone added `@unchecked Sendable` to make the Swift 6 compiler stop complaining.
/// That silenced the warning; it did not make the class safe.
public final class StockLedger: @unchecked Sendable {
    private var balances: [String: Int] = [:]

    public init() {}

    public func apply(_ delta: Int, to sku: String) {
        balances[sku, default: 0] += delta
    }

    public func balance(of sku: String) -> Int {
        balances[sku] ?? 0
    }
}
