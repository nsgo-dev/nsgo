package main

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	projectcfg "github.com/nsgo-dev/nsgo/project"
)

// intentsProject has an intent that opens the app with a text, one that the app answers, and catalogs for the texts of the first.
func intentsProject(t *testing.T) *project {
	t.Helper()
	dir := t.TempDir()
	locales := filepath.Join(dir, "locales")
	writeFiles(t, locales, map[string]string{
		"en.yaml": "start: Start a task\nstartText: What should be done?\nstartPhrase: Start a task in {app}\n",
		"ja.yaml": "start: タスクを開始\nstartPhrase: \"{app}でタスクを開始\"\n",
	})
	p := &project{Dir: dir, Name: "Example", ID: "dev.example.app", Version: "1.0.0", Intents: []projectcfg.Intent{
		{ID: "start", Title: "start", Icon: "plus", Phrases: []string{"startPhrase", "New \"task\" in {app}"}, Link: "example://start?text={text}", Parameters: []projectcfg.IntentParameter{{Name: "text", Title: "startText"}}},
		{ID: "what-is-waiting", Title: "What is waiting", Description: "Says what waits for you.", Unlocked: true},
	}}
	p.I18n.Dir, p.I18n.Source = locales, "en"
	return p
}

func TestIntentsSwift(t *testing.T) {
	p := intentsProject(t)
	src, err := intentsSwift(p)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`static var title: LocalizedStringResource = "start"`,
		`@Parameter(title: "startText", requestValueDialog: "startText") var p_text: String`,
		`try openIntentLink("example://start?text={text}", ["text": p_text])`,
		`try await answerIntent("what-is-waiting", [:])`,
		`static var authenticationPolicy: IntentAuthenticationPolicy = .requiresAuthentication`,
		`static var description = IntentDescription("Says what waits for you.")`,
		`AppShortcut(intent: NSGoAppIntent_start(), phrases: ["Start a task in \(.applicationName)", "New \"task\" in \(.applicationName)"], shortTitle: "start", systemImageName: "plus")`,
	} {
		if !strings.Contains(src, want) {
			t.Errorf("no %s in\n%s", want, src)
		}
	}
	if strings.Count(src, "AppShortcut(") != 1 {
		t.Errorf("an intent without phrases is an App Shortcut:\n%s", src)
	}
	for _, phrase := range []string{"start", "unknown", "startNothing: Say it", "startTwice: \"{app} {app}\"", "startOther: \"{app} {name}\""} {
		key, _, isNew := strings.Cut(phrase, ":")
		if isNew {
			writeFiles(t, p.I18n.Dir, map[string]string{"en.yaml": phrase + "\n"})
		}
		p.Intents[0].Phrases = []string{key}
		if _, err := intentsSwift(p); err == nil {
			t.Errorf("takes the phrase %q", phrase)
		}
	}
}

