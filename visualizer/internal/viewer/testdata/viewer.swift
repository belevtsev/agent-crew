import AppKit
import CoreFoundation
import WebKit

struct BackgroundActivationSnapshot {
    let hasBackgroundStyle: Bool
    let canBecomeKey: Bool
    let canBecomeMain: Bool
    let isKeyWindow: Bool
    let isMainWindow: Bool
    let appIsActive: Bool
    let activationPolicy: Int
}

func activationViolations(_ snapshot: BackgroundActivationSnapshot) -> [String] {
    var violations: [String] = []
    if !snapshot.hasBackgroundStyle { violations.append("window.styleMask") }
    if snapshot.canBecomeKey { violations.append("window.canBecomeKey") }
    if snapshot.canBecomeMain { violations.append("window.canBecomeMain") }
    if snapshot.isKeyWindow { violations.append("window.isKeyWindow") }
    if snapshot.isMainWindow { violations.append("window.isMainWindow") }
    violations.append(contentsOf: fixtureActivationViolations(isActive: snapshot.appIsActive, policy: snapshot.activationPolicy))
    return violations
}

func backgroundGuardDiagnostic(_ operation: String, scenario: String, file: String, line: UInt,
                               violations: [String]) -> String {
    "Background WebKit guard failed \(operation) (scenario \(scenario), \(file):\(line)): \(violations.joined(separator: ", "))"
}

func fixtureBundleViolations(_ info: [String: Any]) -> [String] {
    var violations: [String] = []
    if info["CFBundlePackageType"] as? String != "APPL" { violations.append("Info.plist.CFBundlePackageType") }
    if info["CFBundleExecutable"] as? String != "ViewerFixture" { violations.append("Info.plist.CFBundleExecutable") }
    if let value = info["LSUIElement"] as? NSNumber, CFGetTypeID(value) == CFBooleanGetTypeID(), value.boolValue {
        return violations
    }
    violations.append("Info.plist.LSUIElement")
    return violations
}

func fixtureActivationViolations(isActive: Bool, policy: Int) -> [String] {
    var violations: [String] = []
    if isActive { violations.append("app.isActive") }
    if policy != NSApplication.ActivationPolicy.accessory.rawValue { violations.append("app.activationPolicy=\(policy)") }
    return violations
}

if CommandLine.arguments.dropFirst().contains("--test-background-launch") {
    let fields: [String: Any] = ["CFBundlePackageType": "APPL", "CFBundleExecutable": "ViewerFixture", "LSUIElement": true]
    let cases: [(String, [String: Any], Int, Bool)] = [
        ("healthy", fields, 1, false),
        ("missing-agent", fields.filter { $0.key != "LSUIElement" }, 1, false),
        ("false-agent", fields.merging(["LSUIElement": false]) { _, new in new }, 1, false),
        ("numeric-agent", fields.merging(["LSUIElement": 1]) { _, new in new }, 1, false),
        ("string-agent", fields.merging(["LSUIElement": "true"]) { _, new in new }, 1, false),
        ("wrong-package", fields.merging(["CFBundlePackageType": "BNDL"]) { _, new in new }, 1, false),
        ("wrong-executable", fields.merging(["CFBundleExecutable": "Other"]) { _, new in new }, 1, false),
        ("regular", fields, 0, false),
        ("prohibited", fields, 2, false),
        ("invalid-policy", fields, 9, false),
        ("active", fields, 1, true),
        ("active-regular", fields, 0, true),
    ]
    for (name, bundle, policy, active) in cases {
        let violations = fixtureBundleViolations(bundle) + fixtureActivationViolations(isActive: active, policy: policy)
        print("\(name)\t\(violations.isEmpty ? "healthy" : violations.joined(separator: ", "))")
    }
    exit(0)
}

if CommandLine.arguments.dropFirst().contains("--test-background-guard") {
    for mask in [0, 1, 2, 4, 8, 16, 32, 64, 127] {
        let violations = activationViolations(BackgroundActivationSnapshot(
            hasBackgroundStyle: mask & 1 == 0, canBecomeKey: mask & 2 != 0, canBecomeMain: mask & 4 != 0,
            isKeyWindow: mask & 8 != 0, isMainWindow: mask & 16 != 0, appIsActive: mask & 32 != 0,
            activationPolicy: mask & 64 == 0 ? 1 : 0
        ))
        let report = violations.isEmpty ? "healthy" : backgroundGuardDiagnostic(
            "before local keyboard delivery", scenario: "native", file: "viewer.swift", line: 321, violations: violations
        )
        print("\(mask)\t\(report)")
    }
    exit(0)
}

let scenarioName = ProcessInfo.processInfo.environment["AGENT_CREW_TEST_SCENARIO"] ?? "workspace"
let fixtureBundle = Bundle.main
var launchViolations = fixtureBundleViolations(fixtureBundle.infoDictionary ?? [:])
let expectedExecutable = fixtureBundle.bundleURL.appendingPathComponent("Contents/MacOS/ViewerFixture").standardizedFileURL
if fixtureBundle.bundleURL.lastPathComponent != "ViewerFixture.app" ||
    fixtureBundle.executableURL?.standardizedFileURL != expectedExecutable {
    launchViolations.append("bundle executable location")
}
if !launchViolations.isEmpty {
    let diagnostic = backgroundGuardDiagnostic(
        "before initializing AppKit", scenario: scenarioName, file: #fileID, line: #line, violations: launchViolations
    )
    fputs(diagnostic + "\n", stderr)
    exit(1)
}
if CommandLine.arguments.dropFirst().contains("--verify-bundle") {
    print("Background WebKit bundle metadata verified before initializing AppKit")
    exit(0)
}

let app = NSApplication.shared
var backgroundStage = "checking the accessory activation policy"
var appKitEvents = 0
var panelEvents = 0

@MainActor
func rejectActivation(_ notification: Notification.Name, object: AnyObject) -> NSObjectProtocol {
    NotificationCenter.default.addObserver(forName: notification, object: object, queue: .main) { event in
        MainActor.assumeIsolated {
            for testWindow in app.windows where testWindow.isVisible {
                testWindow.orderOut(nil)
            }
            fputs("Background WebKit attempted activation during \(backgroundStage): \(event.name.rawValue)\n", stderr)
            exit(1)
        }
    }
}

let applicationObservers = MainActor.assumeIsolated {
    let observers = [
        rejectActivation(NSApplication.willBecomeActiveNotification, object: app),
        rejectActivation(NSApplication.didBecomeActiveNotification, object: app)
    ]
    let violations = fixtureActivationViolations(isActive: app.isActive, policy: app.activationPolicy().rawValue)
    if !violations.isEmpty {
        let diagnostic = backgroundGuardDiagnostic(
            "at startup before creating a window", scenario: scenarioName, file: #fileID, line: #line, violations: violations
        )
        fputs(diagnostic + "\n", stderr)
        exit(1)
    }
    backgroundStage = "configuring the transparent test panel"
    return observers
}

final class BackgroundPanel: NSPanel {
    override var canBecomeKey: Bool { false }
    override var canBecomeMain: Bool { false }
}

let window = BackgroundPanel(
    contentRect: NSRect(x: 0, y: 0, width: 375, height: 720),
    styleMask: [.borderless, .nonactivatingPanel], backing: .buffered, defer: false
)
window.isOpaque = false
window.backgroundColor = .clear
window.hasShadow = false
window.animationBehavior = .none
window.ignoresMouseEvents = true
window.isFloatingPanel = false
window.hidesOnDeactivate = false
window.isRestorable = false
window.level = .normal
window.collectionBehavior = [.ignoresCycle, .transient]

// Keep WebKit attached to an ordered window so normal page visibility and polling
// work. Hide its entire composited subtree without marking any view hidden.
let host = NSView(frame: window.contentView!.bounds)
host.autoresizingMask = [.width, .height]
host.wantsLayer = true
host.layer?.masksToBounds = true
host.alphaValue = 0
window.contentView = host

let configuration = WKWebViewConfiguration()
configuration.websiteDataStore = .nonPersistent()
configuration.userContentController.addUserScript(WKUserScript(source: """
    (() => {
        const actualMatchMedia = window.matchMedia.bind(window);
        let keepExistingQueriesNarrow = false;
        // Model WebKit retaining a mobile result on a query created before the resize.
        window.matchMedia = (query) => {
            const result = actualMatchMedia(query);
            if (query !== "(max-width: 980px)" || keepExistingQueriesNarrow) return result;
            return new Proxy(result, {
                get(target, key) {
                    if (key === "matches" && keepExistingQueriesNarrow) return true;
                    return Reflect.get(target, key, target);
                }
            });
        };
        window.viewerTestKeepExistingQueriesNarrow = () => { keepExistingQueriesNarrow = true; };
    })();
    """, injectionTime: .atDocumentStart, forMainFrameOnly: true))
let browser = WKWebView(frame: host.bounds, configuration: configuration)
browser.autoresizingMask = [.width, .height]
host.addSubview(browser)

@MainActor
func verifyBackgroundWindow(_ operation: String, file: StaticString = #fileID, line: UInt = #line) {
    var violations = activationViolations(BackgroundActivationSnapshot(
        hasBackgroundStyle: window.styleMask == [.borderless, .nonactivatingPanel],
        canBecomeKey: window.canBecomeKey, canBecomeMain: window.canBecomeMain,
        isKeyWindow: window.isKeyWindow, isMainWindow: window.isMainWindow,
        appIsActive: app.isActive, activationPolicy: app.activationPolicy().rawValue
    ))
    if window.isOpaque || window.backgroundColor?.alphaComponent != 0 || window.hasShadow ||
        !window.ignoresMouseEvents || window.animationBehavior != .none {
        violations.append("window appearance or input")
    }
    if window.contentView !== host || !host.wantsLayer || host.alphaValue != 0 ||
        host.layer?.opacity != 0 || host.layer?.masksToBounds != true || host.isHidden || host.subviews.count != 1 || browser.superview !== host || browser.isHidden {
        violations.append("WebKit host concealment")
    }
    if window.isRestorable || window.level != .normal ||
        !window.collectionBehavior.contains([.ignoresCycle, .transient]) ||
        window.isFloatingPanel || window.hidesOnDeactivate {
        violations.append("panel behavior")
    }
    if !violations.isEmpty {
        if window.isVisible { window.orderOut(nil) }
        let diagnostic = backgroundGuardDiagnostic(
            operation, scenario: scenarioName, file: String(describing: file), line: line, violations: violations
        )
        fputs(diagnostic + "\n", stderr)
        exit(1)
    }
}

let windowObservers = MainActor.assumeIsolated {
    [
        rejectActivation(NSWindow.didBecomeKeyNotification, object: window),
        rejectActivation(NSWindow.didBecomeMainNotification, object: window)
    ]
}

@MainActor
func finishBackgroundScenario() -> Never {
    verifyBackgroundWindow("at scenario completion")
    window.orderOut(nil)
    print("Background WebKit window verified")
    exit(0)
}

@MainActor
func evaluate(_ source: String, file: StaticString = #fileID, line: UInt = #line) async throws -> Any? {
    // Page evaluation can move focus through an explicit focus call or an event handler.
    verifyBackgroundWindow("before evaluating page JavaScript", file: file, line: line)
    defer { verifyBackgroundWindow("after evaluating page JavaScript", file: file, line: line) }
    return try await withCheckedThrowingContinuation { continuation in
        browser.evaluateJavaScript(source) { value, error in
            if let error { continuation.resume(throwing: error) }
            else { continuation.resume(returning: value) }
        }
    }
}

@MainActor
func require(_ expression: String, _ message: String) async throws {
    for _ in 0..<60 {
        if try await evaluate(expression) as? Bool == true { return }
        try await Task.sleep(nanoseconds: 100_000_000)
    }
    throw NSError(domain: message, code: 1)
}


@MainActor
func resizeViewer(width: Int, height: Int) {
    verifyBackgroundWindow("before resizing")
    window.setContentSize(NSSize(width: width, height: height))
    verifyBackgroundWindow("after resizing")
}

@MainActor
func waitForPickerArtwork(_ viewport: NSSize) async throws {
    _ = try await browser.callAsyncJavaScript("""
        const image = document.getElementById('office-art');
        const scene = document.getElementById('office-scene');
        const deadline = performance.now() + 5000;
        const settled = async () => {
            await document.fonts.ready;
            let decoded = '', previous = '', stableFrames = 0;
            while (performance.now() < deadline) {
                await new Promise(resolve => requestAnimationFrame(resolve));
                if (innerWidth !== width || innerHeight !== height || !image.complete ||
                    !image.naturalWidth || !image.currentSrc || document.fonts.status !== 'loaded') {
                    previous = '';
                    stableFrames = 0;
                    continue;
                }
                if (decoded !== image.currentSrc) {
                    decoded = image.currentSrc;
                    await image.decode();
                    previous = '';
                    stableFrames = 0;
                    continue;
                }
                const rects = [scene, image].map(node => node.getBoundingClientRect());
                if (rects.some(rect => !rect.width || !rect.height)) {
                    previous = '';
                    stableFrames = 0;
                    continue;
                }
                const layout = rects.flatMap(({x, y, width, height}) => [x, y, width, height]).join(',');
                stableFrames = layout === previous ? stableFrames + 1 : 0;
                previous = layout;
                if (stableFrames === 2) return true;
            }
            throw new Error('Timed out waiting for decoded and painted session picker artwork');
        };
        let timer;
        try {
            return await Promise.race([
                settled(),
                new Promise((_, reject) => {
                    timer = setTimeout(() => reject(new Error('Timed out waiting for session picker paint frames')), 5000);
                })
            ]);
        } finally {
            clearTimeout(timer);
        }
        """, arguments: ["width": viewport.width, "height": viewport.height], in: nil, contentWorld: .page)
}

@MainActor
func snapshotViewer(pickerViewport: NSSize? = nil) async throws -> NSBitmapImageRep {
    verifyBackgroundWindow("before snapshot")
    let configuration: WKSnapshotConfiguration?
    if let pickerViewport {
        try await waitForPickerArtwork(pickerViewport)
        let pickerConfiguration = WKSnapshotConfiguration()
        pickerConfiguration.afterScreenUpdates = true
        configuration = pickerConfiguration
    } else {
        // Allow the compositor to repaint the room at the new window size.
        try await Task.sleep(nanoseconds: 160_000_000)
        configuration = nil
    }
    let image: NSImage = try await withCheckedThrowingContinuation { continuation in
        browser.takeSnapshot(with: configuration) { image, error in
            if let image { continuation.resume(returning: image) }
            else { continuation.resume(throwing: error ?? NSError(domain: "No WebKit snapshot", code: 1)) }
        }
    }
    verifyBackgroundWindow("after snapshot")
    guard let tiff = image.tiffRepresentation,
          let bitmap = NSBitmapImageRep(data: tiff) else {
        throw NSError(domain: "WebKit snapshot could not be decoded", code: 1)
    }
    return bitmap
}

@MainActor
@discardableResult
func captureViewport(_ name: String, pickerViewport: NSSize? = nil) async throws -> NSBitmapImageRep? {
    guard let directory = ProcessInfo.processInfo.environment["AGENT_CREW_WEBKIT_SCREENSHOTS"] else { return nil }
    let bitmap = try await snapshotViewer(pickerViewport: pickerViewport)
    guard let data = bitmap.representation(using: .png, properties: [:]) else {
        throw NSError(domain: "WebKit snapshot PNG encoding failed", code: 1)
    }
    let path = URL(fileURLWithPath: directory, isDirectory: true).appendingPathComponent(name + ".png")
    try data.write(to: path)
    return bitmap
}

@MainActor
func pressKeyInViewer(_ characters: String, code: UInt16, modifiers: NSEvent.ModifierFlags = [],
                      file: StaticString = #fileID, line: UInt = #line) throws {
    verifyBackgroundWindow("before local keyboard delivery", file: file, line: line)
    guard let event = NSEvent.keyEvent(
        with: .keyDown, location: .zero, modifierFlags: modifiers,
        timestamp: ProcessInfo.processInfo.systemUptime, windowNumber: window.windowNumber,
        context: nil, characters: characters, charactersIgnoringModifiers: characters, isARepeat: false, keyCode: code
    ) else {
        throw NSError(domain: "Could not create viewer keyboard event", code: 1)
    }
    browser.keyDown(with: event)
    verifyBackgroundWindow("after local keyboard delivery", file: file, line: line)
}

