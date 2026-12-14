package nsgotest

import "github.com/nsgo-dev/nsgo/internal/driver"

// SimulateSystemWake reports a system wake from sleep to the app independently
// of window activity or lifecycle, advancing desktop.SystemWakes (and
// core.Env.SystemWakes) by one and settling reactive observers.
func (a *App) SimulateSystemWake() {
	a.t.Helper()
	if a.owner != nil {
		a.owner.SimulateSystemWake()
		return
	}
	a.step("simulateSystemWake()")
	a.dispatch(driver.Event{Kind: driver.EventSystemWake})
}
