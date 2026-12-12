package nsgotest

import (
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// SetDynamicColors has the platform report colors as the system's dynamic colors (core.Env.DynamicColors), as a new wallpaper does, nil for a device without them, and settles. The rest of the environment stays as the test last set it. Under `nsgo test -target` it pins them on the device, as Environment does.
func (a *App) SetDynamicColors(colors *core.DynamicColors) {
	a.t.Helper()
	if a.owner != nil {
		a.owner.SetDynamicColors(colors)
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
	env.DynamicColors = colors
	a.SetEnvironment(env)
}
