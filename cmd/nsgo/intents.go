package main

import (
	"context"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/nsgo-dev/nsgo/internal/icumsg"
	projectcfg "github.com/nsgo-dev/nsgo/project"
)

// The App Intents of nsgo.yaml's intents are Swift that the tool writes and compiles into the library of the app's widgets (compileWidgets), which an app without widgets has for them alone: App Intents finds them by the metadata of the app's bundle, which holds one module's. Their texts are in the app's own Localizable.strings, and the phrases Siri hears in its AppShortcuts.strings, from which Xcode's appintentsnltrainingprocessor makes what Siri matches.
//
// nsgo.yaml's shortcuts, and those the app sets as it runs (core.SetShortcuts), are the values of one intent's parameter (widgets/Shortcuts.swift), and one App Shortcut whose phrases name them.

// intentsKey is the Info.plist's entry that has the app load the library of its App Intents as it starts (internal/platform/apple).
const intentsKey = "NSGoAppIntents"

// shortcutCatalog holds the words of the intent of shortcuts; its importPath is the key an app's catalogs supply them under.
var shortcutCatalog = &nativeCatalog{importPath: nsgoModule + "/widget/locales", languages: []string{"en", "ja", "zh-Hans", "zh-Hant"}, messages: map[string]map[string]string{
	"en":      {"quickAction": "Quick Action", "openQuickAction": "Open Quick Action", "openShortcut": "Open {shortcut}", "shortcutPhrase": "{shortcut} in {app}"},
	"ja":      {"quickAction": "クイックアクション", "openQuickAction": "クイックアクションを開く", "openShortcut": "{shortcut}を開く", "shortcutPhrase": "{app}で{shortcut}"},
	"zh-Hans": {"quickAction": "快捷操作", "openQuickAction": "打开快捷操作", "openShortcut": "打开{shortcut}", "shortcutPhrase": "在{app}中{shortcut}"},
	"zh-Hant": {"quickAction": "快速動作", "openQuickAction": "開啟快速動作", "openShortcut": "開啟{shortcut}", "shortcutPhrase": "在{app}中{shortcut}"},
}}

// shortcutTexts are the messages of shortcutCatalog that Shortcuts.swift says; the English ones in it are their keys in Localizable.strings.
var shortcutTexts = []string{"quickAction", "openQuickAction", "openShortcut"}

// shortcutArgs writes a message's arguments as the metadata and the .strings files do.
var shortcutArgs = map[string]string{"shortcut": "${shortcut}", "app": intentApplicationName}

// shortcutKey is the text of shortcutCatalog's source that names a message in Swift and the .strings files.
func shortcutKey(key string) string {
	return replaceArgs(shortcutCatalog.messages[shortcutCatalog.languages[0]][key], shortcutArgs)
}

// neutralPhrases are what users say to Siri for a shortcut in any language, which work where shortcutPhrase has no translation.
var neutralPhrases = []string{"${shortcut} ${applicationName}", "${applicationName} ${shortcut}"}

// hasIntents reports whether the app asks for App Intents: of its own, or for its shortcuts. An App Clip and a test's host have none.
func (p *project) hasIntents() bool {
	return p.clipParent == "" && !p.isolatedTestHost && (len(p.Intents) > 0 || len(p.Shortcuts) > 0)
}

// intentsPlist is the Info.plist's entry of an app with App Intents.
func (p *project) intentsPlist() string {
	if !p.hasIntents() {
		return ""
	}
	return "\t<key>" + intentsKey + "</key><true/>"
}

// buildsIntents reports whether the build compiles App Intents. Those of shortcuts alone take no build that lacks Xcode's tools, as the shortcuts are in the Dock's menu and on the home screen without them.
func (p *project) buildsIntents(ctx context.Context) bool {
	if !p.hasIntents() {
		return false
	}
	if len(p.Intents) > 0 {
		return true
	}
	if _, err := output(ctx, "xcrun", "--find", "appintentsmetadataprocessor"); err != nil {
		warnIn(ctx, "the shortcuts are left out of Siri, the Shortcuts app and Spotlight, whose App Intents need Xcode")
		return false
	}
	return true
}

