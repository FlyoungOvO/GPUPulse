import Foundation

public struct GPUProcess: Identifiable, Codable, Hashable, Sendable {
    public let gpuUUID: String
    public let pid: Int
    public let username: String
    public let processName: String
    public let usedMemoryMiB: Int

    public var id: String {
        "\(gpuUUID)-\(pid)"
    }

    public init(
        gpuUUID: String,
        pid: Int,
        username: String,
        processName: String,
        usedMemoryMiB: Int
    ) {
        self.gpuUUID = gpuUUID
        self.pid = pid
        self.username = username
        self.processName = processName
        self.usedMemoryMiB = usedMemoryMiB
    }
}
