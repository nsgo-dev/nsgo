package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/fullmatrix"
	projectcfg "github.com/nsgo-dev/nsgo/project"
)

func TestSelectEmbedIntents(t *testing.T) {
	declared := []projectcfg.Intent{
		{ID: "start", Title: "Start"},
		{ID: "what-is-waiting", Title: "What is waiting"},
		{ID: "clear", Title: "Clear"},
	}
	idsOf := func(list []projectcfg.Intent) []string {
		out := make([]string, len(list))
		for i, in := range list {
			out[i] = in.ID
		}
		return out
	}
	for _, tc := range []struct {
		name  string
		names []string
		want  []string
	}{
		{"all by default", nil, []string{"start", "what-is-waiting", "clear"}},
		{"subset keeps declared order and deduplicates", []string{"clear", "start", "clear"}, []string{"start", "clear"}},
		{"none omits intents", []string{"none"}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := selectEmbedIntents(declared, tc.names)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(idsOf(got), tc.want) {
				t.Errorf("selectEmbedIntents(%v) = %v, want %v", tc.names, idsOf(got), tc.want)
			}
		})
	}
	// An intent literally named "none" is still selectable when declared.
	withNone := append(slices.Clone(declared), projectcfg.Intent{ID: "none", Title: "None"})
	got, err := selectEmbedIntents(withNone, []string{"none"})
	if err != nil || !slices.Equal(idsOf(got), []string{"none"}) {
		t.Errorf("selectEmbedIntents(withNone, [none]) = %v, %v", idsOf(got), err)
	}
	// "none" when nothing is declared succeeds as empty.
	if got, err := selectEmbedIntents(nil, []string{"none"}); err != nil || len(got) != 0 {
		t.Errorf("selectEmbedIntents(nil, [none]) = %v, %v", got, err)
	}
	if _, err := selectEmbedIntents(nil, []string{"start"}); err == nil || !strings.Contains(err.Error(), "declares no intents") {
		t.Errorf("selectEmbedIntents(nil, [start]) = %v, want error", err)
	}
	if _, err := selectEmbedIntents(declared, []string{"missing"}); err == nil || !strings.Contains(err.Error(), "what-is-waiting") {
		t.Errorf("selectEmbedIntents(declared, [missing]) = %v, want error naming declared ids", err)
	}
	if _, err := selectEmbedIntents(declared, []string{"none", "start"}); err == nil {
		t.Error("selectEmbedIntents(declared, [none, start]) succeeded, want error")
	}
}

func TestIntentsFlagNeedsIOSEmbed(t *testing.T) {
	for _, tc := range []struct {
		embed  bool
		target string
		want   string
	}{
		{false, "ios", "-intents needs -embed"},
		{true, "tvos", "-intents needs an ios target"},
		{true, "android_arm64", "-intents needs an ios target"},
	} {
		p := &project{Name: "Sample", ID: "dev.nsgo.sample", Version: "1.0.0"}
		p.Build.Targets = []string{tc.target}
		p.buildEmbed, p.buildIntents = tc.embed, []string{"start"}
		if err := buildAll(t.Context(), p); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("buildAll(-embed=%v, %s) = %v, want %q", tc.embed, tc.target, err, tc.want)
		}
	}
}

