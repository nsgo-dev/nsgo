//go:build !nsgo_steam && ((darwin && !nsgoembed && !nsgowatch && !nsgotui) || (linux && !nsgotui) || (windows && !nsgotui) || android || nsgoandroidhost)

package backend

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/imageload"
	"github.com/nsgo-dev/nsgo/internal/platform/updatefeed"
	"github.com/nsgo-dev/nsgo/internal/platform/updates"
	"github.com/nsgo-dev/nsgo/internal/updatemanifest"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/nsgo-dev/nsgo/updater"
	"github.com/nsgo-dev/nsgo/updater/updatekey"
)

// automaticUpdates turns nsgo.yaml's updates.automatic on for a test and
// returns the app function Run would run for a view saying hello.
func automaticUpdates(t *testing.T) func(*core.Scope) {
	t.Helper()
	was := updateAutomatic
	updateAutomatic = "1"
	t.Cleanup(func() { updateAutomatic = was })
	c := updateConfig()
	c.Development = false
	root, app := withUpdateChecks(func(cx *core.Scope) core.Node { return core.Text{Content: "hello"} }, nil, c, true)
	if root != nil || app == nil {
		t.Fatal("automatic updates run no app function")
	}
	return app
}

func TestAutomaticUpdatesCheckAsTheAppStarts(t *testing.T) {
	view := func(cx *core.Scope) core.Node { return core.Text{Content: "hello"} }
	if root, app := withUpdateChecks(view, nil, updateConfig(), true); root == nil || app != nil {
		t.Fatal("an app with no automatic updates changed what it runs")
	}
	// Nothing to check: a build with no release manifest, and an app a
	// store installed, which updates it.
	for _, c := range []updates.Config{{Automatic: true}, {Automatic: true, Manifest: "https://example.com/nsgo-update.yaml", Store: "com.android.vending"}} {
		if root, app := withUpdateChecks(view, nil, c, false); root == nil || app != nil {
			t.Errorf("an app with nothing to check, %+v, changed what it runs", c)
		}
	}
	a := nsgotest.Start(t, core.AppRoot(automaticUpdates(t)))
	a.Find("text:hello")
	if !slices.Equal(a.UpdateChecks, []bool{true}) {
		t.Errorf("checks %v, want one in the background as the app starts", a.UpdateChecks)
	}
	if len(a.Alerts()) != 0 {
		t.Errorf("finding no newer version showed %+v", a.Alerts())
	}
}

// A phone's app stays in memory for days, so coming back to it checks
// too, on the same daily schedule.
func TestAutomaticUpdatesCheckAsTheUserComesBack(t *testing.T) {
	a := nsgotest.Start(t, core.AppRoot(automaticUpdates(t)))
	leaveAndComeBack := func() {
		a.SetEnvironment(core.Environment{Lifecycle: core.LifecycleBackground})
		a.SetEnvironment(core.Environment{})
	}
	leaveAndComeBack()
	if !slices.Equal(a.UpdateChecks, []bool{true}) {
		t.Fatalf("checks %v, want none more within the day", a.UpdateChecks)
	}
	a.Clock.SetWallTime(a.Clock.WallTime().Add(25 * time.Hour))
	leaveAndComeBack()
	if !slices.Equal(a.UpdateChecks, []bool{true, true}) {
		t.Errorf("checks %v, want one more a day later", a.UpdateChecks)
	}
}

// An app started out of sight, as iOS starts one in the background,
// checks once the user sees it.
func TestAutomaticUpdatesWaitForTheUser(t *testing.T) {
	a := nsgotest.Start(t, core.AppRoot(automaticUpdates(t)),
		nsgotest.Environment(core.Environment{Lifecycle: core.LifecycleBackground}))
	if len(a.UpdateChecks) != 0 {
		t.Fatalf("checks %v in the background, want none", a.UpdateChecks)
	}
	a.SetEnvironment(core.Environment{})
	if !slices.Equal(a.UpdateChecks, []bool{true}) {
		t.Errorf("checks %v, want one as the app becomes active", a.UpdateChecks)
	}
}

