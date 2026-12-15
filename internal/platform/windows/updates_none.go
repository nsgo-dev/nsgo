//go:build windows && !nsgo_steam && nsgo_noupdates

package windows

import (
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/updates"
)

var winUpdateConfig updates.Config

func startUpdates(updates.Config, *window, func() string)    {}
func stopUpdates()                                           {}
func answerUpdateQuit(*window, *driver.MountItem) bool       { return false }
func prepareUpdates(c updates.Config, _ uintptr)             { winUpdateConfig = c }
func updaterStatus() driver.UpdaterState                     { return winUpdateConfig.State(false) }
func (*window) setUpdatePreference(*driver.UpdatePreference) {}

func (w *window) checkForUpdates(_ bool, id uint32, _ driver.UpdateRequest) {
	c := winUpdateConfig
	state := c.State(false)
	u := driver.Update{App: c.App, Current: c.Version, Managed: state.Managed, Store: state.Store}
	w.engine.Dispatch(driver.Event{Kind: driver.EventUpdate, Count: id, Data: &u})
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
