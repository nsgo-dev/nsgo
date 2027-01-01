package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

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
	for _, key := range []string{"live_activities", "apple.share_types", "keyboard"} {
		if !strings.Contains(err.Error(), key) {
			t.Errorf("%q does not name %s", err, key)
		}
	}
	// What only iOS has is left out on an Apple TV.
	if err := checkBuildsWithoutXcode(p, tvOS, false); err != nil {
		t.Error(err)
	}
}

// Without a Mac the PNG stands in for an Icon Composer icon, and the tool's own compiler for actool.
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
