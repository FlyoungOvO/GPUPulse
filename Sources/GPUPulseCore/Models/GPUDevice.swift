import Foundation

public enum GPUActivity: String, Codable, Hashable, Sendable {
    case free
    case reserved
    case active

    public var displayName: String {
        switch self {
        case .free:
            return "空闲"
        case .reserved:
            return "已占用"
        case .active:
            return "运行中"
        }
    }
}

public struct GPUDevice: Identifiable, Codable, Hashable, Sendable {
    public let index: Int
    public let uuid: String
    public let name: String
    public let utilizationPercent: Int
    public let memoryUsedMiB: Int
    public let memoryTotalMiB: Int
    public let temperatureCelsius: Int?
    public let powerDrawWatts: Double?
    public let powerLimitWatts: Double?
    public let processes: [GPUProcess]

    public var id: String {
        uuid
    }

    public var activity: GPUActivity {
        if utilizationPercent >= 10 {
            return .active
        }

        let meaningfulMemoryUse = max(1_024, Int(Double(memoryTotalMiB) * 0.05))
        if !processes.isEmpty || memoryUsedMiB >= meaningfulMemoryUse {
            return .reserved
        }

        return .free
    }

    public var memoryFraction: Double {
        guard memoryTotalMiB > 0 else { return 0 }
        return min(max(Double(memoryUsedMiB) / Double(memoryTotalMiB), 0), 1)
    }

    public var owners: [String] {
        Array(Set(processes.map(\.username).filter { !$0.isEmpty && $0 != "?" })).sorted()
    }

    public var shortName: String {
        name
            .replacingOccurrences(of: "NVIDIA GeForce ", with: "")
            .replacingOccurrences(of: "NVIDIA ", with: "")
    }

    public init(
        index: Int,
        uuid: String,
        name: String,
        utilizationPercent: Int,
        memoryUsedMiB: Int,
        memoryTotalMiB: Int,
        temperatureCelsius: Int?,
        powerDrawWatts: Double?,
        powerLimitWatts: Double?,
        processes: [GPUProcess] = []
    ) {
        self.index = index
        self.uuid = uuid
        self.name = name
        self.utilizationPercent = utilizationPercent
        self.memoryUsedMiB = memoryUsedMiB
        self.memoryTotalMiB = memoryTotalMiB
        self.temperatureCelsius = temperatureCelsius
        self.powerDrawWatts = powerDrawWatts
        self.powerLimitWatts = powerLimitWatts
        self.processes = processes
    }
}
