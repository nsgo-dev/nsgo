package main

import (
	"debug/macho"
	"encoding/binary"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/cmd/nsgo/applelink"
	"github.com/nsgo-dev/nsgo/internal/fullmatrix"
	projectcfg "github.com/nsgo-dev/nsgo/project"
)

func TestChecksBuildsWithoutXcode(t *testing.T) {
	plain := &project{}
	for _, sys := range []*appleOS{iOS, tvOS} {
		if err := checkBuildsWithoutXcode(plain, sys, false); err != nil {
			t.Errorf("%s: %v", sys.target, err)
		}
		if err := checkBuildsWithoutXcode(plain, sys, true); err == nil || !strings.Contains(err.Error(), sys.target+"_simulator") {
			t.Errorf("%s's simulator: %v", sys.target, err)
		}
	}
	if err := checkBuildsWithoutXcode(plain, watchOS, false); err == nil {
		t.Error("watchOS builds without Xcode")
	}
	p := iosDevicesProject(t, "")
	err := checkBuildsWithoutXcode(p, iOS, false)
	if err == nil {
		t.Fatal("an app with Xcode's parts builds without it")
	}
	if !strings.Contains(err.Error(), "live_activities") || strings.Contains(err.Error(), "share_types") {
		t.Errorf("%q names the wrong parts", err)
	}
	// What only iOS has is left out on an Apple TV.
	if err := checkBuildsWithoutXcode(p, tvOS, false); err != nil {
		t.Error(err)
	}
}

// Without a Mac the tool's own compiler stands in for actool, and the PNG for an Icon Composer icon it cannot compile.
func TestWriteIOSAssetsWithoutXcode(t *testing.T) {
	setMacHost(t, false)
	p := composerIconProject(t)
	if _, err := writeIOSAssets(t.Context(), p, iOS, t.TempDir(), false); err == nil || !strings.Contains(err.Error(), "PNG/SVG") {
		t.Errorf("without a PNG: %v", err)
	}
	p.Icon.PNG = filepath.Join(p.Dir, "Icon.png")
	writeTestIconPNG(t, p.Icon.PNG)
	p.LaunchScreen = &projectcfg.LaunchScreen{Background: "#102030"}
	app := t.TempDir()
	plist, err := writeIOSAssets(t.Context(), p, iOS, app, false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(plist, "<key>CFBundleIcons</key>") {
		t.Errorf("Info.plist entries: %s", plist)
	}
	for _, name := range []string{"Assets.car", "AppIcon60x60@2x.png"} {
		if _, err := os.Stat(filepath.Join(app, name)); err != nil {
			t.Error(err)
		}
	}
	app = t.TempDir()
	plist, err = writeIOSAssets(t.Context(), p, tvOS, app, false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(plist, "TVTopShelfPrimaryImageWide") {
		t.Errorf("Info.plist entries: %s", plist)
	}
	if _, err := os.Stat(filepath.Join(app, "Assets.car")); err != nil {
		t.Error(err)
	}
}

// A bundle no SDK or Xcode took part in names none.
func TestAppleBuildInfoWithoutXcode(t *testing.T) {
	setMacHost(t, false)
	info, err := appleBuildInfo(t.Context(), iOS, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(info) != 1 || info["UIRequiredDeviceCapabilities"] == nil {
		t.Errorf("build info %v", info)
	}
}

// A go command of the tool's own links devices' programs, in place of a C toolchain.
func TestLinkWithoutXcode(t *testing.T) {
	fullmatrix.Needs(t, "ios/arm64")
	tools, err := applelink.Build(t.Context(), ".", t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	source := filepath.Join(dir, "main.go")
	if err := os.WriteFile(source, []byte("package main\n\nimport _ \"crypto/x509\"\n\nfunc main() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, platform := range []applelink.Platform{applelink.IOS, applelink.TVOS} {
		out := filepath.Join(dir, "app")
		cmd := exec.Command(tools.Go, "build", "-ldflags", applelink.Ldflags(platform, "17.0"), "-o", out, source)
		cmd.Env = append(os.Environ(), tools.Env(platform)...)
		if text, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v\n%s", err, text)
		}
		f, err := macho.Open(out)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		found := false
		for _, l := range f.Loads {
			raw := l.Raw()
			if le := binary.LittleEndian; le.Uint32(raw) == 0x32 { // LC_BUILD_VERSION
				found = le.Uint32(raw[8:]) == uint32(platform) && le.Uint32(raw[12:]) == 17<<16
			}
		}
		if !found {
			t.Errorf("no LC_BUILD_VERSION of platform %d and 17.0", platform)
		}
		libs, err := f.ImportedLibraries()
		if err != nil {
			t.Fatal(err)
		}
		for _, lib := range libs {
			if lib != "/usr/lib/libSystem.B.dylib" && lib != "/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation" && lib != "/System/Library/Frameworks/Security.framework/Security" && lib != "/usr/lib/libresolv.9.dylib" {
				t.Errorf("links %s", lib)
			}
		}
	}
}

// Share and keyboard extensions are programs that Go's linker links, with no C toolchain.
func TestExtensionsLinkWithoutXcode(t *testing.T) {
	fullmatrix.Needs(t, "ios/arm64")
	keyOnNSGo(t, "ios/arm64")
	setMacHost(t, false)
	p, err := load("../../examples/keyboard")
	if err != nil {
		t.Fatal(err)
	}
	p.Apple.ShareTypes = []string{"public.url"}
	env, err := appleLinkEnv(t.Context(), p.Dir, iOS)
	if err != nil {
		t.Fatal(err)
	}
	app := t.TempDir()
	if err := addIOSShare(t.Context(), p, app, env, false); err != nil {
		t.Fatal(err)
	}
	if err := addIOSKeyboard(t.Context(), p, app, env, false); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{filepath.Join(iosSharePath(app), shareExecutable), filepath.Join(iosKeyboardPath(app), keyboardExecutable)} {
		f, err := macho.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		if f.Type != macho.TypeExec {
			t.Errorf("%s is a %v", path, f.Type)
		}
		f.Close()
		if _, err := os.Stat(filepath.Join(filepath.Dir(path), "Info.plist")); err != nil {
			t.Error(err)
		}
	}
}

// Without a Mac the tool compiles Icon Composer icons itself.
func TestComposerIconWithoutXcode(t *testing.T) {
	setMacHost(t, false)
	p := composerIconProject(t)
	files := map[string][]byte{
		"icon.json":    []byte(`{"fill": "automatic", "groups": [{"layers": [{"image-name": "a.svg"}]}]}`),
		"Assets/a.svg": []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64"><circle cx="32" cy="32" r="16"/></svg>`),
	}
	for name, data := range files {
		path := filepath.Join(p.Icon.Apple, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	p.LaunchScreen = &projectcfg.LaunchScreen{Background: "#102030"}
	app := t.TempDir()
	plist, err := writeIOSAssets(t.Context(), p, iOS, app, false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(plist, "<key>CFBundleIconName</key><string>Brand</string>") {
		t.Errorf("iOS's Info.plist entries: %s", plist)
	}
	resources := t.TempDir()
	plist, err = writeMacIcon(t.Context(), p, resources)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(plist, "<key>CFBundleIconFile</key><string>Brand</string>") {
		t.Errorf("macOS's Info.plist entries: %s", plist)
	}
	for _, path := range []string{filepath.Join(app, "Brand60x60@2x.png"), filepath.Join(app, "Assets.car"), filepath.Join(resources, "Brand.icns"), filepath.Join(resources, "Assets.car")} {
		if _, err := os.Stat(path); err != nil {
			t.Error(err)
		}
	}
}
