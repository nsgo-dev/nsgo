//go:build !nsgo_steam

package updater_test

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func legacy(checks, downloads *bool, channel *string) *core.UpdaterPreferences {
	return &core.UpdaterPreferences{AutomaticChecks: checks, AutomaticDownloads: downloads, Channel: channel}
}

// The choices Sparkle (macOS) and WinSparkle (Windows) kept move into the updater's partition at the first launch.
func TestMigratesLegacyPreferences(t *testing.T) {
	for _, c := range []struct {
		name  string
		state core.UpdaterState
		os    core.OS
	}{
		{"WinSparkle", core.UpdaterState{Managed: core.UpdaterSelf, AutomaticChecks: true, Legacy: legacy(new(false), nil, new("beta"))}, core.OSWindows},
		{"Sparkle", core.UpdaterState{Managed: core.UpdaterSelf, ReadsManifest: true, AutomaticChecks: true, Legacy: legacy(new(false), new(true), new("beta"))}, core.OSMacOS},
	} {
		t.Run(c.name, func(t *testing.T) {
			app, seen, storage := channelApp(t, c.state, nsgotest.Environment(core.Environment{OS: c.os}))
			if seen.AutomaticChecks || seen.Channel != "beta" {
				t.Errorf("Status = %+v, want automatic checks off on beta", *seen)
			}
			want := map[string]string{"automatic": "false", "channel": "beta", "migrated": "1"}
			if c.state.Legacy.AutomaticDownloads != nil {
				want["automatic-downloads"] = "true"
				if !seen.AutomaticDownloads {
					t.Error("Sparkle's automatic downloads were not kept")
				}
			}
			for key, value := range want {
				if got, ok := storage.GetItem(key); !ok || got != value {
					t.Errorf("partition %s = %q, %v, want %q", key, got, ok, value)
				}
			}
			// A choice made here stays, the default stream included, across launches.
			app.Press("text:default")
			if seen.Channel != "" {
				t.Fatalf("Status().Channel = %q after choosing the default stream", seen.Channel)
			}
		})
	}
}

// Once migrated, the earlier updater's choices, which stay where it kept them, no longer apply.
func TestMigratesLegacyPreferencesOnce(t *testing.T) {
	state := core.UpdaterState{Managed: core.UpdaterSelf, AutomaticChecks: true, Legacy: legacy(new(false), nil, new("beta"))}
	_, seen, _ := channelApp(t, state, nsgotest.Environment(core.Environment{OS: core.OSWindows}),
		nsgotest.Storage(map[string]string{"\x00nsgo.updater\x00migrated": "1"}))
	if !seen.AutomaticChecks || seen.Channel != "" {
		t.Errorf("Status = %+v after migrating once, want the defaults", *seen)
	}
}

// A choice the partition already holds wins over the earlier updater's, and a channel no release could be published on is dropped.
func TestMigrationKeepsChoicesMadeHere(t *testing.T) {
	state := core.UpdaterState{Managed: core.UpdaterSelf, Legacy: legacy(new(false), nil, new("not a channel"))}
	_, seen, storage := channelApp(t, state, nsgotest.Environment(core.Environment{OS: core.OSWindows}),
		nsgotest.Storage(map[string]string{"\x00nsgo.updater\x00automatic": "true"}))
	if !seen.AutomaticChecks || seen.Channel != "" {
		t.Errorf("Status = %+v, want the partition's automatic checks and no channel", *seen)
	}
	if _, ok := storage.GetItem("migrated"); !ok {
		t.Error("the migration left no mark")
	}
}

// Without anything an earlier updater kept, nothing is written.
func TestNoLegacyPreferencesWritesNothing(t *testing.T) {
	_, _, storage := channelApp(t, core.UpdaterState{Managed: core.UpdaterSelf, AutomaticChecks: true}, nsgotest.Environment(core.Environment{OS: core.OSWindows}))
	if _, ok := storage.GetItem("migrated"); ok {
		t.Error("a build no earlier updater ran marked a migration")
	}
}
