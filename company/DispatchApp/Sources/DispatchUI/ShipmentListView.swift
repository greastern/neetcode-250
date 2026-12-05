#if canImport(SwiftUI)
import DispatchCore
import SwiftUI

public struct ShipmentListView: View {
    @State private var model: ShipmentListModel
    @State private var query = ""

    public init(model: ShipmentListModel) {
        _model = State(initialValue: model)
    }

    public var body: some View {
        NavigationStack {
            content
                .navigationTitle("Shipments")
                .searchable(text: $query, prompt: "Destination")
                .task(id: query) { await model.search(query) }
                .refreshable { await model.refresh() }
                .task { await model.loadFirstPage() }
        }
    }

    @ViewBuilder private var content: some View {
        if model.state == .loading && model.shipments.isEmpty {
            ProgressView("Loading shipments…")
        } else if model.shipments.isEmpty, let message = model.errorMessage {
            ContentUnavailableView {
                Label("Can't load shipments", systemImage: "wifi.exclamationmark")
            } description: {
                Text(message)
            } actions: {
                Button("Retry") { Task { await model.retry() } }
            }
        } else if model.shipments.isEmpty {
            ContentUnavailableView("No shipments", systemImage: "shippingbox")
        } else {
            List {
                if let message = model.errorMessage {
                    Text(message).foregroundStyle(.red)
                }
                ForEach(model.shipments) { shipment in
                    ShipmentRow(shipment: shipment)
                        .task {
                            if shipment.id == model.shipments.last?.id { await model.loadNextPage() }
                        }
                }
                if model.canLoadMore {
                    ProgressView().frame(maxWidth: .infinity)
                }
            }
        }
    }
}

struct ShipmentRow: View {
    let shipment: Shipment

    var body: some View {
        HStack {
            VStack(alignment: .leading, spacing: 4) {
                Text("\(shipment.origin) → \(shipment.destination)").font(.headline)
                Text(WeightFormatter.string(kg: shipment.weightKg)).font(.subheadline).foregroundStyle(.secondary)
            }
            Spacer()
            StatusBadge(status: shipment.status)
        }
    }
}

struct StatusBadge: View {
    let status: ShipmentStatus

    var body: some View {
        Text(status.label)
            .font(.caption.bold())
            .padding(.horizontal, 8)
            .padding(.vertical, 4)
            .background(color.opacity(0.15), in: Capsule())
            .foregroundStyle(color)
    }

    private var color: Color {
        switch status {
        case .created: .gray
        case .inTransit: .blue
        case .delivered: .green
        case .cancelled: .red
        }
    }
}

// MARK: - Previews

private struct PreviewAPI: ShipmentsAPI {
    func list(page: Int, limit: Int) async throws -> ShipmentPage {
        let all = (1...45).map { i in
            Shipment(id: String(format: "shp_%04d", i), origin: "NWK", destination: ["CHI", "ATL", "DFW"][i % 3],
                     weightKg: Double(i * 100), status: ShipmentStatus.allCases[i % 4])
        }
        let start = (page - 1) * limit
        return ShipmentPage(items: Array(all[min(start, all.count)..<min(start + limit, all.count)]), total: all.count)
    }

    func search(destinationPrefix: String) async throws -> [Shipment] { [] }

    func updateStatus(id: String, to status: ShipmentStatus) async throws -> Shipment {
        Shipment(id: id, origin: "NWK", destination: "CHI", weightKg: 100, status: status)
    }
}

#Preview {
    ShipmentListView(model: ShipmentListModel(api: PreviewAPI()))
}
#endif
