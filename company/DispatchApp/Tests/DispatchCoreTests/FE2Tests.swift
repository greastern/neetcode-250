import Foundation
import Testing
@testable import DispatchCore

// FE-201: pull to refresh should reload from page 1 and replace the list.
@Suite(.disabled("FE-201 not started"))
@MainActor
struct FE201Tests {
    @Test func refreshReplacesTheList() async {
        let api = FakeAPI(count: 5)
        let model = ShipmentListModel(api: api, pageSize: 2)
        await model.loadFirstPage()
        await model.loadNextPage()
        await api.setItems([Shipment(id: "shp_0100", origin: "BDL", destination: "ATL", weightKg: 5, status: .created)])
        await model.refresh()
        #expect(model.shipments.map(\.id) == ["shp_0100"])
        #expect(!model.canLoadMore)
    }
}

// FE-202: search by destination with a 300 ms debounce; a slow old search must never
// overwrite the results of a newer one. An empty query shows the normal list again.
@Suite(.disabled("FE-202 not started"))
@MainActor
struct FE202Tests {
    @Test func debouncesAndIgnoresStaleResults() async throws {
        let api = FakeAPI(count: 0)
        await api.setItems([
            Shipment(id: "a", origin: "NWK", destination: "CHI", weightKg: 1, status: .created),
            Shipment(id: "b", origin: "NWK", destination: "CHS", weightKg: 1, status: .created),
            Shipment(id: "c", origin: "NWK", destination: "ATL", weightKg: 1, status: .created),
        ])
        await api.setDelay("C", .milliseconds(300)) // the older search is slow
        let slept = SleepLog()
        let model = ShipmentListModel(api: api, pageSize: 10, sleep: { d in await slept.add(d) })

        let older = Task { await model.search("C") }
        try await Task.sleep(for: .milliseconds(30))
        await model.search("CHI")
        await older.value

        #expect(model.shipments.map(\.id) == ["a"])
        #expect(await slept.durations.contains(.milliseconds(300)))
    }

    @Test func emptyQueryShowsTheList() async {
        let model = ShipmentListModel(api: FakeAPI(count: 3), pageSize: 10, sleep: { _ in })
        await model.search("")
        #expect(model.shipments.count == 3)
    }
}

actor SleepLog {
    var durations: [Duration] = []
    func add(_ d: Duration) { durations.append(d) }
}

// FE-203: status changes should show instantly, and roll back with a message if the
// server refuses.
@Suite(.disabled("FE-203 not started"))
@MainActor
struct FE203Tests {
    @Test func updatesOptimistically() async throws {
        let api = FakeAPI(count: 1)
        await api.setDelay("update", .milliseconds(200))
        let model = ShipmentListModel(api: api)
        await model.loadFirstPage()
        let pending = Task { await model.setStatus(.inTransit, for: "shp_0001") }
        try await Task.sleep(for: .milliseconds(50))
        #expect(model.shipments.first?.status == .inTransit) // before the server answered
        await pending.value
        #expect(model.shipments.first?.status == .inTransit)
    }

    @Test func rollsBackOnFailure() async {
        let api = FakeAPI(count: 1)
        await api.setFailUpdate(true)
        let model = ShipmentListModel(api: api)
        await model.loadFirstPage()
        await model.setStatus(.delivered, for: "shp_0001")
        #expect(model.shipments.first?.status == .created)
        #expect(model.errorMessage != nil)
    }
}
