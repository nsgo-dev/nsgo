package main

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/fullmatrix"
	projectcfg "github.com/nsgo-dev/nsgo/project"
)

// embedWidgetsProject has every kind of thing an extension carries: a kind with localized texts and parameters, and Live Activities.
func embedWidgetsProject(t *testing.T) *project {
	t.Helper()
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{"locales/en.yaml": "widgetName: Counter\n", "locales/de.yaml": "widgetName: Zähler\n"})
	p := &project{Name: "Counter", ID: "dev.example.counter", Version: "0.1.0", Dir: dir,
		Widgets:        []widgetKind{{Kind: "counter", Name: "widgetName"}, {Kind: "cluster", Parameters: []widgetParameter{{Name: "cluster"}}}},
		LiveActivities: liveActivities{Enabled: true}}
	p.I18n.Dir, p.I18n.Source = filepath.Join(dir, "locales"), "en"
	// os.UserCacheDir reads HOME on macOS.
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	return p
}

// fakeWidgetTools stands in for Xcode's tools, each writing the output it is asked for.
func fakeWidgetTools(t *testing.T, calls *[]string) context.Context {
	return withProcessRunner(t, func(_ context.Context, cmd processCommand) ([]byte, error) {
		*calls = append(*calls, cmd.name+" "+strings.Join(cmd.args, " "))
		file, data := "", "binary"
		switch {
		case cmd.name == "lipo":
			file = actoolArg(cmd.args, "-output")
		case cmd.name == "xcodebuild" && cmd.args[0] == "-create-xcframework":
			out := actoolArg(cmd.args, "-output")
			for i, arg := range cmd.args {
				if arg == "-framework" {
					if err := copyDir(cmd.args[i+1], filepath.Join(out, filepath.Base(filepath.Dir(cmd.args[i+1])))); err != nil {
						return nil, err
					}
				}
			}
			file = filepath.Join(out, "Info.plist")
		case cmd.name == "xcrun" && slices.Contains(cmd.args, "appintentsmetadataprocessor"):
			file, data = filepath.Join(actoolArg(cmd.args, "--output"), appIntentsMetadata, "extract.actionsdata"), actoolArg(cmd.args, "--module-name")
		case cmd.name == "xcrun" && slices.Contains(cmd.args, "-o"):
			file = actoolArg(cmd.args, "-o")
			if interfaceFile := actoolArg(cmd.args, "-emit-module-interface-path"); interfaceFile != "" {
				if err := os.WriteFile(interfaceFile, []byte("interface"), 0o644); err != nil {
					return nil, err
				}
			}
		default:
			return []byte("/fake/usr/bin/tool 1\n"), nil
		}
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			return nil, err
		}
		return nil, os.WriteFile(file, []byte(data), 0o755)
	})
}