@MainActor
func testRoleCharacters() async throws {
    try await require("document.getElementById('position')?.textContent.startsWith('Recorded event 17 of 17')",
                      "Character fixture did not load")
    try await require("""
        (() => {
            const seats = document.querySelectorAll('.agent-desk');
            return seats.length === 5 && [...seats].every(seat =>
                /^[A-Za-z ]+$/.test(seat.querySelector('.seat-role')?.textContent ?? '') &&
                seat.querySelector('.seat-settings')?.hidden === true &&
                seat.querySelector('.seat-status')?.textContent === 'Started' &&
                seat.getAttribute('aria-label').startsWith(seat.querySelector('.seat-role').textContent) &&
                !seat.querySelector('.seat-nickname')
            );
        })()
        """, "Character desks did not identify the recorded roles directly without ordinals")
    _ = try await evaluate("window.testSeats = []")
    for page in 0..<3 {
        _ = try await evaluate("""
            window.testSeats.push(...Array.from(document.querySelectorAll('.agent-desk'), seat => ({
                role: seat.querySelector('.seat-role').textContent,
                geometry: Array.from(seat.querySelectorAll('.pixel-agent path'), path => path.getAttribute('d')).join('|')
            })))
            """)
        if page != 2 { _ = try await evaluate("document.getElementById('office-next').click()") }
    }
    try await require("""
        testSeats.length === 15 &&
        new Set(testSeats.map(seat => seat.role)).size === 15 &&
        testSeats[11].role === 'Reviewer A' && testSeats[14].role === 'Reviewer B' &&
        new Set(testSeats.slice(0, 14).map(seat => seat.geometry)).size === 14 &&
        testSeats[11].geometry === testSeats[14].geometry &&
        !document.querySelector('[data-office-agent=character-15], [data-agent=character-15]') &&
        document.querySelector('#office-seats img, #team img') === null
        """, "Distinct roles reused silhouettes or duplicate roles lost their separate labels")
    _ = try await evaluate("""
        (() => {
            const slider = document.getElementById('timeline');
            slider.value = '1';
            slider.dispatchEvent(new Event('change'));
        })()
        """)
    try await require("""
        document.getElementById('position').textContent.startsWith('Recorded event 1 of 17') &&
        document.querySelectorAll('.agent-desk').length === 0 &&
        testSeats[0].role === 'Architect' &&
        !document.querySelector('[data-office-agent=character-0], [data-agent=character-0]')
        """, "Replay exposed a role or desk before it was observed")
}

@MainActor
func testTransferTrace() async throws {
    resizeViewer(width: 1440, height: 900)
    try await require("document.getElementById('position')?.textContent.startsWith('Recorded event 83 of 83')",
                      "Transfer fixture did not load")
    _ = try await evaluate("document.querySelector('[data-office-agent=reviewer-a]').click()")
    try await require("""
        (() => {
            const rows = Array.from(document.querySelectorAll('[data-office-observation]'));
            return rows.map(row => row.dataset.officeObservation).join(',') === '15,14,4' &&
                rows[2].textContent.includes('Incoming dispatch') &&
                rows[2].textContent.includes('Architect') && rows[2].textContent.includes('Reviewer');
        })()
        """, "Agent desk lacked ordered transfers with separate recorded endpoints")
    try await openTransferHistory()
    _ = try await evaluate("document.querySelector('[data-office-observation=\"4\"]').focus()")
    try pressKeyInViewer("\r", code: 36)
    try await require("""
        document.getElementById('inspect-values').textContent.includes('#4') &&
        document.getElementById('inspect-values').textContent.includes(new Date('1970-01-01T00:00:04Z').toLocaleString()) &&
        document.getElementById('inspect-text').textContent.startsWith('Original layout check.') &&
        document.getElementById('assignment-text').textContent.startsWith('Latest assignment.') &&
        document.getElementById('inspect-values').textContent.includes('Architect') &&
        document.getElementById('inspect-values').textContent.includes('Reviewer') &&
        document.querySelector('#inspector img') === null &&
        document.getElementById('context-incoming-text').dataset.event === '4' &&
        document.getElementById('context-incoming-label').textContent === 'Architect → Reviewer A'
        """, "The older dispatch showed the wrong sequence, endpoints or excerpt")
    _ = try await evaluate("document.getElementById('trace-sender').focus()")
    try pressKeyInViewer("\r", code: 36)
    try await require("""
        document.querySelector('[data-office-agent=lead-hidden-identifier]').getAttribute('aria-pressed') === 'true' &&
        document.getElementById('context-title').textContent.startsWith('Reviewer') &&
        document.querySelector('[data-office-observation="4"]').getAttribute('aria-expanded') === 'true' &&
        document.getElementById('inspect-text').textContent.startsWith('Original layout check.') &&
        !document.getElementById('trace-return').hidden
        """, "The sender jump lost the selected historical dispatch")
    _ = try await evaluate("document.getElementById('trace-later').click()")
    try await require("""
        document.querySelector('[data-office-observation="6"]').getAttribute('aria-expanded') === 'true' &&
        !document.getElementById('inspect-missing').hidden
        """, "Stepping through related transfers did not show the selected event's missing excerpt")
    _ = try await evaluate("document.getElementById('trace-return').click()")
    try await require("""
        document.getElementById('context-title').textContent.startsWith('Reviewer') &&
        document.querySelector('[data-office-observation="4"]').getAttribute('aria-expanded') === 'true' &&
        document.getElementById('inspect-text').textContent.startsWith('Original layout check.')
        """, "Return did not recover the original role and transfer")
    _ = try await evaluate("document.querySelector('[data-office-observation=\"15\"]').click()")
    try await require("""
        !document.getElementById('context-sender').hidden &&
        document.getElementById('context-sender').textContent === 'Show sender · page 2' &&
        document.getElementById('office-caption').textContent.includes('Verifier') &&
        document.getElementById('office-caption').textContent.includes('Reviewer') &&
        document.getElementById('inspect-text').textContent === 'Sent from the next desk page.'
        """, "Cross-page handoff lost a recorded endpoint or its page jump")
    _ = try await evaluate("document.getElementById('trace-sender').click()")
    try await require("""
        document.getElementById('context-title').textContent.startsWith('Reviewer') &&
        document.querySelector('[data-office-agent=verifier]').getAttribute('aria-pressed') === 'true' &&
        document.querySelector('[data-office-observation="15"]').getAttribute('aria-expanded') === 'true'
        """, "Cross-page sender navigation lost the handoff")
    _ = try await evaluate("document.getElementById('session-desk').click()")
    try await openTransferHistory()
    _ = try await evaluate("document.querySelector('[data-office-observation=\"2\"]').click()")
    try await require("""
        document.getElementById('inspect-values').textContent.includes('Actor not recorded') &&
        document.getElementById('session-desk').getAttribute('aria-pressed') === 'true' &&
        document.getElementById('trace-sender').hidden &&
        !document.getElementById('trace-recipient').hidden &&
        !document.getElementById('trace-session').hidden
        """, "Session-level trace falsely attributed a sender or concealed the known recipient")
    _ = try await evaluate("document.getElementById('trace-recipient').click()")
    try await require("""
        document.getElementById('context-title').textContent.startsWith('Architect') &&
        document.querySelector('[data-office-observation="2"]').getAttribute('aria-expanded') === 'true' &&
        document.getElementById('inspect-values').textContent.includes('Actor not recorded')
        """, "Session recipient jump did not retain the unresolved actor")
    _ = try await evaluate("""
        (() => {
            const slider = document.getElementById('timeline');
            slider.value = '1';
            slider.dispatchEvent(new Event('change'));
        })()
        """)
    try await require("""
        document.getElementById('position').textContent.startsWith('Recorded event 1 of 83') &&
        document.getElementById('inspector').hidden &&
        document.getElementById('inspect-text').textContent === '' &&
        !document.querySelector('[data-office-observation]')
        """, "Replay exposed a transfer or navigation path after the selected position")
}

@MainActor
func testPixelChrome() async throws {
    try await require("document.getElementById('position')?.textContent.startsWith('Recorded event 83 of 83')",
                      "Chrome fixture did not load")
    _ = try await evaluate("document.getElementById('replay-toggle').click()")
    let widths = [1440, 981, 980, 768, 375, 320]
    var issues: [String] = []
    for width in widths {
        let height = width > 980 ? 640 : 850
        resizeViewer(width: width, height: height)
        try await require("innerWidth === \(width) && document.documentElement.scrollWidth === innerWidth",
                          "Viewer chrome overflowed at \(width)px")
        _ = try await evaluate("scrollTo(0, 0)")
        let result = try await evaluate("""
            (() => {
              const problems = [];
              const find = (id) => document.getElementById(id);
              const bounds = (id) => find(id).getBoundingClientRect();
              const headingNames = ['office-heading', 'activity-heading', 'team-heading'];
              const headings = headingNames.map(id => find(id)?.closest('header'));
              if (headings.some(header => !header || getComputedStyle(header).backgroundColor !== getComputedStyle(headings[0]).backgroundColor)) {
                problems.push('inconsistent visible panel bars');
              }
              const phoneControls = ['session-picker', 'replay-toggle', 'previous', 'timeline', 'next', 'return-live', 'office-next', 'team-toggle', 'history-toggle'];
              if (innerWidth <= 650 && phoneControls.some(id => bounds(id).height < 44 || bounds(id).width < 44)) {
                problems.push('interactive controls below 44px');
              }
              if (innerWidth <= 650 && Math.abs(bounds('return-live').height - bounds('previous').height) > 1) {
                problems.push('replay command wraps to a different control height');
              }
              if (innerWidth > 980) {
                const office = bounds('office-scene');
                const dialogue = bounds('context-incoming');
                const replay = bounds('timeline');
                if (office.top > 235 || office.width < 800 || dialogue.top < office.bottom ||
                    replay.top >= office.top || !replay.height) {
                  problems.push('desktop layout ' + [office.top, office.width, office.bottom, dialogue.top, replay.top, replay.height].join('/'));
                }
              }
              if (innerWidth === 981) {
                const seats = Array.from(document.querySelectorAll('.agent-desk'));
                if (![[0, 2], [1, 3]].every(([back, front]) =>
                  seats[back].querySelector('.station-tag').getBoundingClientRect().bottom <=
                    seats[front].querySelector('.pixel-agent').getBoundingClientRect().top)) {
                  problems.push('front sprite overlaps the label behind it');
                }
              }
              const channels = (value) => value.match(/[\\d.]+/g).map(Number);
              const luminance = (rgb) => rgb.slice(0, 3).map(value => value / 255)
                .map(value => value <= .04045 ? value / 12.92 : ((value + .055) / 1.055) ** 2.4)
                .reduce((sum, value, index) => sum + value * [.2126, .7152, .0722][index], 0);
              const contrast = (node) => {
                const foreground = luminance(channels(getComputedStyle(node).color));
                for (let parent = node; parent; parent = parent.parentElement) {
                  const color = channels(getComputedStyle(parent).backgroundColor);
                  if (color.length === 3 || color[3] === 1) {
                    const background = luminance(color);
                    return (Math.max(foreground, background) + .05) / (Math.min(foreground, background) + .05);
                  }
                }
                return 0;
              };
              if (['#session-picker', '#position', '#mode', '#context-incoming-text', '#dispatch-list .dispatch-copy']
                .some(selector => contrast(document.querySelector(selector)) < 4.5)) {
                problems.push('recorded text or an active control below 4.5:1 contrast');
              }
              const sample = document.querySelector('#dispatch-list .dispatch-copy');
              if (sample && parseFloat(getComputedStyle(sample).fontSize) < 13) {
                problems.push('recorded content below 13px');
              }
              return problems;
            })()
            """)
        if let result = result as? [String], !result.isEmpty {
            issues.append("\(width)px: \(result.joined(separator: ", "))")
        }
        _ = try await evaluate("scrollTo(0, 0)")
        try await captureViewport("chrome-\(width)")
    }
    if !issues.isEmpty { throw NSError(domain: issues.joined(separator: "; "), code: 1) }
    _ = try await evaluate("document.getElementById('team-toggle').focus()")
    try pressKeyInViewer("\r", code: 36)
    try await require("""
        document.activeElement.id === 'team-toggle' &&
        document.activeElement.getAttribute('aria-expanded') === 'true' &&
        document.querySelector('#team [data-agent=reviewer-a]').getClientRects().length === 1
        """, "Return did not expand Team and preserve its toggle focus")
    _ = try await evaluate("document.querySelector('#team [data-agent=reviewer-a]').focus()")
    try pressKeyInViewer("\r", code: 36)
    try await require("""
        document.activeElement.id === 'context-title' &&
        document.activeElement.textContent.startsWith('Reviewer') &&
        document.getElementById('team-toggle').getAttribute('aria-expanded') === 'false'
        """, "Return on a Team member did not move focus to the selected task")
}

@MainActor
func requireBadgeLayout(in document: String, at width: Int, height: Int? = nil) async throws {
    let expectedHeight = height.map(String.init) ?? "height"
    let diagnostics = """
        (() => {
            const d = \(document);
            const { innerWidth: width, innerHeight: height } = d.defaultView;
            if (width !== \(width) || height !== \(expectedHeight) || d.documentElement.scrollWidth !== width) {
                return 'unexpected viewport or overflow at ' + width + '×' + height;
            }
            const bounds = node => node.getBoundingClientRect();
            const scene = bounds(d.getElementById('office-scene'));
            const label = node => node.closest('.agent-desk')?.querySelector('.seat-role').textContent ?? 'Coordinator';
            const overlap = (a, b) => a.left < b.right && b.left < a.right && a.top < b.bottom && b.top < a.bottom;
            const obstacles = [...d.querySelectorAll('.office-station .station-tag, .pixel-agent, .desk-avatar')];
            const badges = [...d.querySelectorAll('.seat-activity:not([hidden])')];
            if (badges.length !== 5) return 'expected five activity badges, saw ' + badges.length;
            const rectangles = badges.map(badge => {
                const parts = [bounds(badge), ...[...badge.querySelectorAll('.activity-outcome')].map(bounds)];
                return {
                    left: Math.min(...parts.map(rect => rect.left)), right: Math.max(...parts.map(rect => rect.right)),
                    top: Math.min(...parts.map(rect => rect.top)), bottom: Math.max(...parts.map(rect => rect.bottom)),
                };
            });
            for (const [index, badge] of badges.entries()) {
                const box = rectangles[index];
                const worker = bounds(badge.closest('.seat-portrait').querySelector('.pixel-agent'));
                if (badge.getAttribute('aria-hidden') !== 'true' || badge.tabIndex >= 0 ||
                    badge.querySelector('[tabindex]') !== null || d.defaultView.getComputedStyle(badge).pointerEvents !== 'none') {
                    return label(badge) + ' badge became independently interactive';
                }
                if (box.left < scene.left || box.right > scene.right || box.top < scene.top ||
                    box.right <= box.left || box.bottom <= box.top) {
                    return label(badge) + ' badge is outside the room';
                }
                if (box.bottom > worker.top) return label(badge) + ' badge is not above its portrait';
                const obstacle = obstacles.find(node => overlap(box, bounds(node)));
                if (obstacle) return label(badge) + ' badge overlaps ' + label(obstacle) + ' ' + obstacle.getAttribute('class');
                const other = rectangles.findIndex((rect, otherIndex) => otherIndex > index && overlap(box, rect));
                if (other !== -1) return label(badge) + ' badge overlaps ' + label(badges[other]) + ' badge';
            }
            return null;
        })()
        """
    do {
        try await require("(\(diagnostics)) === null", "Activity badge layout at \(width)px")
    } catch {
        let problem = try await evaluate(diagnostics) as? String ?? "no stable layout"
        throw NSError(domain: "Activity badge layout at \(width)px: \(problem)", code: 1)
    }
}