// TestShortcutIntents checks that nsgo.yaml's shortcuts are one App Shortcut, which an app without them lacks.
func TestShortcutIntents(t *testing.T) {
	p := intentsProject(t)
	if src, err := intentsSwift(p); err != nil || strings.Contains(src, "NSGoOpenShortcut") {
		t.Errorf("an app without shortcuts has their intent: %v", err)
	}
	p.Intents = nil
	if p.hasIntents() || p.intentsPlist() != "" {
		t.Error("an app without intents and shortcuts has App Intents")
	}
	p.Shortcuts = []projectcfg.Shortcut{{ID: "new", Title: `New "note"`, Icon: "plus", Link: "https://example.dev/new"}, {ID: "find", Title: "Find", Subtitle: "Any note", Link: "example://find"}}
	src, err := intentsSwift(p)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`NSGoShortcut(id: "new", title: "New \"note\"", subtitle: "", icon: "plus", link: "https://example.dev/new")`,
		`NSGoShortcut(id: "find", title: "Find", subtitle: "Any note", icon: "", link: "example://find")`,
		`AppShortcut(intent: NSGoOpenShortcut(), phrases: ["\(\.$shortcut) \(.applicationName)", `,
	} {
		if !strings.Contains(src, want) {
			t.Errorf("no %s in\n%s", want, src)
		}
	}
	if !strings.Contains(p.intentsPlist(), intentsKey) {
		t.Error("the app does not load its intents")
	}
	writeFiles(t, p.I18n.Dir, map[string]string{"fr.yaml": "start: Commencer\n", "zh-TW.yaml": "start: 開始\n"})
	app := t.TempDir()
	if err := p.writeIntentLocalizations(app); err != nil {
		t.Fatal(err)
	}
	for file, want := range map[string]string{
		"fr.lproj/Localizable.strings":     `"Open Quick Action" = "Open Quick Action";`,
		"en.lproj/AppShortcuts.strings":    `"${shortcut} in ${applicationName}" = "${shortcut} in ${applicationName}";`,
		"fr.lproj/AppShortcuts.strings":    `"${shortcut} in ${applicationName}" = "${shortcut} ${applicationName}";`,
		"ja.lproj/AppShortcuts.strings":    `"${shortcut} in ${applicationName}" = "${applicationName}で${shortcut}";`,
		"ja.lproj/Localizable.strings":     `"Open Quick Action" = "クイックアクションを開く";`,
		"zh-TW.lproj/Localizable.strings":  `"Quick Action" = "快速動作";`,
		"zh-TW.lproj/AppShortcuts.strings": `"${applicationName} ${shortcut}" = "${applicationName} ${shortcut}";`,
	} {
		if got, err := os.ReadFile(filepath.Join(app, filepath.FromSlash(file))); err != nil || !strings.Contains(string(got), want) {
			t.Errorf("%s = %q, %v, want %s", file, got, err, want)
		}
	}
	clip := *p
	clip.AppClip = &projectcfg.AppClip{Name: "Clip", ID: "dev.example.app.Clip"}
	if clip.clipProject().hasIntents() || macTestProject(p, true).hasIntents() {
		t.Error("an App Clip or a test's host has the intents of shortcuts")
	}
}

// TestShortcutIntentsFollowTheAppsCatalogs checks that an app adds languages to the words of the intent of shortcuts and replaces NSGo's, its phrase to Siri included, which stays neutral in a language without one.
func TestShortcutIntentsFollowTheAppsCatalogs(t *testing.T) {
	supply := "\n" + shortcutCatalog.importPath + ":\n"
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"en.yaml":    "hi: Hi" + supply + "  openQuickAction: Open a Shortcut\n  shortcutPhrase: \"Open {shortcut} with {app}\"\n",
		"ja.yaml":    "hi: やあ" + supply + "  quickAction: 項目\n",
		"de.yaml":    "hi: Hallo" + supply + "  openShortcut: \"{shortcut} öffnen\"\n  shortcutPhrase: \"{shortcut} in {app} öffnen\"\n",
		"de-AT.yaml": "hi: Servus\n",
		"ko.yaml":    "hi: 안녕" + supply + "  quickAction: 빠른 동작\n",
	})
	p := &project{Name: "Example", ID: "dev.example.app", Shortcuts: []projectcfg.Shortcut{{ID: "new", Title: "New", Link: "example://new"}}}
	p.I18n.Dir, p.I18n.Source = dir, "en"
	app := t.TempDir()
	if err := p.writeIntentLocalizations(app); err != nil {
		t.Fatal(err)
	}
	for file, want := range map[string][]string{
		"en.lproj/Localizable.strings":     {`"Quick Action" = "Quick Action";`, `"Open Quick Action" = "Open a Shortcut";`, `"Open ${shortcut}" = "Open ${shortcut}";`},
		"en.lproj/AppShortcuts.strings":    {`"${shortcut} in ${applicationName}" = "Open ${shortcut} with ${applicationName}";`},
		"ja.lproj/Localizable.strings":     {`"Quick Action" = "項目";`, `"Open Quick Action" = "クイックアクションを開く";`},
		"ja.lproj/AppShortcuts.strings":    {`"${shortcut} in ${applicationName}" = "${applicationName}で${shortcut}";`},
		"de.lproj/Localizable.strings":     {`"Open ${shortcut}" = "${shortcut} öffnen";`},
		"de.lproj/AppShortcuts.strings":    {`"${shortcut} in ${applicationName}" = "${shortcut} in ${applicationName} öffnen";`, `"${shortcut} ${applicationName}" = "${shortcut} ${applicationName}";`},
		"de-AT.lproj/AppShortcuts.strings": {`"${shortcut} in ${applicationName}" = "${shortcut} in ${applicationName} öffnen";`},
		"ko.lproj/Localizable.strings":     {`"Quick Action" = "빠른 동작";`, `"Open Quick Action" = "Open a Shortcut";`},
		"ko.lproj/AppShortcuts.strings":    {`"${shortcut} in ${applicationName}" = "${shortcut} ${applicationName}";`, `"${applicationName} ${shortcut}" = "${applicationName} ${shortcut}";`},
	} {
		got, err := os.ReadFile(filepath.Join(app, filepath.FromSlash(file)))
		if err != nil {
			t.Error(err)
		}
		for _, line := range want {
			if !strings.Contains(string(got), line) {
				t.Errorf("%s lacks %s:\n%s", file, line, got)
			}
		}
	}
	for _, phrase := range []string{"{shortcut}", "{app}", "{shortcut} {shortcut} {app}", "{app} {name}"} {
		writeFiles(t, dir, map[string]string{"de.yaml": "hi: Hallo" + supply + "  shortcutPhrase: \"" + phrase + "\"\n"})
		if p.writeIntentLocalizations(t.TempDir()) == nil {
			t.Errorf("takes the phrase %q", phrase)
		}
	}
}

