import SwiftUI

struct ServerSectionView: View {
    let state: ServerMonitorState

    var body: some View {
        VStack(alignment: .leading, spacing: 10) {
            header

            if let snapshot = state.snapshot {
                HStack(spacing: 5) {
                    ForEach(snapshot.gpus) { gpu in
                        GPUCardView(gpu: gpu)
                    }
                }
                .frame(maxWidth: .infinity, alignment: .leading)

                if let errorMessage = state.errorMessage {
                    Label("上次数据 · \(errorMessage)", systemImage: "exclamationmark.triangle.fill")
                        .font(.caption2)
                        .foregroundStyle(.orange)
                        .lineLimit(1)
                }
            } else if state.isRefreshing {
                HStack(spacing: 8) {
                    ProgressView()
                        .controlSize(.small)
                    Text("正在连接并读取 nvidia-smi…")
                        .foregroundStyle(.secondary)
                }
                .font(.caption)
                .frame(maxWidth: .infinity, alignment: .leading)
                .padding(.vertical, 10)
            } else {
                Label(
                    state.errorMessage ?? "等待首次刷新",
                    systemImage: "exclamationmark.triangle.fill"
                )
                .font(.caption)
                .foregroundStyle(state.errorMessage == nil ? AnyShapeStyle(.secondary) : AnyShapeStyle(.red))
                .frame(maxWidth: .infinity, alignment: .leading)
                .padding(.vertical, 8)
            }
        }
        .padding(11)
        .serverGlassSurface()
    }

    private var header: some View {
        HStack(spacing: 7) {
            statusDot

            VStack(alignment: .leading, spacing: 1) {
                Text(state.host)
                    .font(.headline)
                    .lineLimit(1)

                if let snapshot = state.snapshot {
                    Text(snapshot.modelSummary)
                        .font(.caption2)
                        .foregroundStyle(.secondary)
                        .lineLimit(1)
                } else {
                    Text("SSH 服务器")
                        .font(.caption2)
                        .foregroundStyle(.secondary)
                }
            }

            Spacer()

            if state.isRefreshing {
                ProgressView()
                    .controlSize(.mini)
            }

            if let snapshot = state.snapshot {
                VStack(alignment: .trailing, spacing: 1) {
                    Text("\(snapshot.freeCount) 空闲")
                        .font(.subheadline.weight(.semibold))
                        .foregroundStyle(snapshot.freeCount > 0 ? AnyShapeStyle(.green) : AnyShapeStyle(.secondary))
                    Text("\(snapshot.gpus.count) 张 · \(snapshot.latencyMilliseconds) ms")
                        .font(.caption2.monospacedDigit())
                        .foregroundStyle(.tertiary)
                }
            }
        }
    }

    @ViewBuilder
    private var statusDot: some View {
        if state.errorMessage != nil {
            Circle()
                .fill(.red.gradient)
                .frame(width: 8, height: 8)
        } else if state.snapshot != nil {
            Circle()
                .fill(.green.gradient)
                .frame(width: 8, height: 8)
        } else {
            Circle()
                .fill(.secondary)
                .frame(width: 8, height: 8)
        }
    }
}
