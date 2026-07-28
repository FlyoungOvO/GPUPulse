import Foundation
import GPUPulseCore

struct ServerMonitorState: Identifiable {
    let host: String
    var snapshot: ServerSnapshot?
    var errorMessage: String?
    var isRefreshing: Bool

    var id: String {
        host
    }

    init(
        host: String,
        snapshot: ServerSnapshot? = nil,
        errorMessage: String? = nil,
        isRefreshing: Bool = false
    ) {
        self.host = host
        self.snapshot = snapshot
        self.errorMessage = errorMessage
        self.isRefreshing = isRefreshing
    }
}
