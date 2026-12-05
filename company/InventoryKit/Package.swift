// swift-tools-version:6.0
import PackageDescription

let package = Package(
    name: "InventoryKit",
    platforms: [.macOS(.v14), .iOS(.v17)],
    products: [.library(name: "InventoryKit", targets: ["InventoryKit"])],
    targets: [
        .target(name: "InventoryKit"),
        .testTarget(name: "InventoryKitTests", dependencies: ["InventoryKit"]),
    ]
)
