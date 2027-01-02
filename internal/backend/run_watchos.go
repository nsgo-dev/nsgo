//go:build ios && nsgowatch

package backend

import (
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/engine"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/watchos"
)

func run(root engine.App, app func(*core.Scope), o Options) {
	driver.RuntimeReporter = apple.RuntimeInfo
	watchos.Run(rootOf(root, app), watchos.Options{ID: id, Fonts: o.Fonts, Appearance: o.Appearance, OnError: o.OnError})
}
