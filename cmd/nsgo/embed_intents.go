package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	projectcfg "github.com/nsgo-dev/nsgo/project"
)

// An embedded iOS app's App Intents (nsgo.yaml's intents) travel as a local
// Swift package, <name>Intents, defining module NSGoIntents and its
// AppIntentsPackage NSGoAppIntents. Xcode's AppIntentsSSUTraining reads
// dependency intent metadata only from targets in the host's build graph,
// never from a prebuilt XCFramework, so a local Swift package lets the host
// both include NSGoAppIntents in its AppIntentsPackage and reference any
// NSGoAppIntent_<id> in its own AppShortcutsProvider. No AppShortcutsProvider
// is generated here: an iOS app may have at most one, and the host chooses
// which intents (-intents) and which Siri/Spotlight phrases it exposes.

const (
	intentsModule  = "NSGoIntents"
	intentsPackage = "NSGoAppIntents"
	intentsTable   = "NSGoIntents"
)

// selectEmbedIntents keeps the intents of declared that names lists, in
// declared's order; empty names keep them all. A single "none" omits intents
// unless an intent with id "none" is declared.
func selectEmbedIntents(declared []projectcfg.Intent, names []string) ([]projectcfg.Intent, error) {
	if len(names) == 0 {
		return declared, nil
	}
	ids := make([]string, len(declared))
	for i, in := range declared {
		ids[i] = in.ID
	}
	if len(names) == 1 && names[0] == "none" && !slices.Contains(ids, "none") {
		return nil, nil
	}
	if len(declared) == 0 {
		return nil, fmt.Errorf("-intents %q: nsgo.yaml declares no intents", names[0])
	}
	for _, name := range names {
		if !slices.Contains(ids, name) {
			return nil, fmt.Errorf("-intents %q: use %s, or none", name, strings.Join(ids, ", "))
		}
	}
	var out []projectcfg.Intent
	for _, in := range declared {
		if slices.Contains(names, in.ID) {
			out = append(out, in)
		}
	}
	return out, nil
}

// addEmbeddedIntents writes <dir>/<name>Intents, the local Swift package for
// the app's selected iOS App Intents, or removes any earlier package when none
// are selected.
func addEmbeddedIntents(p *project, selected []projectcfg.Intent, dir string) error {
	out := filepath.Join(dir, p.Name+"Intents")
	if err := os.RemoveAll(out); err != nil {
		return err
	}
	if len(selected) == 0 {
		return nil
	}
	loc, err := p.catalogTexts(intentTexts(selected), "an intent's text")
	if err != nil {
		return err
	}
	runtimeSwift, err := widgetSources.ReadFile("widgets/Intents.swift")
	if err != nil {
		return err
	}
	defaultLocalization := ""
	if loc != nil {
		defaultLocalization = loc.source
	}
	srcDir := filepath.Join(out, "Sources", intentsModule)
	if err := writeDir(out, map[string][]byte{
		"Package.swift": []byte(embedIntentsPackageManifest(defaultLocalization)),
	}); err != nil {
		return err
	}
	if err := writeDir(srcDir, map[string][]byte{
		"Intents.swift":    runtimeSwift,
		"AppIntents.swift": []byte(embedIntentsSwift(selected, loc)),
	}); err != nil {
		return err
	}
	if loc != nil {
		if err := loc.write(filepath.Join(srcDir, "Resources"), intentsTable+".strings"); err != nil {
			return err
		}
	}
	return nil
}

// embedIntentsPackageManifest returns Package.swift for <name>Intents.
func embedIntentsPackageManifest(defaultLocalization string) string {
	var b strings.Builder
	b.WriteString("// swift-tools-version: 5.9\n")
	b.WriteString("// Made by nsgo build -embed: add as a local Swift package and include " + intentsPackage + " in an AppIntentsPackage.\n\n")
	b.WriteString("import PackageDescription\n\n")
	b.WriteString("let package = Package(\n")
	fmt.Fprintf(&b, "    name: %s,\n", swiftString(intentsModule))
	if defaultLocalization != "" {
		fmt.Fprintf(&b, "    defaultLocalization: %s,\n", swiftString(defaultLocalization))
	}
	b.WriteString("    platforms: [.iOS(.v15), .macCatalyst(.v16)],\n")
	fmt.Fprintf(&b, "    products: [.library(name: %[1]s, targets: [%[1]s])],\n", swiftString(intentsModule))
	if defaultLocalization != "" {
		fmt.Fprintf(&b, "    targets: [.target(name: %s, resources: [.process(\"Resources\")])]\n", swiftString(intentsModule))
	} else {
		fmt.Fprintf(&b, "    targets: [.target(name: %s)]\n", swiftString(intentsModule))
	}
	b.WriteString(")\n")
	return b.String()
}