// intentApplicationName is the app's name in an App Shortcut's phrase, as the metadata and AppShortcuts.strings write it.
const intentApplicationName = "${applicationName}"

// intentPhrase is a phrase in every language that has it, the source language's first.
type intentPhrase struct {
	source string
	texts  map[string]string // by language, nil for a literal phrase
}

// intentPhrases reads a phrase, a catalog key or text, whose {app} becomes the app's name.
func (p *project) intentPhrases() (map[string]intentPhrase, error) {
	phrases := map[string]intentPhrase{}
	c, err := p.loadedCatalog()
	if err != nil {
		return nil, err
	}
	for _, in := range p.Intents {
		for _, phrase := range in.Phrases {
			if c == nil || c.files[c.source].msgs[phrase] == nil {
				if strings.Count(phrase, "{app}") != 1 {
					return nil, fmt.Errorf("nsgo.yaml: the phrase %q of the intent %s is no message of the catalogs and does not name the app once, as {app}", phrase, in.ID)
				}
				phrases[phrase] = intentPhrase{source: phrase}
				continue
			}
			texts := map[string]string{}
			for lang, f := range c.files {
				m := f.msgs[phrase]
				if m == nil {
					m = c.files[c.source].msgs[phrase]
				}
				text, ok := phraseText(m.parts)
				if !ok {
					return nil, fmt.Errorf("%s: %s is a phrase of nsgo.yaml's intents, so it names {app} once and takes no other argument", filepath.Base(f.path), phrase)
				}
				texts[lang] = text
			}
			phrases[phrase] = intentPhrase{source: texts[c.source], texts: texts}
		}
	}
	return phrases, nil
}

// phraseText is a phrase's text with {app} in it, false for a message with another argument.
func phraseText(parts []icumsg.Part) (string, bool) {
	var b strings.Builder
	for _, part := range parts {
		switch part := part.(type) {
		case icumsg.Text:
			b.WriteString(string(part))
		case icumsg.Arg:
			if part.Name != "app" || part.Kind != "" {
				return "", false
			}
			b.WriteString("{app}")
		default:
			return "", false
		}
	}
	return b.String(), strings.Count(b.String(), "{app}") == 1
}

// intentType names an intent's Swift type by its ID, which the shortcuts of users keep.
func intentType(id string) string {
	return "NSGoAppIntent_" + strings.NewReplacer("_", "__", ".", "_d", "-", "_h").Replace(id)
}

