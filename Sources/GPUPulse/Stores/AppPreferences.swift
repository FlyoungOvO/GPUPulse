import Foundation
import GPUPulseCore

@MainActor
final class AppPreferences: ObservableObject {
    static let defaultHosts: [String] = []

    private enum Key {
        static let hosts = "sshHosts"
        static let refreshInterval = "refreshInterval"
    }

    @Published var hosts: [String] {
        didSet {
            saveHosts()
        }
    }

    @Published var refreshInterval: TimeInterval {
        didSet {
            defaults.set(refreshInterval, forKey: Key.refreshInterval)
        }
    }

    private let defaults: UserDefaults

    init(defaults: UserDefaults = .standard) {
        self.defaults = defaults

        if let data = defaults.data(forKey: Key.hosts),
           let storedHosts = try? JSONDecoder().decode([String].self, from: data) {
            self.hosts = storedHosts.compactMap(HostAliasValidator.normalized)
        } else {
            self.hosts = Self.defaultHosts
        }

        let storedInterval = defaults.double(forKey: Key.refreshInterval)
        self.refreshInterval = [15, 30, 60, 120].contains(storedInterval) ? storedInterval : 30
    }

    func addHost(_ rawHost: String) -> String? {
        guard let host = HostAliasValidator.normalized(rawHost) else {
            return "请输入有效的 SSH 别名"
        }
        guard !hosts.contains(where: { $0.caseInsensitiveCompare(host) == .orderedSame }) else {
            return "这个 SSH 别名已经存在"
        }

        hosts.append(host)
        return nil
    }

    func removeHost(_ host: String) {
        hosts.removeAll { $0 == host }
    }

    private func saveHosts() {
        if let data = try? JSONEncoder().encode(hosts) {
            defaults.set(data, forKey: Key.hosts)
        }
    }
}
