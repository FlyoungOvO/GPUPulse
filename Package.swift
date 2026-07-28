// swift-tools-version: 5.9

import PackageDescription

let package = Package(
    name: "GPUPulse",
    defaultLocalization: "zh-Hans",
    platforms: [
        .macOS(.v14)
    ],
    products: [
        .executable(name: "GPUPulse", targets: ["GPUPulse"]),
        .executable(name: "GPUPulseCoreChecks", targets: ["GPUPulseCoreChecks"]),
        .library(name: "GPUPulseCore", targets: ["GPUPulseCore"])
    ],
    targets: [
        .target(
            name: "GPUPulseCore"
        ),
        .executableTarget(
            name: "GPUPulse",
            dependencies: ["GPUPulseCore"]
        ),
        .executableTarget(
            name: "GPUPulseCoreChecks",
            dependencies: ["GPUPulseCore"]
        )
    ],
    swiftLanguageVersions: [.v5]
)
