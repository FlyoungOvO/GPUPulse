import Darwin
import Foundation
import GPUPulseCore
import os

enum RemoteGPUServiceError: LocalizedError {
    case invalidHost
    case launchFailed(String)
    case timedOut
    case commandFailed(Int32, String)
    case invalidOutput

    var errorDescription: String? {
        switch self {
        case .invalidHost:
            return "SSH 主机别名无效"
        case .launchFailed(let message):
            return "无法启动 SSH：\(message)"
        case .timedOut:
            return "连接超时"
        case .commandFailed(_, let message):
            return message.isEmpty ? "SSH 或 nvidia-smi 执行失败" : message
        case .invalidOutput:
            return "服务器返回了无效文本"
        }
    }
}

struct RemoteGPUService: Sendable {
    private static let logger = Logger(subsystem: "com.flyoung.GPUPulse", category: "SSH")

    private static let remoteCommand = """
    LC_ALL=C nvidia-smi --query-gpu=index,uuid,name,utilization.gpu,memory.used,memory.total,temperature.gpu,power.draw,power.limit --format=csv,noheader,nounits || exit $?
    printf '\\n__GPU_PROCESSES__\\n'
    {
      ps -eo pid=,user=
      printf '__NVIDIA_PROCESS_ROWS__\\n'
      LC_ALL=C nvidia-smi --query-compute-apps=gpu_uuid,pid,process_name,used_gpu_memory --format=csv,noheader,nounits 2>/dev/null
    } | awk '
      BEGIN { OFS = "\\t"; reading_gpu_rows = 0 }
      $0 == "__NVIDIA_PROCESS_ROWS__" { reading_gpu_rows = 1; next }
      reading_gpu_rows == 0 {
        line = $0
        sub(/^[[:space:]]+/, "", line)
        split(line, process_fields, /[[:space:]]+/)
        if (process_fields[1] != "") {
          owners[process_fields[1]] = process_fields[2]
        }
        next
      }
      reading_gpu_rows == 1 {
        field_count = split($0, gpu_fields, ",")
        if (field_count >= 4) {
          for (column = 1; column <= 4; column++) {
            sub(/^[[:space:]]+/, "", gpu_fields[column])
            sub(/[[:space:]]+$/, "", gpu_fields[column])
          }
          owner = owners[gpu_fields[2]]
          if (owner == "") owner = "?"
          print gpu_fields[1], gpu_fields[2], owner, gpu_fields[3], gpu_fields[4]
        }
      }
    '
    """

    let timeoutSeconds: TimeInterval

    init(timeoutSeconds: TimeInterval = 9) {
        self.timeoutSeconds = timeoutSeconds
    }

    func fetch(host rawHost: String) async throws -> ServerSnapshot {
        guard let host = HostAliasValidator.normalized(rawHost) else {
            throw RemoteGPUServiceError.invalidHost
        }

        let startedAt = Date()
        let output = try await Task.detached(priority: .utility) {
            try runSSH(host: host, timeoutSeconds: timeoutSeconds)
        }.value
        let latency = Int(Date().timeIntervalSince(startedAt) * 1_000)

        do {
            return try NvidiaSMIParser.parse(
                output,
                host: host,
                fetchedAt: Date(),
                latencyMilliseconds: latency
            )
        } catch {
            Self.logger.error("Parse failed for \(host, privacy: .public): \(error.localizedDescription, privacy: .public)")
            throw error
        }
    }

    private func runSSH(host: String, timeoutSeconds: TimeInterval) throws -> String {
        let process = Process()
        let outputPipe = Pipe()
        let errorPipe = Pipe()
        let completion = DispatchSemaphore(value: 0)

        process.executableURL = URL(fileURLWithPath: "/usr/bin/ssh")
        process.arguments = [
            "-o", "BatchMode=yes",
            "-o", "ConnectTimeout=6",
            "-o", "ConnectionAttempts=1",
            "-o", "ServerAliveInterval=5",
            "-o", "ServerAliveCountMax=1",
            "-o", "ClearAllForwardings=yes",
            host,
            Self.remoteCommand
        ]
        process.standardOutput = outputPipe
        process.standardError = errorPipe
        process.terminationHandler = { _ in
            completion.signal()
        }

        do {
            try process.run()
        } catch {
            throw RemoteGPUServiceError.launchFailed(error.localizedDescription)
        }

        if completion.wait(timeout: .now() + timeoutSeconds) == .timedOut {
            process.terminate()
            if completion.wait(timeout: .now() + 0.5) == .timedOut {
                Darwin.kill(process.processIdentifier, SIGKILL)
                _ = completion.wait(timeout: .now() + 0.5)
            }
            throw RemoteGPUServiceError.timedOut
        }

        let outputData = outputPipe.fileHandleForReading.readDataToEndOfFile()
        let errorData = errorPipe.fileHandleForReading.readDataToEndOfFile()

        guard let output = String(data: outputData, encoding: .utf8),
              let errorText = String(data: errorData, encoding: .utf8)
        else {
            throw RemoteGPUServiceError.invalidOutput
        }

        guard process.terminationStatus == 0 else {
            let conciseError = errorText
                .trimmingCharacters(in: .whitespacesAndNewlines)
                .split(separator: "\n")
                .prefix(2)
                .joined(separator: " ")
            throw RemoteGPUServiceError.commandFailed(process.terminationStatus, conciseError)
        }

        return output
    }
}