// TestEmbedWidgets checks what -embed gives an iOS host of the app's widgets: each platform's extension, and nothing that names the app in place of the host.
func TestEmbedWidgets(t *testing.T) {
	p := embedWidgetsProject(t)
	// The host has neither, as Siri would name them as its own.
	p.Intents = []projectcfg.Intent{{ID: "count", Title: "Count"}}
	p.Shortcuts = []projectcfg.Shortcut{{ID: "new", Title: "New", Link: "counter://new"}}
	var calls []string
	ctx := fakeWidgetTools(t, &calls)
	dir := t.TempDir()
	if err := addEmbeddedWidgets(ctx, p, iosSlices, dir, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "CounterWidgets")
	for _, f := range []string{
		"iphoneos/Widgets.appex/Widgets", "iphonesimulator/Widgets.appex/Widgets",
		"iphoneos/Widgets.appex/PrivacyInfo.xcprivacy", "iphoneos/Widgets.appex/de.lproj/Localizable.strings",
		"NSGoWidgetKit.xcframework/Info.plist",
		"NSGoWidgetKit.xcframework/iphoneos/Modules/NSGoWidgetKit.swiftmodule/arm64-apple-ios.swiftinterface",
		"NSGoWidgetKit.xcframework/iphonesimulator/Modules/NSGoWidgetKit.swiftmodule/x86_64-apple-ios-simulator.swiftinterface",
	} {
		if _, err := os.Stat(filepath.Join(out, filepath.FromSlash(f))); err != nil {
			t.Error(err)
		}
	}
	// The extension's intents and those of the library, which run in the app, are of their own modules.
	for path, module := range map[string]string{"iphoneos/Widgets.appex": "NSGoWidgets", "iphonesimulator/Widgets.appex": "NSGoWidgets", "NSGoWidgetKit.xcframework/iphoneos": widgetKit} {
		if data, err := os.ReadFile(filepath.Join(out, path, appIntentsMetadata, "extract.actionsdata")); err != nil || string(data) != module {
			t.Errorf("%s has the App Intents metadata of %q, %v, want %s", path, data, err, module)
		}
	}
	// An Info.plist beside the executable would bring the app's identity into the host's extension.
	if found, _ := filepath.Glob(filepath.Join(out, "*", widgetsAppex, "Info.plist")); len(found) > 0 {
		t.Errorf("the extensions carry an Info.plist of their own: %v", found)
	}
	all := strings.Join(calls, "\n")
	for _, triple := range []string{"arm64-apple-ios15.0 ", "arm64-apple-ios15.0-simulator ", "x86_64-apple-ios15.0-simulator "} {
		if !strings.Contains(all, "swiftc -target "+triple) {
			t.Errorf("compiled nothing for %s", triple)
		}
	}
	for _, file := range []string{"Intents.swift", "AppIntents.swift", "Shortcuts.swift"} {
		if strings.Contains(all, "/"+file) {
			t.Errorf("compiled the app's %s for the host", file)
		}
	}
	if strings.Contains(all, "macabi") {
		t.Error("compiled the widgets for Mac Catalyst")
	}

	group := "$(NSGO_APP_GROUP)"
	info := readPlist(t, filepath.Join(out, widgetsHostInfo))
	for key, want := range map[string]any{
		"CFBundleIdentifier": "$(PRODUCT_BUNDLE_IDENTIFIER)", "CFBundleExecutable": "$(EXECUTABLE_NAME)",
		"CFBundleVersion": "$(CURRENT_PROJECT_VERSION)", "CFBundleShortVersionString": "$(MARKETING_VERSION)",
		widgetGroupKey: group, "CFBundleDevelopmentRegion": "en",
	} {
		if info[key] != want {
			t.Errorf("the extension's %s = %v, want %v", key, info[key], want)
		}
	}
	if app := readPlist(t, filepath.Join(out, widgetsHostAppInfo)); app[widgetGroupKey] != group || app["NSSupportsLiveActivities"] != true || len(app) != 2 {
		t.Errorf("the app's entries = %v", app)
	}
	ents := readPlist(t, filepath.Join(out, widgetsHostEntitlements))
	if groups, _ := ents["com.apple.security.application-groups"].([]any); !slices.Equal(groups, []any{group}) {
		t.Errorf("the entitlements = %v", ents)
	}
	err := filepath.WalkDir(out, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		if data, err := os.ReadFile(path); err != nil || bytes.Contains(data, []byte(p.ID)) && !strings.Contains(path, widgetKit) {
			t.Errorf("%s names %s, which is not the host's: %v", path, p.ID, err)
		}
		return nil
	})
	if err != nil {
		t.Error(err)
	}

	// -slices leaves the others out, and an app without widgets what an earlier build wrote.
	device, err := selectEmbedSlices(iosSlices, []string{"device"})
	if err != nil {
		t.Fatal(err)
	}
	if err := addEmbeddedWidgets(ctx, p, device, dir, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(out, "iphonesimulator")); !os.IsNotExist(err) {
		t.Errorf("a device build kept the simulator's extension: %v", err)
	}
	p.Widgets, p.LiveActivities.Enabled = nil, false
	if err := addEmbeddedWidgets(ctx, p, iosSlices, dir, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Errorf("an app without widgets left %s: %v", out, err)
	}
}

