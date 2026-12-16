//go:build darwin && !ios && nsgo_steam

package macos

import (
	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/updates"
)

const updatesEnabled = false

// ResolveUpdates leaves c as it is: Steam updates the app.
func ResolveUpdates(c updates.Config, _ func(driver.UpdateOrigin) driver.UpdateAction) updates.Config {
	return c
}

func startUpdater(Options) {}

func updatesMenu() bool { return false }

func updatesMenuTarget() objc.ID { return 0 }

func updaterStatus() driver.UpdaterState {
	return driver.UpdaterState{Managed: driver.UpdateManagedChannel}
}
func (s *surface) setUpdatePreference(*driver.UpdatePreference) {}

func (s *surface) checkForUpdates(_ bool, id uint32, _ driver.UpdateRequest) {
	s.engine.Dispatch(driver.Event{Kind: driver.EventUpdate, Count: id,
		Data: &driver.Update{Err: "updates: Steam updates the app"}})
}

func (s *surface) installPackage(id uint32, _ string) {
	s.engine.Dispatch(driver.NoPackageInstaller(id))
}
