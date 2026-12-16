//go:build darwin && !ios && !nsgo_steam && !nsgo_noupdates

package macos

import (
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/updates"
)

// Sparkle's choices are read from real user defaults, a suite of the test's own that it removes again.
func TestReadLegacyPreferences(t *testing.T) {
	onMain(func() {
		name := fmt.Sprintf("dev.nsgo.test.legacy-updater-%d", os.Getpid())
		defaults := objc.ID(apple.Class("NSUserDefaults")).Send(selAlloc).Send(sel("initWithSuiteName:"), apple.NSString(name))
		defer defaults.Send(selRelease)
		defer defaults.Send(sel("removePersistentDomainForName:"), apple.NSString(name))
		if got := readLegacyPreferences(defaults); got != nil {
			t.Errorf("defaults without Sparkle's keys = %+v, want nil", got)
		}
		defaults.Send(sel("setBool:forKey:"), false, apple.NSString("SUEnableAutomaticChecks"))
		got := readLegacyPreferences(defaults)
		if got == nil || got.AutomaticChecks == nil || *got.AutomaticChecks || got.AutomaticDownloads != nil || got.Channel != nil {
			t.Fatalf("automatic checks turned off = %+v", got)
		}
		defaults.Send(sel("setBool:forKey:"), true, apple.NSString("SUAutomaticallyUpdate"))
		defaults.Send(sel("setObject:forKey:"), apple.NSString("beta"), apple.NSString("NSGoReleaseChannel"))
		got = readLegacyPreferences(defaults)
		if got == nil || got.AutomaticChecks == nil || *got.AutomaticChecks || got.AutomaticDownloads == nil || !*got.AutomaticDownloads || got.Channel == nil || *got.Channel != "beta" {
			t.Fatalf("every choice = %+v", got)
		}
		if readLegacyPreferences(0) != nil {
			t.Error("no defaults reported choices")
		}
	})
}

func TestStandaloneAppStartsWithInitialUpdaterState(t *testing.T) {
	onMain(func() {
		loadAppKit()
		config, wasOwn, legacy, prevOwn := updateConfig, ownUpdates, legacyPreferences, own
		defer func() {
			updateConfig, ownUpdates, legacyPreferences, own = config, wasOwn, legacy, prevOwn
		}()
		beta := "beta"
		updateConfig = updates.Config{Channel: "direct", Manifest: "https://example.invalid/nsgo-update.yaml", Automatic: true}
		ownUpdates, legacyPreferences = true, &driver.UpdatePreference{Channel: &beta}
		gotCh := make(chan core.UpdaterState, 1)
		s := startOwn(func(cx *core.Scope) core.Node {
			gotCh <- core.UpdaterStatus(cx)
			return core.View{}
		}, Options{ID: "dev.nsgo.test.updater", Width: 200, Height: 100, Hidden: true})
		defer func() {
			s.close()
			own = nil
		}()
		select {
		case got := <-gotCh:
			if got.Managed != core.UpdaterSelf || got.NativePreferences || !got.ReadsManifest || !got.AutomaticChecks || got.Legacy == nil || *got.Legacy.Channel != "beta" {
				t.Errorf("standalone initial updater state = %+v, want Managed=self ReadsManifest AutomaticChecks and Sparkle's channel", got)
			}
		case <-time.After(5 * time.Second):
			t.Fatal("standalone app did not render initial frame")
		}
	})
}

// Check for Updates… in the default menu runs the app's check where the app reads the release manifest.
func TestDefaultMenuChecksForUpdates(t *testing.T) {
	onMain(func() {
		loadAppKit()
		wasOwn, wasCheck, wasConfig := ownUpdates, checkUpdates, updateConfig
		defer func() { ownUpdates, checkUpdates, updateConfig = wasOwn, wasCheck, wasConfig }()
		ownUpdates, updateConfig = false, updates.Config{Channel: "direct", Manifest: "https://example.invalid/nsgo-update.yaml"}
		if updatesMenu() {
			t.Error("a build that reads no manifest offers Check for Updates…")
		}
		checked := 0
		ownUpdates, checkUpdates = true, func() { checked++ }
		bar := mainMenu("zh-Hans")
		defer bar.Send(selRelease)
		check := bar.Send(selItemAtIndex, 0).Send(sel("submenu")).Send(selItemAtIndex, 2)
		if title := apple.GoString(check.Send(sel("title"))); title != "检查更新…" || objc.Send[objc.SEL](check, sel("action")) != sel("checkForUpdates:") {
			t.Fatalf("Check for Updates… is %q, action %v, want checkForUpdates:", title, objc.Send[objc.SEL](check, sel("action")))
		}
		check.Send(sel("target")).Send(sel("checkForUpdates:"), objc.ID(0))
		if checked != 1 {
			t.Errorf("Check for Updates… ran the app's check %d times, want once", checked)
		}
	})
}