// intentsSwift returns AppIntents.swift, the declaration of nsgo.yaml's intents.
func intentsSwift(p *project) (string, error) {
	phrases, err := p.intentPhrases()
	if err != nil {
		return "", err
	}
	var b, shortcuts strings.Builder
	b.WriteString("// Code generated by nsgo from nsgo.yaml's intents. DO NOT EDIT.\n\nimport AppIntents\n")
	for _, in := range p.Intents {
		name := intentType(in.ID)
		var params, values strings.Builder
		for _, param := range in.Parameters {
			fmt.Fprintf(&params, "    @Parameter(title: %s, requestValueDialog: %[1]s) var p_%s: String\n", swiftString(param.Title), param.Name)
			fmt.Fprintf(&values, "%s: p_%s, ", swiftString(param.Name), param.Name)
		}
		given := "[:]"
		if values.Len() > 0 {
			given = "[" + strings.TrimSuffix(values.String(), ", ") + "]"
		}
		description := ""
		if in.Description != "" {
			description = "    static var description = IntentDescription(" + swiftString(in.Description) + ")\n"
		}
		if in.Unlocked {
			description += "    static var authenticationPolicy: IntentAuthenticationPolicy = .requiresAuthentication\n"
		}
		perform := fmt.Sprintf(`    func perform() async throws -> some IntentResult & ReturnsValue<String> & ProvidesDialog {
        let text = try await answerIntent(%s, %s)
        return .result(value: text, dialog: "\(text)")
    }
`, swiftString(in.ID), given)
		if in.Link != "" {
			perform = fmt.Sprintf(`    static var openAppWhenRun: Bool = true

    @MainActor
    func perform() async throws -> some IntentResult {
        try openIntentLink(%s, %s)
        return .result()
    }
`, swiftString(in.Link), given)
		}
		fmt.Fprintf(&b, "\n@available(iOS 16.0, macOS 13.0, *)\nstruct %s: AppIntent {\n    static var title: LocalizedStringResource = %s\n%s%s%s}\n", name, swiftString(in.Title), description, params.String(), perform)
		if len(in.Phrases) == 0 {
			continue
		}
		var said []string
		for _, phrase := range in.Phrases {
			before, after, _ := strings.Cut(phrases[phrase].source, "{app}")
			said = append(said, strings.TrimSuffix(swiftString(before), `"`)+`\(.applicationName)`+strings.TrimPrefix(swiftString(after), `"`))
		}
		icon := in.Icon
		if icon == "" {
			icon = "app"
		}
		fmt.Fprintf(&shortcuts, "        AppShortcut(intent: %s(), phrases: [%s], shortTitle: %s, systemImageName: %s)\n", name, strings.Join(said, ", "), swiftString(in.Title), swiftString(icon))
	}
	if len(p.Shortcuts) > 0 {
		b.WriteString("\n@available(iOS 16.0, macOS 13.0, *)\nlet declaredShortcuts: [NSGoShortcut] = [\n")
		for _, s := range p.Shortcuts {
			fmt.Fprintf(&b, "    NSGoShortcut(id: %s, title: %s, subtitle: %s, icon: %s, link: %s),\n", swiftString(s.ID), swiftString(s.Title), swiftString(s.Subtitle), swiftString(s.Icon), swiftString(s.Link))
		}
		b.WriteString("]\n")
		var said []string
		for _, phrase := range append(slices.Clone(neutralPhrases), shortcutKey("shortcutPhrase")) {
			said = append(said, `"`+strings.NewReplacer("${shortcut}", `\(\.$shortcut)`, intentApplicationName, `\(.applicationName)`).Replace(phrase)+`"`)
		}
		fmt.Fprintf(&shortcuts, "        AppShortcut(intent: NSGoOpenShortcut(), phrases: [%s], shortTitle: %s, systemImageName: \"bolt\")\n", strings.Join(said, ", "), swiftString(shortcutKey("openQuickAction")))
	}
	if shortcuts.Len() > 0 {
		b.WriteString("\n@available(iOS 16.0, macOS 13.0, *)\nstruct NSGoAppShortcuts: AppShortcutsProvider {\n    static var appShortcuts: [AppShortcut] {\n" + shortcuts.String() + "    }\n}\n")
	}
	return b.String(), nil
}

// intentTexts are the texts of the intents that may be catalog keys.
func intentTexts(intents []projectcfg.Intent) []string {
	var texts []string
	for _, in := range intents {
		texts = append(texts, in.Title, in.Description)
		for _, param := range in.Parameters {
			texts = append(texts, param.Title)
		}
	}
	return texts
}

