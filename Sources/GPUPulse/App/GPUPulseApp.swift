import AppKit
import SwiftUI

final class AppDelegate: NSObject, NSApplicationDelegate {
    func applicationDidFinishLaunching(_ notification: Notification) {
        if ProcessInfo.processInfo.arguments.contains("--ui-preview") {
            NSApplication.shared.setActivationPolicy(.regular)
            NSApplication.shared.activate(ignoringOtherApps: true)
        } else {
            NSApplication.shared.setActivationPolicy(.accessory)
        }
    }
}

@main
struct GPUPulseApp: App {
    @NSApplicationDelegateAdaptor(AppDelegate.self) private var appDelegate

    @StateObject private var preferences: AppPreferences
    @StateObject private var monitorStore: MonitorStore

    init() {
        let defaults: UserDefaults
        if ProcessInfo.processInfo.arguments.contains("--clean-onboarding-preview"),
           let previewDefaults = UserDefaults(suiteName: "com.flyoung.GPUPulse.OnboardingPreview") {
            previewDefaults.removePersistentDomain(forName: "com.flyoung.GPUPulse.OnboardingPreview")
            defaults = previewDefaults
        } else {
            defaults = .standard
        }

        let preferences = AppPreferences(defaults: defaults)
        _preferences = StateObject(wrappedValue: preferences)
        _monitorStore = StateObject(wrappedValue: MonitorStore(preferences: preferences))
    }

    var body: some Scene {
        MenuBarExtra {
            MenuBarContentView(store: monitorStore)
        } label: {
            StatusItemLabel(store: monitorStore)
        }
        .menuBarExtraStyle(.window)

        Settings {
            SettingsView(
                preferences: preferences,
                store: monitorStore
            )
        }

        if #available(macOS 15.0, *) {
            Window("GPU 雷达", id: "ui-preview") {
                MenuBarContentView(store: monitorStore)
            }
            .windowResizability(.contentSize)
            .defaultLaunchBehavior(.suppressed)
        }
    }
}
