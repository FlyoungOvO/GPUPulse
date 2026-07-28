import AppKit
import SwiftUI

struct MenuBarContentView: View {
    @ObservedObject var store: MonitorStore

    var body: some View {
        VStack(spacing: 0) {
            header

            if store.servers.isEmpty {
                EmptyServersView()
                    .padding(.horizontal, 12)
                    .padding(.bottom, 12)
            } else {
                ScrollView {
                    serverList
                        .padding(.horizontal, 12)
                        .padding(.bottom, 12)
                }
                .scrollIndicators(.hidden)
            }

            Divider()

            footer
        }
        .frame(width: 420, height: store.servers.isEmpty ? 330 : 490)
        .onAppear {
            store.start()
        }
    }

    @ViewBuilder
    private var serverList: some View {
        if #available(macOS 26.0, *) {
            GlassEffectContainer(spacing: 10) {
                serverCards
            }
        } else {
            serverCards
        }
    }

    private var serverCards: some View {
        LazyVStack(spacing: 10) {
            ForEach(store.servers) { state in
                ServerSectionView(state: state)
            }
        }
    }

    private var header: some View {
        VStack(spacing: 9) {
            HStack(spacing: 10) {
                VStack(alignment: .leading, spacing: 1) {
                    if store.servers.isEmpty {
                        Text("GPU 雷达")
                            .font(.title3.weight(.semibold))
                        Text("首次配置")
                            .font(.caption)
                            .foregroundStyle(.secondary)
                    } else {
                        HStack(alignment: .firstTextBaseline, spacing: 5) {
                            Text("\(store.freeGPUCount)")
                                .font(.system(size: 28, weight: .bold, design: .rounded))
                                .foregroundStyle(.green)
                                .monospacedDigit()
                            Text("张 GPU 空闲")
                                .font(.headline)
                        }

                        Group {
                            if let latestUpdate = store.latestUpdate {
                                Text("\(store.totalGPUCount) 张 · \(store.servers.count) 台服务器 · \(latestUpdate.formatted(date: .omitted, time: .shortened))")
                            } else {
                                Text("正在检查 \(store.servers.count) 台 SSH 服务器")
                            }
                        }
                        .font(.caption)
                        .foregroundStyle(.secondary)
                    }
                }

                Spacer()

                if !store.servers.isEmpty {
                    Button {
                        Task {
                            await store.refreshAll()
                        }
                    } label: {
                        Image(systemName: "arrow.clockwise")
                            .frame(width: 19, height: 19)
                    }
                    .buttonStyle(.bordered)
                    .buttonBorderShape(.circle)
                    .controlSize(.small)
                    .disabled(store.isRefreshing)
                    .help("立即刷新")
                    .keyboardShortcut("r", modifiers: .command)
                }
            }

            if !store.servers.isEmpty {
                HStack(spacing: 14) {
                    legendItem(color: .green, value: store.freeGPUCount, label: "空闲")
                    legendItem(color: .orange, value: store.reservedGPUCount, label: "已占用")
                    legendItem(color: .red, value: store.activeGPUCount, label: "运行中")
                    Spacer()
                    Text("悬停查看进程")
                        .font(.caption2)
                        .foregroundStyle(.tertiary)
                }
            }
        }
        .padding(.horizontal, 14)
        .padding(.top, 12)
        .padding(.bottom, 11)
    }

    private func legendItem(color: Color, value: Int, label: String) -> some View {
        HStack(spacing: 4) {
            Circle()
                .fill(color)
                .frame(width: 6, height: 6)
            Text("\(value) \(label)")
                .monospacedDigit()
        }
        .font(.caption2)
        .foregroundStyle(.secondary)
    }

    private var footer: some View {
        HStack {
            SettingsLink {
                Label("设置", systemImage: "gearshape")
            }
            .buttonStyle(.plain)

            Spacer()

            if store.unavailableServerCount > 0 {
                Label("\(store.unavailableServerCount) 台离线", systemImage: "wifi.exclamationmark")
                    .font(.caption)
                    .foregroundStyle(.red)
            }

            Button {
                NSApplication.shared.terminate(nil)
            } label: {
                Image(systemName: "power")
            }
            .buttonStyle(.plain)
            .help("退出 GPU 雷达")
        }
        .font(.caption)
        .padding(.horizontal, 14)
        .padding(.vertical, 9)
    }
}
