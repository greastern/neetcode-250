// swift-tools-version:6.0
// Run everything:        swift test
// Run one kata:          swift test --filter StackKataTests
// Run one problem:       swift test --filter LC242Tests
import PackageDescription

let package = Package(
    name: "Gym",
    platforms: [.macOS(.v14)],
    targets: [
        .target(name: "DS"),
        .target(name: "Katas", dependencies: ["DS"]),
        .target(name: "Problems", dependencies: ["DS", "Katas"]),
        .testTarget(name: "DSTests", dependencies: ["DS"]),
        .testTarget(name: "KatasTests", dependencies: ["Katas", "DS"]),
        .testTarget(name: "ProblemsTests", dependencies: ["Problems", "DS"]),
    ]
)
