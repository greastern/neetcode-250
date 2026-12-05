// swift-tools-version:6.0
// The Dispatch iOS app: the front end for the Go shipments API in company/shipments.
//   swift test                      runs DispatchCore tests (models, API client, view models)
//   Open Package.swift in Xcode     to use SwiftUI previews of DispatchUI
// To run it as an app: File > New > Project > iOS App in Xcode, add this package as a local
// package dependency, and show `ShipmentListView(model: .live())` in your App's WindowGroup.
import PackageDescription

let package = Package(
    name: "DispatchApp",
    platforms: [.iOS(.v17), .macOS(.v14)],
    products: [
        .library(name: "DispatchCore", targets: ["DispatchCore"]),
        .library(name: "DispatchUI", targets: ["DispatchUI"]),
    ],
    targets: [
        .target(name: "DispatchCore"),
        .target(name: "DispatchUI", dependencies: ["DispatchCore"]),
        .testTarget(name: "DispatchCoreTests", dependencies: ["DispatchCore"]),
    ]
)
