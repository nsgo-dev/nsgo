package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// An iOS framework's host signs the app's widget extension with its own bundle ID, team and app group, which the tool cannot know. Xcode signs and provisions only what a target of the host makes, so <name>Widgets holds what fills an empty extension target in: the compiled extension of each platform without an Info.plist, the Info.plist and entitlements of the target, which name the host's values as build settings, and the script of its one build phase. This is how the tool's own signing project (iosWidgetsScript) signs the extension for devices.

// widgetGroupSetting is the build setting in which the host names its app group.
const widgetGroupSetting = "NSGO_APP_GROUP"

// The files of <name>Widgets beside each platform's Widgets.appex and the framework of Swift.
const (
	widgetsHostScript       = "copy-extension.sh"
	widgetsHostInfo         = "Widgets-Info.plist"
	widgetsHostEntitlements = "Widgets.entitlements"
	widgetsHostAppInfo      = "App-Info.plist"
)

// embedWidgetsScript fills the host's extension target in, named by Xcode's environment. Xcode processes the Info.plist and signs the bundle itself. For the simulator Xcode puts entitlements into the executable as it links, which this target never does, unless ENTITLEMENTS_DESTINATION has it sign with them; it then adds an application-identifier, which macOS refuses to run in an ad hoc signature, unless CODE_SIGN_INJECT_BASE_ENTITLEMENTS is off.
const embedWidgetsScript = `#!/bin/sh
# Made by nsgo build -embed: the only build phase of the host's widget extension target.
set -e
from="$(dirname "$0")/$PLATFORM_NAME/` + widgetsAppex + `"
if [ ! -d "$from" ]; then
	echo "error: the NSGo widgets are not built for $PLATFORM_NAME" >&2
	exit 1
fi
if [ -z "$` + widgetGroupSetting + `" ]; then
	echo "error: set the build setting ` + widgetGroupSetting + ` to the app group of the app and its widgets" >&2
	exit 1
fi
if [ "$PLATFORM_NAME" = iphonesimulator ] && [ "$ENTITLEMENTS_DESTINATION $CODE_SIGN_INJECT_BASE_ENTITLEMENTS" != "Signature NO" ]; then
	echo "error: for the simulator, set the build settings ENTITLEMENTS_DESTINATION to Signature and CODE_SIGN_INJECT_BASE_ENTITLEMENTS to NO, or the widgets do not start" >&2
	exit 1
fi
mkdir -p "$CODESIGNING_FOLDER_PATH"
for file in "$from"/*; do
	case "${file##*/}" in
	` + widgetsExec + `) cp "$file" "$CODESIGNING_FOLDER_PATH/$EXECUTABLE_NAME" ;;
	*) cp -R "$file" "$CODESIGNING_FOLDER_PATH/" ;;
	esac
done
chmod +x "$CODESIGNING_FOLDER_PATH/$EXECUTABLE_NAME"
`