@MainActor
func testOfficeGlance() async throws {
    try await require("document.getElementById('position')?.textContent.startsWith('Recorded event 83 of 83')",
                      "Glance fixture did not load")
    try await require("""
        (() => {
            const desk = id => document.querySelector('[data-office-agent="' + id + '"]');
            const status = id => desk(id).querySelector('.seat-status').textContent;
            const action = id => {
                const badge = desk(id).querySelector('.seat-activity');
                return badge.hidden ? '' : badge.dataset.action + '/' + badge.dataset.phase;
            };
            return document.querySelector('#office-link, #show-session-links, #show-agent-links, .link-legend, .link-route') === null &&
                status('reviewer-a') === 'Shell call' && action('reviewer-a') === 'shell/working' &&
                status('reviewer-b') === 'Search result' && action('reviewer-b') === 'search/result' &&
                status('lead-hidden-identifier') === 'Sent handoff' && action('lead-hidden-identifier') === 'transfer/sent' &&
                status('orphan') === 'Started' && action('orphan') === 'working/working' &&
                status('coder') === 'Web failure' && action('coder') === 'web/failure' &&
                document.querySelector('#office-seats img') === null &&
                desk('reviewer-a').getAttribute('aria-label').includes('Last observed: Shell call') &&
                desk('coder').getAttribute('aria-label').includes('Last observed: Web failure');
        })()
        """, "The office did not show only the workers' own known events and actual phases without routes")
    for width in [320, 375, 435, 436, 768, 815, 980, 981, 1440] {
        resizeViewer(width: width, height: 850)
        try await requireBadgeLayout(in: "document", at: width)
        if width != 435 && width != 436 {
            try await captureViewport("glance-\(width)")
        }
    }
    _ = try await evaluate("document.querySelector('#transfer-history > summary').focus()")
    try pressKeyInViewer("\r", code: 36)
    _ = try await evaluate("document.getElementById('dispatch-older').focus()")
    try pressKeyInViewer("\r", code: 36)
    _ = try await evaluate("document.querySelector('[data-office-observation=\"16\"]').focus()")
    try pressKeyInViewer("\r", code: 36)
    try await require("""
        document.getElementById('inspect-values').textContent.includes('Actor not recorded') &&
        !document.getElementById('inspect-missing').hidden &&
        document.querySelector('[data-office-observation="16"]').getAttribute('aria-expanded') === 'true' &&
        document.getElementById('context-incoming-text').dataset.event === '16'
        """, "Keyboard transfer history lost recorded actor attribution, blank excerpt or selected event")
    _ = try await evaluate("document.getElementById('trace-recipient').focus()")
    try pressKeyInViewer("\r", code: 36)
    try await require("""
        document.querySelector('[data-office-agent=orphan]').getAttribute('aria-pressed') === 'true' &&
        document.getElementById('context-incoming-text').textContent.startsWith('Last activity')
        """, "A newer blank handoff used the previous text for its compact hint")
    _ = try await evaluate("""
        const replay = document.getElementById('timeline');
        replay.value = '15';
        replay.dispatchEvent(new Event('change'));
        """)
    try await require("""
        document.getElementById('position').textContent.startsWith('Recorded event 15 of 83') &&
        !document.querySelector('[data-office-observation="16"], [data-office-observation="83"]') &&
        document.querySelector('[data-office-observation="10"]') !== null &&
        document.querySelector('[data-office-agent=reviewer-a] .seat-status').textContent === 'Started' &&
        document.querySelector('[data-office-agent=reviewer-a] .seat-activity').dataset.action === 'working'
        """, "Replay exposed a future transfer or desk action")
    _ = try await evaluate("replay.value = '2'; replay.dispatchEvent(new Event('change'))")
    try await require("""
        document.getElementById('position').textContent.startsWith('Recorded event 2 of 83') &&
        !document.querySelector('[data-office-agent=lead-hidden-identifier], [data-agent=lead-hidden-identifier]') &&
        !document.querySelector('[data-office-observation="2"], .seat-activity:not([hidden])') &&
        document.getElementById('board-position').textContent === 'Dispatch'
        """, "Dispatch without an observed start claimed a running role")
    _ = try await evaluate("replay.value = '1'; replay.dispatchEvent(new Event('change'))")
    try await require("""
        document.getElementById('position').textContent.startsWith('Recorded event 1 of 83') &&
        !document.querySelector('[data-office-observation], [data-office-agent], .seat-activity:not([hidden])') &&
        document.getElementById('context-incoming-text').textContent === 'Choose a desk to review its activity.'
        """, "Replay before the first transfer still displayed a badge or task data")
    print("End badge fixture")
    fflush(stdout)
    _ = try await evaluate("document.getElementById('return-live').click()")
    try await require("""
        document.getElementById('position').textContent.startsWith('Recorded event 88 of 88') &&
        document.querySelectorAll('.agent-desk').length > 0 &&
        !document.querySelector('.seat-activity:not([hidden])')
        """, "An ended recording retained an active badge")
    print("Ended recording had no worker activity badges")
}

@MainActor
func testAgentVisibility() async throws {
    resizeViewer(width: 1440, height: 850)
    try await require("document.getElementById('position')?.textContent.startsWith('Recorded event 83 of 83')",
                      "Visibility fixture did not load")
    _ = try await evaluate("""
        window.jumpToObservation = number => {
            const input = document.getElementById('timeline');
            input.value = number;
            input.dispatchEvent(new Event('change'));
        };
        window.jumpToObservation('24');
        """)
    try await require("""
        document.getElementById('position').textContent.startsWith('Recorded event 24 of 83') &&
        document.getElementById('game-agents').textContent === '6' &&
        !document.querySelector('[data-agent^="hidden-"], [data-office-agent^="hidden-"]') &&
        !document.querySelector('[data-office-observation="21"], [data-office-observation="23"], [data-office-observation="24"]') &&
        !document.querySelector('[data-observation="21"], [data-observation="23"], [data-observation="24"]') &&
        document.getElementById('board-position').textContent === 'Dispatch'
        """, "A desk, Team count, event or link exposed an agent without a known role and lifecycle status")
    _ = try await evaluate("window.jumpToObservation('32')")
    try await require("""
        document.getElementById('position').textContent.startsWith('Recorded event 32 of 83') &&
        document.getElementById('game-agents').textContent === '9' &&
        document.querySelector('[data-agent=hidden-role] .agent-name')?.textContent === 'GitHub' &&
        document.querySelector('[data-agent=hidden-status] .agent-name')?.textContent === 'Lookup' &&
        document.querySelector('[data-agent=hidden-both] .agent-name')?.textContent === 'Coder Pro'
        """, "Eligible agents did not appear on their later replay position with their recorded roles")
    _ = try await evaluate("document.getElementById('team-toggle').click(); document.querySelector('[data-agent=hidden-role]').focus()")
    try pressKeyInViewer("\r", code: 36)
    try await require("""
        document.getElementById('context-title').textContent === 'GitHub' &&
        document.querySelector('[data-office-agent=hidden-role]').getAttribute('aria-pressed') === 'true'
        """, "Keyboard could not open the newly observed desk")
    _ = try await evaluate("window.jumpToObservation('24')")
    try await require("""
        document.getElementById('position').textContent.startsWith('Recorded event 24 of 83') &&
        document.getElementById('context-title').textContent === 'Coder' &&
        document.getElementById('session-desk').getAttribute('aria-pressed') === 'true' &&
        document.getElementById('context-incoming-label').textContent === 'Session → Coder' &&
        document.getElementById('context-incoming-text').textContent.startsWith('Last activity') &&
        !document.querySelector('[data-agent^="hidden-"], [data-office-agent^="hidden-"]') &&
        document.getElementById('inspect-text').textContent === ''
        """, "Rewind retained a hidden selection or future task details")
}

@MainActor
func testRecordedEventLanguage() async throws {
    resizeViewer(width: 1440, height: 850)
    try await require("document.querySelector('#team [data-agent=reviewer-b]') !== null",
                      "Recorded event language fixture did not load")
    try await require("""
        document.getElementById('position').textContent === 'Recorded event 83 of 83' &&
        document.getElementById('previous').getAttribute('aria-label') === 'Previous recorded event' &&
        document.getElementById('next').getAttribute('aria-label') === 'Next recorded event' &&
        document.getElementById('board-position').textContent === 'Architect handed off to Reviewer B' &&
        document.getElementById('timeline').getAttribute('aria-valuetext').includes('Architect handed off to Reviewer B') &&
        document.getElementById('board-request').textContent.includes('Review the saved changes. <img') &&
        document.querySelector('#office-board img, #office-board script') === null
        """, "Replay controls and the office screen did not describe the actual recorded event")
    try await captureViewport("wall-board-1440")
    for width in [815, 768, 662] {
        resizeViewer(width: width, height: 850)
        try await require("""
            (() => {
                const board = document.getElementById('office-board');
                const screen = board.getBoundingClientRect();
                const scene = document.getElementById('office-scene').getBoundingClientRect();
                const request = document.getElementById('board-request');
                const latest = document.getElementById('board-position');
                return innerWidth === \(width) &&
                    screen.left >= scene.left + scene.width * .478 &&
                    screen.right <= scene.left + scene.width * .696 &&
                    screen.top >= scene.top + scene.height * .067 &&
                    screen.bottom <= scene.top + scene.height * .28 &&
                    request.textContent.startsWith('Review the saved changes.') &&
                    latest.textContent === 'Architect handed off to Reviewer B' &&
                    [request, latest].every(value => {
                        const style = getComputedStyle(value);
                        const bounds = value.getBoundingClientRect();
                        return parseFloat(style.fontSize) >= 12 &&
                            bounds.height <= parseFloat(style.lineHeight) + 5 &&
                            bounds.bottom <= screen.bottom && style.textOverflow === 'ellipsis';
                    });
            })()
            """, "The painted glass at viewport \(width) did not show the request and event on legible single lines")
        if width == 815 {
            try await captureViewport("wall-board-815")
        }
    }
    resizeViewer(width: 815, height: 850)
    try await require("document.getElementById('view-request')?.hidden === false",
                      "The truncated tablet request had no accessible full-text action")
    _ = try await evaluate("document.getElementById('view-request').focus()")
    try pressKeyInViewer("\r", code: 36)
    try await require("""
        document.getElementById('position').textContent === 'Recorded event 83 of 83' &&
        !document.getElementById('request-inspector').hidden &&
        document.getElementById('inspect-values').textContent.includes('#18') &&
        document.getElementById('inspect-text').textContent === 'Review the saved changes. <img src=x onerror=alert(9)> & </script>' &&
        document.activeElement.id === 'inspect-excerpt-label' &&
        document.querySelector('#inspect-text img') === null
        """, "Native View request changed replay, omitted text, or opened a different request")
    resizeViewer(width: 1440, height: 850)
    try await require("""
        (() => {
            const screen = document.getElementById('office-board').getBoundingClientRect();
            const wall = document.getElementById('office-scene').getBoundingClientRect();
            const style = getComputedStyle(document.getElementById('office-board'));
            return screen.left >= wall.left + wall.width * .478 &&
                screen.right <= wall.left + wall.width * .696 &&
                screen.top >= wall.top + wall.height * .067 &&
                screen.bottom <= wall.top + wall.height * .28 && parseFloat(style.borderTopWidth) === 0;
        })()
        """, "Desktop text sat outside the painted screen or introduced a second frame")
    for width in [842, 862, 881, 882, 898] {
        resizeViewer(width: width, height: 850)
        try await require("""
            (() => {
                const scene = document.getElementById('office-scene').getBoundingClientRect();
                const board = document.getElementById('office-board');
                const screen = board.getBoundingClientRect();
                if (innerWidth !== \(width) || Math.abs(scene.width - (\(width) - 42)) > .5) return false;
                const lines = scene.width < 840 ? 1 : 2;
                return screen.top >= scene.top + scene.height * .067 &&
                    screen.bottom <= scene.top + scene.height * .28 &&
                    [...board.querySelectorAll('span')].every(value => {
                        const bounds = value.getBoundingClientRect();
                        const row = value.parentElement.getBoundingClientRect();
                        const lineHeight = parseFloat(getComputedStyle(value).lineHeight);
                        return bounds.height >= lines * lineHeight - .5 &&
                            bounds.height <= lines * lineHeight + 5 &&
                            bounds.bottom <= row.bottom + .1 && bounds.bottom <= screen.bottom + .1;
                    });
            })()
            """, "Wrapped request and event did not fit the wall readout at viewport \(width)")
        if width == 881 || width == 882 {
            try await captureViewport("wall-transition-\(width)")
        }
    }
    resizeViewer(width: 1440, height: 850)
    _ = try await evaluate("document.getElementById('show-agent-timeline').click()")
    try await require("""
        document.getElementById('map-caption').textContent.startsWith('Recorded events') &&
        document.getElementById('map-scroll').getAttribute('aria-label') === 'Scrollable event timeline'
        """, "The timeline kept observation jargon")
    _ = try await evaluate("document.getElementById('previous').focus()")
    try pressKeyInViewer("\r", code: 36)
    try await require("""
        document.getElementById('position').textContent === 'Recorded event 82 of 83' &&
        document.getElementById('board-position').textContent === 'Architect · Got file results' &&
        document.getElementById('timeline').getAttribute('aria-valuetext').includes('Architect · File result') &&
        document.activeElement.id === 'previous'
        """, "Trusted rewind retained a later event description or lost button focus")
    _ = try await evaluate("""
        const slider = document.getElementById('timeline');
        slider.value = '17';
        slider.dispatchEvent(new Event('change'));
        """)
    try await require("""
        document.getElementById('position').textContent === 'Recorded event 17 of 83' &&
        document.getElementById('board-request-row').hidden && document.getElementById('board-request').textContent === '' &&
        document.getElementById('view-request').hidden &&
        document.getElementById('request-inspector').hidden &&
        document.getElementById('board-position').textContent === 'User request'
        """, "A metadata-only request substituted earlier or later request text")
    _ = try await evaluate("slider.value = '15'; slider.dispatchEvent(new Event('change'))")
    try await require("""
        document.getElementById('position').textContent === 'Recorded event 15 of 83' &&
        document.getElementById('board-request-row').hidden && document.getElementById('board-request').textContent === '' &&
        document.getElementById('board-position').textContent === 'Verifier handed off to Reviewer A'
        """, "Rewind retained future wall request or event text")
    resizeViewer(width: 815, height: 850)
    _ = try await evaluate("slider.value = '10'; slider.dispatchEvent(new Event('change'))")
    try await require("""
        document.getElementById('position').textContent.startsWith('Recorded event 10 of 83') &&
        document.getElementById('board-request-row').hidden && document.getElementById('board-request').textContent === '' &&
        document.getElementById('view-request').hidden &&
        document.getElementById('board-position').textContent === 'Session handoff to Context Explorer' &&
        document.getElementById('board-position').getBoundingClientRect().bottom <
            document.getElementById('office-scene').getBoundingClientRect().bottom
        """, "At tablet width rewind retained future text or moved the actual event out of the glass")
    resizeViewer(width: 320, height: 850)
    try await require("""
        (() => {
            const board = document.getElementById('office-board').getBoundingClientRect();
            const scene = document.getElementById('office-scene').getBoundingClientRect();
            const glyph = document.querySelector('.office-board-indicator');
            const bounds = glyph?.getBoundingClientRect();
            return innerWidth === 320 && board.width >= 200 && board.height >= 44 && board.top >= scene.bottom &&
                document.documentElement.scrollWidth === innerWidth && glyph?.getAttribute('aria-hidden') === 'true' &&
                bounds?.width >= 24 && bounds.left >= scene.left + scene.width * .478 &&
                bounds.right <= scene.left + scene.width * .696 &&
                bounds.top >= scene.top + scene.height * .067 &&
                bounds.bottom <= scene.top + scene.height * .28 &&
                document.querySelectorAll('#board-request').length === 1 &&
                document.querySelectorAll('#board-position').length === 1 &&
                document.getElementById('board-position').textContent === 'Session handoff to Context Explorer';
        })()
        """, "The phone needed both a painted screen indicator and one readable event strip")
    try await captureViewport("wall-display-320")
}

