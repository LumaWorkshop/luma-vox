// vox-helper is Vox's macOS helper: the clipboard and pressing keys, the
// native work vox can't do from Go (ADR-0028). vox runs it; people don't.
//
// Run through Vox.app, macOS counts it as Vox.app, so Vox.app's permissions
// apply to it. Dictated text is only ever passed in files, never arguments,
// so it never appears in the process list.

import AppKit
import ApplicationServices
import Foundation

let usage = """
    Vox's macOS helper: the clipboard and pressing keys. vox runs it.

    USAGE
      vox-helper <command> [args]

    COMMANDS
      clipboard save <file>             Save the whole clipboard; print its change count
      clipboard set-text <file>         Put the text in <file> on the clipboard; print the change count
      clipboard restore <file> <count>  Put a saved clipboard back, only if the change count is still <count>
      paste                             Press Command-V
      accessibility [--prompt]          Say whether Accessibility is allowed, asking if --prompt
      settings-window voice-control <on|off> [--on-start hide|show]
          [--on-dialog quit|stop] [--on-done hide|show|close|restore] [--quit-first]
                                        Switch Voice Control with System Settings' switch;
                                        print pressed, already or stopped.
                                        --quit-first quits a running System Settings first
      version                           Print the version

    EXIT CODES
      0 done   2 could not run   3 not set up (Accessibility not allowed)

    """

let version = "3"

func fail(_ code: Int32, _ message: String) -> Never {
    FileHandle.standardError.write(("vox-helper: " + message + "\n").data(using: .utf8)!)
    exit(code)
}

// The clipboard is saved as a property list: one dictionary per item, from
// each type it holds to that type's data.
func saveClipboard(to path: String) {
    let pb = NSPasteboard.general
    var items: [[String: Data]] = []
    for item in pb.pasteboardItems ?? [] {
        var entry: [String: Data] = [:]
        for type in item.types {
            if let data = item.data(forType: type) {
                entry[type.rawValue] = data
            }
        }
        items.append(entry)
    }
    do {
        let data = try PropertyListSerialization.data(fromPropertyList: items, format: .binary, options: 0)
        try data.write(to: URL(fileURLWithPath: path), options: .atomic)
    } catch {
        fail(2, "saving the clipboard: \(error.localizedDescription)")
    }
    print(pb.changeCount)
}

func restoreClipboard(from path: String, ifCount expected: Int) {
    let pb = NSPasteboard.general
    guard pb.changeCount == expected else {
        print("kept")  // something else was copied since; leave it
        return
    }
    guard let data = FileManager.default.contents(atPath: path),
        let items = try? PropertyListSerialization.propertyList(from: data, format: nil) as? [[String: Data]]
    else {
        fail(2, "reading the saved clipboard at \(path)")
    }
    pb.clearContents()
    let restored = items.map { entry -> NSPasteboardItem in
        let item = NSPasteboardItem()
        for (type, value) in entry {
            item.setData(value, forType: NSPasteboard.PasteboardType(type))
        }
        return item
    }
    if !restored.isEmpty {
        pb.writeObjects(restored)
    }
    print("restored")
}

func setText(from path: String) {
    guard let data = FileManager.default.contents(atPath: path),
        let text = String(data: data, encoding: .utf8)
    else {
        fail(2, "reading text from \(path)")
    }
    let pb = NSPasteboard.general
    pb.clearContents()
    pb.setString(text, forType: .string)
    print(pb.changeCount)
}

func paste() {
    guard AXIsProcessTrusted() else {
        fail(3, "Accessibility isn't allowed, so it can't press Command-V")
    }
    // Press it as a keyboard would: Command down, V down, V up, Command up.
    // Some apps, such as Electron ones, ignore a V that only carries the
    // Command flag without the Command key itself being held.
    let source = CGEventSource(stateID: .hidSystemState)
    let command: CGKeyCode = 55
    let v: CGKeyCode = 9
    let steps: [(CGKeyCode, Bool, CGEventFlags)] = [
        (command, true, .maskCommand),
        (v, true, .maskCommand),
        (v, false, .maskCommand),
        (command, false, []),
    ]
    for (key, down, flags) in steps {
        guard let event = CGEvent(keyboardEventSource: source, virtualKey: key, keyDown: down) else {
            fail(2, "couldn't create a key event")
        }
        event.flags = flags
        event.post(tap: .cghidEventTap)
        usleep(10_000)
    }
}

func accessibility(prompt: Bool) {
    let options = [kAXTrustedCheckOptionPrompt.takeUnretainedValue() as String: prompt] as CFDictionary
    print(AXIsProcessTrustedWithOptions(options) ? "allowed" : "not allowed")
}