// addEmbeddedWidgets writes <dir>/<name>Widgets, the widget extension and the library of Swift for the host of an iOS framework of slices, or removes it for an app without them.
func addEmbeddedWidgets(ctx context.Context, p *project, selected []appleEmbedSlice, dir, tmp string) error {
	out := filepath.Join(dir, p.Name+"Widgets")
	if err := os.RemoveAll(out); err != nil {
		return err
	}
	// WidgetKit's Mac Catalyst extensions are not built.
	selected = slices.DeleteFunc(slices.Clone(selected), func(sl appleEmbedSlice) bool { return sl.catalyst })
	if !p.iosExtension() || len(selected) == 0 {
		return nil
	}
	// The app's own App Intents, those of its shortcuts included, are its bundle's, which is the host's here.
	app := *p
	app.Intents, app.Shortcuts = nil, nil
	p = &app
	kit := []string{"-create-xcframework"}
	for _, sl := range selected {
		var exes, libs []string
		interfaces := map[string][]byte{}
		var first compiledWidgets
		for _, arch := range sl.archs {
			w, err := compileWidgets(ctx, p, widgetTarget{sdk: sl.sdk, triple: fmt.Sprintf(sl.target, clangArch(arch), iOS.minimum), ios: true, module: true})
			if err != nil {
				return err
			}
			if first.exe == "" {
				first = w
			}
			interfaces[clangArch(arch)+"-apple-ios"+strings.TrimPrefix(sl.target, "%s-apple-ios%s")+".swiftinterface"], err = os.ReadFile(w.swiftInterface)
			if err != nil {
				return err
			}
			exes, libs = append(exes, w.exe), append(libs, w.lib)
		}
		appex := filepath.Join(out, sl.sdk, widgetsAppex)
		// The metadata is the same for each architecture.
		if err := copyDir(first.exeIntents, filepath.Join(appex, appIntentsMetadata)); err != nil {
			return err
		}
		if err := run(ctx, "lipo", append([]string{"-create", "-output", filepath.Join(appex, widgetsExec)}, exes...)...); err != nil {
			return err
		}
		if err := p.writePrivacyManifest(appex); err != nil {
			return err
		}
		if err := p.writeWidgetLocalizations(appex); err != nil {
			return err
		}
		fw, err := writeFrameworkBundle(filepath.Join(tmp, "widgets", sl.sdk), widgetKit, p.ID+".widgetkit", "", iOS.minimum, sl.supportedPlatform, false)
		if err != nil {
			return err
		}
		if err := run(ctx, "lipo", append([]string{"-create", "-output", filepath.Join(fw, widgetKit)}, libs...)...); err != nil {
			return err
		}
		if err := copyDir(first.libIntents, filepath.Join(fw, appIntentsMetadata)); err != nil {
			return err
		}
		if err := writeDir(filepath.Join(fw, "Modules", widgetKit+".swiftmodule"), interfaces); err != nil {
			return err
		}
		if err := run(ctx, "codesign", "--force", "--sign", "-", fw); err != nil {
			return err
		}
		kit = append(kit, "-framework", fw)
	}
	if err := run(ctx, "xcodebuild", append(kit, "-output", filepath.Join(out, widgetKit+".xcframework"))...); err != nil {
		return err
	}
	return p.writeWidgetsHostFiles(out)
}

// writeWidgetsHostFiles writes what the host's targets read: every value of the host's own is a build setting.
func (p *project) writeWidgetsHostFiles(dir string) error {
	group := "$(" + widgetGroupSetting + ")"
	info, err := widgetsInfo(p, map[string]any{
		"CFBundleName":               "$(PRODUCT_NAME)",
		"CFBundleDisplayName":        "$(PRODUCT_NAME)",
		"CFBundleIdentifier":         "$(PRODUCT_BUNDLE_IDENTIFIER)",
		"CFBundleVersion":            "$(CURRENT_PROJECT_VERSION)",
		"CFBundleShortVersionString": "$(MARKETING_VERSION)",
		"CFBundleExecutable":         "$(EXECUTABLE_NAME)",
		widgetGroupKey:               group,
	})
	if err != nil {
		return err
	}
	// The app's entries are those of a package of its own (widgetPlist), with the host's group.
	host := map[string]any{widgetGroupKey: group}
	if p.LiveActivities.Enabled {
		host["NSSupportsLiveActivities"] = true
		if p.LiveActivities.FrequentUpdates {
			host["NSSupportsLiveActivitiesFrequentUpdates"] = true
		}
	}
	files := map[string][]byte{
		widgetsHostInfo:         info,
		widgetsHostAppInfo:      encodePlist(host),
		widgetsHostEntitlements: encodePlist(map[string]any{"com.apple.security.application-groups": []any{group}}),
	}
	if err := writeDir(dir, files); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, widgetsHostScript), []byte(embedWidgetsScript), 0o755)
}