func TestAutomaticUpdatesCanEnableAnOffDefault(t *testing.T) {
	view := func(cx *core.Scope) core.Node {
		return core.Text{Content: "enable", OnPress: func(core.PressEvent) { updater.SetAutomaticChecks(cx, true) }}
	}
	root, app := withUpdateChecks(view, nil, updates.Config{Channel: "direct", Manifest: "https://example.invalid/nsgo-update.yaml"}, false)
	if root != nil || app == nil {
		t.Fatal("off default removed the runtime scheduler")
	}
	a := nsgotest.StartApp(t, app, nsgotest.UpdaterState(core.UpdaterState{Managed: core.UpdaterSelf, AutomaticChecks: false}))
	if len(a.UpdateChecks) != 0 {
		t.Fatal("off default checked on launch")
	}
	a.Press("text:enable")
	if !slices.Equal(a.UpdateChecks, []bool{true}) {
		t.Fatalf("enabling did not start a background check: %v", a.UpdateChecks)
	}
}

// configureUpdates sets the app's runtime configuration for a test, restoring the build's after it.
func configureUpdates(t *testing.T, c updater.Config) {
	t.Helper()
	if err := updater.Configure(c); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { updater.Configure(updater.Config{}) })
}

// A test binary is a plain go build: no -ldflags set the updates, so the runtime configuration alone makes it a build that updates itself.
func TestRuntimeConfigurationUpdatesAPlainGoBuild(t *testing.T) {
	if c := updateConfig(); c.Checks(false) || !c.Development || c.Channel != "" {
		t.Fatalf("a plain go build without configuration: %+v", c)
	}
	key, _ := updatekey.Generate(updatekey.MLDSA65Ed25519)
	old, _ := updatekey.Generate(updatekey.Ed25519)
	configureUpdates(t, updater.Config{Version: "1.2.0", Build: "120", Feed: "https://example.com/nsgo-update.yaml",
		Feeds: map[string]string{"beta": "https://example.com/beta.yaml"}, Keys: []string{key.Public().String(), old.Public().String()},
		Mirrors: []string{"https://mirror.example/"}, Channels: map[string][]string{"beta": {""}},
		Schedule: &updater.Schedule{Checks: true, Downloads: true, Interval: 6 * time.Hour}})
	c := updateConfig()
	if !c.Checks(false) || c.Development || c.Channel != "direct" || c.Version != "1.2.0" || c.CurrentBuild() != "120" {
		t.Fatalf("configured build %+v", c)
	}
	if c.Manifest != "https://example.com/nsgo-update.yaml" || c.Feeds["beta"] != "https://example.com/beta.yaml" ||
		c.ManifestKey != key.Public().String()+" "+old.Public().String() || !slices.Equal(c.Mirrors, []string{"https://mirror.example/"}) ||
		!slices.Equal(c.Channels["beta"], []string{""}) || c.Target != runningTarget() {
		t.Errorf("configured feed %+v", c)
	}
	if s := c.State(false); s.Managed != driver.UpdateManagedSelf || !s.AutomaticChecks || !s.AutomaticDownloads || s.CheckInterval != 6*time.Hour {
		t.Errorf("configured state %+v", s)
	}
	// nsgo dev's builds stay development builds, which check nothing.
	if c := configured(updates.Config{Development: true}, mustConfigured(t), true); c.Checks(false) || !c.Development {
		t.Errorf("nsgo dev's configured build %+v", c)
	}
}

// What nsgo build built in is the default the runtime configuration replaces field by field.
func TestRuntimeConfigurationTakesPrecedenceOverTheBuild(t *testing.T) {
	built := updates.Config{Version: "1.0", Build: "10", Channel: "direct", Manifest: "https://built.example/nsgo-update.yaml", ManifestKey: "built-key",
		Target: "linux_arm64", Mirrors: []string{"https://built-mirror.example/"}, Automatic: true, Interval: time.Hour}
	configureUpdates(t, updater.Config{Mirrors: []string{}, Schedule: &updater.Schedule{}})
	c := configured(built, mustConfigured(t), false)
	if c.Manifest != built.Manifest || c.ManifestKey != "built-key" || c.Target != "linux_arm64" || c.Version != "1.0" || c.Build != "10" {
		t.Errorf("unset fields changed: %+v", c)
	}
	if c.Mirrors == nil || len(c.Mirrors) != 0 || c.Automatic || c.Interval != 0 {
		t.Errorf("set fields kept the build's: %+v", c)
	}
	// A version without a build compares the version.
	configureUpdates(t, updater.Config{Version: "2.0"})
	if c := configured(built, mustConfigured(t), false); c.CurrentBuild() != "2.0" {
		t.Errorf("version 2.0 compares %q", c.CurrentBuild())
	}
	// A store build keeps checking nothing of its own.
	configureUpdates(t, updater.Config{Feed: "https://example.com/nsgo-update.yaml"})
	if c := configured(updates.Config{Channel: "store"}, mustConfigured(t), false); c.Checks(false) {
		t.Errorf("a store build checks %+v", c)
	}
}

