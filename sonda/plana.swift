// Temporary probe control: a plain AppKit window with the title bar style of the apps.
import AppKit
let app = NSApplication.shared
app.setActivationPolicy(.regular)
let w = NSWindow(contentRect: NSRect(x: 60, y: 200, width: 860, height: 488), styleMask: [.titled, .closable, .miniaturizable, .resizable], backing: .buffered, defer: false)
w.titlebarAppearsTransparent = true; w.titleVisibility = .hidden; w.titlebarSeparatorStyle = .none
w.backgroundColor = .systemTeal
w.makeKeyAndOrderFront(nil)
app.activate(ignoringOtherApps: true)
app.run()