@MainActor
func testOfficeMessages() async throws {
    resizeViewer(width: 1440, height: 900)
    try await require("document.querySelector('[data-office-agent=orphan]') !== null",
                      "The office message fixture did not load")
    try await require("""
        document.getElementById('playback').getClientRects().length === 0 &&
        document.getElementById('activity').getClientRects().length === 0 &&
        document.getElementById('team-content').getClientRects().length === 0 &&
        document.getElementById('game-agents').textContent === '9' &&
        document.getElementById('game-finished').textContent === '0' &&
        document.getElementById('game-handoffs').textContent === '4' &&
        (() => {
            const scene = document.getElementById('office-scene').getBoundingClientRect();
            const message = document.getElementById('context-incoming').getBoundingClientRect();
            return scene.width >= 1000 && message.top >= scene.bottom && message.bottom <= innerHeight;
        })()
        """, "The initial screen did not put the office, observed counts, and its message ahead of the full history")
    try await require("""
        document.getElementById('game-tokens')?.textContent.replace(/[^0-9]/g, '') === '9007199254740993' &&
        document.getElementById('recorded-token-stat').getClientRects().length === 1
        """, "A reported token total was omitted or rounded above Number.MAX_SAFE_INTEGER")
    resizeViewer(width: 1280, height: 720)
    try await require("""
        innerWidth === 1280 && document.documentElement.scrollWidth === innerWidth &&
        document.getElementById('context-incoming').getBoundingClientRect().bottom <= innerHeight
        """, "The message was pushed out of view by the office at 1280×720")
    try await captureViewport("office-overview-1280")
    resizeViewer(width: 1440, height: 900)
    _ = try await evaluate("document.querySelector('[data-office-agent=reviewer-a]').focus()")
    try pressKeyInViewer("\r", code: 36)
    try await require("""
        document.getElementById('context-title').textContent === 'Reviewer A' &&
        document.getElementById('context-incoming-label').textContent === 'Session → Reviewer A' &&
        document.getElementById('context-incoming-text').textContent.startsWith('Last activity') &&
        document.getElementById('context-message-sender').textContent === 'Actor not recorded' &&
        document.getElementById('game-history').open === false
        """, "Selecting the recipient confused a later named handoff with the session instruction or backfilled missing text")
    _ = try await evaluate("document.querySelector('[data-office-agent=lead-hidden-identifier]').focus()")
    try pressKeyInViewer("\r", code: 36)
    _ = try await evaluate("document.getElementById('history-toggle').focus()")
    try pressKeyInViewer("\r", code: 36)
    _ = try await evaluate("document.querySelector('#transfer-history > summary').focus()")
    try pressKeyInViewer("\r", code: 36)
    _ = try await evaluate("document.querySelector('[data-office-observation=\"83\"]').focus()")
    try pressKeyInViewer("\r", code: 36)
    try await require("""
        document.getElementById('context-incoming-label').textContent === 'Architect → Reviewer B' &&
        document.getElementById('context-incoming-text').textContent === 'Review the updated rollout.' &&
        document.getElementById('context-message-sender').hidden &&
        document.querySelector('[data-office-observation="83"]').getAttribute('aria-expanded') === 'true'
        """, "An identified handoff did not open its own message from transfer history")
    try pressKeyInViewer("\r", code: 36)
    _ = try await evaluate("document.getElementById('history-toggle').focus()")
    try pressKeyInViewer("\r", code: 36)
    _ = try await evaluate("document.querySelector('[data-office-agent=lead-hidden-identifier]').focus()")
    try pressKeyInViewer("\r", code: 36)
    try await require("""
        !document.getElementById('game-history').open &&
        document.getElementById('context-incoming-label').textContent === 'Session → Architect' &&
        document.getElementById('context-incoming-text').textContent.startsWith('Last activity')
        """, "Selecting the sender desk again retained the named handoff instead of the session instruction")
    _ = try await evaluate("""
        document.getElementById('office-next').click();
        document.querySelector('[data-office-agent=hidden-role]').focus();
        """)
    try pressKeyInViewer("\r", code: 36)
    try await require("""
        document.getElementById('context-incoming-text').textContent.includes('<img') &&
        document.getElementById('context-incoming-text').querySelector('img') === null &&
        !document.getElementById('context-more').hidden
        """, "The clipped real message was unavailable or interpreted as markup")
    _ = try await evaluate("document.getElementById('context-more').focus()")
    try pressKeyInViewer("\r", code: 36)
    try await require("""
        document.getElementById('context-more').getAttribute('aria-expanded') === 'true' &&
        document.getElementById('context-incoming-text').hasAttribute('data-expanded') &&
        document.getElementById('context-incoming-text').textContent.endsWith('End of recorded message.')
        """, "Read full message lost recorded text or keyboard control")
    _ = try await evaluate("document.getElementById('replay-toggle').focus()")
    try pressKeyInViewer("\r", code: 36)
    try await require("""
        document.activeElement.id === 'replay-toggle' &&
        document.getElementById('replay-toggle').getAttribute('aria-expanded') === 'true' &&
        document.getElementById('timeline').getClientRects().length === 1
        """, "Replay was not available through the deliberate keyboard control")
    _ = try await evaluate("""
        const range = document.getElementById('timeline');
        range.value = '10'; range.dispatchEvent(new Event('change'));
        """)
    try await require("""
        document.getElementById('position').textContent.startsWith('Recorded event 10 of 83') &&
        document.getElementById('game-agents').textContent === '4' &&
        document.getElementById('game-handoffs').textContent === '1' &&
        document.getElementById('game-tokens').textContent === '0' &&
        !document.getElementById('recorded-token-stat').hidden &&
        !document.getElementById('context-incoming-text').textContent.includes('updated rollout')
        """, "Rewind retained future messages or totals")
    _ = try await evaluate("document.querySelector('[data-office-agent=orphan]').focus()")
    try pressKeyInViewer("\r", code: 36)
    try await require("""
        document.getElementById('context-incoming-text').textContent === 'Confirm viewport layouts.' &&
        document.getElementById('context-incoming-label').textContent === 'Session → Context Explorer' &&
        document.querySelector('[data-office-agent=orphan] .seat-message').textContent.includes('Confirm viewport')
        """, "The earlier replay position did not restore its recorded session message")
    _ = try await evaluate("range.value = '11'; range.dispatchEvent(new Event('change'))")
    try await require("""
        document.getElementById('position').textContent.startsWith('Recorded event 11 of 83') &&
        document.getElementById('recorded-token-stat').hidden &&
        document.getElementById('game-tokens').textContent === ''
        """, "A missing token count showed a stale or fabricated number")
    try await captureViewport("office-dialogue-1440")
    resizeViewer(width: 320, height: 850)
    try await require("""
        innerWidth === 320 && document.documentElement.scrollWidth === innerWidth &&
        document.getElementById('history-toggle').getBoundingClientRect().height >= 44 &&
        document.getElementById('replay-toggle').getBoundingClientRect().height >= 44
        """, "The game controls overflowed or shrank below a touch target at phone width")
    _ = try await evaluate("document.getElementById('history-toggle').focus()")
    try pressKeyInViewer("\r", code: 36)
    try await require("""
        document.activeElement.id === 'history-toggle' &&
        document.getElementById('game-history').open &&
        document.getElementById('activity').getClientRects().length === 1
        """, "History was not available through its native keyboard disclosure")
    try await captureViewport("office-dialogue-320")
}

@MainActor
func testSessionPickerLabels() async throws {
    try await require("document.getElementById('session-picker')?.options.length === 3",
                      "The two-session picker fixture did not load")
    for width in [320, 1440] {
        resizeViewer(width: width, height: 850)
        try await require("""
            (() => {
                const picker = document.getElementById('session-picker');
                const optionLabels = [...picker.options].slice(1).map(option => option.textContent);
                const started = new Date('1970-01-01T00:00:01Z');
                const time = started.toLocaleTimeString(undefined, {hour: '2-digit', minute: '2-digit', second: '2-digit', hourCycle: 'h23'});
                const date = started.toLocaleDateString(undefined, {month: 'short', day: 'numeric', year: 'numeric'});
                const style = getComputedStyle(picker);
                const measured = document.createElement('canvas').getContext('2d');
                measured.font = style.fontSize + ' ' + style.fontFamily;
                const space = picker.clientWidth - parseFloat(style.paddingLeft) - parseFloat(style.paddingRight);
                return innerWidth === \(width) && document.documentElement.scrollWidth === innerWidth &&
                    [...picker.options].slice(1).map(option => option.value).join(',') === 'session-A,session-B' &&
                    optionLabels[0] !== optionLabels[1] &&
                    optionLabels.every(label => {
                        const prefix = label.split(' · ')[0];
                        return prefix.startsWith(time + ' (') && /[(][AB][)]$/.test(prefix) &&
                            label.endsWith(' · ' + date) && !label.includes('#') && !label.includes('a'.repeat(64)) &&
                            !label.includes('session-A') && !label.includes('session-B') && !/Codex|Claude/.test(label) &&
                            measured.measureText(label).width <= space;
                    });
            })()
            """, "Both options needed visible time, date and cross-client collision labels at \(width)px")
        let delayedArtwork = width == 320 && ProcessInfo.processInfo.environment["AGENT_CREW_WEBKIT_DELAY_PICKER_ART"] == "1"
        if delayedArtwork {
            _ = try await evaluate("""
                (() => {
                    const image = document.getElementById('office-art');
                    const source = image.getAttribute('src');
                    image.removeAttribute('src');
                    setTimeout(() => { image.src = source; }, 1000);
                })()
                """)
        }
        let bitmap = try await captureViewport("session-picker-\(width)", pickerViewport: NSSize(width: width, height: 850))
        if delayedArtwork {
            guard let bitmap else {
                throw NSError(domain: "Delayed picker artwork requires AGENT_CREW_WEBKIT_SCREENSHOTS", code: 1)
            }
            // Both points are in the unobstructed top of the room. The actual
            // picture has different colors there, but the empty room is flat.
            let y = 249 * bitmap.pixelsHigh / 850
            let left = bitmap.colorAt(x: 23 * bitmap.pixelsWide / 320, y: y)
            let right = bitmap.colorAt(x: 199 * bitmap.pixelsWide / 320, y: y)
            guard left != nil, right != nil, left != right else {
                throw NSError(domain: "The first 320px picker snapshot omitted the delayed room artwork", code: 1)
            }
            print("Delayed room artwork rendered in the first 320px picker snapshot")
        }
    }
    _ = try await evaluate("""
        const picker = document.getElementById('session-picker');
        window.__pickerLabels = Object.fromEntries([...picker.options].slice(1).map(option => [option.value, option.textContent]));
        picker.value = 'session-B';
        picker.dispatchEvent(new Event('change'));
        """)
    try await require("""
        picker.value === 'session-B' &&
        document.getElementById('position').textContent === 'Recorded event 12 of 12' &&
        document.getElementById('board-position').textContent === 'Coder · Agent started'
        """, "Selecting the second collision label did not open its recording")
    _ = try await evaluate("document.getElementById('replay-toggle').focus()")
    try pressKeyInViewer("\r", code: 36)
    _ = try await evaluate("document.getElementById('previous').focus()")
    try pressKeyInViewer("\r", code: 36)
    try await require("document.getElementById('position').textContent === 'Recorded event 11 of 12'",
                      "The second recording could not rewind by keyboard")
    print("Reorder sessions")
    fflush(stdout)
    try await require("""
        picker.value === 'session-B' &&
        picker.options[1].value === 'session-B' &&
        [...picker.options].slice(1).every(option => option.textContent === __pickerLabels[option.value]) &&
        document.getElementById('position').textContent === 'Recorded event 11 of 12'
        """, "Polling reordered the recordings but changed the disambiguated labels, selected recording or pinned replay")
    for width in [320, 1440] {
        resizeViewer(width: width, height: 850)
        try await require("innerWidth === \(width)", "Session overview viewport did not resize")
        _ = try await evaluate("""
            document.getElementById('session-desk').click();
            document.getElementById('team-toggle').focus();
            """)
        try pressKeyInViewer("\r", code: 36)
        try await require("""
            document.activeElement.id === 'team-toggle' &&
            document.getElementById('team-toggle').getAttribute('aria-expanded') === 'true' &&
            document.getElementById('overview').getClientRects().length > 0
            """, "Keyboard could not open Team at \(width)px")
        _ = try await evaluate("document.getElementById('overview').focus()")
        try pressKeyInViewer("\r", code: 36)
        try await require("""
            (() => {
                const title = document.getElementById('context-title').textContent;
                const picker = document.getElementById('session-picker');
                const overview = document.getElementById('overview');
                const mobile = \(width) <= 980;
                return overview.getAttribute('aria-pressed') === 'true' &&
                    document.activeElement.id === (mobile ? 'context-title' : 'overview') &&
                    title === __pickerLabels['session-B'] && title === picker.selectedOptions[0].textContent &&
                    !title.includes('a'.repeat(64)) && !title.includes('session-B') &&
                    picker.value === 'session-B' &&
                    document.getElementById('position').textContent === 'Recorded event 11 of 12' &&
                    document.getElementById('replay-toggle').getAttribute('aria-expanded') === 'true' &&
                    !document.getElementById('next').disabled &&
                    document.documentElement.scrollWidth === innerWidth;
            })()
            """, "Session overview at \(width)px did not reuse the selected recording label while preserving replay")
        try await captureViewport("session-overview-\(width)", pickerViewport: NSSize(width: width, height: 850))
    }
}

@MainActor
func requireVisibleModelLabels(in document: String, at width: Int) async throws {
    try await require("""
        (() => {
            const d = \(document);
            const desk = id => d.querySelector('[data-office-agent="' + id + '"]');
            const label = (id, selector) => desk(id)?.querySelector(selector);
            const observed = label('reviewer-a', '.seat-settings');
            const preset = label('reviewer-b', '.seat-settings');
            return d.defaultView.innerWidth === \(width) &&
                label('reviewer-a', '.seat-role')?.textContent === 'Reviewer A' &&
                label('reviewer-b', '.seat-role')?.textContent === 'Reviewer B' &&
                observed?.textContent === 'Astra 6.3 · High' &&
                preset?.textContent === 'Astra 6.3 · Preset XHigh' &&
                [observed, preset].every(node => node.getClientRects().length === 1 &&
                    node.scrollWidth <= node.clientWidth + 1 && node.scrollHeight <= node.clientHeight + 1) &&
                label('reviewer-a', '.seat-status')?.textContent === 'File result' &&
                label('reviewer-a', '.seat-status')?.getClientRects().length === 1 &&
                label('orphan', '.seat-settings')?.hidden === true &&
                desk('reviewer-a')?.getAttribute('aria-label').includes('Reviewer A · GPT-6.3 Astra · High · Last observed: File result') &&
                desk('reviewer-b')?.getAttribute('aria-label').includes('Reviewer B · GPT-6.3 Astra · Preset Extra high') &&
                d.querySelector('[data-agent=reviewer-b] .agent-settings')?.textContent === 'GPT-6.3 Astra · Preset Extra high';
        })()
        """, "Observed and preset model settings, distinct roles or current action were unreadable at \(width)px")
    try await requireBadgeLayout(in: document, at: width)
}

@MainActor
func openTransferHistory() async throws {
    for id in ["game-history", "transfer-history"] {
        let open = try await evaluate("document.getElementById('\(id)').open") as? Bool
        if open != true {
            _ = try await evaluate("document.querySelector('#\(id) > summary').focus()")
            try pressKeyInViewer("\r", code: 36)
        }
    }
    try await require("document.getElementById('transfer-history').open && !document.getElementById('transfer-history').hidden",
                      "The selected desk's transfer history did not open with the keyboard")
}

