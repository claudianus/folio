import Cocoa

let folio = ProcessInfo.processInfo.environment["FOLIO_BIN"] ?? "Folio"

func run(_ args: [String]) {
    let p = Process()
    p.executableURL = URL(fileURLWithPath: folio)
    p.arguments = args
    try? p.run()
}

final class App: NSObject, NSApplicationDelegate {
    var item: NSStatusItem!

    func applicationDidFinishLaunching(_ n: Notification) {
        item = NSStatusBar.system.statusItem(withLength: NSStatusItem.variableLength)
        item.button?.title = "F"
        let m = NSMenu()
        m.addItem(withTitle: "Status", action: #selector(status), keyEquivalent: "")
        m.addItem(withTitle: "Lock session", action: #selector(lock), keyEquivalent: "")
        m.addItem(withTitle: "I'm here", action: #selector(here), keyEquivalent: "")
        m.addItem(NSMenuItem.separator())
        m.addItem(withTitle: "Quit Folio bar", action: #selector(NSApplication.terminate), keyEquivalent: "q")
        for it in m.items { it.target = self }
        item.menu = m
    }

    @objc func status() { run(["status"]) }
    @objc func lock() { run(["lock", "--confirm"]) }
    @objc func here() { run(["recover"]) }
}

let app = NSApplication.shared
let d = App()
app.delegate = d
app.setActivationPolicy(.accessory)
app.run()
