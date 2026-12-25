//go:build nsgo_steam

package updater

import (
	"errors"

	"github.com/nsgo-dev/nsgo/core"
)

// Check does nothing in a Steam build, which Steam updates.
func Check(*core.Scope) {}

// CheckInBackground does nothing in a Steam build, which Steam updates.
func CheckInBackground(*core.Scope) {}

// CheckDaily does nothing in a Steam build, which Steam updates.
func CheckDaily(*core.Scope) {}

// Find answers at once that Steam updates a Steam build.
func Find(cx *core.Scope, _ bool, done func(Update)) {
	if done != nil {
		c := CapabilityOf(cx)
		done(Update{Managed: c.Managed, Store: c.Store})
	}
}

var errSteam = errors.New("updater: Steam updates this build")

// Download fails in a Steam build, which Steam updates.
func Download(_ *core.Scope, _ Update, done func(error)) {
	if done != nil {
		done(errSteam)
	}
}

// Install fails in a Steam build, which Steam updates.
func Install(_ *core.Scope, done func(error)) {
	if done != nil {
		done(errSteam)
	}
}

// InstallOnQuit does nothing in a Steam build, which Steam updates.
func InstallOnQuit(*core.Scope) {}
