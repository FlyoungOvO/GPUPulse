import GPUPulseCore
import SwiftUI

extension GPUActivity {
    var color: Color {
        switch self {
        case .free:
            return .green
        case .reserved:
            return .orange
        case .active:
            return .red
        }
    }

    var systemImage: String {
        switch self {
        case .free:
            return "checkmark.circle.fill"
        case .reserved:
            return "pause.circle.fill"
        case .active:
            return "bolt.circle.fill"
        }
    }
}
