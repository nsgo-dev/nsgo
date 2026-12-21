//go:build ios

package ios

import (
	"github.com/ebitengine/purego/objc"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

// snapshotWeb answers a WebSnapshot command with the page WebKit renders, at the display's scale. tvOS has no web views and answers that it cannot.
func (v *view) snapshotWeb(it *driver.MountItem) {
	engine, count := v.surface.engine, it.Count
	opts, _ := it.Data().(*driver.WebSnapshot)
	if v.web == nil || opts == nil {
		engine.Dispatch(driver.Event{Kind: driver.EventFiles, Count: count, Text: driver.NoWebSnapshot})
		return
	}
	scale := ffi.GetFloat(ffi.GetID(v.surface.native, sel("traitCollection")), sel("displayScale"))
	if scale <= 0 {
		scale = ffi.GetFloat(ffi.GetID(objc.ID(apple.Class("UIScreen")), sel("mainScreen")), sel("scale"))
	}
	v.web.Snapshot(*opts, scale, func(data []byte, err error) { engine.Dispatch(driver.CaptureResult(count, data, err)) })
}
