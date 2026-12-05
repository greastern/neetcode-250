import Foundation
import Observation

/// The state behind the shipment list screen. All logic lives here so it can be tested
/// without any UI.
@MainActor
@Observable
public final class ShipmentListModel {
    public enum State: Equatable {
        case idle, loading, loaded, failed
    }

    public private(set) var shipments: [Shipment] = []
    public private(set) var state: State = .idle
    public private(set) var errorMessage: String?
    public private(set) var total = 0

    private let api: any ShipmentsAPI
    private let pageSize: Int
    private let sleep: @Sendable (Duration) async throws -> Void
    private var page = 0 // last page loaded

    /// `sleep` is injected so tests don't wait for real debounce delays.
    public init(api: any ShipmentsAPI, pageSize: Int = 20,
                sleep: @escaping @Sendable (Duration) async throws -> Void = { try await Task.sleep(for: $0) }) {
        self.api = api
        self.pageSize = pageSize
        self.sleep = sleep
    }

    public static func live() -> ShipmentListModel {
        ShipmentListModel(api: HTTPShipmentsAPI())
    }

    public var canLoadMore: Bool { shipments.count < total }

    public func loadFirstPage() async {
        shipments = []
        page = 0
        await fetch(page: 1)
    }

    public func loadNextPage() async {
        guard canLoadMore, state != .loading else { return }
        await fetch(page: page)
    }

    /// Pull to refresh.
    public func refresh() async {
        await loadNextPage()
    }

    public func retry() async {
        await fetch(page: page + 1)
    }

    private func fetch(page number: Int) async {
        state = .loading
        do {
            let result = try await api.list(page: number, limit: pageSize)
            shipments += result.items
            total = result.total
            page = number
            state = .loaded
        } catch {
            errorMessage = "Couldn't load shipments. Check your connection and try again."
            state = .failed
        }
    }

    /// Search by destination prefix as the user types (FE-202).
    public func search(_ text: String) async {
        // TODO: FE-202
    }

    /// Change a shipment's status (FE-203: make this optimistic with rollback).
    public func setStatus(_ status: ShipmentStatus, for id: String) async {
        do {
            let updated = try await api.updateStatus(id: id, to: status)
            if let i = shipments.firstIndex(where: { $0.id == id }) {
                shipments[i] = updated
            }
        } catch {
            errorMessage = "Couldn't update the shipment."
        }
    }
}
