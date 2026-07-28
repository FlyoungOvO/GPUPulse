import Foundation

public enum NvidiaSMIParserError: LocalizedError, Equatable {
    case noGPUData
    case malformedGPULine(String)

    public var errorDescription: String? {
        switch self {
        case .noGPUData:
            return "没有读到 GPU 数据"
        case .malformedGPULine:
            return "服务器返回了无法识别的 nvidia-smi 数据"
        }
    }
}

public enum NvidiaSMIParser {
    public static let processMarker = "__GPU_PROCESSES__"

    public static func parse(
        _ output: String,
        host: String,
        fetchedAt: Date = Date(),
        latencyMilliseconds: Int = 0
    ) throws -> ServerSnapshot {
        let sections = output.components(separatedBy: processMarker)
        let gpuSection = sections.first ?? ""
        let processSection = sections.dropFirst().joined(separator: processMarker)

        let processes = parseProcesses(processSection)
        let processesByUUID = Dictionary(grouping: processes, by: \.gpuUUID)

        let gpuLines = gpuSection
            .split(whereSeparator: \.isNewline)
            .map(String.init)
            .filter { !$0.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty }

        guard !gpuLines.isEmpty else {
            throw NvidiaSMIParserError.noGPUData
        }

        let gpus = try gpuLines.map { line -> GPUDevice in
            let fields = line
                .components(separatedBy: ",")
                .map { $0.trimmingCharacters(in: .whitespacesAndNewlines) }

            guard fields.count >= 9,
                  let index = Int(fields[0]),
                  let utilization = parseInteger(fields[3]),
                  let memoryUsed = parseInteger(fields[4]),
                  let memoryTotal = parseInteger(fields[5])
            else {
                throw NvidiaSMIParserError.malformedGPULine(line)
            }

            let uuid = fields[1]
            return GPUDevice(
                index: index,
                uuid: uuid,
                name: fields[2],
                utilizationPercent: utilization,
                memoryUsedMiB: memoryUsed,
                memoryTotalMiB: memoryTotal,
                temperatureCelsius: parseInteger(fields[6]),
                powerDrawWatts: parseDouble(fields[7]),
                powerLimitWatts: parseDouble(fields[8]),
                processes: (processesByUUID[uuid] ?? []).sorted { $0.usedMemoryMiB > $1.usedMemoryMiB }
            )
        }

        return ServerSnapshot(
            host: host,
            fetchedAt: fetchedAt,
            latencyMilliseconds: latencyMilliseconds,
            gpus: gpus.sorted { $0.index < $1.index }
        )
    }

    private static func parseProcesses(_ section: String) -> [GPUProcess] {
        section
            .split(whereSeparator: \.isNewline)
            .compactMap { rawLine in
                let fields = rawLine
                    .split(separator: "\t", omittingEmptySubsequences: false)
                    .map { $0.trimmingCharacters(in: .whitespacesAndNewlines) }

                guard fields.count >= 5,
                      !fields[0].isEmpty,
                      let pid = Int(fields[1]),
                      let usedMemory = parseInteger(fields[4])
                else {
                    return nil
                }

                return GPUProcess(
                    gpuUUID: fields[0],
                    pid: pid,
                    username: fields[2],
                    processName: fields[3],
                    usedMemoryMiB: usedMemory
                )
            }
    }

    private static func parseInteger(_ value: String) -> Int? {
        guard !value.isEmpty, value != "N/A", value != "[N/A]" else {
            return nil
        }

        let numericPrefix = value.prefix { $0.isNumber || $0 == "-" || $0 == "." }
        guard let number = Double(numericPrefix) else {
            return nil
        }
        return Int(number.rounded())
    }

    private static func parseDouble(_ value: String) -> Double? {
        guard !value.isEmpty, value != "N/A", value != "[N/A]" else {
            return nil
        }

        let numericPrefix = value.prefix { $0.isNumber || $0 == "-" || $0 == "." }
        return Double(numericPrefix)
    }
}