@MainActor
func testMetadataOffice() async throws {
    resizeViewer(width: 1280, height: 720)
    try await require("document.getElementById('position')?.textContent === 'Recorded event 86 of 86'",
                      "The metadata-only recording did not load")
    try await requireVisibleModelLabels(in: "document", at: 1280)
    try await requireBadgeLayout(in: "document", at: 1280, height: 720)
    try await require("""
        document.getElementById('game-agents').textContent === '9' &&
        document.getElementById('office-page').textContent === '1 / 2' &&
        document.getElementById('context-incoming-text').dataset.event === '20' &&
        document.querySelector('[data-office-agent=coder]').hasAttribute('data-endpoint') &&
        document.getElementById('context-avatar').dataset.avatarAgent === 'coder' &&
        document.getElementById('context-title').textContent === 'Coder' &&
        document.getElementById('context-settings').textContent === 'GPT-6.2 Sol · Medium' &&
        document.getElementById('context-incoming-label').textContent === 'Session → Coder' &&
        document.getElementById('context-message-sender').textContent === 'Actor not recorded' &&
        document.getElementById('context-incoming-text').textContent.includes('Last activity') &&
        !document.getElementById('context-incoming-text').textContent.includes('not recorded') &&
        document.getElementById('context-incoming').getBoundingClientRect().bottom <= innerHeight &&
        !document.getElementById('game-history').open
        """, "The default metadata view must show its page-one recipient instead of the newer off-page assignment")
    try await require("""
        document.getElementById('board-request').closest('div').hidden &&
        document.getElementById('board-position').textContent.includes('Reviewer A') &&
        document.getElementById('board-position').textContent === 'Reviewer A · Got file results' &&
        document.getElementById('board-time').dateTime.startsWith('1970-01-01T00:01:26')
        """, "The metadata wall should show the factual latest action and its time with no empty request row")
    try await captureViewport("metadata-office-1280")
    _ = try await evaluate("document.querySelector('[data-office-agent=coder]').focus()")
    try pressKeyInViewer("\r", code: 36)
    try await require("""
        document.querySelector('[data-office-agent=coder]').getAttribute('aria-pressed') === 'true' &&
        document.getElementById('context-incoming-text').dataset.event === '20'
        """, "The Coder desk did not open its recorded session assignment")
    try await openTransferHistory()
    _ = try await evaluate("document.querySelector('[data-office-observation=\"14\"]').focus()")
    try pressKeyInViewer("\r", code: 36)
    try await require("""
        document.activeElement.dataset.officeObservation === '14' &&
        document.activeElement.getAttribute('aria-expanded') === 'true' &&
        document.getElementById('context-incoming-text').dataset.event === '14' &&
        !document.getElementById('session-desk').hasAttribute('data-endpoint') &&
        document.getElementById('context-avatar').dataset.avatarAgent === 'reviewer-a' &&
        document.getElementById('context-incoming-label').textContent === 'Coder → Reviewer A' &&
        document.getElementById('context-settings').textContent === 'GPT-6.3 Astra · High' &&
        document.getElementById('context-message-sender').hidden
        """, "Selecting the Coder's dispatch did not open the named recipient and exact event")
    _ = try await evaluate("document.getElementById('history-toggle').focus()")
    try pressKeyInViewer("\r", code: 36)
    _ = try await evaluate("scrollTo(0, 0)")
    try await captureViewport("metadata-coder-named-mode")
    _ = try await evaluate("document.querySelector('[data-office-agent=orphan]').focus()")
    try pressKeyInViewer("\r", code: 36)
    try await require("""
        document.querySelector('[data-office-agent=orphan]').getAttribute('aria-pressed') === 'true' &&
        document.getElementById('context-incoming-text').dataset.event === '16' &&
        document.getElementById('context-incoming-label').textContent === 'Session → Context Explorer' &&
        document.getElementById('session-desk').hasAttribute('data-endpoint') &&
        document.getElementById('context-settings').hidden &&
        document.getElementById('context-avatar').dataset.avatarAgent === 'orphan' &&
        document.getElementById('context-incoming-text').textContent === 'Last activity · Started'
        """, "Selecting Explorer showed another worker's action or filled in missing settings")
    _ = try await evaluate("document.querySelector('[data-office-agent=reviewer-b]').focus()")
    try pressKeyInViewer("\r", code: 36)
    try await require("""
        document.querySelector('[data-office-agent=reviewer-b]').getAttribute('aria-pressed') === 'true' &&
        !document.getElementById('session-desk').hasAttribute('data-endpoint') &&
        document.getElementById('context-incoming-label').hidden &&
        document.getElementById('context-message-sender').hidden &&
        document.getElementById('context-avatar').dataset.avatarAgent === 'reviewer-b' &&
        document.getElementById('context-incoming-text').textContent === 'Last activity · Got search results'
        """, "A worker without a session assignment did not show their own recorded activity")
    _ = try await evaluate("document.getElementById('session-desk').click()")
    for width in [320, 375, 435, 436, 768, 815, 980, 981, 1440] {
        resizeViewer(width: width, height: 850)
        try await requireVisibleModelLabels(in: "document", at: width)
        try await require("""
            (() => {
                const avatar = document.getElementById('context-avatar').dataset.avatarAgent;
                const bottom = [...document.querySelectorAll('.agent-desk')].slice(2)
                    .map(desk => desk.querySelector('.station-tag').getBoundingClientRect());
                const overlap = (a, b) => a.left < b.right && b.left < a.right && a.top < b.bottom && b.top < a.bottom;
                const compact = document.querySelector('[data-office-agent=orphan] .seat-role-compact');
                return innerWidth === \(width) && document.documentElement.scrollWidth === innerWidth &&
                    bottom.every((box, index) => bottom.slice(index + 1).every(other => !overlap(box, other))) &&
                    document.getElementById('context-incoming-text').dataset.event === '20' &&
                    document.querySelector('[data-office-agent="' + avatar + '"]').hasAttribute('data-endpoint') &&
                    (innerWidth > 435 ||
                      (compact.textContent === 'Explorer' && compact.getClientRects().length === 1 &&
                       compact.scrollWidth <= compact.clientWidth + 1 && compact.scrollHeight <= compact.clientHeight + 1 &&
                       document.querySelector('[data-office-agent=orphan]').getAttribute('aria-label').startsWith('Context Explorer'))) &&
                    parseFloat(getComputedStyle(document.querySelector('.seat-role')).fontSize) >= 12 &&
                    parseFloat(getComputedStyle(document.querySelector('.seat-status')).fontSize) >= 11;
            })()
            """, "The recorded recipient, dialogue or readable names changed during a resize at \(width)px")
        if width != 435 && width != 436 {
            try await captureViewport("metadata-office-\(width)")
        }
    }
    _ = try await evaluate("document.getElementById('office-next').focus()")
    try pressKeyInViewer("\r", code: 36)
    try await require("""
        document.getElementById('office-page').textContent === '2 / 2' &&
        document.getElementById('context-incoming-text').dataset.event === '84' &&
        document.querySelector('[data-office-agent=verifier]').hasAttribute('data-endpoint') &&
        document.getElementById('context-avatar').dataset.avatarAgent === 'verifier' &&
        document.getElementById('context-title').textContent === 'Verifier'
        """, "Paging did not update the current recipient and event together")
    try await openTransferHistory()
    _ = try await evaluate("document.querySelector('[data-office-observation=\"84\"]').focus()")
    try pressKeyInViewer("\r", code: 36)
    _ = try await evaluate("document.getElementById('office-previous').focus()")
    try pressKeyInViewer("\r", code: 36)
    try await require("""
        document.getElementById('office-page').textContent === '1 / 2' &&
        document.querySelector('[data-office-agent=verifier]') === null &&
        document.getElementById('context-incoming-text').dataset.event === '84' &&
        document.getElementById('context-avatar').dataset.avatarAgent === 'verifier' &&
        !document.getElementById('context-recipient').hidden &&
        document.getElementById('context-recipient').textContent === 'Show recipient · page 2'
        """, "An explicit off-page transfer needs a real return control")
    _ = try await evaluate("document.getElementById('context-recipient').focus()")
    try pressKeyInViewer("\r", code: 36)
    try await require("""
        document.activeElement.dataset.officeAgent === 'verifier' &&
        document.getElementById('context-incoming-text').dataset.event === '84' &&
        document.activeElement.hasAttribute('data-endpoint')
        """, "Return to recipient did not restore and focus the real endpoint")
    _ = try await evaluate("document.getElementById('office-previous').click(); document.querySelector('[data-office-agent=lead-hidden-identifier]').focus()")
    try pressKeyInViewer("\r", code: 36)
    try await openTransferHistory()
    _ = try await evaluate("document.querySelector('[data-office-observation=\"83\"]').focus()")
    try pressKeyInViewer("\r", code: 36)
    try await require("""
        document.activeElement.dataset.officeObservation === '83' &&
        document.activeElement.getAttribute('aria-expanded') === 'true' &&
        document.getElementById('context-incoming-text').dataset.event === '83' &&
        document.getElementById('context-avatar').dataset.avatarAgent === 'reviewer-b' &&
        document.getElementById('context-incoming-label').textContent === 'Architect → Reviewer B'
        """, "Keyboard transfer selection left a stale session-level card or lost focus")
    _ = try await evaluate("document.getElementById('history-toggle').focus()")
    try pressKeyInViewer("\r", code: 36)
    _ = try await evaluate("document.getElementById('session-desk').focus({preventScroll: true})")
    try pressKeyInViewer("\r", code: 36)
    _ = try await evaluate("scrollTo(0, 0)")
    print("Poll metadata")
    fflush(stdout)
    try await require("""
        document.getElementById('position').textContent === 'Recorded event 87 of 87' &&
        document.getElementById('context-incoming-text').dataset.event === '87' &&
        document.getElementById('context-avatar').dataset.avatarAgent === 'reviewer-b' &&
        document.activeElement.id === 'session-desk' && scrollY === 0
        """, "Polling did not move the selected dialogue or preserve focus and scroll")
    _ = try await evaluate("""
        document.getElementById('replay-toggle').click();
        const replay = document.getElementById('timeline');
        replay.value = '20'; replay.dispatchEvent(new Event('change'));
        """)
    try await require("""
        document.getElementById('position').textContent === 'Recorded event 20 of 87' &&
        document.getElementById('context-incoming-text').dataset.event === '20' &&
        !document.querySelector('[data-office-observation="83"], [data-office-observation="84"]') &&
        !document.getElementById('context-incoming-label').textContent.includes('Reviewer B')
        """, "Rewind kept a future transfer visible")
    print("Remove sessions")
    fflush(stdout)
    try await require("""
        document.getElementById('connection-heading').textContent === 'No recorded sessions' &&
        document.getElementById('notice').textContent.includes('within 10 minutes') &&
        document.getElementById('notice').textContent.includes('Earlier sessions are not imported') &&
        document.getElementById('notice').textContent.includes('updates automatically') &&
        document.getElementById('session-workspace').hidden
        """, "The empty recorder needs setup guidance distinct from a disconnect")
    for width in [1280, 320] {
        resizeViewer(width: width, height: 720)
        try await require("""
            (() => {
                const illustration = document.getElementById('empty-office-art');
                const notice = document.getElementById('notice').getBoundingClientRect();
                const box = illustration?.getBoundingClientRect();
                return innerWidth === \(width) && illustration?.naturalWidth === 1672 &&
                    illustration.currentSrc === location.origin + '/office.png' &&
                    illustration.alt === '' && box.width >= 250 && box.height >= 120 &&
                    box.bottom <= innerHeight && document.documentElement.scrollWidth === innerWidth &&
                    (innerWidth > 650 ? notice.right <= box.left : notice.bottom <= box.top) &&
                    document.getElementById('session-workspace').hidden &&
                    !document.querySelector('[data-office-agent]');
            })()
            """, "The empty recorder needs an unoccupied office illustration and readable enrollment prompt at \(width)px")
        try await captureViewport("metadata-enrollment-empty-\(width)")
    }
    print("Restore sessions")
    fflush(stdout)
    try await require("""
        document.getElementById('connection').hidden &&
        document.getElementById('empty-office-art').hidden &&
        document.getElementById('session-picker').value === 'session-A' &&
        !document.getElementById('session-workspace').hidden &&
        document.querySelector('[data-office-agent=lead-hidden-identifier]') !== null
        """, "A new recording did not appear automatically after the empty state")
}

@MainActor
func requireNaturalVisibility(protocol expectedProtocol: String = "http:") async throws {
    do {
        try await require("location.protocol === '\(expectedProtocol)' && document.visibilityState === 'visible' && !document.hidden",
                          "WebKit did not consider the attached page visible")
    } catch {
        let visibility = try? await evaluate("document.visibilityState")
        fputs("Background window visibility: page=\(visibility ?? "unavailable"), ordered=\(window.isVisible), occlusionVisible=\(window.occlusionState.contains(.visible)), activeSpace=\(window.isOnActiveSpace), onScreen=\(window.screen?.frame.intersects(window.frame) == true), appKitEvents=\(appKitEvents), panelEvents=\(panelEvents)\n", stderr)
        throw error
    }
}

@MainActor
func testBackgroundRendering() async throws {
    try await require("document.getElementById('position')?.textContent === 'Recorded event 83 of 83'",
                      "The background viewer did not load its test recording")
    _ = try await evaluate("""
        const toggle = document.getElementById('replay-toggle');
        toggle.addEventListener('click', event => { window.viewerTestTrustedBackgroundKey = event.isTrusted; }, { once: true });
        toggle.focus({ preventScroll: true });
        """)
    try pressKeyInViewer("\r", code: 36)
    try await require("""
        window.viewerTestTrustedBackgroundKey === true &&
        document.getElementById('replay-toggle').getAttribute('aria-expanded') === 'true'
        """, "The background viewer did not handle trusted local keyboard input")
    _ = try await evaluate("""
        const slider = document.getElementById('timeline');
        slider.value = '37';
        slider.dispatchEvent(new Event('change'));
        """)
    try await require("document.getElementById('position')?.textContent === 'Recorded event 37 of 83'",
                      "The background viewer did not replay the chosen event")
    _ = try await evaluate("document.getElementById('return-live').focus({ preventScroll: true })")
    try pressKeyInViewer("\r", code: 36)
    try await requireWorkspaceFollowingLatest("the background replay control")
    print("Poll background")
    fflush(stdout)
    try await require("document.getElementById('position')?.textContent === 'Recorded event 84 of 84'",
                      "The background viewer did not poll for a new recorded event")
    for (width, height) in [(320, 720), (1280, 800)] {
        resizeViewer(width: width, height: height)
        try await require("innerWidth === \(width) && innerHeight === \(height)",
                          "The background viewer did not resize")
        try await requireNaturalVisibility()
        let bitmap = try await snapshotViewer()
        let size = bitmap.size
        guard size.width == CGFloat(width), size.height == CGFloat(height),
              bitmap.pixelsWide >= width, bitmap.pixelsHigh >= height else {
            throw NSError(domain: "Unexpected WebKit snapshot size: \(size)", code: 1)
        }
        var colors: Set<NSColor> = []
        for y in 0..<8 {
            for x in 0..<8 {
                if let color = bitmap.colorAt(x: (x * 2 + 1) * bitmap.pixelsWide / 16,
                                              y: (y * 2 + 1) * bitmap.pixelsHigh / 16),
                   color.alphaComponent > 0.9 {
                    colors.insert(color)
                }
            }
        }
        guard colors.count > 1 else {
            throw NSError(domain: "The \(width)×\(height) WebKit snapshot was blank", code: 1)
        }
        print("Background snapshot \(width)×\(height) rendered")
    }
}

@MainActor
func testNativeOfficeSessionPages() async throws {
    try await require("""
        app('position')?.textContent === 'Recorded event 86 of 86' &&
        app('session-picker').value === 'a'.repeat(64) && app('session-picker').options.length === 3 &&
        app('coordinator-plan').querySelector('.plan-empty-text')?.textContent === 'No plan reported' &&
        app('older-sessions') && !app('older-sessions').disabled && app('newer-sessions').disabled &&
        JSON.stringify(calls.find(({name}) => name === 'office_sessions').arguments) === '{}'
        """, "The recent recording page did not load or offer older sessions")
    _ = try await evaluate("""
        window.initialRecentLabel = app('session-picker').selectedOptions[0].textContent;
        app('replay-toggle').click(); app('timeline').value = '10'; app('timeline').dispatchEvent(new Event('change'));
        reverseRecent = true;
        """)
    try await require("""
        app('position').textContent === 'Recorded event 10 of 86' && app('session-picker').options[1].value === 'b'.repeat(64) &&
        app('session-picker').selectedOptions[0].textContent === initialRecentLabel &&
        calls.some(({name, arguments: args}) => name === 'office_sessions' && args.selected === 'a'.repeat(64) && !args.cursor)
        """, "A tied-page reorder lost the recording identity, alias, or replay position")
    _ = try await evaluate("pageFailure = true; app('older-sessions').click();")
    try await require("""
        !app('retry-sessions').hidden && app('session-picker').value === 'a'.repeat(64) && app('session-picker').options.length === 3 &&
        app('position').textContent === 'Recorded event 10 of 86' && !app('session-workspace').hidden
        """, "A failed page request cleared a valid picker or its replay view")
    _ = try await evaluate("pageFailure = false; app('retry-sessions').click();")
    try await require("""
        app('retry-sessions').hidden && app('session-picker').value === 'a'.repeat(64) &&
        Array.from(app('session-picker').options).map(option => option.value).join() === ['', 'a'.repeat(64), 'c'.repeat(64), 'd'.repeat(64)].join() &&
        !app('newer-sessions').disabled && app('older-sessions').disabled && app('position').textContent === 'Recorded event 10 of 86'
        """, "The older page did not pin only one copy of the selected recording and preserve replay")
    try await captureViewport("native-office-session-pages")
    _ = try await evaluate("app('session-picker').value = 'd'.repeat(64); app('session-picker').dispatchEvent(new Event('change'));")
    try await require("""
        app('position').textContent === 'Recorded event 86 of 86' && calls.some(({name, arguments: args}) => name === 'office_view' && args.session === 'd'.repeat(64)) &&
        app('session-picker').options.length === 3 && app('session-picker').value === 'd'.repeat(64)
        """, "The oldest recording could not be selected or was duplicated in the picker")
    _ = try await evaluate("""
        app('replay-toggle').click(); app('timeline').value = '10'; app('timeline').dispatchEvent(new Event('change'));
        """)
    try await require("""
        app('position').textContent === 'Recorded event 10 of 86' &&
        calls.some(({name, arguments: args}) => name === 'office_view' && args.session === 'd'.repeat(64) && args.through === '10')
        """, "The oldest recording did not load the selected replay position")
    _ = try await evaluate("app('team-toggle').focus()")
    try pressKeyInViewer("\r", code: 36)
    _ = try await evaluate("app('overview').focus()")
    try pressKeyInViewer("\r", code: 36)
    try await require("""
        app('overview').getAttribute('aria-pressed') === 'true' &&
        office.contentDocument.activeElement === app('context-title') &&
        app('context-title').textContent === app('session-picker').selectedOptions[0].textContent &&
        app('context-title').textContent.includes(' (B)')
        """, "Overview did not show and focus the oldest recording's label on the older page")
    _ = try await evaluate("""
        window.pagedOverviewHeading = app('context-title');
        window.pagedReplayViewCount = calls.filter(({name, arguments: args}) =>
            name === 'office_view' && args.session === 'd'.repeat(64) && args.through === '10').length;
        """)
    _ = try await evaluate("app('newer-sessions').click();")
    try await require("""
        !app('older-sessions').disabled && app('newer-sessions').disabled &&
        app('session-picker').value === 'd'.repeat(64) && app('session-picker').options.length === 4 &&
        calls.some(({name, arguments: args}) => name === 'office_sessions' && args.selected === 'd'.repeat(64) && !args.cursor)
        """, "Returning to recent recordings lost the selected oldest session")
    let labels = try await evaluate("""
        JSON.stringify({heading: app('context-title').textContent, picker: app('session-picker').selectedOptions[0].textContent})
        """) as? String
    try await require("""
        app('session-picker').selectedOptions[0].textContent.includes(' (C)') &&
        app('context-title').textContent === app('session-picker').selectedOptions[0].textContent &&
        office.contentDocument.activeElement === pagedOverviewHeading &&
        app('position').textContent === 'Recorded event 10 of 86' && app('timeline').value === '10' &&
        calls.filter(({name, arguments: args}) =>
            name === 'office_view' && args.session === 'd'.repeat(64) && args.through === '10').length === pagedReplayViewCount
        """, "Paging left a stale Overview title or disturbed the focused replay: \(labels ?? "unavailable")")
    _ = try await evaluate("expiredSession = 'd'.repeat(64);")
    try await require("""
        app('session-picker').value === '' && app('session-picker').options.length === 3 && app('session-workspace').hidden &&
        app('connection-heading').textContent === 'Session unavailable'
        """, "An expired selection remained pinned or cleared the current page")
    _ = try await evaluate("holdPage = true; app('older-sessions').click();")
    try await require("Boolean(heldPageReply)", "The mock host did not receive the delayed page request")
    _ = try await evaluate("status.enabled = false;")
    try await require("""
        app('connection-heading').textContent === 'Visualization is off' && app('session-picker').options.length === 1 &&
        app('session-pages').hidden && app('session-workspace').hidden
        """, "Revocation left a page or pinned session visible")
    _ = try await evaluate("send(heldPageReply); holdPage = false;")
    try await Task.sleep(nanoseconds: 250_000_000)
    try await require("app('session-picker').options.length === 1 && app('session-pages').hidden",
                      "A delayed page restored the revoked picker")
    _ = try await evaluate("status.enabled = true; reverseRecent = false;")
    try await require("""
        app('session-picker').value === 'a'.repeat(64) && !app('older-sessions').disabled && app('newer-sessions').disabled &&
        JSON.stringify(calls.filter(({name}) => name === 'office_sessions').at(-1).arguments) === '{}'
        """, "Re-enabling visualization did not reset the session cursor")
}

