// The shortcuts of nsgo.yaml and core.SetShortcuts in Siri, the Shortcuts app and Spotlight. App Intents reads an app's intents as it is built, so the shortcuts an app sets as it runs are the values of one intent's parameter.

import AppIntents
import Foundation

@available(iOS 16.0, macOS 13.0, *)
struct NSGoShortcut: AppEntity, Codable {
    static var typeDisplayRepresentation: TypeDisplayRepresentation = "Quick Action"
    static var defaultQuery = NSGoShortcutQuery()

    let id: String
    let title: String
    let subtitle: String
    let icon: String
    let link: String

    var displayRepresentation: DisplayRepresentation {
        DisplayRepresentation(
            title: "\(title)",
            subtitle: subtitle.isEmpty ? nil : "\(subtitle)",
            image: icon.isEmpty ? nil : DisplayRepresentation.Image(systemName: icon))
    }

    /// The key of the app's defaults that keeps what core.SetShortcuts set, as the system asks for shortcuts before the app sets them.
    static let key = "NSGoShortcuts"

    /// all are nsgo.yaml's shortcuts, those with the ID of a set one replaced by it, and the other set ones, as driver.MergeAppShortcuts.
    static var all: [NSGoShortcut] {
        let set = UserDefaults.standard.data(forKey: key).flatMap { try? JSONDecoder().decode([NSGoShortcut].self, from: $0) } ?? []
        return declaredShortcuts.map { s in set.first { $0.id == s.id } ?? s }
            + set.filter { s in !declaredShortcuts.contains { $0.id == s.id } }
    }
}

@available(iOS 16.0, macOS 13.0, *)
struct NSGoShortcutQuery: EntityQuery {
    func suggestedEntities() async throws -> [NSGoShortcut] { NSGoShortcut.all }

    func entities(for identifiers: [String]) async throws -> [NSGoShortcut] {
        NSGoShortcut.all.filter { identifiers.contains($0.id) }
    }
}

@available(iOS 16.0, macOS 13.0, *)
struct NSGoOpenShortcut: AppIntent {
    static var title: LocalizedStringResource = "Open Quick Action"
    static var openAppWhenRun: Bool = true
    static var parameterSummary: some ParameterSummary { Summary("Open \(\.$shortcut)") }

    @Parameter(title: "Quick Action") var shortcut: NSGoShortcut

    @MainActor
    func perform() async throws -> some IntentResult {
        try openIntentLink(shortcut.link, [:])
        return .result()
    }
}

/// nsgo_shortcuts_set keeps the JSON of the shortcuts core.SetShortcuts set, or with nil what an earlier run kept, and has the system read all again, which it does only when told.
@_cdecl("nsgo_shortcuts_set")
public func nsgoShortcutsSet(_ json: UnsafePointer<CChar>?) {
    guard #available(iOS 16.0, macOS 13.0, *) else { return }
    if let json { UserDefaults.standard.set(Data(String(cString: json).utf8), forKey: NSGoShortcut.key) }
    NSGoAppShortcuts.updateAppShortcutParameters()
}