// TestShortcutIntentsMatchWidgetLocales holds the tool's mirror to widget/locales, and Shortcuts.swift's English to the keys the tool writes.
func TestShortcutIntentsMatchWidgetLocales(t *testing.T) {
	testNativeCatalog(t, shortcutCatalog, append(slices.Clone(shortcutTexts), "shortcutPhrase"))
	swift, err := os.ReadFile(filepath.Join("widgets", "Shortcuts.swift"))
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range shortcutTexts {
		if text := strings.ReplaceAll(shortcutKey(key), "${shortcut}", `\(\.$shortcut)`); !strings.Contains(string(swift), `"`+text+`"`) {
			t.Errorf("Shortcuts.swift does not say %s as %q", key, text)
		}
	}
}

// TestShortcutsWithoutXcode checks that an app whose shortcuts alone want App Intents builds with a warning where Xcode's tools are missing, and one with intents fails.
func TestShortcutsWithoutXcode(t *testing.T) {
	ctx := context.WithValue(t.Context(), processRunnerKey{}, processRunner(func(context.Context, processCommand) ([]byte, error) { return nil, errors.New("no Xcode") }))
	p, app := intentsProject(t), t.TempDir()
	if addMacWidgets(ctx, p, app, "arm64") == nil || addIOSWidgets(ctx, p, app, true) == nil {
		t.Error("the intents were left out without an error")
	}
	p.Intents, p.Shortcuts = nil, []projectcfg.Shortcut{{ID: "new", Title: "New", Link: "example://new"}}
	for target, add := range map[string][]func() error{
		"macOS": {func() error { return addMacWidgets(ctx, p, app, "arm64") }, func() error { return addMacIntents(ctx, p, app) }},
		"iOS":   {func() error { return addIOSWidgets(ctx, p, app, true) }, func() error { return addIOSIntents(ctx, p, app) }},
	} {
		said := captureStderr(t, func() {
			for _, add := range add {
				if err := add(); err != nil {
					t.Errorf("%s: %v", target, err)
				}
			}
		})
		if strings.Count(said, "the shortcuts are left out of Siri, the Shortcuts app and Spotlight, whose App Intents need Xcode") != 1 {
			t.Errorf("%s does not warn once: %q", target, said)
		}
	}
	if files, _ := os.ReadDir(app); len(files) != 0 {
		t.Errorf("the app got %v", files)
	}
}