@MainActor
func testNativeOfficeBoundedViews() async throws {
    let capture = ProcessInfo.processInfo.environment["AGENT_CREW_WEBKIT_SCREENSHOTS"] != nil
    if capture { resizeViewer(width: 1280, height: 800) }
    try await require("""
        app('position')?.textContent === 'Recorded event 12,000 of 12,000' &&
        app('game-agents').textContent === '2' && app('game-finished').textContent === '1' &&
        app('game-tokens').textContent === '9,007,199,254,740,993'
        """, "The large native recording did not show its original cursor and full snapshot totals")
    try await require("""
        app('activity-window') && !app('activity-window').hidden && app('activity-window').textContent.includes('Use Replay') &&
        app('game-handoff-label').textContent === 'Handoffs shown' && app('activity-count').textContent === '75 in view' &&
        app('assignment-text').textContent.includes('metadata mode') && !app('assignment-text').textContent.includes('detailed capture')
        """, "The clipped view still labels partial activity as complete or suggests enabling detailed capture")
    try await captureViewport("native-office-bounded")
    _ = try await evaluate("""
        app('replay-toggle').click();
        app('timeline').value = '1';
        app('timeline').dispatchEvent(new Event('change'));
        """)
    try await require("""
        app('position').textContent === 'Recorded event 12 of 12,000' && app('board-position').textContent.includes('file') &&
        app('activity-window').hidden && calls.some(({name, arguments: args}) => name === 'office_view' && args.through === '12')
        """, "The full earlier replay did not recover activity with its original sequence")
    _ = try await evaluate("app('timeline').value = '2'; app('timeline').dispatchEvent(new Event('change'));")
    try await require("""
        app('connection-heading').textContent === 'Recording view too large' && app('session-workspace').hidden &&
        app('session-picker').value === 'session-A' && app('session-picker').options.length === 3 &&
        !app('session-picker').disabled && !app('timeline').disabled && !app('playback').hidden &&
        !app('retry-view').hidden && app('office-seats').children.length === 0
        """, "An unshrinkable recording view cleared the picker, retained stale desks or failed to offer replay and retry")
    try await captureViewport("native-office-view-too-large")
    try await Task.sleep(nanoseconds: 2_600_000_000)
    try await require("""
        calls.filter(({name, arguments: args}) => name === 'office_view' && args.through === '24').length === 1 &&
        app('session-picker').options.length === 3
        """, "A poll retried a failed cursor or cleared its session list")
    _ = try await evaluate("failureCode = 'view_unavailable'; app('retry-view').click();")
    try await require("""
        calls.filter(({name, arguments: args}) => name === 'office_view' && args.through === '24').length === 2 &&
        app('connection-heading').textContent === 'Recorded activity unavailable' && app('session-picker').options.length === 3
        """, "An explicit retry did not request the same cursor or preserve the picker on a view read error")
    _ = try await evaluate("app('session-picker').value = 'session-B'; app('session-picker').dispatchEvent(new Event('change'));")
    try await require("""
        app('session-picker').value === 'session-B' && !app('session-workspace').hidden && app('retry-view').hidden &&
        app('position').textContent === 'Recorded event 10 of 10' && app('activity-window').hidden
        """, "A stored view failure prevented selecting a healthy session")
    _ = try await evaluate("status.enabled = false;")
    try await require("""
        app('connection-heading').textContent === 'Visualization is off' && app('session-workspace').hidden &&
        app('session-picker').options.length === 1 && app('office-seats').children.length === 0 && app('retry-view').hidden
        """, "Revocation retained the picker, view or retry control")
}

@MainActor
func testNativeOfficeBridge() async throws {
    let capture = ProcessInfo.processInfo.environment["AGENT_CREW_WEBKIT_SCREENSHOTS"] != nil
    if capture { resizeViewer(width: 1280, height: 800) }
    try await require("""
        typeof initialized !== 'undefined' && initialized && app('connection-heading')?.textContent === 'Visualization is off' &&
        !app('visualization-toggle').hidden && app('visualization-toggle').textContent === 'Enable visualization' &&
        calls.every(({name}) => name === 'office_status') && app('session-picker').options.length === 1
        """, "Native office did not complete the MCP Apps handshake and load read-only status")
    let disabledGuidance = try await evaluate("app('notice').textContent") as? String
    try await require("""
        !app('empty-office-art').hidden && app('empty-office-art').naturalWidth === 1672 &&
        app('visualization-toggle').closest('.connection-copy') &&
        app('notice').textContent.includes('Coordinator step titles, which can contain private details') &&
        office.contentDocument.querySelectorAll('.agent-desk').length === 0
        """, "The off state separated Enable from its recording disclosure or omitted the original unoccupied room")
    try await captureViewport("native-office-disabled")
    _ = try await evaluate("app('visualization-toggle').click(); app('visualization-toggle').focus()")
    try await require("calls.every(({name}) => name === 'office_status')", "A synthetic activation changed settings")
    try pressKeyInViewer("\r", code: 36)
    try await require("""
        calls.filter(({name}) => name === 'settings_update').length === 1 &&
        calls.find(({name}) => name === 'settings_update').arguments.set.visualization === true &&
        !app('session-workspace').hidden && app('position').textContent === 'Recorded event 86 of 86' &&
        app('office-art').naturalWidth === 1672 && getComputedStyle(app('office-scene')).position === 'relative' &&
        app('office-seats').children.length > 0 && app('game-history').open === false
        """, "Native enable did not load the original styled office with live metadata and history closed")
    try await require("app('visualization-toggle').closest('.office .panel-heading') !== null",
                      "The active Disable control is still outside the workspace header")
    if capture {
        try await requireVisibleModelLabels(in: "office.contentDocument", at: 1280)
    }
    try await require("""
        app('coordinator-plan').querySelector('.plan-progress-text')?.textContent === '1 of 5 completed' &&
        app('coordinator-plan').querySelector('.plan-current .plan-glance-title')?.textContent === 'Inspect <draft> 猫' &&
        app('coordinator-plan').querySelector('.plan-next .plan-glance-title')?.textContent === 'Check small viewport' &&
        app('coordinator-plan').querySelector('details')?.open === false
        """, "An authorized Coordinator plan did not show the real progress, current and next steps")
    try await captureViewport("native-office-metadata")
    resizeViewer(width: 320, height: 720)
    try await require("""
        (() => {
          const rect = app('visualization-toggle').getBoundingClientRect();
          const heading = app('office-heading').getBoundingClientRect();
          return office.contentWindow.innerWidth === 320 && rect.height >= 44 && rect.width >= 44 &&
            rect.left >= heading.right && rect.right <= 320 && office.contentDocument.documentElement.scrollWidth <= 320;
        })()
        """, "The 320 px office lacks an unobstructed and usable Disable control")
    try await requireVisibleModelLabels(in: "office.contentDocument", at: 320)
    try await captureViewport("native-office-small")
    _ = try await evaluate("app('coordinator-plan').querySelector('.plan-summary').focus()")
    try pressKeyInViewer("\r", code: 36)
    try await require("""
        (() => {
            const plan = app('coordinator-plan');
            const titles = [...plan.querySelectorAll('.plan-step-title')];
            const statuses = [...plan.querySelectorAll('.plan-status-label')].map(node => node.textContent);
            return plan.querySelector('details').open && titles.length === 5 &&
                titles[1].textContent === 'Inspect <draft> 猫' && !plan.querySelector('draft') &&
                titles.every(title => title.getClientRects().length === 1 && title.scrollWidth <= title.clientWidth + 1) &&
                statuses.join(',') === 'Completed,In progress,Pending,Blocked,Skipped';
        })()
        """, "Keyboard expansion did not show safe and ordered plan titles and statuses at phone width")
    try pressKeyInViewer("\r", code: 36)
    _ = try await evaluate("office.contentDocument.querySelector('[data-office-agent=reviewer-b]').click()")
    try await require("""
        app('context-title').textContent === 'Reviewer B' &&
        app('context-settings').textContent === 'GPT-6.3 Astra · Preset Extra high' &&
        app('context-settings').getClientRects().length === 1
        """, "The selected desk did not expose the full model and preset effort")
    _ = try await evaluate("app('session-desk').click()")
    _ = try await evaluate("""
        app('replay-toggle').click();
        app('timeline').value = 24;
        app('timeline').dispatchEvent(new Event('change'));
        """)
    try await require("""
        app('position').textContent === 'Recorded event 24 of 86' && app('game-agents').textContent === '6' &&
        !office.contentDocument.querySelector('[data-office-agent^="hidden-"]')
        """, "The native office rendered a desk without both a known role and a recorded status")
    _ = try await evaluate("""
        app('timeline').value = 10;
        app('timeline').dispatchEvent(new Event('change'));
        """)
    try await require("""
        app('position').textContent === 'Recorded event 10 of 86' && app('mode').textContent === 'Replay' &&
        calls.some(({name, arguments: args}) => name === 'office_view' && args.session === 'session-A' && args.through === '10') &&
        app('coordinator-plan').querySelector('.plan-empty-text')?.textContent === 'No plan reported' &&
        app('coordinator-plan').querySelector('.plan-step-title') === null &&
        app('game-handoffs').textContent === '1' && app('office-seats').children.length > 0 &&
        [...office.contentDocument.querySelectorAll('.seat-settings')].every(node => node.hidden)
        """, "Native replay did not pass the exact cursor and render the original recorded counts")
    _ = try await evaluate("holdThrough = '9'; app('previous').click()")
    try await require("Boolean(heldReply)", "Native replay did not send the held view request")
    _ = try await evaluate("spoofHeldReply()")
    try await Task.sleep(nanoseconds: 200_000_000)
    try await require("app('office-seats').children.length === 0", "Native office accepted a matching reply from a sibling iframe")
    _ = try await evaluate("status.enabled = false")
    try await require("""
        app('connection-heading').textContent === 'Visualization is off' && app('session-workspace').hidden &&
        app('session-picker').options.length === 1 && app('office-seats').children.length === 0 && app('game-history').open === false
        """, "Revoking visualization left recorded data visible while a replay request was pending")
    _ = try await evaluate("send(heldReply); notify()")
    try await Task.sleep(nanoseconds: 250_000_000)
    try await require("app('session-workspace').hidden && app('office-seats').children.length === 0",
                      "A delayed or unsolicited result restored revoked office data")
    _ = try await evaluate("status.enabled = true; empty = true; notify()")
    try await require("""
        app('connection-heading').textContent === 'No recorded sessions' && !app('empty-office-art').hidden &&
        app('empty-office-art').naturalWidth === 1672 && app('session-picker').options.length === 1
        """, "The native empty state did not load the shared office art without restoring removed data")
    let emptyGuidance = try await evaluate("app('notice').textContent") as? String
    guard disabledGuidance == "Enable visualization to record new Agent Crew workflows. Recording includes session metadata and Coordinator step titles, which can contain private details. Turning it off deletes recordings from this installation.",
          emptyGuidance == "Start a new Codex chat and run an Agent Crew skill within 10 minutes. Activity appears here automatically. If Codex requests hook approval, review the Agent Crew hooks in /hooks." else {
        throw NSError(domain: "Native recording guidance needs automatic activity and deletion copy. Off: \(disabledGuidance ?? "missing"). Empty: \(emptyGuidance ?? "missing")", code: 1)
    }
    _ = try await evaluate("app('visualization-toggle').focus()")
    try pressKeyInViewer("\r", code: 36)
    try await require("""
        !app('visualization-confirm').hidden && app('visualization-confirm').textContent.includes('This cannot be undone.') &&
        calls.filter(({name}) => name === 'settings_update').length === 1
        """, "Disable did not disclose deletion before making a settings change")
    _ = try await evaluate("failCleanup = true; app('visualization-disable').focus()")
    try pressKeyInViewer("\r", code: 36)
    try await require("""
        app('connection-heading').textContent === 'Visualization is off' &&
        calls.filter(({name}) => name === 'settings_update').map(({arguments: args}) => args.set.visualization).join() === 'true,false'
        """, "Explicit disable did not use the native settings update tool")
    try await require("""
        !app('visualization-toggle').hidden && app('visualization-toggle').textContent === 'Retry cleanup' &&
        app('notice').textContent.includes('pending') && app('session-workspace').hidden && !status.enabled && !status.cleanupConfirmed
        """, "A failed deletion offered to enable visualization instead of retrying cleanup")
    _ = try await evaluate("holdNextCleanup = true; app('visualization-toggle').focus()")
    try pressKeyInViewer("\r", code: 36)
    try await require("typeof heldCleanup === 'function'", "The pending cleanup action did not reach the mock host")
    _ = try await evaluate("status.enabled = true; status.cleanupConfirmed = true; empty = false; freshRecording = true; heldCleanup(); heldCleanup = null;")
    try await require("""
        status.enabled && freshRecording && !app('session-workspace').hidden && app('position').textContent === 'Recorded event 86 of 86' &&
        !app('notice').textContent.includes('cleanup') && app('visualization-notice').hidden && app('visualization-confirm').hidden &&
        calls.filter(({name}) => name === 'settings_update').map(({arguments: args}) => args.set.visualization).join() === 'true,false' &&
        calls.some(({name, arguments: args}) => name === 'office_retry_cleanup' && Object.keys(args).length === 0)
        """, "A stale cleanup retry disabled visualization or erased the recording enabled in another window")
    _ = try await evaluate("app('visualization-toggle').focus()")
    try pressKeyInViewer("\r", code: 36)
    try await require("!app('visualization-confirm').hidden", "The explicit Disable confirmation did not open")
    _ = try await evaluate("status.enabled = false; status.cleanupConfirmed = false; supportsCleanupRetry = false")
    try await require("app('visualization-confirm').hidden && app('visualization-toggle').textContent === 'Retry cleanup'",
                      "A stale disable confirmation survived an update to pending cleanup")
    _ = try await evaluate("app('visualization-toggle').focus()")
    try pressKeyInViewer("\r", code: 36)
    try await require("""
        calls.filter(({name}) => name === 'office_retry_cleanup').length === 2 && !status.enabled && !status.cleanupConfirmed &&
        app('visualization-toggle').textContent === 'Retry cleanup' && !app('visualization-notice').hidden &&
        calls.filter(({name}) => name === 'settings_update').length === 2
        """, "A host without the retry tool fell back to disabling or dismissed pending cleanup")
    _ = try await evaluate("supportsCleanupRetry = true; app('visualization-toggle').focus()")
    try pressKeyInViewer("\r", code: 36)
    try await require("""
        calls.filter(({name}) => name === 'office_retry_cleanup').length === 3 && !status.enabled && !status.cleanupConfirmed &&
        app('visualization-toggle').textContent === 'Retry cleanup' && app('notice').textContent.includes('pending') &&
        app('visualization-notice').hidden && calls.filter(({name}) => name === 'settings_update').length === 2
        """, "An unsuccessful cleanup retry changed activation or lost the pending warning")
    _ = try await evaluate("failCleanup = false; app('visualization-toggle').focus()")
    try pressKeyInViewer("\r", code: 36)
    try await require("""
        calls.filter(({name}) => name === 'office_retry_cleanup').length === 4 &&
        calls.filter(({name}) => name === 'settings_update').map(({arguments: args}) => args.set.visualization).join() === 'true,false' &&
        !status.enabled && status.cleanupConfirmed && app('visualization-toggle').textContent === 'Enable visualization' &&
        app('visualization-notice').hidden && app('session-workspace').hidden
        """, "Cleanup retry changed recording activation or failed to clear the deletion warning")
    _ = try await evaluate("rejecting = true; notify()")
    try await require("""
        app('connection-heading').textContent === 'Office disconnected' && app('session-workspace').hidden &&
        app('visualization-toggle').hidden
        """, "Loss of the native host did not clear data and unavailable controls")
    _ = try await evaluate("rejecting = false; status.enabled = true; empty = false; notify()")
    try await require("!app('session-workspace').hidden", "Native office did not recover with a fresh live session")
    _ = try await evaluate("send({id: 'mock-teardown', method: 'ui/resource-teardown'});")
    try await require("""
        teardownReply && app('session-workspace').hidden && app('session-picker').options.length === 1 &&
        app('office-seats').children.length === 0
        """, "Native teardown did not acknowledge removal and clear recorded metadata")
}

