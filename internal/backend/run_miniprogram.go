//go:build js && wasm && nsgominiprogram

package backend

import (
	"os"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/engine"
	"github.com/nsgo-dev/nsgo/internal/platform/miniprogram"
)

// run fills the mini program's page with app.
func run(root engine.App, app func(*core.Scope), o Options) {
	info := core.App()
	miniprogram.Run(rootOf(root, app), miniprogram.Options{Name: name, Version: info.Version, Build: info.Build, Development: info.Development, UpdateChannel: os.Getenv("NSGO_UPDATE_CHANNEL"), ID: id, Fonts: o.Fonts, Appearance: o.Appearance, OnError: o.OnError})
}