func TestIntentLocalizations(t *testing.T) {
	p, app := intentsProject(t), t.TempDir()
	if err := p.writeIntentLocalizations(app); err != nil {
		t.Fatal(err)
	}
	for file, want := range map[string]string{
		"en.lproj/Localizable.strings":  "\"start\" = \"Start a task\";\n\"startText\" = \"What should be done?\";\n",
		"ja.lproj/Localizable.strings":  "\"start\" = \"タスクを開始\";\n\"startText\" = \"What should be done?\";\n",
		"en.lproj/AppShortcuts.strings": "\"Start a task in ${applicationName}\" = \"Start a task in ${applicationName}\";\n",
		"ja.lproj/AppShortcuts.strings": "\"Start a task in ${applicationName}\" = \"${applicationName}でタスクを開始\";\n",
	} {
		if got, err := os.ReadFile(filepath.Join(app, filepath.FromSlash(file))); err != nil || string(got) != want {
			t.Errorf("%s = %q, %v, want %q", file, got, err, want)
		}
	}
}

// TestIntentsCompile compiles the library of an app with intents and no widgets, whose metadata names the intents and the phrases.
func TestIntentsCompile(t *testing.T) {
	if runtime.GOOS != "darwin" || exec.Command("xcrun", "--sdk", "iphonesimulator", "--find", "swiftc").Run() != nil {
		t.Skip("needs Xcode")
	}
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // os.UserCacheDir reads it on macOS
	p := intentsProject(t)
	p.Shortcuts = []projectcfg.Shortcut{{ID: "new", Title: "New note", Icon: "plus", Link: "example://new"}}
	w, err := compileWidgets(t.Context(), p, iosWidgetTarget(true))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(w.exe); err == nil {
		t.Error("an app with intents alone has a widget extension")
	}
	out, err := exec.Command("nm", "-gU", w.lib).Output()
	for _, sym := range []string{"_nsgo_intent_listen", "_nsgo_intent_answer", "_nsgo_intent_links", "_nsgo_shortcuts_set"} {
		if err != nil || !strings.Contains(string(out), sym) {
			t.Errorf("the library exports no %s: %v", sym, err)
		}
	}
	info := encodePlist(map[string]any{"CFBundleIdentifier": p.ID, "CFBundleName": p.Name, "CFBundleDisplayName": p.Name, "CFBundleDevelopmentRegion": "en"})
	app := t.TempDir()
	if err := addIOSWidgets(t.Context(), p, app, true); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(app, "Info.plist"), info, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := addIOSIntents(t.Context(), p, app); err != nil {
		t.Fatal(err)
	}
	checkIntentsBundle(t, app)
	if _, err := os.Stat(iosWidgetsAppex(app)); err == nil {
		t.Error("the app got a widget extension")
	}

	mac := filepath.Join(t.TempDir(), "Example.app")
	if err := addMacWidgets(t.Context(), p, mac, runtime.GOARCH); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(mac, "Contents", "Info.plist"), info, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := addMacIntents(t.Context(), p, mac); err != nil {
		t.Fatal(err)
	}
	checkIntentsBundle(t, filepath.Join(mac, "Contents", "Resources"))
	if _, err := os.Stat(macWidgetsAppex(mac)); err == nil {
		t.Error("the macOS app got a widget extension")
	}
	if _, err := os.Stat(filepath.Join(mac, "Contents", "Frameworks", widgetKitDylib)); err != nil {
		t.Error(err)
	}
}

