package nsgotest

import (
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// SetContrastColors has the platform report colors as the active contrast
// theme's system colors (core.Env.ContrastColors), nil when no contrast theme
// is active, and settles. The rest of the environment stays as the test last
// set it. Under `nsgo test -target` it pins them on the device, as Environment
// does.
func (a *App) SetContrastColors(colors *core.ContrastColors) {
	a.t.Helper()
	if a.owner != nil {
		a.owner.SetContrastColors(colors)
		return
	}
	var env driver.Environment
	if a.env != nil {
		env = *a.env
	}
	if colors != nil {
		c := *colors
		colors = &c
	}
	env.ContrastColors = colors
	a.SetEnvironment(env)
}