// TestEmbedIntents checks the local Swift package emitted for an embedded iOS
// app's App Intents: public AppIntent types, NSGoAppIntents AppIntentsPackage,
// no AppShortcutsProvider, localized strings in a dedicated NSGoIntents table,
// subset filtering, and removal when omitted.
func TestEmbedIntents(t *testing.T) {
	p := intentsProject(t)
	dir := t.TempDir()
	if err := addEmbeddedIntents(p, p.Intents, dir); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "ExampleIntents")
	manifest, err := os.ReadFile(filepath.Join(out, "Package.swift"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`name: "NSGoIntents"`,
		`defaultLocalization: "en"`,
		`platforms: [.iOS(.v15), .macCatalyst(.v16)]`,
		`resources: [.process("Resources")]`,
	} {
		if !strings.Contains(string(manifest), want) {
			t.Errorf("Package.swift lacks %s:\n%s", want, manifest)
		}
	}
	swift, err := os.ReadFile(filepath.Join(out, "Sources", intentsModule, "AppIntents.swift"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`public struct NSGoAppIntents: AppIntentsPackage {}`,
		`public struct NSGoAppIntent_start: AppIntent`,
		`public static var title: LocalizedStringResource = LocalizedStringResource("start", defaultValue: "Start a task", table: "NSGoIntents")`,
		`public static var openAppWhenRun: Bool = true`,
		`@Parameter(title: LocalizedStringResource("startText", defaultValue: "What should be done?", table: "NSGoIntents"), requestValueDialog: IntentDialog(LocalizedStringResource("startText", defaultValue: "What should be done?", table: "NSGoIntents"))) var p_text: String`,
		`public init(text p_text: String)`,
		`public struct NSGoAppIntent_what_his_hwaiting: AppIntent`,
		`public static var title: LocalizedStringResource = "What is waiting"`,
		`public static var description = IntentDescription("Says what waits for you.")`,
		`public static var authenticationPolicy: IntentAuthenticationPolicy = .requiresAuthentication`,
		`public init() {}`,
		`try await answerIntent("what-is-waiting", [:])`,
	} {
		if !strings.Contains(string(swift), want) {
			t.Errorf("AppIntents.swift lacks %s:\n%s", want, swift)
		}
	}
	if strings.Contains(string(swift), "AppShortcutsProvider") {
		t.Errorf("embedded AppIntents.swift must not define an AppShortcutsProvider:\n%s", swift)
	}
	for file, want := range map[string]string{
		"Sources/NSGoIntents/Resources/en.lproj/NSGoIntents.strings": "\"start\" = \"Start a task\";\n\"startText\" = \"What should be done?\";\n",
		"Sources/NSGoIntents/Resources/ja.lproj/NSGoIntents.strings": "\"start\" = \"タスクを開始\";\n\"startText\" = \"What should be done?\";\n",
	} {
		if got, err := os.ReadFile(filepath.Join(out, filepath.FromSlash(file))); err != nil || string(got) != want {
			t.Errorf("%s = %q, %v, want %q", file, got, err, want)
		}
	}
	// Nothing in <Name>Intents should hardcode the embedded app's bundle ID.
	if err := filepath.WalkDir(out, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		if data, err := os.ReadFile(path); err != nil || bytes.Contains(data, []byte(p.ID)) {
			t.Errorf("%s names %s: %v", path, p.ID, err)
		}
		return nil
	}); err != nil {
		t.Error(err)
	}

	// Narrowing to only the unlocalized intent drops the excluded intent and omits Resources/.
	subset, err := selectEmbedIntents(p.Intents, []string{"what-is-waiting"})
	if err != nil {
		t.Fatal(err)
	}
	if err := addEmbeddedIntents(p, subset, dir); err != nil {
		t.Fatal(err)
	}
	swift, err = os.ReadFile(filepath.Join(out, "Sources", intentsModule, "AppIntents.swift"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(swift), "NSGoAppIntent_start") || !strings.Contains(string(swift), "NSGoAppIntent_what_his_hwaiting") {
		t.Errorf("subset AppIntents.swift unexpected:\n%s", swift)
	}
	manifest, err = os.ReadFile(filepath.Join(out, "Package.swift"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(manifest), "defaultLocalization") || strings.Contains(string(manifest), "Resources") {
		t.Errorf("unlocalized subset Package.swift kept resources:\n%s", manifest)
	}
	if _, err := os.Stat(filepath.Join(out, "Sources", intentsModule, "Resources")); !os.IsNotExist(err) {
		t.Errorf("unlocalized subset left Resources/: %v", err)
	}

	// -intents none removes any earlier <Name>Intents directory.
	if err := addEmbeddedIntents(p, nil, dir); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Errorf("omitting intents left %s: %v", out, err)
	}
}

// TestEmbedIntentsXcodeBuild builds testdata/embedintents, a host Xcode project
// targeting iOS 15.0, against the generated <Name>Intents Swift package: the
// host includes NSGoAppIntents in its AppIntentsPackage and picks one intent
// and its Siri phrase in its own AppShortcutsProvider.
func TestEmbedIntentsXcodeBuild(t *testing.T) {
	fullmatrix.Needs(t, "ios/arm64")
	if runtime.GOOS != "darwin" {
		t.Skip("needs Xcode")
	}
	for _, sdk := range []string{"iphoneos", "iphonesimulator"} {
		if err := exec.Command("xcrun", "--sdk", sdk, "--show-sdk-path").Run(); err != nil {
			t.Skipf("needs the %s SDK", sdk)
		}
	}
	p := intentsProject(t)
	dir := t.TempDir()
	if err := copyDir(filepath.Join("testdata", "embedintents"), dir); err != nil {
		t.Fatal(err)
	}
	if err := addEmbeddedIntents(p, p.Intents, dir); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		sdk  string
		args []string
	}{
		{"iphonesimulator", []string{"ARCHS=arm64", "ONLY_ACTIVE_ARCH=YES"}},
		{"iphoneos", []string{"ARCHS=arm64", "CODE_SIGNING_ALLOWED=NO"}},
	} {
		t.Run(c.sdk, func(t *testing.T) {
			build := t.TempDir()
			args := append([]string{
				"-project", filepath.Join(dir, "Host.xcodeproj"),
				"-target", "Host", "-configuration", "Release", "-sdk", c.sdk,
				"SYMROOT=" + filepath.Join(build, "products"),
				"OBJROOT=" + filepath.Join(build, "obj"),
			}, c.args...)
			if err := runXcodebuild(t.Context(), append(args, "build")...); err != nil {
				t.Fatal(err)
			}
			app := filepath.Join(build, "products", "Release-"+c.sdk, "Host.app")
			actionsData, err := os.ReadFile(filepath.Join(app, appIntentsMetadata, "extract.actionsdata"))
			for _, want := range []string{
				"NSGoIntents.NSGoAppIntent_start",
				"NSGoIntents.NSGoAppIntent_what_his_hwaiting",
				`"table":"NSGoIntents"`,
				"Check what is waiting in ${applicationName}",
			} {
				if err != nil || !bytes.Contains(actionsData, []byte(want)) {
					t.Errorf("Host.app extract.actionsdata lacks %s: %v", want, err)
				}
			}
			entries, _ := os.ReadDir(filepath.Join(app, appIntentsMetadata))
			if !slices.ContainsFunc(entries, func(e os.DirEntry) bool {
				return strings.Contains(e.Name(), "nlu") || strings.Contains(e.Name(), "ssu")
			}) {
				t.Errorf("Host.app lacks Siri SSU/NLU training assets: %v", entries)
			}
			for _, lang := range []string{"en", "ja"} {
				if _, err := os.Stat(filepath.Join(app, "NSGoIntents_NSGoIntents.bundle", lang+".lproj", "NSGoIntents.strings")); err != nil {
					t.Errorf("Host.app missing localized strings for %s: %v", lang, err)
				}
			}
			syms, err := output(t.Context(), "nm", "-gU", filepath.Join(app, "Host"))
			for _, sym := range []string{"_nsgo_intent_listen", "_nsgo_intent_answer"} {
				if err != nil || !strings.Contains(syms, sym) {
					t.Errorf("Host binary missing %s under dead-code stripping: %v", sym, err)
				}
			}
			if c.sdk == "iphonesimulator" {
				if err := run(t.Context(), "codesign", "--verify", "--deep", "--strict", app); err != nil {
					t.Error(err)
				}
			}
		})
	}
}

