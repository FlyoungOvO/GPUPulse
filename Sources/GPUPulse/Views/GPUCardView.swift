import GPUPulseCore
import SwiftUI

struct GPUCardView: View {
    let gpu: GPUDevice

    private var activity: GPUActivity {
        gpu.activity
    }

    var body: some View {
        VStack(spacing: 3) {
            Text("\(gpu.index)")
                .font(.system(size: 15, weight: .semibold, design: .rounded))
                .monospacedDigit()

            GeometryReader { proxy in
                ZStack(alignment: .leading) {
                    Capsule()
                        .fill(.secondary.opacity(0.16))
                    Capsule()
                        .fill(activity.color)
                        .frame(width: max(2, proxy.size.width * gpu.memoryFraction))
                }
            }
            .frame(height: 3)

            Text("\(gpu.utilizationPercent)%")
                .font(.system(size: 9, weight: .medium, design: .rounded))
                .foregroundStyle(activity == .free ? AnyShapeStyle(.secondary) : AnyShapeStyle(activity.color))
                .monospacedDigit()
        }
        .frame(width: 36, height: 43)
        .padding(.horizontal, 3)
        .padding(.vertical, 2)
        .background(activity.color.opacity(0.10), in: RoundedRectangle(cornerRadius: 9, style: .continuous))
        .overlay {
            RoundedRectangle(cornerRadius: 9, style: .continuous)
                .stroke(activity.color.opacity(0.22), lineWidth: 0.7)
        }
        .help(MetricFormatter.tooltip(for: gpu))
        .accessibilityElement(children: .ignore)
        .accessibilityLabel(
            "GPU \(gpu.index)，\(activity.displayName)，利用率 \(gpu.utilizationPercent)%，显存 \(MetricFormatter.gibibytes(gpu.memoryUsedMiB))，\(MetricFormatter.compactOwner(for: gpu))"
        )
    }
}