@MainActor
func requireOfficeTextFits(_ name: String) async throws {
    for width in [1280, 320] {
        resizeViewer(width: width, height: width == 320 ? 720 : 800)
        try await require("""
            (() => {
                const page = office.contentDocument;
                const nodes = [...page.querySelectorAll(
                    '#visualization-feedback :is(p, output, button), #connection :is(h2, p, button), .office :is(h1, h2, dt, dd), #mode')]
                    .filter(node => node.getClientRects().length && node.textContent);
                return office.contentWindow.innerWidth === \(width) && page.documentElement.scrollWidth <= \(width) && nodes.length > 2 &&
                    nodes.every(node => {
                        const box = node.getBoundingClientRect();
                        return box.left >= 0 && box.right <= \(width) && node.scrollWidth <= node.clientWidth + 1 &&
                            (node.tagName !== 'BUTTON' || box.height >= (\(width) === 320 ? 44 : 24));
                    });
            })()
            """, "The \(name) state clips text or a control at \(width) px")
        try await captureViewport("office-\(name)-\(width)")
    }
}

@MainActor
func testNativeRecordingStates() async throws {
    func focused(_ id: String) -> String { "office.contentDocument.activeElement?.id === '\(id)'" }
    func press(_ id: String) async throws {
        _ = try await evaluate("app('\(id)').focus()")
        try await require(focused(id), "\(id) does not take focus")
        try pressKeyInViewer("\r", code: 36)
    }
    resizeViewer(width: 1280, height: 800)
    try await require("initialized && app('connection-heading').textContent === 'Visualization is off' && !app('visualization-toggle').hidden",
                      "The off state did not load")
    _ = try await evaluate("""
        window.poke = () => office.contentDocument.dispatchEvent(new Event('visibilitychange'));
        window.hideTab = hidden => {
            Object.defineProperty(office.contentDocument, 'hidden', { configurable: true, get: () => hidden });
            poke();
        };
        window.place = () => [app('session-picker').value, app('position').textContent, app('mode').textContent,
            app('replay-toggle').getAttribute('aria-expanded'), app('game-history').open, app('context-title').textContent].join('|');
        window.hides = 0;
        new office.contentWindow.MutationObserver(() => { if (app('session-workspace').hidden) hides++; })
            .observe(app('session-workspace'), { attributes: true, attributeFilter: ['hidden'] });
        window.changes = () => calls.filter(({name}) => name === 'settings_update').map(({arguments: args}) => args.set.visualization).join();
        true;
        """)
    try await requireOfficeTextFits("off")

    try await press("visualization-toggle")
    try await require("!app('session-workspace').hidden && app('position').textContent === 'Recorded event 86 of 86' && " + focused("visualization-toggle"),
                      "Focus was lost after recording was enabled")
    try await requireOfficeTextFits("on")

    // Leave the live view, so that any reset shows.
    _ = try await evaluate("""
        app('replay-toggle').click();
        app('game-history').open = true;
        app('timeline').value = 24;
        app('timeline').dispatchEvent(new Event('change'));
        """)
    try await require("app('position').textContent === 'Recorded event 24 of 86' && app('office-seats').children.length > 0", "Replay did not open")
    _ = try await evaluate("office.contentDocument.querySelector('[data-office-agent]').click(); window.before = place(); window.hides = 0;")

    _ = try await evaluate("hideTab(true)")
    try await Task.sleep(nanoseconds: 300_000_000)
    try await require("place() === before && hides === 0", "Leaving the tab reset the office")
    _ = try await evaluate("hideTab(false)")
    try await Task.sleep(nanoseconds: 500_000_000)
    try await require("place() === before && hides === 0", "Returning to the tab reset the office")

    _ = try await evaluate("statusDelay = 6000; poke()")
    try await Task.sleep(nanoseconds: 6_300_000_000)
    try await require("slowReplies > 0 && place() === before && hides === 0", "A slow status reply reset the office")
    _ = try await evaluate("statusDelay = 0")

    _ = try await evaluate("rejecting = true; poke()")
    try await require("app('connection-heading').textContent === 'Office disconnected' && app('session-workspace').hidden && app('session-bar').hidden",
                      "A lost plugin left recorded data visible")
    _ = try await evaluate("rejecting = false; poke()")
    try await require("!app('session-workspace').hidden && place() === before", "A lost connection reset the office")

    _ = try await evaluate("app('return-live').click(); fixture.views['86'].session.ended = true; poke()")
    try await require("app('mode').textContent === 'Session ended'", "The live office does not say that the session ended")
    _ = try await evaluate("""
        fixture.views['86'].session.ended = false;
        app('timeline').value = 24;
        app('timeline').dispatchEvent(new Event('change'));
        """)
    try await require("place() === before", "The replay position did not return")

    for (reason, sentence, resumes) in [
        ("not_confirmed", "Recording is paused until you confirm it", true),
        ("other_profile", "Recording was turned on from another profile.", true),
        ("plugin_removed", "The plugin is no longer installed", false),
        ("install_unverified", "This plugin installation could not be checked", false),
        ("install_changed", "The plugin was installed again.", true),
    ] {
        _ = try await evaluate("setRecording('paused', '\(reason)'); poke()")
        try await require("""
            app('connection-heading').textContent === 'Visualization is paused' && app('session-workspace').hidden && app('session-bar').hidden &&
            app('mode').textContent === 'Office' && app('notice').textContent.startsWith('\(sentence)') &&
            app('visualization-toggle').hidden === \(!resumes) && app('visualization-toggle').textContent === 'Resume visualization' &&
            !app('visualization-delete').hidden && app('visualization-delete').textContent === 'Delete recordings'
            """, "The paused state \(reason) has the wrong sentence or controls")
    }
    try await requireOfficeTextFits("paused")
    _ = try await evaluate("refusal = 'launch_agents_unsafe'")
    try await press("visualization-toggle")
    try await require("""
        !app('visualization-notice').hidden && app('visualization-notice').textContent.startsWith('Other users can change your LaunchAgents folder.') &&
        app('connection-heading').textContent === 'Visualization is paused' && !app('visualization-toggle').hidden &&
        !app('visualization-delete').hidden && \(focused("visualization-toggle"))
        """, "A refused Resume lost its reason, the controls or the focus")
    try await requireOfficeTextFits("refused")
    _ = try await evaluate("refusal = ''")
    try await press("visualization-toggle")
    try await require("!app('session-workspace').hidden && place() === before && app('visualization-notice').hidden && " + focused("visualization-toggle"),
                      "Resume lost the session, the position or the focus")

    _ = try await evaluate("setRecording('rebooting'); poke()")
    try await require("""
        app('connection-heading').textContent === 'Visualization status is unknown' && app('visualization-toggle').hidden &&
        !app('visualization-delete').hidden && app('session-workspace').hidden
        """, "An unrecognised state is not shown as unknown")
    _ = try await evaluate("setRecording('unknown', 'record_damaged'); poke(); window.settled = changes()")
    try await require("app('notice').textContent.startsWith('The recording switch is damaged.')", "The unknown state has no reason")
    try await requireOfficeTextFits("unknown")
    try await press("visualization-delete")
    try await require("""
        !app('visualization-confirm').hidden && \(focused("visualization-cancel")) && app('visualization-delete').hidden &&
        app('visualization-disable').textContent === 'Delete recordings' &&
        app('visualization-confirm').textContent.includes('Delete all saved Codex recordings on this Mac account? This cannot be undone.')
        """, "Delete did not ask first with Cancel focused")
    try await requireOfficeTextFits("confirm-delete")
    _ = try await evaluate("window.reads = calls.length; poke()")
    try await require("calls.length > reads", "The office stopped checking")
    try await Task.sleep(nanoseconds: 300_000_000)
    try await require("!app('visualization-confirm').hidden && " + focused("visualization-cancel"), "A status check closed the question")
    try pressKeyInViewer("\r", code: 36)
    try await require("app('visualization-confirm').hidden && changes() === settled && " + focused("visualization-delete"),
                      "Cancel changed the setting or lost the focus")
    try await press("visualization-delete")
    try await require("!app('visualization-confirm').hidden", "The question did not open again")
    try await press("visualization-disable")
    try await require("""
        app('connection-heading').textContent === 'Visualization is off' && changes() === settled + ',false' &&
        app('session-picker').options.length === 1 && app('visualization-delete').hidden && \(focused("visualization-toggle"))
        """, "Delete kept recorded data or lost the focus")

    try await press("visualization-toggle")
    try await require("!app('session-workspace').hidden && app('position').textContent === 'Recorded event 86 of 86'", "Recording did not start again")
    _ = try await evaluate("status.reason = 'clock'; status.cleanupCheck = 'failed'; poke()")
    try await require("""
        !app('visualization-warning').hidden && app('visualization-warning').textContent.includes("this Mac's clock moved back") &&
        app('visualization-warning').textContent.includes('The hourly cleanup job is not running') && !app('session-workspace').hidden
        """, "The office hides a stopped cleanup job or a clock that moved back")
    try await requireOfficeTextFits("warnings")
    _ = try await evaluate("status.cleanupCheck = 'unknown'; failCleanup = true")
    try await press("visualization-toggle")
    try await require("app('visualization-disable').textContent === 'Turn off and delete recordings' && " + focused("visualization-cancel"),
                      "Disable did not ask first with Cancel focused")
    try await requireOfficeTextFits("confirm-disable")
    try await press("visualization-disable")
    try await require("""
        app('visualization-toggle').textContent === 'Retry cleanup' && app('visualization-delete').hidden &&
        app('visualization-warning').hidden && app('notice').textContent.includes('pending') && \(focused("visualization-toggle"))
        """, "An unfinished deletion does not offer a retry")
    try await requireOfficeTextFits("stopping")
}

@MainActor
func requireWorkspaceFollowingLatest(_ phase: String) async throws {
    try await require("""
        document.getElementById('position')?.textContent === 'Recorded event 83 of 83' &&
        document.getElementById('return-live')?.disabled === true
        """, "Workspace unexpectedly stopped following event 83 during \(phase)")
}