// TestEmbedWidgetsScript runs the build phase as Xcode does, in a target named by the host.
func TestEmbedWidgetsScript(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("needs sh, as Xcode runs it")
	}
	dir := filepath.Join(t.TempDir(), "with space")
	writeFiles(t, dir, map[string]string{
		widgetsHostScript:                                     embedWidgetsScript,
		"iphoneos/Widgets.appex/Widgets":                      "binary",
		"iphonesimulator/Widgets.appex/Widgets":               "binary",
		"iphoneos/Widgets.appex/de.lproj/Localizable.strings": "strings",
	})
	product := filepath.Join(t.TempDir(), "Host Widgets.appex")
	script := func(platform, group string, more ...string) (string, error) {
		cmd := exec.Command("/bin/sh", filepath.Join(dir, widgetsHostScript))
		cmd.Env = append(os.Environ(), "PLATFORM_NAME="+platform, widgetGroupSetting+"="+group, "CODESIGNING_FOLDER_PATH="+product, "EXECUTABLE_NAME=Host Widgets")
		cmd.Env = append(cmd.Env, more...)
		out, err := cmd.CombinedOutput()
		return string(out), err
	}
	if out, err := script("iphoneos", ""); err == nil || !strings.Contains(out, "error: set the build setting NSGO_APP_GROUP") {
		t.Errorf("without an app group: %v, %s", err, out)
	}
	if out, err := script("macosx", "group.host"); err == nil || !strings.Contains(out, "error: the NSGo widgets are not built for macosx") {
		t.Errorf("for Mac Catalyst: %v, %s", err, out)
	}
	if out, err := script("iphonesimulator", "group.host", "ENTITLEMENTS_DESTINATION=Signature", "CODE_SIGN_INJECT_BASE_ENTITLEMENTS=YES"); err == nil || !strings.Contains(out, "error: for the simulator, set the build settings ENTITLEMENTS_DESTINATION") {
		t.Errorf("with entitlements the simulator refuses: %v, %s", err, out)
	}
	if out, err := script("iphonesimulator", "group.host", "ENTITLEMENTS_DESTINATION=Signature", "CODE_SIGN_INJECT_BASE_ENTITLEMENTS=NO"); err != nil {
		t.Errorf("for the simulator: %v, %s", err, out)
	}
	if out, err := script("iphoneos", "group.host"); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	if info, err := os.Stat(filepath.Join(product, "Host Widgets")); err != nil || info.Mode()&0o111 == 0 {
		t.Errorf("the executable has not the target's name: %v, %v", info, err)
	}
	if _, err := os.Stat(filepath.Join(product, "de.lproj", "Localizable.strings")); err != nil {
		t.Error(err)
	}
	if _, err := os.Stat(filepath.Join(product, widgetsExec)); !os.IsNotExist(err) {
		t.Errorf("the executable is there twice: %v", err)
	}
}

