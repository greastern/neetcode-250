import Foundation
import Testing
@testable import DispatchCore

// FE-101: scrolling to the bottom shows the first two shipments again.
@Suite(.disabled("FE-101 not started"))
@MainActor
struct FE101Tests {
    @Test func secondPageAppendsNewItems() async {
        let model = ShipmentListModel(api: FakeAPI(count: 5), pageSize: 2)
        await model.loadFirstPage()
        await model.loadNextPage()
        await model.loadNextPage()
        #expect(model.shipments.map(\.id) == ["shp_0001", "shp_0002", "shp_0003", "shp_0004", "shp_0005"])
        #expect(!model.canLoadMore)
    }
}

// FE-102: after a failed load and a successful retry, the error text stays on screen.
@Suite(.disabled("FE-102 not started"))
@MainActor
struct FE102Tests {
    @Test func successfulRetryClearsTheError() async {
        let api = FakeAPI(count: 3)
        await api.setFailList(true)
        let model = ShipmentListModel(api: api, pageSize: 2)
        await model.loadFirstPage()
        #expect(model.state == .failed)
        #expect(model.errorMessage != nil)
        await api.setFailList(false)
        await model.retry()
        #expect(model.state == .loaded)
        #expect(model.errorMessage == nil)
    }
}

// FE-103: weights read "1200.0 kg". Product wants "1,200 kg" and "12.5 kg" (US English).
@Suite(.disabled("FE-103 not started"))
struct FE103Tests {
    @Test func formatsWeightsForPeople() {
        let us = Locale(identifier: "en_US")
        #expect(WeightFormatter.string(kg: 1200, locale: us) == "1,200 kg")
        #expect(WeightFormatter.string(kg: 12.5, locale: us) == "12.5 kg")
        #expect(WeightFormatter.string(kg: 0, locale: us) == "0 kg")
    }
}
