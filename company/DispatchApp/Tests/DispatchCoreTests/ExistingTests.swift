import Foundation
import Testing
@testable import DispatchCore

// Existing behaviour. These must keep passing on every ticket.
@MainActor
struct ExistingTests {
    @Test func firstPageLoads() async {
        let model = ShipmentListModel(api: FakeAPI(count: 5), pageSize: 2)
        await model.loadFirstPage()
        #expect(model.shipments.map(\.id) == ["shp_0001", "shp_0002"])
        #expect(model.state == .loaded)
        #expect(model.canLoadMore)
    }

    @Test func decodesTheGoAPI() throws {
        let json = #"{"items":[{"id":"shp_0001","origin":"NWK","destination":"CHI","weightKg":1200,"status":"IN_TRANSIT","createdAt":"2026-12-05T12:00:00.123-05:00"}],"total":1}"#
        let page = try JSONDecoder().decode(ShipmentPage.self, from: Data(json.utf8))
        #expect(page.items.first?.status == .inTransit)
        #expect(page.total == 1)
    }
}
