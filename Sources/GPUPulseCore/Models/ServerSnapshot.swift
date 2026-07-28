import Foundation

public struct ServerSnapshot: Identifiable, Codable, Hashable, Sendable {
    public let host: String
    public let fetchedAt: Date
    public let latencyMilliseconds: Int
    public let gpus: [GPUDevice]

    public var id: String {
        host
    }

    public var freeCount: Int {
        gpus.filter { $0.activity == .free }.count
    }

    public var reservedCount: Int {
        gpus.filter { $0.activity == .reserved }.count
    }

    public var activeCount: Int {
        gpus.filter { $0.activity == .active }.count
    }

    public var modelSummary: String {
        let names = Array(Set(gpus.map(\.shortName))).sorted()
        if names.count == 1, let name = names.first {
            return "\(gpus.count) × \(name)"
        }
        return "\(gpus.count) 张 GPU"
    }

    public init(
        host: String,
        fetchedAt: Date,
        latencyMilliseconds: Int,
        gpus: [GPUDevice]
    ) {
        self.host = host
        self.fetchedAt = fetchedAt
        self.latencyMilliseconds = latencyMilliseconds
        self.gpus = gpus
    }
}