// The system-settings-window routine (ADR-0041): press the switch on System
// Settings' Voice Control page through the Accessibility API, keeping System
// Settings out of sight. Every element is found by its identifier, never its
// name, so the display language doesn't matter.
enum SettingsWindow {
    static let bundleID = "com.apple.systempreferences"
    static let link = "x-apple.systempreferences:com.apple.Accessibility-Settings.extension?VoiceControl"
    static let sidebarButton = "com.apple.settings.accessibility"
    static let generalButton = "com.apple.settings.general"
    static let featureButton = "AX_FEATURE_VOICECONTROL"
    static let voiceControlSwitch = "AX_VOICE_CONTROL_ENABLED"
    // Seconds to wait for each step: well inside the 30 seconds vox gives
    // the whole routine, so a stuck step names itself.
    static let limit = 5.0

    static func runningApp() -> NSRunningApplication? {
        NSRunningApplication.runningApplications(withBundleIdentifier: bundleID).first { !$0.isTerminated }
    }

    static func attribute(_ element: AXUIElement, _ name: String) -> AnyObject? {
        var value: AnyObject?
        return AXUIElementCopyAttributeValue(element, name as CFString, &value) == .success ? value : nil
    }

    static func window(_ app: NSRunningApplication) -> AXUIElement? {
        let element = AXUIElementCreateApplication(app.processIdentifier)
        AXUIElementSetMessagingTimeout(element, 2)
        return (attribute(element, kAXWindowsAttribute) as? [AXUIElement])?.first
    }

    static func isMinimized(_ window: AXUIElement) -> Bool {
        attribute(window, kAXMinimizedAttribute) as? Bool ?? false
    }

    // A dialog shows as a sheet among the window's children.
    static func hasDialog(_ window: AXUIElement) -> Bool {
        let children = attribute(window, kAXChildrenAttribute) as? [AXUIElement] ?? []
        return children.contains { attribute($0, kAXRoleAttribute) as? String == kAXSheetRole }
    }

    // find searches the window's elements, breadth first, for an identifier.
    static func find(_ id: String, in window: AXUIElement) -> AXUIElement? {
        var queue = [window]
        var seen = 0
        while !queue.isEmpty, seen < 20_000 {
            let element = queue.removeFirst()
            seen += 1
            if attribute(element, kAXIdentifierAttribute) as? String == id {
                return element
            }
            queue += attribute(element, kAXChildrenAttribute) as? [AXUIElement] ?? []
        }
        return nil
    }

    static func wait<T>(_ what: String, _ seconds: Double = limit, _ f: () -> T?) -> T {
        guard let value = poll(seconds, f) else { fail(2, "timed out waiting for \(what)") }
        return value
    }

    // poll is wait that gives up quietly, returning nil.
    static func poll<T>(_ seconds: Double, _ f: () -> T?) -> T? {
        let end = Date().addingTimeInterval(seconds)
        while true {
            if let value = f() { return value }
            if Date() > end { return nil }
            RunLoop.current.run(until: Date().addingTimeInterval(0.1))
        }
    }

    static func press(_ element: AXUIElement, _ what: String) {
        guard AXUIElementPerformAction(element, kAXPressAction as CFString) == .success else {
            fail(2, "couldn't press \(what)")
        }
    }

    // quit hides System Settings first, so its window never visibly closes.
    static func quit(_ app: NSRunningApplication) {
        app.hide()
        app.terminate()
        _ = wait("System Settings to quit") { app.isTerminated ? true : nil }
    }

    // navigate reaches the Voice Control page by pressing buttons: General
    // first, so Accessibility's own page loads even when a page inside it,
    // such as Voice Control's, is already showing. A button pressed as soon
    // as it appears may be ignored, so each is pressed again until the next
    // step's element appears.
    static func navigate(_ win: AXUIElement) -> AXUIElement {
        let steps = [
            (generalButton, "the General button", sidebarButton),
            (sidebarButton, "the Accessibility button", featureButton),
            (featureButton, "the Voice Control button", voiceControlSwitch),
        ]
        var next: AXUIElement?
        for (id, what, then) in steps {
            let button = wait(what) { find(id, in: win) }
            next = nil
            for _ in 0..<3 where next == nil {
                press(button, what)
                select(button)
                // The Accessibility button is always there, so General has
                // loaded once nothing from inside Accessibility is.
                if id == generalButton {
                    next = poll(1.5) {
                        find(featureButton, in: win) == nil && find(voiceControlSwitch, in: win) == nil
                            ? find(then, in: win) : nil
                    }
                } else {
                    next = poll(1.5) { find(then, in: win) }
                }
            }
            if next == nil { fail(2, "timed out waiting for the page after \(what)") }
        }
        return next!
    }

    // select selects a sidebar button's row, since pressing the button may
    // not; it does nothing for other buttons.
    static func select(_ button: AXUIElement) {
        guard let cell = attribute(button, kAXParentAttribute),
            let row = attribute(cell as! AXUIElement, kAXParentAttribute),
            attribute(row as! AXUIElement, kAXRoleAttribute) as? String == kAXRowRole
        else { return }
        AXUIElementSetAttributeValue(row as! AXUIElement, kAXSelectedAttribute as CFString, kCFBooleanTrue)
    }

