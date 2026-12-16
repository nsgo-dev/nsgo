package main

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/cmd/nsgo/harmony"
	projectcfg "github.com/nsgo-dev/nsgo/project"
)

func TestTestBundleID(t *testing.T) {
	short := testBundleID("dev.example.app")
	if short != "dev.example.app.nsgotest" {
		t.Fatalf("short test bundle = %q", short)
	}
	empty := testBundleID("")
	if empty == "" || strings.HasPrefix(empty, ".") || !strings.HasPrefix(empty, "dev.nsgo.test.") {
		t.Fatalf("empty test bundle = %q", empty)
	}
	long := testBundleID(strings.Repeat("a", 56))
	if long == strings.Repeat("a", 56)+".nsgotest" {
		t.Fatal("long test bundle kept the app identity")
	}
	if _, err := harmony.BundleName(long); err != nil {
		t.Fatalf("fallback bundle = %q: %v", long, err)
	}
}

func TestTestProjectDropsHarmonyOSReleaseProfile(t *testing.T) {
	p := &project{ID: "dev.example.app"}
	signing := &harmony.Signing{Profile: "app.p7b"}
	p.Harmonyos.Signing = signing
	if testProject(p).Harmonyos.Signing != nil || p.Harmonyos.Signing != signing {
		t.Fatal("the release profile must stay with the original bundle ID")
	}
}

// iOS installs an App Clip only under its app's ID, so the test build's clip moves under the test's ID and leaves the app's own alone (#898).
func TestTestProjectMovesTheAppClip(t *testing.T) {
	p := &project{ID: "dev.example.app", AppClip: &appClip{ID: "dev.example.app.Clip"}}
	test := testProject(p)
	if test.ID != "dev.example.app.nsgotest" || test.AppClip.ID != "dev.example.app.nsgotest.Clip" {
		t.Fatalf("test project = %q with clip %q", test.ID, test.AppClip.ID)
	}
	if p.AppClip.ID != "dev.example.app.Clip" {
		t.Fatalf("the app's clip became %q", p.AppClip.ID)
	}
}

func TestMacTestProjectIsolatesIdentityAndAssociations(t *testing.T) {
	origInfo := map[string]any{
		"CFBundleIdentifier":             "dev.example.app",
		"CFBundleName":                   "Fixture",
		"CFBundleDisplayName":            "Fixture Display",
		"CFBundleDocumentTypes":          []any{map[string]any{"CFBundleTypeName": "Doc"}},
		"CFBundleURLTypes":               []any{map[string]any{"CFBundleURLName": "URL"}},
		"UTExportedTypeDeclarations":     []any{map[string]any{"UTTypeIdentifier": "dev.example.app.doc"}},
		"UTImportedTypeDeclarations":     []any{map[string]any{"UTTypeIdentifier": "public.custom"}},
		"NSServices":                     []any{map[string]any{"NSMenuItem": map[string]any{"default": "Svc"}}},
		"NSCameraUsageDescription":       "Camera for tests",
		"NSLocalNetworkUsageDescription": "Discover local test service",
	}
	p := &project{
		Name:       "Fixture",
		ID:         "dev.example.app",
		FileTypes:  []fileType{{Name: "Doc", ID: "dev.example.app.doc", Extensions: []string{"fxdoc"}}},
		URLSchemes: []string{"fixtureapp"},
		Widgets:    []projectcfg.WidgetKind{{Kind: "counter", Name: "Counter"}},
		QuickLook: &projectcfg.QuickLook{
			ID:    "dev.example.app.quicklook",
			Types: []string{"dev.example.app.doc"},
		},
		QuickLookThumbnail: &projectcfg.QuickLook{
			ID:    "dev.example.app.thumbnail",
			Types: []string{"dev.example.app.doc"},
		},
		Keyboard: &projectcfg.Keyboard{
			ID:   "dev.example.app.keyboard",
			Name: "Fixture Keyboard",
		},
		Apple: projectcfg.AppleConfig{Info: origInfo},
	}

	visible := macTestProject(p, false)
	if visible.ID != "dev.example.app.nsgotest" {
		t.Errorf("visible ID = %q, want dev.example.app.nsgotest", visible.ID)
	}
	if visible.Name != "Fixture Test" {
		t.Errorf("visible Name = %q, want Fixture Test", visible.Name)
	}
	if !visible.isolatedTestHost {
		t.Error("visible isolatedTestHost = false, want true")
	}
	if len(visible.FileTypes) != 0 || len(visible.URLSchemes) != 0 {
		t.Errorf("associations kept: FileTypes=%v URLSchemes=%v", visible.FileTypes, visible.URLSchemes)
	}
	if len(visible.Widgets) != 0 || visible.QuickLook != nil || visible.QuickLookThumbnail != nil || visible.Keyboard != nil {
		t.Errorf("extensions kept: Widgets=%v QuickLook=%v Thumbnail=%v Keyboard=%v",
			visible.Widgets, visible.QuickLook, visible.QuickLookThumbnail, visible.Keyboard)
	}
	for _, key := range macTestSuppressedInfoKeys {
		if _, ok := visible.Apple.Info[key]; ok {
			t.Errorf("visible Apple.Info kept suppressed key %s", key)
		}
	}
	if visible.Apple.Info["NSCameraUsageDescription"] != "Camera for tests" ||
		visible.Apple.Info["NSLocalNetworkUsageDescription"] != "Discover local test service" {
		t.Errorf("visible Apple.Info dropped runtime keys: %v", visible.Apple.Info)
	}
	if _, ok := visible.Apple.Info["LSUIElement"]; ok {
		t.Errorf("visible Apple.Info unexpectedly set LSUIElement: %v", visible.Apple.Info["LSUIElement"])
	}

	offscreen := macTestProject(p, true)
	if offscreen.Apple.Info["LSUIElement"] != true {
		t.Errorf("offscreen Apple.Info[LSUIElement] = %v, want true", offscreen.Apple.Info["LSUIElement"])
	}

	// The original production project must remain untouched.
	if p.ID != "dev.example.app" || p.Name != "Fixture" || len(p.FileTypes) != 1 || len(p.URLSchemes) != 1 {
		t.Fatalf("production project mutated: %+v", p)
	}
	if _, ok := p.Apple.Info["CFBundleDocumentTypes"]; !ok {
		t.Fatal("production Apple.Info mutated")
	}
	if _, ok := p.Apple.Info["LSUIElement"]; ok {
		t.Fatal("offscreen mutated production Apple.Info with LSUIElement")
	}

	empty := macTestProject(&project{}, false)
	if empty.Name != "NSGo Test" {
		t.Errorf("empty Name = %q, want NSGo Test", empty.Name)
	}
	if empty.ID == "" || strings.HasPrefix(empty.ID, ".") {
		t.Errorf("empty ID = %q", empty.ID)
	}
}

