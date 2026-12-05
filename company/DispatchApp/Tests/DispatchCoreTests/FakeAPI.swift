import Foundation
@testable import DispatchCore

/// An in-memory back end for tests. Delays and failures are configurable.
actor FakeAPI: ShipmentsAPI {
    var items: [Shipment]
    var failList = false
    var failUpdate = false
    var listCalls: [Int] = []
    var delays: [String: Duration] = [:] // search prefix or "update" -> delay

    init(count: Int) {
        items = (1...max(count, 1)).prefix(count).map { i in
            Shipment(id: String(format: "shp_%04d", i), origin: "NWK", destination: "CHI", weightKg: 100, status: .created)
        }
    }

    func setItems(_ new: [Shipment]) { items = new }
    func setFailList(_ v: Bool) { failList = v }
    func setFailUpdate(_ v: Bool) { failUpdate = v }
    func setDelay(_ key: String, _ d: Duration) { delays[key] = d }

    func list(page: Int, limit: Int) async throws -> ShipmentPage {
        listCalls.append(page)
        if failList { throw APIError.http(503) }
        let start = (page - 1) * limit
        let slice = start < items.count ? Array(items[start..<min(start + limit, items.count)]) : []
        return ShipmentPage(items: slice, total: items.count)
    }

    func search(destinationPrefix: String) async throws -> [Shipment] {
        if let d = delays[destinationPrefix] { try await Task.sleep(for: d) }
        return items.filter { $0.destination.hasPrefix(destinationPrefix) }
    }

    func updateStatus(id: String, to status: ShipmentStatus) async throws -> Shipment {
        if let d = delays["update"] { try await Task.sleep(for: d) }
        if failUpdate { throw APIError.http(500) }
        guard let i = items.firstIndex(where: { $0.id == id }) else { throw APIError.http(404) }
        items[i].status = status
        return items[i]
    }
}