// writeIntentLocalizations writes the texts of the intents into the app's Localizable.strings, and the phrases into its AppShortcuts.strings.
func (p *project) writeIntentLocalizations(resources string) error {
	l, err := p.catalogTexts(intentTexts(p.Intents), "an intent's text")
	if err != nil {
		return err
	}
	if l == nil {
		l = &widgetLocalizations{texts: map[string]map[string]string{}}
	}
	phrases, err := p.intentPhrases()
	if err != nil {
		return err
	}
	spoken := &widgetLocalizations{texts: map[string]map[string]string{}}
	add := func(l *widgetLocalizations, lang, key, text string) {
		if l.texts[lang] == nil {
			l.texts[lang] = map[string]string{}
		}
		l.texts[lang][key] = text
	}
	named := strings.NewReplacer("{app}", intentApplicationName)
	for _, name := range slices.Sorted(maps.Keys(phrases)) {
		phrase := phrases[name]
		for lang, text := range phrase.texts {
			add(spoken, lang, named.Replace(phrase.source), named.Replace(text))
		}
	}
	if len(p.Shortcuts) > 0 {
		c, err := p.loadedCatalog()
		if err != nil {
			return err
		}
		var langs []string
		if c != nil {
			langs = c.languages()
		}
		words := shortcutCatalog.with(c)
		for _, lang := range langs {
			for _, key := range shortcutTexts {
				text, _, err := words.text(lang, key, shortcutArgs)
				if err != nil {
					return err
				}
				add(l, lang, shortcutKey(key), text)
			}
			phrase, translated, err := words.text(lang, "shortcutPhrase", shortcutArgs)
			if err != nil {
				return err
			}
			if strings.Count(phrase, intentApplicationName) != 1 || strings.Count(phrase, "${shortcut}") != 1 {
				return fmt.Errorf("%s: shortcutPhrase in %s names {shortcut} and {app} once each", shortcutCatalog.importPath, lang)
			}
			if !translated {
				phrase = neutralPhrases[0]
			}
			add(spoken, lang, shortcutKey("shortcutPhrase"), phrase)
			for _, neutral := range neutralPhrases {
				add(spoken, lang, neutral, neutral)
			}
		}
	}
	if err := l.write(resources, "Localizable.strings"); err != nil {
		return err
	}
	return spoken.write(resources, "AppShortcuts.strings")
}

// loadedCatalog is the app's catalogs, nil for an app without them.
func (p *project) loadedCatalog() (*catalog, error) {
	if p.I18n.Dir == "" || !hasCatalogs(p.I18n.Dir) {
		return nil, nil
	}
	c, ds := loadCatalog(p.I18n.Dir, p.I18n.Source)
	return c, ds.err()
}

// addIOSIntents puts what the system reads of the app's intents into an iOS bundle whose Info.plist and App Intents metadata are there already.
func addIOSIntents(ctx context.Context, p *project, app string) error {
	return p.addIntents(ctx, app, filepath.Join(app, "Info.plist"), app)
}

// addMacIntents is addIOSIntents for a macOS bundle.
func addMacIntents(ctx context.Context, p *project, app string) error {
	contents := filepath.Join(app, "Contents")
	return p.addIntents(ctx, app, filepath.Join(contents, "Info.plist"), filepath.Join(contents, "Resources"))
}

func (p *project) addIntents(ctx context.Context, app, info, resources string) error {
	metadata := filepath.Join(resources, appIntentsMetadata)
	if !p.hasIntents() {
		return nil
	}
	// A build without Xcode's tools left the intents of shortcuts out (buildsIntents).
	if _, err := os.Stat(metadata); os.IsNotExist(err) && len(p.Intents) == 0 {
		return nil
	}
	if err := p.writeIntentLocalizations(resources); err != nil {
		return err
	}
	if len(p.Shortcuts) == 0 && !slices.ContainsFunc(p.Intents, func(in projectcfg.Intent) bool { return len(in.Phrases) > 0 }) {
		return nil
	}
	tmp, err := os.MkdirTemp("", "nsgo-intents-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	err = run(ctx, "xcrun", "appintentsnltrainingprocessor", "--infoplist-path", info, "--temp-dir-path", tmp,
		"--bundle-id", p.ID, "--product-path", app, "--extracted-metadata-path", metadata, "--archive-ssu-assets")
	if err != nil {
		return fmt.Errorf("preparing the phrases of the intents for Siri: %w", err)
	}
	return nil
}