let preflightOnly = CommandLine.arguments.dropFirst().contains("--preflight")
MainActor.assumeIsolated {
    verifyBackgroundWindow("before any window ordering")
    if preflightOnly {
        print("Background WebKit preflight passed without ordering")
        exit(0)
    }
    backgroundStage = "ordering the transparent test panel"
    window.order(.above, relativeTo: 0)
    verifyBackgroundWindow("after window ordering")
    backgroundStage = "starting the WebKit page"
}
let address = ProcessInfo.processInfo.environment["AGENT_CREW_TEST_URL"] ?? ""
if let hostFile = ProcessInfo.processInfo.environment["AGENT_CREW_TEST_HOST_FILE"] {
    let location = URL(fileURLWithPath: hostFile)
    browser.loadFileURL(location, allowingReadAccessTo: location.deletingLastPathComponent())
} else {
    browser.load(URLRequest(url: URL(string: address)!))
}
Task { @MainActor in
    do {
        let scenario = ProcessInfo.processInfo.environment["AGENT_CREW_TEST_SCENARIO"]
        try await requireNaturalVisibility(protocol: scenario?.hasPrefix("native") == true ? "file:" : "http:")
        backgroundStage = "running the \(scenario ?? "workspace") scenario"
        if scenario == "background" {
            try await testBackgroundRendering()
            finishBackgroundScenario()
        }
        if scenario == "native" {
            try await testNativeOfficeBridge()
            print("Native MCP Apps office handshake, settings, live metadata, replay, revocation, disconnect, and teardown passed")
            finishBackgroundScenario()
        }
        if scenario == "native-states" {
            try await testNativeRecordingStates()
            print("Native recording states, reasons, confirmations, focus, slow replies and tab switches passed")
            finishBackgroundScenario()
        }
        if scenario == "native-bounded" {
            try await testNativeOfficeBoundedViews()
            print("Native large recording, exact replay, view error, retry, session switch, and revocation passed")
            finishBackgroundScenario()
        }
        if scenario == "native-paged" {
            try await testNativeOfficeSessionPages()
            print("Native session page navigation, pinning, ties, expiry, retry and revocation passed")
            finishBackgroundScenario()
        }
        if scenario != "game" && scenario != "chrome" && scenario != "session-picker" && scenario != "metadata-office" {
            try await require("document.getElementById('session-picker')?.value === 'session-A'",
                              "The selected recording did not load")
            _ = try await evaluate("""
                document.getElementById('replay-toggle').click();
                document.getElementById('game-history').open = true;
                """)
        }
        switch scenario {
        case "metadata-office":
            try await testMetadataOffice()
            print("Metadata-only transfer focus, paging, wall activity, and enrollment guidance passed")
            finishBackgroundScenario()
        case "session-picker":
            try await testSessionPickerLabels()
            print("Session collision labels, phone and desktop picker, selection, and pinned replay passed")
            finishBackgroundScenario()
        case "game":
            try await testOfficeMessages()
            print("Office-first messages, recorded stats, deliberate history, and replay passed")
            finishBackgroundScenario()
        case "language":
            try await testRecordedEventLanguage()
            print("Recorded event labels, actual descriptions, and native rewind focus passed")
            finishBackgroundScenario()
        case "visibility":
            try await testAgentVisibility()
            print("Unknown-role, unknown-status, and later visibility through native selection and rewind passed")
            finishBackgroundScenario()
        case "glance":
            try await testOfficeGlance()
            print("Worker activity badges, collision bounds, keyboard transfers and replay passed")
            finishBackgroundScenario()
        case "chrome":
            try await testPixelChrome()
            print("Pixel chrome, minimum mobile targets, short desktop and trusted Team focus passed")
            finishBackgroundScenario()
        case "characters":
            try await testRoleCharacters()
            print("Fourteen distinct role geometries, distinct duplicate role labels, and pre-role replay passed")
            finishBackgroundScenario()
        case "trace":
            try await testTransferTrace()
            print("Recorded transfer order, historical excerpts, native endpoint jumps, cross-page, and replay passed")
            finishBackgroundScenario()
        default: break
        }
        try await require("document.getElementById('position')?.textContent.startsWith('Recorded event 83 of 83')",
                          "Viewer session did not load")
        try await require("""
            document.querySelector('#team [data-agent="reviewer-b"]') !== null &&
            document.getElementById('assignment-text')?.textContent ===
              'No assignment text was recorded here. Message excerpts require detailed capture.'
            """, "Team navigator and metadata-only assignment state were not available")
        try await require("""
            (() => {
                const team = document.getElementById('team');
                const items = ['lead-hidden-identifier', 'reviewer-a', 'reviewer-b'].map(id => team.querySelector('[data-agent="' + id + '"]'));
                return items[0].compareDocumentPosition(items[1]) & Node.DOCUMENT_POSITION_FOLLOWING &&
                    items[0].compareDocumentPosition(items[2]) & Node.DOCUMENT_POSITION_FOLLOWING &&
                    items[1].textContent !== items[2].textContent &&
                    items[1].closest('li').dataset.depth === '1' &&
                    items[2].closest('li').dataset.depth === '1' &&
                    team.querySelector('[data-agent="orphan"]').textContent.includes('Parent not observed') &&
                    team.querySelector('img') === null && !team.textContent.includes('lead-hidden-identifier');
            })()
            """, "Team did not show distinct, safe, hierarchical labels")
        try await require("""
            document.getElementById('team-statuses')?.textContent.includes('6 Started') &&
            document.querySelector('[data-collapse="lead-hidden-identifier"]')?.getAttribute('aria-expanded') === 'true'
            """, "The observed team states and branch controls were missing")
        _ = try await evaluate("document.querySelector('[data-collapse=lead-hidden-identifier]').click()")
        try await require("""
            document.querySelector('#team [data-agent=reviewer-a]') === null &&
            document.querySelector('#team [data-agent=orphan]') !== null
            """, "Collapsing a parent did not hide only its observed descendants")
        _ = try await evaluate("document.querySelector('[data-collapse=lead-hidden-identifier]').click()")
        try await require("""
            document.querySelector('#team [data-agent=reviewer-a]')?.getAttribute('aria-label').includes('Parent Architect')
            """, "Expanding a parent did not restore accessible relationship labels")
        try await require("""
            document.getElementById('office-art')?.naturalWidth === 1672 &&
            document.getElementById('session-desk')?.textContent.includes('Coordinator / session') &&
            document.getElementById('session-desk')?.textContent.includes('identity not recorded') &&
            document.querySelectorAll('[data-office-agent]').length === 5 &&
            !document.getElementById('office-next').disabled
            """, "The pixel office did not load its central session desk and first page of seats")
        _ = try await evaluate("document.getElementById('session-desk').focus({preventScroll: true})")
        try pressKeyInViewer("\t", code: 48, modifiers: [.option])
        try await require("document.activeElement.dataset.officeAgent === 'lead-hidden-identifier'",
                          "Native Tab navigation did not reach the first agent seat")
        _ = try await evaluate("""
            const desk = document.getElementById('session-desk');
            desk.addEventListener('click', event => { window.viewerTestTrustedDeskClick = event.isTrusted; }, {once: true});
            desk.focus({preventScroll: true});
            """)
        try pressKeyInViewer("\r", code: 36)
        try await require("""
            window.viewerTestTrustedDeskClick === true &&
            document.getElementById('session-desk').getAttribute('aria-pressed') === 'true' &&
            document.getElementById('context-title').textContent === 'Context Explorer' &&
            Array.from(document.querySelectorAll('[data-office-observation]')).map(button => button.dataset.officeObservation).join(',') === '11,10,2' &&
            document.querySelector('[data-office-observation="11"]').textContent.includes('Target not recorded') &&
            document.querySelector('[data-office-observation="10"]').textContent.includes('Session-level handoff')
            """, "The session desk did not expose ordered actorless activity with explicit target evidence")
        _ = try await evaluate("document.querySelector('[data-office-observation=\"10\"]').click()")
        try await require("""
            document.querySelector('[data-office-agent=orphan]').hasAttribute('data-endpoint') &&
            document.getElementById('context-incoming-text').dataset.event === '10' &&
            document.getElementById('inspect-text').textContent === 'Confirm viewport layouts.' &&
            document.getElementById('inspect-values').textContent.includes('Actor not recorded') &&
            !document.getElementById('inspect-values').textContent.includes('Coordinator')
            """, "The actorless handoff did not reveal excerpt and recorded target without coordinator attribution")
        _ = try await evaluate("document.querySelector('[data-office-observation=\"11\"]').click()")
        try await require("""
            !document.querySelector('[data-office-agent][data-endpoint]') &&
            !document.getElementById('inspect-missing').hidden
            """,
            "A targetless dispatch highlighted an invented recipient or concealed missing text")
        _ = try await evaluate("document.getElementById('office-next').click()")
        try await require("""
            document.querySelectorAll('[data-office-agent]').length === 1 &&
            document.querySelector('[data-office-agent=verifier]') !== null &&
            document.querySelector('#team [data-agent=reviewer-a]') !== null
            """, "Seat pagination affected the team navigator or lost the sixth agent")
        _ = try await evaluate("document.getElementById('office-previous').click()")
        _ = try await evaluate("""
            const seat = document.querySelector('[data-office-agent=reviewer-a]');
            seat.addEventListener('click', event => { window.viewerTestTrustedSeatClick = event.isTrusted; }, {once: true});
            seat.focus({preventScroll: true});
            """)
        try pressKeyInViewer("\r", code: 36)
        try await require("""
            window.viewerTestTrustedSeatClick === true &&
            document.getElementById('context-title').textContent.startsWith('Reviewer') &&
            document.getElementById('assignment-source').textContent.includes('Coder') &&
            document.getElementById('assignment-text').textContent.includes('<img') &&
            document.querySelector('#assignment-text img, #office-board img') === null
            """, "The seat did not expose the latest recorded assignment safely")
        _ = try await evaluate("""
            document.addEventListener('securitypolicyviolation', event => {
                if (event.blockedURI === 'inline' && event.effectiveDirective.startsWith('script-src')) window.viewerTestCSP = true;
            });
            const inline = document.createElement('script');
            inline.textContent = 'window.viewerTestInlineExecuted = true';
            document.body.append(inline);
            document.getElementById('overview').click();
            """)
        try await require("window.viewerTestCSP === true && window.viewerTestInlineExecuted !== true",
                          "The viewer permitted an inline script")
        try await require("location.hash === ''", "Launch fragment was retained")
        for width in [320, 375, 768, 1440] {
            resizeViewer(width: width, height: 850)
            do {
                try await require("innerWidth === \(width) && document.documentElement.scrollWidth === innerWidth",
                                  "The layout overflowed at \(width)px")
            } catch {
                if let overflow = try? await evaluate("""
                    JSON.stringify({
                        width: innerWidth, scroll: document.documentElement.scrollWidth,
                        elements: Array.from(document.querySelectorAll('body *')).filter(node => {
                            const bounds = node.getBoundingClientRect();
                            return bounds.width && bounds.right > innerWidth + 1 && !node.closest('#office-seats, svg, .map-scroll');
                        }).slice(0, 12).map(node => node.id || node.className || node.tagName)
                    })
                    """) {
                    fputs("Viewport overflow: \(overflow)\n", stderr)
                }
                throw error
            }
            if width <= 375 {
                try await require("""
                    (() => {
                        const seats = Array.from(document.querySelectorAll('.agent-desk'));
                        return [[0, 2], [1, 3]].every(([back, front]) =>
                            seats[back].querySelector('.station-tag').getBoundingClientRect().bottom <=
                            seats[front].querySelector('.pixel-agent').getBoundingClientRect().top);
                    })()
                    """, "A front agent sprite obscured the status of a back desk at \(width)px")
            }
            _ = try await evaluate("document.getElementById('session-desk').click(); scrollTo(0, 0)")
            try await requireWorkspaceFollowingLatest("the \(width)px office capture")
            try await captureViewport("office-\(width)")
            _ = try await evaluate("document.getElementById('overview').click()")
            if width == 375 {
                try await require("""
                    document.getElementById('team-toggle')?.getAttribute('aria-expanded') === 'false' &&
                    document.getElementById('team-content')?.getClientRects().length === 0
                    """, "The mobile navigator did not leave room for the current task")
                _ = try await evaluate("document.getElementById('team-toggle').click()")
                try await require("""
                    document.getElementById('team-toggle').getAttribute('aria-expanded') === 'true' &&
                    document.querySelector('#team [data-agent="reviewer-b"]').getClientRects().length > 0
                    """, "The mobile navigator did not reveal the team")
                _ = try await evaluate("document.querySelector('#team [data-agent=reviewer-b]').click()")
                try await require("""
                    document.getElementById('team-toggle').getAttribute('aria-expanded') === 'false' &&
                    document.activeElement.id === 'context-title' &&
                    document.getElementById('context-title').textContent.startsWith('Reviewer')
                    """, "Choosing a team member did not move focus to the mobile task")
                _ = try await evaluate("""
                    document.getElementById('overview').click();
                    document.getElementById('team-toggle').click();
                    window.viewerTestKeepExistingQueriesNarrow();
                    """)
            }
        }
        try await requireWorkspaceFollowingLatest("activity pagination")
        try await require("""
            document.querySelectorAll('#activity-list .observation').length === 75 &&
            document.querySelector('#activity-list .observation').dataset.observation === '83' &&
            !document.getElementById('older').hidden
            """, "Activity pagination was not newest first")
        _ = try await evaluate("document.getElementById('older').click()")
        try await require("""
            document.querySelectorAll('#activity-list .observation').length === 83 &&
            document.activeElement.dataset.observation === '8'
            """, "Show older activity did not reveal and focus the next page")
        _ = try await evaluate("""
            (() => {
                if (document.getElementById('team-content').hidden) document.getElementById('team-toggle').click();
                const agent = document.querySelector('#team [data-agent="reviewer-a"]');
                agent.focus({ preventScroll: true });
                agent.click();
            })()
            """)
        try await require("""
            document.activeElement.dataset.agent === 'reviewer-a' &&
            document.activeElement.getAttribute('aria-pressed') === 'true' &&
            !document.getElementById('activity-filter').hidden
            """, "Desktop agent activation moved focus as if the layout were still mobile")
        _ = try await evaluate("document.querySelector('[data-observation=\"4\"]').click()")
        try await require("""
            document.getElementById('assignment-text').textContent.includes('<img') &&
            document.getElementById('inspect-text').textContent.includes('<img') &&
            document.querySelector('#inspector img, #assignment-text img') === null
            """, "The agent filter and observation did not show inert assignment and observation excerpts")
        _ = try await evaluate("""
            (() => {
                const agent = document.querySelector('#team [data-agent="reviewer-b"]');
                agent.addEventListener('click', (event) => { window.viewerTestTrustedAgentClick = event.isTrusted; }, { once: true });
                agent.focus({ preventScroll: true });
            })()
            """)
        try pressKeyInViewer("\r", code: 36)
        try await require("""
            window.viewerTestTrustedAgentClick === true &&
            document.activeElement.dataset.agent === 'reviewer-b' &&
            document.activeElement.getAttribute('aria-pressed') === 'true'
            """, "Return did not activate the focused Reviewer B button")
        _ = try await evaluate("document.getElementById('show-agent-timeline').click()")
        try await require("""
            !document.getElementById('agent-timeline').hidden &&
            document.getElementById('activity-list').hidden &&
            document.getElementById('map-caption').textContent.includes('Recorded events') &&
            document.querySelectorAll('[data-map-observation]').length === 14
            """, "The agent timeline did not show a bounded observation sequence")
        _ = try await evaluate("document.getElementById('map-older').click()")
        try await require("""
            document.querySelector('[data-map-observation="83"]') === null &&
            document.querySelector('[data-map-observation="69"]') !== null
            """, "The timeline did not move to an adjacent older window")
        _ = try await evaluate("""
            document.getElementById('map-newer').click();
            document.querySelector('[data-map-observation="83"]').click();
            """)
        try await require("""
            document.querySelector('[data-map-observation="83"]').getAttribute('aria-expanded') === 'true' &&
            document.getElementById('inspect-text').textContent === 'Review the updated rollout.' &&
            document.getElementById('context-incoming-text').dataset.event === '83' &&
            document.querySelector('[data-office-agent=lead-hidden-identifier]').hasAttribute('data-endpoint') &&
            document.querySelector('[data-office-agent=reviewer-b]').hasAttribute('data-endpoint') &&
            !document.getElementById('session-desk').hasAttribute('data-endpoint')
            """, "The timeline marker did not open the matching observation")
        _ = try await evaluate("""
            document.getElementById('show-activity-list').click();
            """)
        try await require("""
            document.querySelector('[data-observation="83"]').getAttribute('aria-expanded') === 'true' &&
            document.getElementById('inspect-text').textContent === 'Review the updated rollout.'
            """, "Switching back to Activity lost the selected observation")
        _ = try await evaluate("""
            (() => {
                const observation = document.querySelector('[data-observation="83"]');
                observation.focus();
                document.getElementById('technical').open = true;
            })()
            """)
        try await require("""
            document.getElementById('handoff-text').textContent === 'Review the updated rollout.' &&
            document.getElementById('assignment-source').textContent.includes('Architect') &&
            document.getElementById('assignment-text').textContent.startsWith('No assignment text') &&
            document.querySelector('[data-observation="83"]').textContent.includes('Reviewer') &&
            document.querySelector('[data-observation="9"]').textContent.includes('Target not observed')
            """, "Incoming and outgoing activity did not retain their distinct targets")
        print("Live focus set")
        fflush(stdout)
        try await require("""
            document.getElementById('position').textContent.startsWith('Recorded event 84 of 84') &&
            document.querySelector('#team [data-agent="reviewer-b"]')?.dataset.state === 'completed' &&
            document.activeElement.dataset.observation === '83' &&
            document.activeElement.getAttribute('aria-expanded') === 'true' &&
            document.getElementById('technical').open
            """, "Live polling lost focused activity, details or agent status")
        _ = try await evaluate("""
            const previous = document.getElementById('previous');
            previous.addEventListener('click', event => { window.viewerTestTrustedReplayClick = event.isTrusted; }, {once: true});
            previous.focus({preventScroll: true});
            """)
        try pressKeyInViewer("\r", code: 36)
        try await require("""
            window.viewerTestTrustedReplayClick === true &&
            document.getElementById('position').textContent.startsWith('Recorded event 83 of 84')
            """, "Native Return did not replay the previous observation")
        _ = try await evaluate("document.getElementById('previous').click()")
        try await require("""
            document.getElementById('position').textContent.startsWith('Recorded event 82 of 84') &&
            document.querySelector('#team [data-agent="reviewer-b"]')?.dataset.state === 'started' &&
            document.getElementById('assignment-text').textContent.startsWith('No assignment text') &&
            document.getElementById('handoff').hidden &&
            document.getElementById('inspector').hidden &&
            !document.getElementById('next').disabled
            """, "Earlier replay showed a future assignment, detail or status")
        print("Replay pinned")
        fflush(stdout)
        try await require("""
            document.getElementById('position').textContent.startsWith('Recorded event 82 of 85') &&
            document.querySelector('#team [data-agent="reviewer-b"]')?.dataset.state === 'started' &&
            document.getElementById('assignment-text').textContent.startsWith('No assignment text') &&
            document.getElementById('handoff').hidden
            """, "Live update changed the replay cursor")
        _ = try await evaluate("document.getElementById('return-live').click()")
        try await require("""
            document.getElementById('position').textContent.startsWith('Recorded event 85 of 85') &&
            document.querySelector('#team [data-agent="reviewer-b"]')?.dataset.state === 'completed' &&
            document.getElementById('handoff-text').textContent === 'Review the updated rollout.'
            """, "Return to live did not show new data")
        _ = try await evaluate("""
            (() => {
                const slider = document.getElementById('timeline');
                slider.value = '0';
                slider.dispatchEvent(new Event('change'));
            })()
            """)
        try await require("""
            !document.getElementById('session-meta').hidden &&
            document.getElementById('position').textContent.startsWith('Before the first recorded event') &&
            document.getElementById('last-activity').textContent === '—' &&
            document.querySelector('#team [data-agent]') === null &&
            document.querySelector('[data-office-agent]') === null &&
            !document.querySelector('[data-office-observation]') &&
            !document.querySelector('.seat-activity:not([hidden])')
            """, "Cursor zero displayed an agent or activity date")
        _ = try await evaluate("document.getElementById('next').click()")
        try await require("""
            (() => {
                const activityTime = document.getElementById('last-activity');
                return !document.getElementById('session-meta').hidden &&
                    activityTime.previousElementSibling.textContent === 'Last activity' &&
                    activityTime.textContent === new Date('1970-01-01T00:00:01Z').toLocaleString();
            })()
            """, "Observed last activity did not return with its label")
        print("Disconnect viewer")
        fflush(stdout)
        try await require("""
            document.getElementById('connection-heading').textContent === 'Viewer disconnected' &&
            document.getElementById('empty-office-art').hidden &&
            !document.getElementById('connection').hidden &&
            document.getElementById('session-workspace').hidden &&
            document.getElementById('session-bar').hidden
            """, "Request failure did not show the disconnected state")
        print("Reconnect viewer")
        fflush(stdout)
        try await require("""
            document.getElementById('connection').hidden &&
            document.getElementById('position').textContent.startsWith('Recorded event 1 of 85') &&
            document.querySelector('[data-observation="1"]') !== null
            """, "Viewer did not recover at the same replay position")
        print("Remove sessions")
        fflush(stdout)
        try await require("""
            document.getElementById('connection-heading').textContent === 'No recorded sessions' &&
            !document.getElementById('connection').hidden &&
            document.getElementById('session-workspace').hidden
            """, "The empty recording state depended on the disconnected state")
        browser.load(URLRequest(url: URL(string: address.components(separatedBy: "#")[0] + "#token=invalid")!))
        browser.reload()
        try await require("""
            document.getElementById('connection-heading')?.textContent === 'Viewer link expired' &&
            !document.getElementById('connection').hidden &&
            sessionStorage.getItem('agent-crew.viewer') === null
            """, "Invalid link did not clear authorization and show recovery")
        browser.reload()
        try await require("""
            document.getElementById('connection-heading')?.textContent === 'Open the local viewer' &&
            !document.getElementById('connection').hidden &&
            document.getElementById('session-workspace').hidden
            """, "Missing link did not show recovery")
        print("Office, recorded transfers, CSP, trusted keyboard, team, activity, and replay passed at four viewport widths")
        print("Viewer recovered from disconnect and gave distinct empty and link recovery states")
        finishBackgroundScenario()
    } catch {
        window.orderOut(nil)
        if let state = try? await evaluate("""
            JSON.stringify({
                visibility: document.visibilityState,
                position: document.getElementById('position')?.textContent,
                followingLatest: document.getElementById('return-live')?.disabled,
                activityRows: document.querySelectorAll('#activity-list .observation').length,
                latestActivity: document.querySelector('#activity-list .observation')?.dataset.observation,
                focus: document.activeElement?.id
            })
            """) {
            fputs("WebKit state: \(state)\n", stderr)
        }
        window.orderOut(nil)
        fputs("WebKit smoke check failed: \(error)\n", stderr)
        exit(1)
    }
}
// Service our AppKit window and the WebKit main run loop without AppKit's
// application launch sequence or handling hardware input.
let deadline = Date(timeIntervalSinceNow: 50)
while Date() < deadline {
    MainActor.assumeIsolated {
        autoreleasepool {
            if let event = app.nextEvent(matching: .appKitDefined,
                                         until: min(deadline, Date(timeIntervalSinceNow: 0.02)),
                                         inMode: .default, dequeue: true) {
                appKitEvents += 1
                if event.subtype == .applicationActivated {
                    window.orderOut(nil)
                    fputs("Background WebKit received an activation event during \(backgroundStage)\n", stderr)
                    exit(1)
                }
                if event.windowNumber == window.windowNumber &&
                    (event.subtype == .windowExposed || event.subtype == .windowMoved) {
                    panelEvents += 1
                    app.sendEvent(event)
                }
            }
            app.updateWindows()
            window.displayIfNeeded()
        }
    }
}
window.orderOut(nil)
fputs("Background WebKit main run loop timed out during \(backgroundStage)\n", stderr)
exit(1)
