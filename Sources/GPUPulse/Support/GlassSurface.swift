import SwiftUI

extension View {
    @ViewBuilder
    func serverGlassSurface(tint: Color? = nil) -> some View {
        if #available(macOS 26.0, *) {
            glassEffect(
                .regular.tint(tint?.opacity(0.06)),
                in: RoundedRectangle(cornerRadius: 14, style: .continuous)
            )
        } else {
            background(
                .thinMaterial,
                in: RoundedRectangle(cornerRadius: 14, style: .continuous)
            )
            .overlay {
                RoundedRectangle(cornerRadius: 14, style: .continuous)
                    .stroke(.white.opacity(0.08), lineWidth: 0.5)
            }
        }
    }
}
