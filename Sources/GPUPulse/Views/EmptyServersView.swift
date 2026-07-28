import SwiftUI

struct EmptyServersView: View {
    var body: some View {
        VStack(spacing: 14) {
            Image(systemName: "server.rack")
                .font(.system(size: 30, weight: .medium))
                .foregroundStyle(.blue)
                .frame(width: 58, height: 58)
                .background(.blue.opacity(0.10), in: Circle())

            VStack(spacing: 5) {
                Text("添加你的 GPU 服务器")
                    .font(.headline)

                Text("填写 ~/.ssh/config 中的 Host 别名，\nGPU 雷达会自动开始监控。")
                    .font(.caption)
                    .foregroundStyle(.secondary)
                    .multilineTextAlignment(.center)
                    .lineSpacing(2)
            }

            SettingsLink {
                Label("添加服务器", systemImage: "plus")
            }
            .buttonStyle(.borderedProminent)
            .controlSize(.large)

            Label("不保存密码、私钥或服务器地址", systemImage: "checkmark.shield")
                .font(.caption2)
                .foregroundStyle(.tertiary)
        }
        .frame(maxWidth: .infinity, minHeight: 190)
        .padding(22)
        .serverGlassSurface(tint: .blue)
    }
}
