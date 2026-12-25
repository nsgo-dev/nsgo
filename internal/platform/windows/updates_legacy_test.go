//go:build windows && !nsgo_steam && !nsgo_noupdates

package windows

import (
	"fmt"
	"os"
	"testing"

	"golang.org/x/sys/windows/registry"
)

// WinSparkle's choices are read from the current user's registry, under a key of the test's own that it removes again.
func TestReadLegacyPreferences(t *testing.T) {
	id := fmt.Sprintf("dev.nsgo.test.legacy-updater-%d", os.Getpid())
	path := winSparkleKey(id)
	t.Cleanup(func() {
		registry.DeleteKey(registry.CURRENT_USER, path)
		registry.DeleteKey(registry.CURRENT_USER, `Software\`+id)
	})
	if got := readLegacyPreferences(path); got != nil {
		t.Fatalf("no key = %+v, want nil", got)
	}
	key, _, err := registry.CreateKey(registry.CURRENT_USER, path, registry.SET_VALUE)
	if err != nil {
		t.Fatal(err)
	}
	defer key.Close()
	// WinSparkle keeps its own settings beside the user's choices, which are no choice to move.
	if err := key.SetStringValue("LastCheckTime", "1700000000"); err != nil {
		t.Fatal(err)
	}
	if got := readLegacyPreferences(path); got != nil {
		t.Fatalf("a key without choices = %+v, want nil", got)
	}
	if err := key.SetStringValue("CheckForUpdates", "0"); err != nil {
		t.Fatal(err)
	}
	if err := key.SetStringValue("NSGoReleaseChannel", "beta"); err != nil {
		t.Fatal(err)
	}
	got := readLegacyPreferences(path)
	if got == nil || got.AutomaticChecks == nil || *got.AutomaticChecks || got.AutomaticDownloads != nil || got.Channel == nil || *got.Channel != "beta" {
		t.Fatalf("WinSparkle's choices = %+v", got)
	}
	if err := key.SetDWordValue("CheckForUpdates", 1); err != nil {
		t.Fatal(err)
	}
	if got := readLegacyPreferences(path); got == nil || got.AutomaticChecks == nil || !*got.AutomaticChecks {
		t.Fatalf("a DWORD choice = %+v", got)
	}
}
