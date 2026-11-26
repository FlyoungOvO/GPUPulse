// Run from the repository root to regenerate the menu bar and Finder artwork.
import AppKit

let files = FileManager.default
let temp = files.temporaryDirectory.appendingPathComponent(UUID().uuidString)
let set = temp.appendingPathComponent("GPUPulse.iconset")
try files.createDirectory(at: set, withIntermediateDirectories: true)
defer { try? files.removeItem(at: temp) }

func rgb(_ r: CGFloat, _ g: CGFloat, _ b: CGFloat, _ a: CGFloat = 1) -> CGColor {
    CGColor(srgbRed: r, green: g, blue: b, alpha: a)
}

// A pulse crosses an open orbit. At 18 pt the gaps remain wider than a pixel.
func pulse(_ c: CGContext, color: CGColor) {
    c.setStrokeColor(color)
    c.setLineWidth(8.4)
    c.setLineCap(.round)
    c.setLineJoin(.round)
    for (start, end) in [(26.0, 154.0), (206.0, 334.0)] {
        c.addArc(center: CGPoint(x: 50, y: 50), radius: 39,
                 startAngle: start * .pi / 180, endAngle: end * .pi / 180, clockwise: false)
        c.strokePath()
    }
    c.move(to: CGPoint(x: 5, y: 48))
    for (x,y) in [(30,48),(42,66),(55,30),(68,52),(95,52)] {
        c.addLine(to: CGPoint(x:x,y:y))
    }
    c.strokePath()
}

func png(pixels: Int, menu: Bool) -> Data {
    let c = CGContext(data:nil,width:pixels,height:pixels,bitsPerComponent:8,bytesPerRow:0,
                      space: CGColorSpace(name: CGColorSpace.sRGB)!,
                      bitmapInfo: CGImageAlphaInfo.premultipliedLast.rawValue)!
    let scale = CGFloat(pixels)/100
    c.scaleBy(x:scale,y:scale)
    if menu {
        c.translateBy(x:3,y:3); c.scaleBy(x:0.94,y:0.94)
        pulse(c,color:rgb(0,0,0))
    } else {
        let plate = CGPath(roundedRect:CGRect(x:7,y:7,width:86,height:86),cornerWidth:20,cornerHeight:20,transform:nil)
        c.saveGState()
        c.setShadow(offset:CGSize(width:0,height:-1.8),blur:2.8,color:rgb(0.02,0.04,0.06,0.42))
        c.addPath(plate); c.setFillColor(rgb(0.09,0.10,0.13)); c.fillPath()
        c.restoreGState()

        c.saveGState()
        c.addPath(plate); c.clip()
        // Deep titanium-obsidian vertical gradient
        let gradient = CGGradient(
            colorsSpace: CGColorSpace(name: CGColorSpace.sRGB),
            colors: [rgb(0.16, 0.19, 0.24), rgb(0.10, 0.12, 0.16), rgb(0.06, 0.07, 0.095)] as CFArray,
            locations: [0, 0.55, 1]
        )!
        c.drawLinearGradient(gradient, start: CGPoint(x: 50, y: 94), end: CGPoint(x: 50, y: 6), options: [.drawsBeforeStartLocation, .drawsAfterEndLocation])

        // Subtle emerald ambient telemetry glow behind the pulse
        let glow = CGGradient(
            colorsSpace: CGColorSpace(name: CGColorSpace.sRGB),
            colors: [rgb(0.06, 0.73, 0.51, 0.26), rgb(0.06, 0.73, 0.51, 0.0)] as CFArray,
            locations: [0, 1]
        )!
        c.drawRadialGradient(glow, startCenter: CGPoint(x: 50, y: 50), startRadius: 2, endCenter: CGPoint(x: 50, y: 50), endRadius: 42, options: [])

        // Crisp specular top rim
        c.addPath(plate); c.setStrokeColor(rgb(1, 1, 1, 0.18)); c.setLineWidth(1.4); c.strokePath()

        // Luminous emerald pulse mark
        c.translateBy(x: 18, y: 18); c.scaleBy(x: 0.64, y: 0.64)
        c.setShadow(offset: CGSize(width: 0, height: 0), blur: 3.5, color: rgb(0.06, 0.73, 0.51, 0.55))
        pulse(c, color: rgb(0.20, 0.85, 0.62))
        c.restoreGState()
    }
    return NSBitmapImageRep(cgImage:c.makeImage()!).representation(using:.png,properties:[:])!
}

let resources = URL(fileURLWithPath: "Resources", isDirectory: true)
try png(pixels: 72, menu: true).write(to: resources.appendingPathComponent("MenuMark.png"))
for points in [16, 32, 128, 256, 512] {
    for density in 1...2 {
        let suffix = density == 2 ? "@2x" : ""
        try png(pixels: points * density, menu: false).write(to: set.appendingPathComponent("icon_\(points)x\(points)\(suffix).png"))
    }
}
let tool = Process()
tool.executableURL = URL(fileURLWithPath: "/usr/bin/iconutil")
tool.arguments = ["-c", "icns", set.path, "-o", resources.appendingPathComponent("GPUPulse.icns").path]
try tool.run()
tool.waitUntilExit()
exit(tool.terminationStatus)
