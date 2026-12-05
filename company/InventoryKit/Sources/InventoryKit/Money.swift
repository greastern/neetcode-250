/// A price. Shared by the iOS app (shown in the cart) and the server (charged to the card).
public struct Money: Equatable, Sendable {
    public var dollars: Double

    public init(_ dollars: Double) {
        self.dollars = dollars
    }

    /// Whole cents, used when we charge the customer.
    public var cents: Int {
        Int(dollars * 100)
    }

    public static func + (a: Money, b: Money) -> Money { Money(a.dollars + b.dollars) }
    public static func * (a: Money, n: Int) -> Money { Money(a.dollars * Double(n)) }
}
