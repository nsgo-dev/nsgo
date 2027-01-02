// A host app of an embedded NSGo app's App Intents (and optionally its widgets):
// includes NSGoAppIntents in its AppIntentsPackage and picks the intents and
// Siri phrases it wants in its own AppShortcutsProvider.
import AppIntents
import NSGoIntents
import UIKit

@available(iOS 17.0, *)
struct HostIntents: AppIntentsPackage {
    static var includedPackages: [any AppIntentsPackage.Type] { [NSGoAppIntents.self] }
}

@available(iOS 17.0, *)
struct HostShortcuts: AppShortcutsProvider {
    static var appShortcuts: [AppShortcut] {
        AppShortcut(
            intent: NSGoAppIntent_what_his_hwaiting(),
            phrases: ["Check what is waiting in \(.applicationName)"],
            shortTitle: "What is waiting",
            systemImageName: "checklist"
        )
    }
}

final class AppDelegate: UIResponder, UIApplicationDelegate {
    func application(_ app: UIApplication, didFinishLaunchingWithOptions options: [UIApplication.LaunchOptionsKey: Any]?) -> Bool {
        return true
    }
}

UIApplicationMain(CommandLine.argc, CommandLine.unsafeArgv, nil, NSStringFromClass(AppDelegate.self))
