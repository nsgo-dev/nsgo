//go:build windows && !nsgo_steam && !nsgo_noupdates

package windows

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/windows/registry"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/updates"
)

func TestResolveUpdatesChecksTheConfiguredInstallLocation(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	id := fmt.Sprintf("dev.nsgo.test.setup-%d", os.Getpid())
	name := id + "_is1"
	path := `Software\Microsoft\Windows\CurrentVersion\Uninstall\` + name
	key, exists, err := registry.CreateKey(registry.CURRENT_USER, path, registry.SET_VALUE)
	if err != nil {
		t.Fatal(err)
	}
	defer key.Close()
	if exists {
		t.Fatal("test key already exists")
	}
	t.Cleanup(func() { registry.DeleteKey(registry.CURRENT_USER, path) })
	c := updates.Config{ID: id, Channel: "direct", Manifest: "https://example.com/nsgo-update.yaml", ManifestKey: "k"}
	check := func(dir string, want driver.UpdateOriginKind) {
		t.Helper()
		if err := key.SetStringValue("InstallLocation", dir); err != nil {
			t.Fatal(err)
		}
		got := ResolveUpdates(c, func(driver.UpdateOrigin) driver.UpdateAction { return driver.UpdateActionPackage })
		if got.Origin.Kind != want {
			t.Fatalf("directory %q: origin %+v", dir, got.Origin)
		}
		if want == driver.UpdateOriginPackage && (got.Origin.Package != id || got.Origin.Manager != driver.SetupManager || !got.Origin.Direct) {
			t.Fatalf("custom setup changed the app identity: %+v", got.Origin)
		}
	}
	check(filepath.Dir(exe), driver.UpdateOriginPortable)
	c.WindowsSetup = &updates.WindowsSetup{UninstallKey: name}
	check(t.TempDir(), driver.UpdateOriginPortable)
	check(filepath.Dir(exe), driver.UpdateOriginPackage)
}