// TestEmbedIntentsEndToEnd builds a real embedded Go app with widget.OnIntent,
// links its XCFramework and <Name>Intents Swift package into a host Xcode app,
// launches it in the iOS simulator, and verifies that invoking the generated
// AppIntent executes the Go handler (including queuing before NSGoStart,
// passing parameters, and returning errors).
//
//	NSGO_FULL_MATRIX=ios NSGO_SIMULATOR_E2E=1 go tool nsgo test -run '^TestEmbedIntentsEndToEnd$' ./cmd/nsgo
func TestEmbedIntentsEndToEnd(t *testing.T) {
	fullmatrix.Needs(t, "ios/arm64")
	if runtime.GOOS != "darwin" || runtime.GOARCH != "arm64" || os.Getenv("NSGO_SIMULATOR_E2E") != "1" {
		t.Skip("set NSGO_SIMULATOR_E2E=1 on an Apple silicon Mac to test embedded App Intents in the iOS simulator")
	}
	ctx := t.Context()
	keyOnNSGo(t, "ios/arm64", "cmd/nsgo/testdata/embedintents/app", "widget", "internal/platform/ios", "internal/backend")

	p, err := load(filepath.Join("testdata", "embedintents", "app"))
	if err != nil {
		t.Fatal(err)
	}
	p.buildEmbed = true
	p.buildSlices = []string{"simulator/arm64"}
	p.buildIntents = []string{"greet"}
	p.packageLicenses = false

	hostDir := t.TempDir()
	if err := buildAppleFramework(ctx, p, iOS, hostDir); err != nil {
		t.Fatal(err)
	}

	const hostBundleID = "dev.nsgo.test.embedintents.host"
	writeFiles(t, hostDir, map[string]string{
		"main.swift": `import AppIntents
import Foundation
import IntentDemo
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
            intent: NSGoAppIntent_greet(),
            phrases: ["Greet in \(.applicationName)"],
            shortTitle: "Greet",
            systemImageName: "hand.wave"
        )
    }
}

final class AppDelegate: UIResponder, UIApplicationDelegate {
    func application(_ app: UIApplication, didFinishLaunchingWithOptions options: [UIApplication.LaunchOptionsKey: Any]?) -> Bool {
        // Queue an intent before NSGoStart finishes to verify early-intent handoff.
        let earlyTask = Task<String, Error> {
            let result = try await NSGoAppIntent_greet(name: "Early").perform()
            return result.value ?? ""
        }
        NSGoStart()
        Task {
            var report: [String: String] = [:]
            do {
                report["early"] = try await earlyTask.value
            } catch {
                report["early_error"] = error.localizedDescription
            }
            do {
                let result = try await NSGoAppIntent_greet(name: "Ada").perform()
                report["greet"] = result.value ?? ""
            } catch {
                report["greet_error"] = error.localizedDescription
            }
            do {
                _ = try await NSGoAppIntent_greet(name: "fail").perform()
                report["fail"] = "unexpected_success"
            } catch {
                report["fail_error"] = error.localizedDescription
            }
            if let dir = FileManager.default.urls(for: .documentDirectory, in: .userDomainMask).first,
               let data = try? JSONSerialization.data(withJSONObject: report) {
                try? data.write(to: dir.appendingPathComponent("result.json"), options: .atomic)
            }
        }
        return true
    }
}

UIApplicationMain(CommandLine.argc, CommandLine.unsafeArgv, nil, NSStringFromClass(AppDelegate.self))
`,
		"Host.xcodeproj/project.pbxproj": `// !$*UTF8*$!
{
	archiveVersion = 1; classes = {}; objectVersion = 56;
	objects = {
		AA0000000000000000000001 = {isa = PBXFileReference; explicitFileType = wrapper.application; includeInIndex = 0; path = Host.app; sourceTree = BUILT_PRODUCTS_DIR; };
		AA0000000000000000000003 = {isa = PBXFileReference; lastKnownFileType = sourcecode.swift; path = main.swift; sourceTree = "<group>"; };
		AA0000000000000000000004 = {isa = PBXFileReference; lastKnownFileType = wrapper.xcframework; path = IntentDemo.xcframework; sourceTree = "<group>"; };
		AA0000000000000000000011 = {isa = PBXBuildFile; fileRef = AA0000000000000000000003; };
		AA0000000000000000000012 = {isa = PBXBuildFile; fileRef = AA0000000000000000000004; };
		AA0000000000000000000013 = {isa = PBXBuildFile; productRef = AA0000000000000000000082; };
		AA0000000000000000000021 = {isa = PBXSourcesBuildPhase; buildActionMask = 2147483647; files = (AA0000000000000000000011, ); runOnlyForDeploymentPostprocessing = 0; };
		AA0000000000000000000022 = {isa = PBXFrameworksBuildPhase; buildActionMask = 2147483647; files = (AA0000000000000000000012, AA0000000000000000000013, ); runOnlyForDeploymentPostprocessing = 0; };
		AA0000000000000000000031 = {isa = PBXGroup; children = (AA0000000000000000000003, AA0000000000000000000004, AA0000000000000000000032, ); sourceTree = "<group>"; };
		AA0000000000000000000032 = {isa = PBXGroup; children = (AA0000000000000000000001, ); name = Products; sourceTree = "<group>"; };
		AA0000000000000000000041 = {
			isa = PBXNativeTarget;
			buildConfigurationList = AA0000000000000000000062;
			buildPhases = (AA0000000000000000000021, AA0000000000000000000022, );
			buildRules = (); dependencies = (); name = Host;
			packageProductDependencies = (AA0000000000000000000082, );
			productName = Host; productReference = AA0000000000000000000001;
			productType = "com.apple.product-type.application";
		};
		AA0000000000000000000051 = {
			isa = PBXProject;
			attributes = {BuildIndependentTargetsInParallel = 1; LastUpgradeCheck = 1500; };
			buildConfigurationList = AA0000000000000000000061;
			compatibilityVersion = "Xcode 14.0"; developmentRegion = en; hasScannedForEncodings = 0; knownRegions = (en, Base, );
			mainGroup = AA0000000000000000000031;
			packageReferences = (AA0000000000000000000081, );
			productRefGroup = AA0000000000000000000032; projectDirPath = ""; projectRoot = "";
			targets = (AA0000000000000000000041, );
		};
		AA0000000000000000000061 = {isa = XCConfigurationList; buildConfigurations = (AA0000000000000000000071, ); defaultConfigurationIsVisible = 0; defaultConfigurationName = Release; };
		AA0000000000000000000062 = {isa = XCConfigurationList; buildConfigurations = (AA0000000000000000000072, ); defaultConfigurationIsVisible = 0; defaultConfigurationName = Release; };
		AA0000000000000000000071 = {isa = XCBuildConfiguration; buildSettings = { CODE_SIGN_IDENTITY = "-"; CODE_SIGN_STYLE = Manual; DEAD_CODE_STRIPPING = YES; GENERATE_INFOPLIST_FILE = YES; IPHONEOS_DEPLOYMENT_TARGET = 16.0; PRODUCT_NAME = "$(TARGET_NAME)"; SDKROOT = iphoneos; SWIFT_VERSION = 5.0; TARGETED_DEVICE_FAMILY = "1,2"; }; name = Release; };
		AA0000000000000000000072 = {isa = XCBuildConfiguration; buildSettings = { INFOPLIST_KEY_UILaunchScreen_Generation = YES; LD_RUNPATH_SEARCH_PATHS = "$(inherited) @executable_path/Frameworks"; PRODUCT_BUNDLE_IDENTIFIER = ` + hostBundleID + `; }; name = Release; };
		AA0000000000000000000081 = {isa = XCLocalSwiftPackageReference; relativePath = IntentDemoIntents; };
		AA0000000000000000000082 = {isa = XCSwiftPackageProductDependency; package = AA0000000000000000000081; productName = NSGoIntents; };
	};
	rootObject = AA0000000000000000000051;
}
`,
	})
	build := t.TempDir()
	if err := runXcodebuild(ctx,
		"-project", filepath.Join(hostDir, "Host.xcodeproj"),
		"-target", "Host", "-configuration", "Release", "-sdk", "iphonesimulator",
		"ARCHS=arm64", "ONLY_ACTIVE_ARCH=YES",
		"SYMROOT="+filepath.Join(build, "products"),
		"OBJROOT="+filepath.Join(build, "obj"),
		"build",
	); err != nil {
		t.Fatal(err)
	}
	bundle := filepath.Join(build, "products", "Release-iphonesimulator", "Host.app")
	actionsData, err := os.ReadFile(filepath.Join(bundle, appIntentsMetadata, "extract.actionsdata"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(actionsData, []byte("NSGoAppIntent_greet")) || bytes.Contains(actionsData, []byte("NSGoAppIntent_skipped")) {
		t.Errorf("extract.actionsdata should include greet and exclude skipped:\n%s", actionsData)
	}

	udid, err := bootSimulator(ctx, iOS, iOS.device, os.Getenv("NSGO_SIMULATOR_DEVICE"))
	if err != nil {
		t.Fatal(err)
	}
	exec.Command("xcrun", "simctl", "terminate", udid, hostBundleID).Run()
	exec.Command("xcrun", "simctl", "uninstall", udid, hostBundleID).Run()
	if err := run(ctx, "xcrun", "simctl", "install", udid, bundle); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		exec.Command("xcrun", "simctl", "terminate", udid, hostBundleID).Run()
		exec.Command("xcrun", "simctl", "uninstall", udid, hostBundleID).Run()
	})
	container, err := exec.CommandContext(ctx, "xcrun", "simctl", "get_app_container", udid, hostBundleID, "data").Output()
	if err != nil {
		t.Fatal(err)
	}
	resultPath := filepath.Join(strings.TrimSpace(string(container)), "Documents", "result.json")
	os.Remove(resultPath)
	if err := run(ctx, "xcrun", "simctl", "launch", udid, hostBundleID); err != nil {
		t.Fatal(err)
	}
	var report map[string]string
	deadline := time.Now().Add(20 * time.Second)
	for time.Now().Before(deadline) {
		if data, err := os.ReadFile(resultPath); err == nil {
			if err := json.Unmarshal(data, &report); err == nil {
				break
			}
		}
		time.Sleep(200 * time.Millisecond)
	}
	if report == nil {
		t.Fatalf("host app did not write %s before timeout", resultPath)
	}
	if report["early"] != "go:greet:Early" {
		t.Errorf("early intent = %v, want go:greet:Early", report)
	}
	if report["greet"] != "go:greet:Ada" {
		t.Errorf("greet intent = %v, want go:greet:Ada", report)
	}
	if report["fail_error"] != "refused: greet" {
		t.Errorf("fail_error = %v, want refused: greet", report)
	}
}
