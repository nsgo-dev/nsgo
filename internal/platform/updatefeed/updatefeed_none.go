//go:build nsgo_noupdates

package updatefeed

import (
	"context"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/updates"
	"github.com/nsgo-dev/nsgo/internal/updatemanifest"
)

// Match reports whether a package of kind at url is one this copy installs.
type Match func(kind updatemanifest.Kind, url string) bool

// Find answers at once in a build of the none channel, which checks nothing, so it links neither the manifest's reader nor its keys.
func Find(_ context.Context, c updates.Config, _ driver.UpdateRequest, _ Match) driver.Update {
	return c.Reply(false)
}

// Linux matches nothing in a build of the none channel.
func Linux(updates.Config) Match { return nil }

// Windows matches nothing in a build of the none channel.
func Windows(updates.Config) Match { return nil }

// Android matches nothing in a build of the none channel.
func Android(updatemanifest.Kind, string) bool { return false }
