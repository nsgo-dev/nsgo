//go:build darwin && !ios && !nsgo_steam && nsgo_noupdates

package macos

import (
	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/updates"
)

const updatesEnabled = false

var updateConfig updates.Config

// ResolveUpdates leaves c as it is: a build of the none channel checks nothing.
func ResolveUpdates(c updates.Config, _ func(driver.UpdateOrigin) driver.UpdateAction) updates.Config {
	return c
}

func startUpdater(opts Options) { updateConfig = opts.Updates }

func updatesMenu() bool { return false }

func updatesMenuTarget() objc.ID { return 0 }

func updaterStatus() driver.UpdaterState { return updateConfig.State(false) }

func (*surface) setUpdatePreference(*driver.UpdatePreference) {}

func (s *surface) checkForUpdates(_ bool, id uint32, _ driver.UpdateRequest) {
	c := updateConfig
	state := c.State(false)
	u := driver.Update{App: c.App, Current: c.Version, Managed: state.Managed, Store: state.Store}
	s.engine.Dispatch(driver.Event{Kind: driver.EventUpdate, Count: id, Data: &u})
}

func (s *surface) installPackage(id uint32, _ string) {
	s.engine.Dispatch(driver.NoPackageInstaller(id))
}