// embedIntentResource returns a LocalizedStringResource expression using the
// package's own strings table and source defaultValue when text is a catalog
// key, else a Swift string literal.
func embedIntentResource(text string, loc *widgetLocalizations) (expr string, isResource bool) {
	if loc != nil {
		if source, ok := loc.texts[loc.source][text]; ok {
			return fmt.Sprintf("LocalizedStringResource(%s, defaultValue: %s, table: %s)",
				swiftString(text), swiftString(source), swiftString(intentsTable)), true
		}
	}
	return swiftString(text), false
}

// embedIntentsSwift returns Sources/NSGoIntents/AppIntents.swift for an
// embedded host: public AppIntent types and NSGoAppIntents: AppIntentsPackage,
// without an AppShortcutsProvider so the host keeps its own and chooses which
// intents and phrases Siri and Spotlight expose.
func embedIntentsSwift(selected []projectcfg.Intent, loc *widgetLocalizations) string {
	var b strings.Builder
	b.WriteString("// Code generated by nsgo from nsgo.yaml's intents. DO NOT EDIT.\n\nimport AppIntents\nimport Foundation\n")
	fmt.Fprintf(&b, "\n@available(iOS 17.0, *)\npublic struct %s: AppIntentsPackage {}\n", intentsPackage)
	for _, in := range selected {
		name := intentType(in.ID)
		titleExpr, _ := embedIntentResource(in.Title, loc)
		var params, initArgs, initBody, values strings.Builder
		for _, param := range in.Parameters {
			paramTitle, isRes := embedIntentResource(param.Title, loc)
			dialog := paramTitle
			if isRes {
				dialog = "IntentDialog(" + paramTitle + ")"
			}
			// Keep @Parameter internal: Swift library evolution cannot verify public @Parameter wrappers, while App Intents still extracts them.
			fmt.Fprintf(&params, "    @Parameter(title: %s, requestValueDialog: %s) var p_%s: String\n", paramTitle, dialog, param.Name)
			fmt.Fprintf(&initArgs, "%s p_%[1]s: String, ", param.Name)
			fmt.Fprintf(&initBody, "        self.p_%s = p_%[1]s\n", param.Name)
			fmt.Fprintf(&values, "%s: p_%s, ", swiftString(param.Name), param.Name)
		}
		given := "[:]"
		if values.Len() > 0 {
			given = "[" + strings.TrimSuffix(values.String(), ", ") + "]"
		}
		var meta strings.Builder
		if in.Description != "" {
			descExpr, _ := embedIntentResource(in.Description, loc)
			fmt.Fprintf(&meta, "    public static var description = IntentDescription(%s)\n", descExpr)
		}
		if in.Unlocked {
			meta.WriteString("    public static var authenticationPolicy: IntentAuthenticationPolicy = .requiresAuthentication\n")
		}
		var inits strings.Builder
		inits.WriteString("\n    public init() {}\n")
		if initArgs.Len() > 0 {
			fmt.Fprintf(&inits, "\n    public init(%s) {\n%s    }\n", strings.TrimSuffix(initArgs.String(), ", "), initBody.String())
		}
		perform := fmt.Sprintf(`
    public func perform() async throws -> some IntentResult & ReturnsValue<String> & ProvidesDialog {
        let text = try await answerIntent(%s, %s)
        return .result(value: text, dialog: "\(text)")
    }
`, swiftString(in.ID), given)
		if in.Link != "" {
			meta.WriteString("    public static var openAppWhenRun: Bool = true\n")
			perform = fmt.Sprintf(`
    @MainActor
    public func perform() async throws -> some IntentResult {
        try await openIntentLink(%s, %s)
        return .result()
    }
`, swiftString(in.Link), given)
		}
		fmt.Fprintf(&b, "\n@available(iOS 16.0, *)\npublic struct %s: AppIntent {\n    public static var title: LocalizedStringResource = %s\n%s%s%s%s}\n",
			name, titleExpr, meta.String(), params.String(), inits.String(), perform)
	}
	return b.String()
}
