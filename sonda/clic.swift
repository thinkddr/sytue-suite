// Temporary probe: double clicks on the top of a running app's window and follows its frame.
import AppKit
import ApplicationServices

let args = CommandLine.arguments
if args[1] == "modo" {   // modo W H: change the display mode of the runner
    let d = CGMainDisplayID()
    let o = [kCGDisplayShowDuplicateLowResolutionModes as String: true] as CFDictionary
    let ms = CGDisplayCopyAllDisplayModes(d, o) as! [CGDisplayMode]
    print("modes", Set(ms.map { "\($0.width)x\($0.height)" }).sorted())
    if let m = ms.first(where: { $0.width == Int(args[2])! && $0.height == Int(args[3])! }) { var c: CGDisplayConfigRef?
        CGBeginDisplayConfiguration(&c); CGConfigureDisplayWithDisplayMode(c, d, m, nil)
        print("set", CGCompleteDisplayConfiguration(c, .forSession).rawValue) }
    sleep(2); print("now", NSScreen.main!.frame); exit(0)
}
let pid = pid_t(args[1])!
let veces = Int(args[2])!

func marco() -> CGRect? {
    let l = CGWindowListCopyWindowInfo([.optionOnScreenOnly, .excludeDesktopElements], kCGNullWindowID) as! [[String: Any]]
    var mejor: CGRect?
    for w in l where (w[kCGWindowOwnerPID as String] as? pid_t) == pid && (w[kCGWindowLayer as String] as? Int) == 0 {
        let r = CGRect(dictionaryRepresentation: w[kCGWindowBounds as String] as! CFDictionary)!
        if mejor == nil || r.width * r.height > mejor!.width * mejor!.height { mejor = r }
    }
    return mejor
}
func raton(_ p: CGPoint, _ t: CGEventType, _ n: Int64) {
    let e = CGEvent(mouseEventSource: nil, mouseType: t, mouseCursorPosition: p, mouseButton: .left)!
    if n > 0 { e.setIntegerValueField(.mouseEventClickState, value: n) }
    e.post(tap: .cghidEventTap)
}
func doble(_ p: CGPoint) {
    raton(p, .mouseMoved, 0); usleep(150_000)
    for n in 1...2 { raton(p, .leftMouseDown, Int64(n)); usleep(40_000); raton(p, .leftMouseUp, Int64(n)); usleep(60_000) }
}
func seguir(_ s: Double) -> String {
    var t: [String] = [], ultimo = CGRect.zero
    let ini = Date()
    while Date().timeIntervalSince(ini) < s {
        if let m = marco(), m != ultimo {
            ultimo = m
            t.append(String(format: "%.0fms:%.0fx%.0f+%.0f+%.0f", Date().timeIntervalSince(ini) * 1000, m.width, m.height, m.minX, m.minY))
        }
        usleep(15_000)
    }
    return t.joined(separator: " ")
}
func captura(_ n: String) {
    let p = Process(); p.launchPath = "/usr/sbin/screencapture"; p.arguments = ["-x", "shots/\(n).png"]; p.launch(); p.waitUntilExit()
}
func ax(_ size: CGSize?, _ pos: CGPoint?) {
    var v: CFTypeRef?
    let app = AXUIElementCreateApplication(pid)
    let r = AXUIElementCopyAttributeValue(app, kAXWindowsAttribute as CFString, &v)
    guard r == .success, let ws = v as? [AXUIElement], let w = ws.first else { print("  AX: \(r.rawValue)"); return }
    if var p = pos { print("  AX pos", AXUIElementSetAttributeValue(w, kAXPositionAttribute as CFString, AXValueCreate(.cgPoint, &p)!).rawValue) }
    if var s = size { print("  AX size", AXUIElementSetAttributeValue(w, kAXSizeAttribute as CFString, AXValueCreate(.cgSize, &s)!).rawValue) }
}

for _ in 0..<60 { if marco() != nil { break }; usleep(500_000) }
sleep(4)
NSRunningApplication(processIdentifier: pid)?.activate(options: [])
print("screen", NSScreen.main!.frame, "visible", NSScreen.main!.visibleFrame, "initial", marco() ?? .null)
func ahora() -> Double { Date().timeIntervalSinceReferenceDate * 1000 }
for vez in 1...veces {
    guard let a = marco() else { print("no window"); exit(1) }
    doble(CGPoint(x: a.midX, y: a.minY + 12))
    print(String(format: "== franja %d fin-del-clic=%.0f antes=%.0fx%.0f+%.0f+%.0f", vez, ahora(), a.width, a.height, a.minX, a.minY))
    print("  ", seguir(2.0))
}
if args.count > 3 {   // leave it with the focus elsewhere, so that the app saves its frame
    NSRunningApplication.runningApplications(withBundleIdentifier: "com.apple.finder").first?.activate(options: [])
    sleep(2)
}
