//go:build windows && nsgo_steam

package windows

import (
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/updates"
)

func startUpdates(updates.Config, *window, func() string) {}
func stopUpdates()                                        {}
func answerUpdateQuit(*window, *driver.MountItem) bool    { return false }
func prepareUpdates(updates.Config, uintptr)              {}
func updaterStatus() driver.UpdaterState {
	return driver.UpdaterState{Managed: driver.UpdateManagedChannel}
}
func (w *window) setUpdatePreference(*driver.UpdatePreference) {}

func (w *window) checkForUpdates(_ bool, id uint32, _ driver.UpdateRequest) {
	w.engine.Dispatch(driver.Event{Kind: driver.EventUpdate, Count: id,
		Data: &driver.Update{Err: "updates: Steam updates the app"}})
}

func (w *window) installPackage(id uint32, _ string) {
	w.engine.Dispatch(driver.NoPackageInstaller(id))
}

// ResolveUpdates leaves c as it is in a build that checks for nothing.
func ResolveUpdates(c updates.Config, _ func(driver.UpdateOrigin) driver.UpdateAction) updates.Config {
	return c
}

// RunStagedSetup does nothing in a build that installs no update.
func RunStagedSetup() {}
