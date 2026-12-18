//go:build darwin && !ios && !nsgo_noupdates

package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/platform/updates"
)

// macDiskImage writes to path the disk image of p's release, as nsgo build lays it out (buildDMG), holding an ad hoc signed Hello.app of p's version and build that keeps Sparkle's key as p's Info.plist does.
func macDiskImage(t *testing.T, p *project, path string) {
	t.Helper()
	bundle := filepath.Join(t.TempDir(), "Hello.app")
	exe := filepath.Join(bundle, "Contents", "MacOS", "Hello")
	if err := os.MkdirAll(filepath.Dir(exe), 0o755); err != nil {
		t.Fatal(err)
	}
	program, err := os.ReadFile("/usr/bin/true")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(exe, program, 0o755); err != nil {
		t.Fatal(err)
	}
	plist := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>CFBundleExecutable</key><string>Hello</string>
	<key>CFBundleIdentifier</key><string>%s</string>
	<key>CFBundlePackageType</key><string>APPL</string>
	<key>CFBundleShortVersionString</key><string>%s</string>
	<key>CFBundleVersion</key><string>%s</string>
%s
</dict>
</plist>
`, p.ID, p.Version, p.BundleVersion(), p.sparkleKeyPlist())
	if err := os.WriteFile(filepath.Join(bundle, "Contents", "Info.plist"), []byte(plist), 0o644); err != nil {
		t.Fatal(err)
	}
	macRun(t, "codesign", "--force", "--sign", "-", bundle)
	dmg, err := buildDMG(context.Background(), p, bundle, t.TempDir(), "universal")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(dmg, path); err != nil {
		t.Fatal(err)
	}
}

func macRun(t *testing.T, name string, args ...string) {
	t.Helper()
	if out, err := exec.Command(name, args...).CombinedOutput(); err != nil {
		t.Fatalf("%s %s: %v\n%s", name, strings.Join(args, " "), err, out)
	}
}

// macInstall is the app installed from a release's disk image.
type macInstall struct{ bundle string }

// installMac copies the app out of dmg into a folder of its own, as Sparkle installs it.
func installMac(t *testing.T, dmg string) *macInstall {
	t.Helper()
	mount := t.TempDir()
	macRun(t, "hdiutil", "attach", "-nobrowse", "-readonly", "-noautoopen", "-mountpoint", mount, dmg)
	defer macRun(t, "hdiutil", "detach", "-force", mount)
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	bundle := filepath.Join(dir, "Hello.app")
	macRun(t, "ditto", "--noqtn", filepath.Join(mount, "Hello.app"), bundle)
	return &macInstall{bundle}
}

// stage stages the app from pkg, a downloaded disk image, beside the installed one of build current, as the updater does before it swaps them, and checks the staged app is build next.
func (m *macInstall) stage(t *testing.T, ctx context.Context, pkg, current, next string) {
	t.Helper()
	running, err := updates.MacIdentityOf(ctx, m.bundle)
	if err != nil || running.Build != current {
		t.Fatalf("installed %+v, %v, want build %s", running, err, current)
	}
	staged, err := updates.StageMacUpdate(ctx, pkg, m.bundle, running, current)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(filepath.Dir(staged)) })
	got, err := updates.MacIdentityOf(ctx, staged)
	if err != nil || got.BundleID != running.BundleID || got.Build != next {
		t.Errorf("staged %+v, %v, want build %s", got, err, next)
	}
	macRun(t, "codesign", "--verify", "--deep", "--strict", staged)
}
