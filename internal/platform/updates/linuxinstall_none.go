//go:build (linux || darwin) && nsgo_noupdates

package updates

import "github.com/nsgo-dev/nsgo/internal/driver"

// ResolveLinux reports what the path tells about the running copy in a build of the none channel, which checks for nothing and so asks no package manager, and names its sandbox or store as Store.
func ResolveLinux(c Config, exe, appImage, sandbox string, _ func(driver.UpdateOrigin) driver.UpdateAction) Config {
	c.Origin, _ = linuxOriginOf(exe, appImage, sandbox)
	if c.Origin.Kind == driver.UpdateOriginPackage {
		c.Store = c.Origin.Manager
	}
	return c
}
