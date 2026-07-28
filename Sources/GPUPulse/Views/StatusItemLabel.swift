import SwiftUI

struct StatusItemLabel: View {
    @ObservedObject var store: MonitorStore
    @Environment(\.openWindow) private var openWindow
    @State private var didOpenPreview = false

    private var title: String {
        if store.servers.isEmpty {
            return "GPU +"
        }
        if store.totalGPUCount == 0 {
            return store.unavailableServerCount > 0 ? "GPU !" : "GPU …"
        }
        return "GPU \(store.freeGPUCount)/\(store.totalGPUCount)"
    }

    var body: some View {
        Label(title, systemImage: "cpu")
            .onAppear {
                store.start()
                openPreviewIfRequested()
            }
            .accessibilityLabel("GPU 状态，\(title)")
    }

    private func openPreviewIfRequested() {
        guard !didOpenPreview,
              ProcessInfo.processInfo.arguments.contains("--ui-preview")
        else {
            return
        }

        didOpenPreview = true
        if #available(macOS 15.0, *) {
            openWindow(id: "ui-preview")
        }
    }
}
