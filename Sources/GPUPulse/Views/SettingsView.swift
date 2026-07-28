import SwiftUI

struct SettingsView: View {
    @ObservedObject var preferences: AppPreferences
    @ObservedObject var store: MonitorStore

    @State private var newHost = ""
    @State private var validationMessage: String?

    var body: some View {
        Form {
            Section {
                VStack(spacing: 0) {
                    if preferences.hosts.isEmpty {
                        Label("尚未添加服务器", systemImage: "server.rack")
                            .font(.callout)
                            .foregroundStyle(.secondary)
                            .frame(maxWidth: .infinity)
                            .padding(.vertical, 12)
                    }

                    ForEach(preferences.hosts, id: \.self) { host in
                        HStack {
                            Image(systemName: "server.rack")
                                .foregroundStyle(.secondary)
                            Text(host)
                                .font(.body.monospaced())
                            Spacer()
                            Button {
                                preferences.removeHost(host)
                                store.hostsDidChange()
                            } label: {
                                Image(systemName: "minus.circle.fill")
                                    .foregroundStyle(.secondary)
                            }
                            .buttonStyle(.plain)
                            .help("移除 \(host)")
                        }
                        .padding(.vertical, 7)

                        if host != preferences.hosts.last {
                            Divider()
                        }
                    }
                }

                HStack {
                    TextField("例如：gpu-server", text: $newHost)
                        .textFieldStyle(.roundedBorder)
                        .onSubmit(addHost)

                    Button("添加", action: addHost)
                        .disabled(newHost.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty)
                }

                if let validationMessage {
                    Text(validationMessage)
                        .font(.caption)
                        .foregroundStyle(.red)
                }

                Text("这里填写 ~/.ssh/config 中的 Host 别名；应用只使用免密 SSH，不保存密码或私钥。")
                    .font(.caption)
                    .foregroundStyle(.secondary)
            } header: {
                Text("SSH 服务器")
            }

            Section("刷新") {
                Picker("自动刷新间隔", selection: $preferences.refreshInterval) {
                    Text("15 秒").tag(15.0)
                    Text("30 秒").tag(30.0)
                    Text("1 分钟").tag(60.0)
                    Text("2 分钟").tag(120.0)
                }

                Button {
                    Task {
                        await store.refreshAll()
                    }
                } label: {
                    Label("立即刷新全部服务器", systemImage: "arrow.clockwise")
                }
                .disabled(store.isRefreshing)
            }

            Section("状态判定") {
                LabeledContent("绿色", value: "空闲")
                LabeledContent("橙色", value: "低利用率但显存或进程已占用")
                LabeledContent("红色", value: "GPU 利用率 ≥ 10%")
            }
        }
        .formStyle(.grouped)
        .frame(width: 460, height: 510)
        .navigationTitle("GPU 雷达设置")
    }

    private func addHost() {
        validationMessage = preferences.addHost(newHost)
        guard validationMessage == nil else { return }

        newHost = ""
        store.hostsDidChange()
    }
}
