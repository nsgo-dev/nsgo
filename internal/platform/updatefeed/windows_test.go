//go:build !nsgo_noupdates

package updatefeed

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/updates"
	"github.com/nsgo-dev/nsgo/internal/updatemanifest"
	"github.com/nsgo-dev/nsgo/updater/updatekey"
)

func windowsRelease(channel, build string, days int) updatemanifest.Release {
	r := linuxRelease(channel, build, days)
	r.Targets = map[string][]updatemanifest.Package{"windows_x64": {
		{URL: "hello-" + build + "-windows-x64-setup.exe", Size: 7, SHA256: strings.Repeat("05", 32), Kind: updatemanifest.Setup},
		{URL: "hello-" + build + "-windows-x64.exe", Size: 8, SHA256: strings.Repeat("06", 32), Kind: updatemanifest.Exe},
	}}
	return r
}

var (
	setupCopy    = driver.UpdateOrigin{Kind: driver.UpdateOriginPackage, Manager: driver.SetupManager, Package: "dev.nsgo.hello", Direct: true, Writable: true}
	portableCopy = driver.UpdateOrigin{Kind: driver.UpdateOriginPortable, Writable: true}
)

// windowsConfig is c resolved for the copy in, as the backend resolves it at launch.
func windowsConfig(key updatekey.SecretKey, in driver.UpdateOrigin, decide func(driver.UpdateOrigin) driver.UpdateAction) updates.Config {
	return config(key, "windows_x64").Decide(in, decide)
}

func defaultAction(in driver.UpdateOrigin) driver.UpdateAction {
	switch {
	case in.Kind == driver.UpdateOriginPortable && in.Writable:
		return driver.UpdateActionReplace
	case in.Kind == driver.UpdateOriginPortable:
		return driver.UpdateActionPage
	}
	return driver.UpdateActionPackage
}

func TestFindSelectsTheWindowsPackageThePolicyChose(t *testing.T) {
	key, _ := updatekey.Generate(updatekey.Ed25519)
	serve(t, map[string][]byte{manifestURL: signed(t, key, windowsRelease("", "11", 0))})
	readOnly := portableCopy
	readOnly.Writable = false
	for _, tc := range []struct {
		name   string
		origin driver.UpdateOrigin
		want   string
		size   int64
	}{
		{"setup", setupCopy, "https://example.com/releases/latest/download/hello-11-windows-x64-setup.exe", 7},
		{"portable", portableCopy, "https://example.com/releases/latest/download/hello-11-windows-x64.exe", 8},
		{"read-only portable", readOnly, "", 0},
	} {
		c := windowsConfig(key, tc.origin, defaultAction)
		got := Find(context.Background(), c, driver.UpdateRequest{}, Windows(c))
		if got.Err != "" || got.Version != "11.0" || got.URL != "https://example.com/releases/11" {
			t.Fatalf("%s: %+v", tc.name, got)
		}
		if got.Download != tc.want || got.Size != tc.size {
			t.Errorf("%s: download %q (%d bytes), want %q", tc.name, got.Download, got.Size, tc.want)
		}
	}

	// A setup's copy whose policy chose replacing, which it cannot take, offers the page.
	c := windowsConfig(key, setupCopy, func(driver.UpdateOrigin) driver.UpdateAction { return driver.UpdateActionReplace })
	if !c.PageOnly {
		t.Fatalf("a setup's copy took a replacement: %+v", c)
	}
	if got := Find(context.Background(), c, driver.UpdateRequest{}, Windows(c)); got.Download != "" || got.Version != "11.0" {
		t.Errorf("page only: %+v", got)
	}

	// A setup's copy in a directory the app may not write cannot run the setup, which never asks for administrator rights.
	unwritable := setupCopy
	unwritable.Writable = false
	if c := windowsConfig(key, unwritable, defaultAction); !c.PageOnly || c.State(false).Managed != driver.UpdateManagedPage {
		t.Errorf("an unwritable setup's copy: %+v", c)
	}
}

func TestWindowsMatchesOnlyItsKindAndExecutables(t *testing.T) {
	key, _ := updatekey.Generate(updatekey.Ed25519)
	setup := Windows(windowsConfig(key, setupCopy, defaultAction))
	portable := Windows(windowsConfig(key, portableCopy, defaultAction))
	for _, tc := range []struct {
		match Match
		kind  updatemanifest.Kind
		link  string
		name  string
		want  bool
	}{
		{setup, updatemanifest.Setup, "https://example.com/a-setup.exe", "setup", true},
		{setup, updatemanifest.Exe, "https://example.com/a.exe", "setup takes no portable", false},
		{portable, updatemanifest.Exe, "https://example.com/a.EXE", "portable", true},
		{portable, updatemanifest.Setup, "https://example.com/a-setup.exe", "portable takes no setup", false},
		{setup, updatemanifest.Setup, "https://example.com/a.msi", "not an executable", false},
		{portable, updatemanifest.Exe, "https://example.com/a.exe.zip", "an archive", false},
	} {
		if got := tc.match(tc.kind, tc.link); got != tc.want {
			t.Errorf("%s: %v", tc.name, got)
		}
	}
}

// TestWindowsChannelsAndPhasedRollouts reads one feed of several channels' releases as a Windows copy: the channel it chose and those it takes, the default stream's, and a phased release only once it reached the installation's group, which only a background check applies.
func TestWindowsChannelsAndPhasedRollouts(t *testing.T) {
	key, _ := updatekey.Generate(updatekey.Ed25519)
	stable := windowsRelease("", "11", 0)
	beta := windowsRelease("beta", "12", 0)
	phased := windowsRelease("", "13", 1)
	phased.PhasedRollout = 24 * time.Hour // a day a group; published a day before now
	serve(t, map[string][]byte{manifestURL: signed(t, key, stable, beta, phased)})
	c := windowsConfig(key, setupCopy, defaultAction)
	for _, tc := range []struct {
		name string
		r    driver.UpdateRequest
		want string
	}{
		{"manual, default stream", driver.UpdateRequest{}, "13.0"},
		{"background, group 0", driver.UpdateRequest{Phased: true, RolloutID: 7}, "13.0"},
		{"background, group 1", driver.UpdateRequest{Phased: true, RolloutID: 1}, "13.0"},
		{"background, group 2", driver.UpdateRequest{Phased: true, RolloutID: 2}, "11.0"},
		{"background, beta, group 2", driver.UpdateRequest{Channel: "beta", Phased: true, RolloutID: 2}, "12.0"},
		{"manual, beta", driver.UpdateRequest{Channel: "beta"}, "13.0"},
	} {
		got := Find(context.Background(), c, tc.r, Windows(c))
		if got.Err != "" || got.Version != tc.want {
			t.Errorf("%s: %+v, want %s", tc.name, got, tc.want)
			continue
		}
		build := strings.TrimSuffix(tc.want, ".0")
		if want := "https://example.com/releases/latest/download/hello-" + build + "-windows-x64-setup.exe"; got.Download != want {
			t.Errorf("%s: download %q, want %q", tc.name, got.Download, want)
		}
	}
}
