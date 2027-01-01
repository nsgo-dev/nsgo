package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo/cmd/nsgo/harmony"
)

// macLSRegisterPath is macOS's Launch Services registration utility, used to
// unregister a temporary test host bundle before deleting its directory.
const macLSRegisterPath = "/System/Library/Frameworks/CoreServices.framework/Frameworks/LaunchServices.framework/Support/lsregister"

// macTestSuppressedInfoKeys are Info.plist keys from apple.info that claim
// production bundle identity or Launch Services handler registrations and are
// stripped from isolated macOS test hosts.
var macTestSuppressedInfoKeys = []string{
	"CFBundleIdentifier",
	"CFBundleName",
	"CFBundleDisplayName",
	"CFBundleDocumentTypes",
	"CFBundleURLTypes",
	"UTExportedTypeDeclarations",
	"UTImportedTypeDeclarations",
	"NSServices",
}

// testProject gives a target test its own installed application identity, so installing a test build never replaces the app the developer is testing. An App Clip's ID moves under it too, as iOS installs a clip only under its app's ID.
func testProject(p *project) *project {
	t := *p
	t.ID = testBundleID(p.ID)
	// HarmonyOS target tests install on emulators under their own bundle ID.
	// The release profile belongs to the original bundle ID.
	t.Harmonyos.Signing = nil
	if p.AppClip != nil {
		clip := *p.AppClip
		clip.ID = t.ID + strings.TrimPrefix(clip.ID, p.ID)
		t.AppClip = &clip
	}
	return &t
}

// macTestProject gives a macOS target test an isolated host bundle identity
// and strips production document, URL and extension associations so running
// nsgo test -target macos never registers the temporary test host as a handler
// for the production app's bundle ID, display name or document types.
func macTestProject(p *project, offscreen bool) *project {
	t := testProject(p)
	t.Name = testAppName(p.Name)
	t.isolatedTestHost = true
	t.FileTypes = nil
	t.URLSchemes = nil
	t.Widgets = nil
	t.Intents = nil
	t.QuickLook = nil
	t.QuickLookThumbnail = nil
	t.Keyboard = nil
	t.Apple.Info = macTestInfoPlist(p.Apple.Info, offscreen)
	return t
}

func testAppName(name string) string {
	if strings.TrimSpace(name) == "" {
		return "NSGo Test"
	}
	return name + " Test"
}

func macTestInfoPlist(info map[string]any, offscreen bool) map[string]any {
	if len(info) == 0 && !offscreen {
		return nil
	}
	out := maps.Clone(info)
	if out == nil {
		out = map[string]any{}
	}
	for _, key := range macTestSuppressedInfoKeys {
		delete(out, key)
	}
	if offscreen {
		out["LSUIElement"] = true
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func testBundleID(id string) string {
	if id != "" {
		candidate := id + ".nsgotest"
		if _, err := harmony.BundleName(candidate); err == nil {
			return candidate
		}
	}
	sum := sha256.Sum256([]byte(id))
	return "dev.nsgo.test." + hex.EncodeToString(sum[:8])
}

// unregisterMacTestBundle removes app from macOS Launch Services before its
// temporary directory is deleted, scoped strictly to that bundle path so no
// installed copy of the app is affected. Best-effort: a missing tool or a
// bundle that Launch Services never registered does not fail the test run.
var unregisterMacTestBundle = func(app string) {
	if runtime.GOOS != "darwin" || app == "" {
		return
	}
	if resolved, err := filepath.EvalSymlinks(app); err == nil {
		app = resolved
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, macLSRegisterPath, "-u", app)
	cmd.Stdout = io.Discard
	cmd.Stderr = io.Discard
	_ = cmd.Run()
}

// unregisterStaleMacTestBundles unregisters any temporary .app bundle inside
// path before sweepTargetBuilds deletes a crashed macOS test run's directory.
func unregisterStaleMacTestBundles(path string) {
	if strings.HasSuffix(path, ".app") {
		unregisterMacTestBundle(path)
		return
	}
	entries, err := os.ReadDir(path)
	if err != nil {
		return
	}
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".app") {
			unregisterMacTestBundle(filepath.Join(path, e.Name()))
		}
	}
}
