import Foundation
#if canImport(FoundationNetworking)
import FoundationNetworking
#endif

/// Everything the app needs from the back end. Views and view models depend on this
/// protocol, never on URLSession, so tests and previews can use fakes.
public protocol ShipmentsAPI: Sendable {
    /// Pages start at 1, like the Go API.
    func list(page: Int, limit: Int) async throws -> ShipmentPage
    func search(destinationPrefix: String) async throws -> [Shipment]
    func updateStatus(id: String, to status: ShipmentStatus) async throws -> Shipment
}

public enum APIError: Error, Equatable {
    case http(Int)
}

/// Talks to the Go service: go run ./company/shipments/cmd/shipmentsd
public struct HTTPShipmentsAPI: ShipmentsAPI {
    public let baseURL: URL

    public init(baseURL: URL = URL(string: "http://localhost:8080")!) {
        self.baseURL = baseURL
    }

    public func list(page: Int, limit: Int) async throws -> ShipmentPage {
        try await get("shipments", query: ["page": String(page), "limit": String(limit)])
    }

    public func search(destinationPrefix: String) async throws -> [Shipment] {
        // Needs SHIP-202 on the Go side.
        let page: ShipmentPage = try await get("shipments", query: ["dest": destinationPrefix, "limit": "100"])
        return page.items
    }

    public func updateStatus(id: String, to status: ShipmentStatus) async throws -> Shipment {
        var request = URLRequest(url: baseURL.appendingPathComponent("shipments/\(id)/status"))
        request.httpMethod = "PATCH"
        request.setValue("application/json", forHTTPHeaderField: "Content-Type")
        request.httpBody = try JSONEncoder().encode(["status": status.rawValue])
        let (data, response) = try await URLSession.shared.data(for: request)
        try check(response)
        return try JSONDecoder().decode(Shipment.self, from: data)
    }

    private func get<T: Decodable>(_ path: String, query: [String: String]) async throws -> T {
        var components = URLComponents(url: baseURL.appendingPathComponent(path), resolvingAgainstBaseURL: false)!
        components.queryItems = query.sorted { $0.key < $1.key }.map { URLQueryItem(name: $0.key, value: $0.value) }
        let (data, response) = try await URLSession.shared.data(from: components.url!)
        try check(response)
        return try JSONDecoder().decode(T.self, from: data)
    }

    private func check(_ response: URLResponse) throws {
        if let http = response as? HTTPURLResponse, !(200..<300).contains(http.statusCode) {
            throw APIError.http(http.statusCode)
        }
    }
}
