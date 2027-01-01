// The App Intents of nsgo.yaml's intents, which AppIntents.swift declares: Siri, the Shortcuts app, Spotlight and the Action button run them in the app's process.

import AppIntents
import Foundation

public typealias IntentCallback = @convention(c) (Int64, UnsafePointer<CChar>, UnsafePointer<CChar>, UnsafePointer<CChar>) -> Void

@available(iOS 16.0, macOS 13.0, *)
struct NSGoIntentError: Error, CustomLocalizedStringResourceConvertible {
    let message: String
    var localizedStringResource: LocalizedStringResource { "\(message)" }
}

/// IntentRuns hands a run to Go and waits for its answer. A run waits for the callback too, as the system starts the app for one before its main sets it.
enum IntentRuns {
    static let lock = NSLock()
    static var callback: IntentCallback?
    static var early: [() -> Void] = []
    static var last: Int64 = 0
    static var answers: [Int64: CheckedContinuation<(text: String, failed: Bool), Never>] = [:]

    static func answer(_ id: String, _ values: [String: String]) async -> (text: String, failed: Bool) {
        let json = (try? JSONEncoder().encode(values)).flatMap { String(data: $0, encoding: .utf8) } ?? "{}"
        let language = Bundle.main.preferredLocalizations.first ?? ""
        return await withCheckedContinuation { continuation in
            let start: (() -> Void)? = lock.withLock {
                last += 1
                let run = last
                answers[run] = continuation
                let start = {
                    guard let cb = lock.withLock({ callback }) else { return }
                    id.withCString { i in json.withCString { v in language.withCString { l in cb(run, i, v, l) } } }
                }
                if callback == nil {
                    early.append(start)
                    return nil
                }
                return start
            }
            start?()
        }
    }
}

@_cdecl("nsgo_intent_listen")
public func nsgoIntentListen(_ cb: @escaping IntentCallback) {
    let early = IntentRuns.lock.withLock {
        IntentRuns.callback = cb
        defer { IntentRuns.early.removeAll() }
        return IntentRuns.early
    }
    for start in early { start() }
}

@_cdecl("nsgo_intent_answer")
public func nsgoIntentAnswer(_ run: Int64, _ text: UnsafePointer<CChar>, _ failed: Int32) {
    let text = String(cString: text)
    IntentRuns.lock.withLock { IntentRuns.answers.removeValue(forKey: run) }?.resume(returning: (text, failed != 0))
}

@available(iOS 16.0, macOS 13.0, *)
func answerIntent(_ id: String, _ values: [String: String]) async throws -> String {
    let answer = await IntentRuns.answer(id, values)
    if answer.failed { throw NSGoIntentError(message: answer.text) }
    return answer.text
}

public typealias IntentLinkCallback = @convention(c) (UnsafePointer<CChar>) -> Void

/// intentLinks takes the links of intents to the app, which the backend sets before its loop runs, and so before an intent does.
@MainActor var intentLinks: IntentLinkCallback?

@_cdecl("nsgo_intent_links")
public func nsgoIntentLinks(_ cb: @escaping IntentLinkCallback) {
    MainActor.assumeIsolated { intentLinks = cb }
}

/// openIntentLink hands the app a link, whose {name} are its parameters' values: not through the system, which opens an https link in the browser and a scheme in whichever copy of the app it knows.
@available(iOS 16.0, macOS 13.0, *)
@MainActor
func openIntentLink(_ link: String, _ values: [String: String]) throws {
    let plain = CharacterSet(charactersIn: "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-._~")
    var link = link
    for (name, value) in values {
        link = link.replacingOccurrences(of: "{\(name)}", with: value.addingPercentEncoding(withAllowedCharacters: plain) ?? "")
    }
    guard let open = intentLinks else {
        throw NSGoIntentError(message: "The app could not open the link.")
    }
    link.withCString { open($0) }
}
