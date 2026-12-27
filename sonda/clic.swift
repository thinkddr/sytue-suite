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
func doble(_ p0: CGPoint, _ d: CGFloat, _ gap: UInt32) {   // d: how many points the hand moves in each press; gap: ms between them
    var p = p0
    raton(CGPoint(x: p.x - 3, y: p.y), .mouseMoved, 0); usleep(50_000); raton(p, .mouseMoved, 0); usleep(150_000)
    for n in 1...2 {
        raton(p, .leftMouseDown, Int64(n)); usleep(40_000)
        for _ in 0..<Int(d) { p.x += 1; raton(p, .leftMouseDragged, Int64(n)); usleep(10_000) }
        usleep(40_000); raton(p, .leftMouseUp, Int64(n)); usleep(n == 1 ? gap * 1000 : 10_000)
    }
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
    if var p = pos { _ = (AXUIElementSetAttributeValue(w, kAXPositionAttribute as CFString, AXValueCreate(.cgPoint, &p)!).rawValue) }
    if var s = size { _ = (AXUIElementSetAttributeValue(w, kAXSizeAttribute as CFString, AXValueCreate(.cgSize, &s)!).rawValue) }
}


func menuZoom() -> Bool {
    func hijos(_ e: AXUIElement) -> [AXUIElement] {
        var v: CFTypeRef?
        return AXUIElementCopyAttributeValue(e, kAXChildrenAttribute as CFString, &v) == .success ? (v as? [AXUIElement] ?? []) : []
    }
    func texto(_ e: AXUIElement, _ a: String) -> String { var v: CFTypeRef?; AXUIElementCopyAttributeValue(e, a as CFString, &v); return v as? String ?? "" }
    var b: CFTypeRef?
    guard AXUIElementCopyAttributeValue(AXUIElementCreateApplication(pid), kAXMenuBarAttribute as CFString, &b) == .success else { return false }
    for m in hijos(b as! AXUIElement) { for s in hijos(m) { for i in hijos(s) where texto(i, "AXIdentifier") == "performZoom:" || texto(i, "AXTitle") == "Zoom" {
        return AXUIElementPerformAction(i, kAXPressAction as CFString) == .success
    } } }
    return false
}

for _ in 0..<60 { if marco() != nil { break }; usleep(500_000) }
sleep(4)
NSRunningApplication(processIdentifier: pid)?.activate(options: [])
usleep(500_000)
for s in NSScreen.screens { print("screen", s.frame, "visible", s.visibleFrame, "x\(s.backingScaleFactor)") }
print("initial", marco() ?? .null)
// steps: strip[:drift]  bar[:drift]  move:X,Y,W,H  save
for paso in args[2...] {
    let q = paso.split(separator: ":").map(String.init)
    if q[0] == "move" {
        let n = q[1].split(separator: ",").map { CGFloat(Double($0)!) }
        ax(nil, CGPoint(x: n[0], y: n[1])); ax(CGSize(width: n[2], height: n[3]), nil); ax(nil, CGPoint(x: n[0], y: n[1]))
        sleep(2); print("moved to", marco() ?? .null); continue
    }
    if q[0] == "reset" {
        ax(CGSize(width: 860, height: 520), CGPoint(x: 60, y: 60)); usleep(900_000); continue
    }
    if q[0] == "menu" {   // the app's own Window > Zoom
        let a = marco() ?? .null
        print("== menu before=\(Int(a.width))x\(Int(a.height)) pressed=\(menuZoom()) ->", seguir(2.5)); continue
    }
    if q[0] == "drag" {   // one press that moves the window 80 points down
        let a = marco()!, p = CGPoint(x: a.midX, y: a.minY + 12)
        raton(p, .mouseMoved, 0); usleep(600_000); raton(p, .leftMouseDown, 1)
        for i in 1...20 { usleep(15_000); raton(CGPoint(x: p.x, y: p.y + CGFloat(i) * 4), .leftMouseDragged, 1) }
        raton(CGPoint(x: p.x, y: p.y + 80), .leftMouseUp, 1); usleep(600_000)
        print("== drag before=\(a) after=\(marco() ?? .null)"); continue
    }
    if q[0] == "save" {
        NSRunningApplication.runningApplications(withBundleIdentifier: "com.apple.finder").first?.activate(options: [])
        sleep(2); continue
    }
    guard let a = marco() else { print("no window"); exit(1) }
    let d = q.count > 1 ? CGFloat(Double(q[1])!) : 0, gap = q.count > 2 ? UInt32(q[2])! : 120
    let p = q[0] == "bar" ? CGPoint(x: a.minX + 300, y: a.minY + 58) : q[0] == "edge" ? CGPoint(x: a.midX, y: a.minY + 2) : q[0] == "brand" ? CGPoint(x: a.minX + 120, y: a.minY + 58) : CGPoint(x: a.midX, y: a.minY + 12)
    doble(p, d, gap)
    print(String(format: "== %@ before=%.0fx%.0f+%.0f+%.0f ->", paso, a.width, a.height, a.minX, a.minY), seguir(2.5))
}
