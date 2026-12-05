import Foundation

public enum ShipmentStatus: String, Codable, Sendable, CaseIterable {
    case created = "CREATED"
    case inTransit = "IN_TRANSIT"
    case delivered = "DELIVERED"
    case cancelled = "CANCELLED"

    public var label: String {
        switch self {
        case .created: "Created"
        case .inTransit: "In transit"
        case .delivered: "Delivered"
        case .cancelled: "Cancelled"
        }
    }
}

/// Matches the JSON from the Go API (unknown keys like createdAt are ignored).
public struct Shipment: Codable, Identifiable, Equatable, Sendable {
    public let id: String
    public let origin: String
    public let destination: String
    public let weightKg: Double
    public var status: ShipmentStatus

    public init(id: String, origin: String, destination: String, weightKg: Double, status: ShipmentStatus) {
        self.id = id
        self.origin = origin
        self.destination = destination
        self.weightKg = weightKg
        self.status = status
    }
}

/// One page of GET /shipments.
public struct ShipmentPage: Codable, Equatable, Sendable {
    public let items: [Shipment]
    public let total: Int

    public init(items: [Shipment], total: Int) {
        self.items = items
        self.total = total
    }
}