// TestEmbedWidgetsXcodeBuild builds testdata/embedwidgets, a host's Xcode project, with the widgets of an app, for the simulator signed ad hoc and for devices unsigned, which takes an account's profiles.
func TestEmbedWidgetsXcodeBuild(t *testing.T) {
	fullmatrix.Needs(t, "ios/arm64")
	if runtime.GOOS != "darwin" {
		t.Skip("needs Xcode")
	}
	for _, sdk := range []string{"iphoneos", "iphonesimulator"} {
		if err := exec.Command("xcrun", "--sdk", sdk, "--show-sdk-path").Run(); err != nil {
			t.Skipf("needs the %s SDK", sdk)
		}
	}
	p := embedWidgetsProject(t)
	dir := t.TempDir()
	if err := copyDir(filepath.Join("testdata", "embedwidgets"), dir); err != nil {
		t.Fatal(err)
	}
	slices, err := selectEmbedSlices(iosSlices, []string{"device", "simulator"})
	if err != nil {
		t.Fatal(err)
	}
	if err := addEmbeddedWidgets(t.Context(), p, slices, dir, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		sdk, archs string
		args       []string
	}{{"iphonesimulator", "x86_64 arm64", nil}, {"iphoneos", "arm64", []string{"CODE_SIGNING_ALLOWED=NO"}}} {
		t.Run(c.sdk, func(t *testing.T) {
			build := t.TempDir()
			args := append([]string{"-project", filepath.Join(dir, "Host.xcodeproj"), "-target", "Host", "-configuration", "Release", "-sdk", c.sdk,
				"ONLY_ACTIVE_ARCH=NO", "INFOPLIST_OUTPUT_FORMAT=xml", "SYMROOT=" + filepath.Join(build, "products"), "OBJROOT=" + filepath.Join(build, "obj")}, c.args...)
			if err := runXcodebuild(t.Context(), append(args, "build")...); err != nil {
				t.Fatal(err)
			}
			app := filepath.Join(build, "products", "Release-"+c.sdk, "Host.app")
			appex := filepath.Join(app, "PlugIns", "HostWidgets.appex")
			info := readPlist(t, filepath.Join(appex, "Info.plist"))
			for key, want := range map[string]any{
				"CFBundleIdentifier": "com.example.host.widgets", "CFBundleExecutable": "HostWidgets", "CFBundleVersion": "7",
				"CFBundleShortVersionString": "3.2", "MinimumOSVersion": "16.0", "DTPlatformName": c.sdk, widgetGroupKey: "group.com.example.host",
			} {
				if info[key] != want {
					t.Errorf("the extension's %s = %v, want %v", key, info[key], want)
				}
			}
			if got := readPlist(t, filepath.Join(app, "Info.plist")); got[widgetGroupKey] != "group.com.example.host" || got["NSSupportsLiveActivities"] != true {
				t.Errorf("the app's Info.plist lacks its entries: %v", got)
			}
			for _, binary := range []string{filepath.Join(appex, "HostWidgets"), filepath.Join(app, "Frameworks", widgetKit+".framework", widgetKit)} {
				if got, err := output(t.Context(), "lipo", "-archs", binary); err != nil || got != c.archs {
					t.Errorf("%s is for %q, %v, want %q", binary, got, err, c.archs)
				}
			}
			for _, bundle := range []string{filepath.Join(app, "Frameworks", widgetKit+".framework"), appex} {
				data, err := os.ReadFile(filepath.Join(bundle, appIntentsMetadata, "extract.actionsdata"))
				if err != nil || !bytes.Contains(data, []byte("NSGoActionIntent")) {
					t.Errorf("%s lacks the buttons' intent: %v", bundle, err)
				}
			}
			// Without the host's package the system runs the buttons' intent in the extension, where it does nothing.
			if data, err := os.ReadFile(filepath.Join(app, appIntentsMetadata, "extract.packagedata")); err != nil || !bytes.Contains(data, []byte("NSGoWidgetKit")) {
				t.Errorf("the app includes no intents of the widgets' buttons: %s, %v", data, err)
			}
			if c.sdk != "iphonesimulator" {
				return
			}
			if err := run(t.Context(), "codesign", "--verify", "--deep", "--strict", app); err != nil {
				t.Error(err)
			}
			for _, bundle := range []string{app, appex} {
				if ents, err := entitlementsOf(t.Context(), bundle); err != nil || !strings.Contains(ents, "group.com.example.host") {
					t.Errorf("%s is signed without the app group: %s, %v", bundle, ents, err)
				}
			}
			// macOS refuses to start an extension whose ad hoc signature claims one.
			if signed, err := output(t.Context(), "codesign", "-d", "--entitlements", "-", "--xml", appex); err != nil || strings.Contains(signed, "application-identifier") {
				t.Errorf("the simulator cannot start the extension signed with %s, %v", signed, err)
			}
		})
	}
}

// entitlementsOf reads a simulator bundle's entitlements, from its signature or where Xcode links them.
func entitlementsOf(ctx context.Context, bundle string) (string, error) {
	signed, err := output(ctx, "codesign", "-d", "--entitlements", "-", "--xml", bundle)
	if err != nil {
		return "", err
	}
	linked, err := os.ReadFile(filepath.Join(bundle, strings.TrimSuffix(filepath.Base(bundle), filepath.Ext(bundle))))
	if err != nil {
		return "", err
	}
	// The section __TEXT,__entitlements is a property list.
	if _, after, ok := bytes.Cut(linked, []byte("<key>com.apple.security.application-groups</key>")); ok {
		signed += string(after[:min(len(after), 200)])
	}
	return signed, nil
}
