import Foundation
import GPUPulseCore
import os

@MainActor
final class MonitorStore: ObservableObject {
    private static let logger = Logger(subsystem: "com.flyoung.GPUPulse", category: "Monitor")

    @Published private(set) var servers: [ServerMonitorState] = []
    @Published private(set) var isRefreshing = false

    private let preferences: AppPreferences
    private let service: RemoteGPUService
    private var monitoringTask: Task<Void, Never>?

    init(
        preferences: AppPreferences,
        service: RemoteGPUService = RemoteGPUService()
    ) {
        self.preferences = preferences
        self.service = service
        synchronizeHosts()
    }

    deinit {
        monitoringTask?.cancel()
    }

    var freeGPUCount: Int {
        servers.compactMap(\.snapshot).reduce(0) { $0 + $1.freeCount }
    }

    var totalGPUCount: Int {
        servers.compactMap(\.snapshot).reduce(0) { $0 + $1.gpus.count }
    }

    var activeGPUCount: Int {
        servers.compactMap(\.snapshot).reduce(0) { $0 + $1.activeCount }
    }

    var reservedGPUCount: Int {
        servers.compactMap(\.snapshot).reduce(0) { $0 + $1.reservedCount }
    }

    var unavailableServerCount: Int {
        servers.filter { $0.errorMessage != nil }.count
    }

    var latestUpdate: Date? {
        servers.compactMap(\.snapshot?.fetchedAt).max()
    }

    func start() {
        guard monitoringTask == nil else { return }

        monitoringTask = Task { [weak self] in
            guard let self else { return }

            while !Task.isCancelled {
                self.synchronizeHosts()
                await self.refreshAll()

                let seconds = max(self.preferences.refreshInterval, 5)
                do {
                    try await Task.sleep(for: .seconds(seconds))
                } catch {
                    break
                }
            }
        }
    }

    func hostsDidChange() {
        synchronizeHosts()
        Task {
            await refreshAll()
        }
    }

    func refreshAll() async {
        guard !isRefreshing else { return }

        synchronizeHosts()
        let hosts = servers.map(\.host)
        guard !hosts.isEmpty else { return }

        isRefreshing = true
        for index in servers.indices {
            servers[index].isRefreshing = true
        }

        await withTaskGroup(of: (String, Result<ServerSnapshot, Error>).self) { group in
            for host in hosts {
                group.addTask { [service] in
                    do {
                        return (host, .success(try await service.fetch(host: host)))
                    } catch {
                        return (host, .failure(error))
                    }
                }
            }

            for await (host, result) in group {
                guard let index = servers.firstIndex(where: { $0.host == host }) else {
                    continue
                }

                servers[index].isRefreshing = false
                switch result {
                case .success(let snapshot):
                    servers[index].snapshot = snapshot
                    servers[index].errorMessage = nil
                    Self.logger.info("Updated \(host, privacy: .public): \(snapshot.freeCount)/\(snapshot.gpus.count) free")
                case .failure(let error):
                    servers[index].errorMessage = error.localizedDescription
                    Self.logger.error("Update failed for \(host, privacy: .public): \(error.localizedDescription, privacy: .public)")
                }
            }
        }

        isRefreshing = false
    }

    private func synchronizeHosts() {
        let existing = Dictionary(uniqueKeysWithValues: servers.map { ($0.host, $0) })
        servers = preferences.hosts.map { host in
            existing[host] ?? ServerMonitorState(host: host)
        }
    }
}