    static func open(hidden: Bool) {
        let open = Process()
        open.executableURL = URL(fileURLWithPath: "/usr/bin/open")
        open.arguments = (hidden ? ["-j"] : []) + ["-g", link]
        do {
            try open.run()
            open.waitUntilExit()
        } catch {
            fail(2, "opening System Settings: \(error.localizedDescription)")
        }
    }

    static func run(on: Bool, onStart: String, onDialog: String, onDone: String, quitFirst: Bool) {
        guard AXIsProcessTrusted() else {
            fail(3, "Accessibility isn't allowed, so it can't use System Settings")
        }
        let hide = onStart == "hide"
        var app = runningApp()
        var wasVisible = false
        var openedHere = false

        // A minimized window exposes only its sidebar, and un-minimizing it
        // shows it; a dialog covers the page. Either way, quit and start
        // again, unless a dialog should stop the routine. --quit-first starts
        // again anyway, so the page reads Voice Control's real state: its
        // switch can show a state Voice Control isn't in
        // (docs/issues/switch-out-of-step.md).
        if let running = app {
            let win = window(running)
            if let win, hasDialog(win), onDialog == "stop" {
                print("stopped")
                return
            }
            if quitFirst || win.map({ hasDialog($0) || isMinimized($0) }) == true {
                quit(running)
                app = nil
            }
        }

        var target: AXUIElement
        if let running = app {
            // Never use the link here: it reveals a hidden System Settings.
            wasVisible = !running.isHidden
            if hide, wasVisible { running.hide() }
            let win = wait("System Settings' window") { window(running) }
            // On the Voice Control page, give the switch a moment: hiding the
            // window briefly rebuilds what the Accessibility API sees. The
            // title is a name, so in another language this falls back to
            // navigating, which works, only slower.
            let onPage = attribute(win, kAXTitleAttribute) as? String == "Voice Control"
            target = (onPage ? poll(2) { find(voiceControlSwitch, in: win) } : nil) ?? navigate(win)
        } else {
            open(hidden: hide)
            openedHere = true
            let running = wait("System Settings to open") { runningApp() }
            app = running
            // A cold start can be slow, and may not land on the page.
            let win = wait("System Settings' window", 10) { window(running) }
            target = poll(10) { find(voiceControlSwitch, in: win) } ?? navigate(win)
        }

        let current = (attribute(target, kAXValueAttribute) as? NSNumber)?.boolValue
        if current == on {
            print("already")
        } else {
            press(target, "the Voice Control switch")
            print("pressed")
        }

        guard let running = app else { return }
        switch onDone {
        case "show": running.unhide()
        case "close": quit(running)
        case "restore":
            if openedHere {
                quit(running)
            } else if wasVisible {
                running.unhide()
            } else {
                running.hide()
            }
        default: running.hide()
        }
    }
}

// settingsWindow parses the routine's arguments after "settings-window".
func settingsWindow(_ args: [String]) {
    guard args.count >= 2, args[0] == "voice-control", args[1] == "on" || args[1] == "off" else {
        fail(2, "usage: settings-window voice-control <on|off> [options]")
    }
    var options = ["--on-start": "hide", "--on-dialog": "quit", "--on-done": "hide"]
    let allowed = [
        "--on-start": ["hide", "show"],
        "--on-dialog": ["quit", "stop"],
        "--on-done": ["hide", "show", "close", "restore"],
    ]
    var quitFirst = false
    var rest = args.dropFirst(2)
    while let flag = rest.popFirst() {
        if flag == "--quit-first" {
            quitFirst = true
            continue
        }
        guard let values = allowed[flag], let value = rest.popFirst(), values.contains(value) else {
            fail(2, "settings-window: unknown option or value at \(flag)")
        }
        options[flag] = value
    }
    SettingsWindow.run(
        on: args[1] == "on", onStart: options["--on-start"]!, onDialog: options["--on-dialog"]!,
        onDone: options["--on-done"]!, quitFirst: quitFirst)
}

let args = Array(CommandLine.arguments.dropFirst())
switch (args.first, args.count) {
case ("clipboard", 3) where args[1] == "save":
    saveClipboard(to: args[2])
case ("clipboard", 3) where args[1] == "set-text":
    setText(from: args[2])
case ("clipboard", 4) where args[1] == "restore":
    guard let count = Int(args[3]) else { fail(2, "the change count must be a number") }
    restoreClipboard(from: args[2], ifCount: count)
case ("paste", 1):
    paste()
case ("accessibility", 1):
    accessibility(prompt: false)
case ("accessibility", 2) where args[1] == "--prompt":
    accessibility(prompt: true)
case ("settings-window", _):
    settingsWindow(Array(args.dropFirst()))
case ("version", 1):
    print(version)
case ("help", _), ("-h", _), ("--help", _), (nil, _):
    print(usage, terminator: "")
default:
    FileHandle.standardError.write(usage.data(using: .utf8)!)
    exit(2)
}
