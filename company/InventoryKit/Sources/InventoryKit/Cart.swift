/// One product line in a cart.
public final class CartLine {
    public let sku: String
    public let unitPrice: Money
    public var quantity: Int

    public init(sku: String, unitPrice: Money, quantity: Int) {
        self.sku = sku
        self.unitPrice = unitPrice
        self.quantity = quantity
    }
}

/// A shopping cart. The app keeps a copy of the cart from before checkout so the user can
/// cancel their edits, which is why `copy()` exists.
public final class Cart {
    public private(set) var lines: [CartLine]

    public init(lines: [CartLine] = []) {
        self.lines = lines
    }

    public func add(sku: String, unitPrice: Money, quantity: Int = 1) {
        if let line = lines.first(where: { $0.sku == sku }) {
            line.quantity += quantity
        } else {
            lines.append(CartLine(sku: sku, unitPrice: unitPrice, quantity: quantity))
        }
    }

    public func setQuantity(_ quantity: Int, for sku: String) {
        lines.first(where: { $0.sku == sku })?.quantity = quantity
    }

    public func quantity(of sku: String) -> Int {
        lines.first(where: { $0.sku == sku })?.quantity ?? 0
    }

    public var total: Money {
        lines.reduce(Money(0)) { $0 + $1.unitPrice * $1.quantity }
    }

    public func copy() -> Cart {
        Cart(lines: lines)
    }
}
