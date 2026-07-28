import Foundation
import GPUPulseCore

enum MetricFormatter {
    static func gibibytes(_ mebibytes: Int) -> String {
        let gibibytes = Double(mebibytes) / 1_024
        if gibibytes < 10 {
            return String(format: "%.1fG", gibibytes)
        }
        return String(format: "%.0fG", gibibytes)
    }

    static func compactOwner(for gpu: GPUDevice) -> String {
        guard let first = gpu.owners.first else {
            return gpu.activity.displayName
        }
        let extraCount = gpu.owners.count - 1
        return extraCount > 0 ? "\(first) +\(extraCount)" : first
    }

    static func tooltip(for gpu: GPUDevice) -> String {
        var lines = [
            "GPU \(gpu.index) · \(gpu.name)",
            "状态：\(gpu.activity.displayName)",
            "利用率：\(gpu.utilizationPercent)%",
            "显存：\(gibibytes(gpu.memoryUsedMiB)) / \(gibibytes(gpu.memoryTotalMiB))"
        ]

        if let temperature = gpu.temperatureCelsius {
            lines.append("温度：\(temperature)°C")
        }
        if let powerDraw = gpu.powerDrawWatts, let powerLimit = gpu.powerLimitWatts {
            lines.append(String(format: "功耗：%.0fW / %.0fW", powerDraw, powerLimit))
        }

        if !gpu.processes.isEmpty {
            lines.append("进程：")
            lines.append(contentsOf: gpu.processes.prefix(6).map {
                "  \($0.username) · \($0.processName) · PID \($0.pid) · \(gibibytes($0.usedMemoryMiB))"
            })
            if gpu.processes.count > 6 {
                lines.append("  另有 \(gpu.processes.count - 6) 个进程")
            }
        }

        return lines.joined(separator: "\n")
    }
}