// TestWidgetsWithIntentsCompile compiles an app with widgets, intents and shortcuts, whose library has the types of all three, as the app's bundle holds one module's metadata, and whose extension has none of the app's own intents. An app with the widgets alone has neither.
func TestWidgetsWithIntentsCompile(t *testing.T) {
	if runtime.GOOS != "darwin" || exec.Command("xcrun", "--sdk", "iphonesimulator", "--find", "swiftc").Run() != nil {
		t.Skip("needs Xcode")
	}
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // os.UserCacheDir reads it on macOS
	both := intentsProject(t)
	both.Shortcuts = []projectcfg.Shortcut{{ID: "new", Title: "New note", Icon: "plus", Link: "example://new"}}
	both.Widgets = []widgetKind{{Kind: "counter"}, {Kind: "cluster", Parameters: []widgetParameter{{Name: "cluster"}}}}
	widgets := *both
	widgets.Intents, widgets.Shortcuts = nil, nil
	widgetTypes := []string{`"NSGoActionIntent"`, `"NSGoIntent1"`}
	appTypes := []string{`"NSGoAppIntent_start"`, `"NSGoOpenShortcut"`}
	check := func(what, metadata string, has, lacks []string) {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(metadata, "extract.actionsdata"))
		if err != nil {
			t.Error(err)
		}
		for _, name := range has {
			if !strings.Contains(string(data), name) {
				t.Errorf("%s lacks %s", what, name)
			}
		}
		for _, name := range lacks {
			if strings.Contains(string(data), name) {
				t.Errorf("%s has %s", what, name)
			}
		}
	}
	for _, target := range []widgetTarget{macWidgetTarget(runtime.GOARCH), iosWidgetTarget(true)} {
		w, err := compileWidgets(t.Context(), &widgets, target)
		if err != nil {
			t.Fatal(err)
		}
		check(target.sdk+"'s library of widgets alone", w.libIntents, widgetTypes, appTypes)
		if w, err = compileWidgets(t.Context(), both, target); err != nil {
			t.Fatal(err)
		}
		check(target.sdk+"'s library", w.libIntents, slices.Concat(widgetTypes, appTypes), nil)
		check(target.sdk+"'s extension", w.exeIntents, widgetTypes, appTypes)
		out, err := exec.Command("nm", "-gU", w.lib).Output()
		for _, sym := range []string{"_nsgo_widgets_reload", "_nsgo_widgets_placed", "_nsgo_activity_listen", "_nsgo_intent_listen", "_nsgo_intent_links", "_nsgo_shortcuts_set"} {
			if err != nil || !strings.Contains(string(out), sym) {
				t.Errorf("the %s library exports no %s: %v", target.sdk, sym, err)
			}
		}
	}

	info := encodePlist(map[string]any{"CFBundleIdentifier": both.ID, "CFBundleName": both.Name, "CFBundleDisplayName": both.Name, "CFBundleDevelopmentRegion": "en"})
	mac := filepath.Join(t.TempDir(), "Example.app")
	if err := addMacWidgets(t.Context(), both, mac, runtime.GOARCH); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(mac, "Contents", "Info.plist"), info, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := addMacIntents(t.Context(), both, mac); err != nil {
		t.Fatal(err)
	}
	checkIntentsBundle(t, filepath.Join(mac, "Contents", "Resources"))
	check("the macOS app", filepath.Join(mac, "Contents", "Resources", appIntentsMetadata), widgetTypes, nil)
	check("the macOS extension", filepath.Join(macWidgetsAppex(mac), "Contents", "Resources", appIntentsMetadata), widgetTypes, appTypes)
	ios := t.TempDir()
	if err := addIOSWidgets(t.Context(), both, ios, true); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(ios, "Info.plist"), info, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := addIOSIntents(t.Context(), both, ios); err != nil {
		t.Fatal(err)
	}
	checkIntentsBundle(t, ios)
	check("the iOS extension", filepath.Join(iosWidgetsAppex(ios), appIntentsMetadata), widgetTypes, appTypes)
}

// checkIntentsBundle checks the metadata and Siri's phrases of intentsProject's intents and a shortcut in a bundle's resources.
func checkIntentsBundle(t *testing.T, resources string) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(resources, appIntentsMetadata, "extract.actionsdata"))
	for _, want := range []string{"NSGoAppIntent_start", "NSGoOpenShortcut", "${shortcut} in ${applicationName}", "NSGoAppIntent_what_his_hwaiting", "NSGoActionIntent", "Start a task in ${applicationName}"} {
		if err != nil || !strings.Contains(string(data), want) {
			t.Errorf("the app's metadata lacks %s: %v", want, err)
		}
	}
	entries, _ := os.ReadDir(filepath.Join(resources, appIntentsMetadata))
	if !slices.ContainsFunc(entries, func(e os.DirEntry) bool {
		return strings.Contains(e.Name(), "nlu") || strings.Contains(e.Name(), "ssu")
	}) {
		t.Errorf("no phrases were prepared for Siri: %v", entries)
	}
}