func TestWriteAppleNamesIsolatedTestHostSkipsAppName(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"locales/en.yaml":      "appName: Production App\nNSCameraUsageDescription: Camera needed\n",
		"locales/zh-Hans.yaml": "appName: 正式应用\nNSCameraUsageDescription: 需要相机\n",
	})
	p := &project{
		Dir:   dir,
		Name:  "Production App",
		ID:    "dev.example.prod",
		I18n:  projectcfg.I18nConfig{Dir: filepath.Join(dir, "locales"), Source: "en"},
		Apple: projectcfg.AppleConfig{Info: map[string]any{"NSCameraUsageDescription": "Camera needed"}},
	}
	test := macTestProject(p, false)
	res := filepath.Join(t.TempDir(), "Resources")
	if err := os.MkdirAll(res, 0o755); err != nil {
		t.Fatal(err)
	}
	extra, err := writeAppleNames(test, res)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(extra, "CFBundleDisplayName") || strings.Contains(extra, "Production App") {
		t.Errorf("isolated writeAppleNames emitted production app name:\n%s", extra)
	}
	if !strings.Contains(extra, "<key>CFBundleLocalizations</key>") {
		t.Errorf("isolated writeAppleNames dropped CFBundleLocalizations:\n%s", extra)
	}
	if !strings.Contains(extra, "<key>CFBundleDevelopmentRegion</key><string>en</string>") {
		t.Errorf("isolated writeAppleNames dropped CFBundleDevelopmentRegion:\n%s", extra)
	}
	for _, lang := range []string{"en", "zh-Hans"} {
		data, err := os.ReadFile(filepath.Join(res, lang+".lproj", "InfoPlist.strings"))
		if err != nil {
			t.Fatalf("%s InfoPlist.strings: %v", lang, err)
		}
		text := string(data)
		if strings.Contains(text, "CFBundleDisplayName") || strings.Contains(text, "CFBundleName") {
			t.Errorf("%s InfoPlist.strings overwrote bundle name:\n%s", lang, text)
		}
		if !strings.Contains(text, `"NSCameraUsageDescription"`) {
			t.Errorf("%s InfoPlist.strings dropped localized usage description:\n%s", lang, text)
		}
	}
}

func TestSweepTargetBuildsUnregistersStaleMacBundles(t *testing.T) {
	root := t.TempDir()
	staleTime := time.Now().Add(-2 * staleTargetBuild)

	macBase := filepath.Join(root, "macos")
	staleRun := filepath.Join(macBase, "run-stale")
	staleApp := filepath.Join(staleRun, "Fixture Test.app")
	if err := os.MkdirAll(filepath.Join(staleApp, "Contents"), 0o755); err != nil {
		t.Fatal(err)
	}
	freshRun := filepath.Join(macBase, "run-fresh")
	freshApp := filepath.Join(freshRun, "Fixture Test.app")
	if err := os.MkdirAll(filepath.Join(freshApp, "Contents"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(staleRun, staleTime, staleTime); err != nil {
		t.Fatal(err)
	}

	simBase := filepath.Join(root, "ios_simulator")
	simRun := filepath.Join(simBase, "run-stale")
	simApp := filepath.Join(simRun, "Fixture.app")
	if err := os.MkdirAll(simApp, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(simRun, staleTime, staleTime); err != nil {
		t.Fatal(err)
	}

	var got []string
	var existedAtUnregister []bool
	prev := unregisterMacTestBundle
	unregisterMacTestBundle = func(app string) {
		got = append(got, app)
		_, err := os.Stat(app)
		existedAtUnregister = append(existedAtUnregister, err == nil)
	}
	t.Cleanup(func() { unregisterMacTestBundle = prev })

	sweepTargetBuilds(macBase, time.Now())
	sweepTargetBuilds(simBase, time.Now())

	if runtime.GOOS == "darwin" {
		if !slices.Equal(got, []string{staleApp}) {
			t.Fatalf("unregistered = %v, want [%s]", got, staleApp)
		}
		if !slices.Equal(existedAtUnregister, []bool{true}) {
			t.Fatalf("existed at unregister = %v, want [true]", existedAtUnregister)
		}
	} else if len(got) != 0 {
		t.Fatalf("non-darwin unregistered %v, want none", got)
	}
	if _, err := os.Stat(staleRun); !os.IsNotExist(err) {
		t.Errorf("stale macos run directory still exists: %v", err)
	}
	if _, err := os.Stat(freshRun); err != nil {
		t.Errorf("fresh macos run directory was removed: %v", err)
	}
	if _, err := os.Stat(simRun); !os.IsNotExist(err) {
		t.Errorf("stale ios_simulator run directory still exists: %v", err)
	}
}
