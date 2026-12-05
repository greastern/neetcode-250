# InventoryKit: ticket board (Swift)

InventoryKit is a Swift package shared by the iOS app and the server. It holds money, carts, inventory, the warehouse API client and the stock ledger. The bugs here are the classic Swift ones: value vs. reference types, floating-point money, optionals that hide errors, and concurrency.

## How to work a ticket

1. `git switch -c ticket/inv-101`
2. In the ticket's test file, delete the `.disabled(...)` trait. Run `cd company/InventoryKit && swift test` and watch it fail. Commit.
3. Fix, run all tests (`ExistingTests` must stay green), commit, open a PR, then `go run ./coach log INV-101 done`.

## L1: bugs

**INV-101 · Bug · cart totals drift by a cent**
A customer was charged $3.38 for a $3.39 cart. `Money` stores `Double`. You have two options: round at the edge, or store integer cents everywhere. Pick one and defend it in the PR. (Real teams store integer minor units or use `Decimal`.)

**INV-102 · Bug · editing a copied cart changes the original**
`CartLine` is a class, so `copy()` shares the same line objects. Fix it the Swift way, with value semantics. Then explain in the PR why `Cart` itself still being a class is or isn't a problem.

**INV-103 · Bug · unknown SKU silently returns 0**
`quantity(of:)` is declared `throws` but never throws. Make it throw `.unknownSKU` for SKUs outside the catalog.

## L2

**INV-201 · Feature · decode the warehouse API's snake_case JSON**
Use `JSONDecoder` strategies, or `CodingKeys` if you want explicit control. Say which you chose and why.

## L3

**INV-202 · Feature · make StockLedger safe for concurrent use**
Remove `@unchecked Sendable` and turn it into an `actor`. Then fix every call site the compiler shows you. In the PR: what is actor reentrancy, and could it bite a "check stock, then reserve" flow?

**INV-203 · Feature · k lowest-stock SKUs in O(n log k)**
Swift has no heap. Bring the `MinHeap` you wrote in the heap kata (copy it into this package). Hint: keep a heap of size k that drops the *largest*.
