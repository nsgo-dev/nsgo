package nsgotest

import (
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// SetAccentColor has the platform report c as the system's accent color
// (core.Env.AccentColor), 0 for none, and settles. The rest of the environment
// stays as the test last set it. Under `nsgo test -target` it pins it on the
// device, as Environment does.
func (a *App) SetAccentColor(c core.Color) {
	a.t.Helper()
	if a.owner != nil {
		a.owner.SetAccentColor(c)
		return
	}
	var env driver.Environment
	if a.env != nil {
		env = *a.env
	}
	env.AccentColor = c
	a.SetEnvironment(env)
}