func mustConfigured(t *testing.T) core.UpdaterConfig {
	t.Helper()
	rc, ok := core.UpdaterConfigured()
	if !ok {
		t.Fatal("nothing configured")
	}
	return rc
}

// A plain go build configured at run time reads its feed through its mirror, verifies it with its key and offers the package for the platform it runs on, with the releases since its version.
func TestRuntimeConfigurationFindsTheRunningTargetsPackage(t *testing.T) {
	key, _ := updatekey.Generate(updatekey.MLDSA65Ed25519)
	const feed = "https://example.com/downloads/nsgo-update.yaml"
	release := func(build string, days int) updatemanifest.Release {
		return updatemanifest.Release{Version: build, Build: build, Published: time.Date(2026, 12, 1+days, 0, 0, 0, 0, time.UTC), Notes: map[string]updatemanifest.Notes{"": {Text: "- " + build}},
			Targets: map[string][]updatemanifest.Package{
				runningTarget(): {{URL: "hello-" + build + ".pkg", Size: 7, SHA256: strings.Repeat("ab", 32), Kind: updatemanifest.APK}},
				"other_target":  {{URL: "other-" + build + ".pkg", Size: 7, SHA256: strings.Repeat("cd", 32), Kind: updatemanifest.APK}},
			}}
	}
	body, err := (&updatemanifest.Manifest{Name: "Hello", Releases: []updatemanifest.Release{release("1.1.0", 0), release("1.2.0", 1)}}).Marshal()
	if err != nil {
		t.Fatal(err)
	}
	signed, err := updatemanifest.Sign(body, nil, key)
	if err != nil {
		t.Fatal(err)
	}
	var asked []string
	was, wasNoRedirect := imageload.HTTP, imageload.HTTPNoRedirect
	imageload.HTTPNoRedirect = nil
	imageload.HTTP = func(_ context.Context, url string, _ imageload.Header, _ imageload.Progress) (*imageload.Response, error) {
		asked = append(asked, url)
		if url == "https://mirror.example/"+feed {
			return &imageload.Response{Status: 200, Body: signed}, nil
		}
		return &imageload.Response{Status: 404}, nil
	}
	t.Cleanup(func() { imageload.HTTP, imageload.HTTPNoRedirect = was, wasNoRedirect })

	configureUpdates(t, updater.Config{Version: "1.0.0", Feed: feed, Keys: []string{key.Public().String()}, Mirrors: []string{"https://mirror.example/"}})
	c := updateConfig()
	got := updatefeed.Find(context.Background(), c, driver.UpdateRequest{}, func(updatemanifest.Kind, string) bool { return true })
	if got.Err != "" || got.Version != "1.2.0" || got.Download != "https://example.com/downloads/hello-1.2.0.pkg" || got.Size != 7 {
		t.Fatalf("found %+v", got)
	}
	if len(got.Releases) != 2 || got.Releases[1].Version != "1.1.0" || got.Releases[1].Notes[0].Text != "- 1.1.0" {
		t.Errorf("releases since 1.0.0 %+v", got.Releases)
	}
	// The mirror serves, and the origin is asked after it in case its manifest is newer.
	if !slices.Equal(asked, []string{"https://mirror.example/" + feed, feed}) {
		t.Errorf("asked %q", asked)
	}
}

func TestRuntimeWindowsSetupKeepsTheBuildAndCopiesArguments(t *testing.T) {
	setup := &updater.WindowsSetup{
		UninstallKey: "dev.nsgo.hello_is1",
		SilentArgs:   []string{"/VERYSILENT"},
		RelaunchArgs: []string{"/STARTAPP=1"},
	}
	configureUpdates(t, updater.Config{WindowsSetup: setup})
	setup.UninstallKey, setup.SilentArgs[0], setup.RelaunchArgs[0] = "other", "changed", "changed"
	c := configured(updates.Config{ID: "dev.nsgo.hello", Channel: "none"}, mustConfigured(t), false)
	if c.Checks(false) || c.Channel != "none" {
		t.Errorf("a Windows setup enabled updates: %+v", c)
	}
	got := c.WindowsSetup
	if got == nil || got.UninstallKey != "dev.nsgo.hello_is1" || !slices.Equal(got.SilentArgs, []string{"/VERYSILENT"}) || !slices.Equal(got.RelaunchArgs, []string{"/STARTAPP=1"}) {
		t.Errorf("configured setup %+v", got)
	}
}
