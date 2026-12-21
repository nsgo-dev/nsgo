//go:build ios && nsgotest

package ios

import (
	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/engine"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

// HudStopsWithSurfaceForTest shows a performance HUD over a surface of its own, closes the surface and reports whether the HUD stopped sampling, left the traces and let its panel go.
func HudStopsWithSurfaceForTest() (stopped, forgotten, removed bool) {
	onMainSync(func() {
		s := newSurface(nil, Options{})
		s.native = ffi.GetIDOfRect(ffi.GetID(objc.ID(apple.Class("UIView")), selAlloc), sel("initWithFrame:"), apple.Rect(0, 0, 200, 100))
		defer ffi.Send(s.native, selRelease)
		s.perf = engine.NewPerfMonitor()
		s.hud = newHud(s, s.perf)
		h := s.hud
		ffi.Send(h.panel, sel("retain"))
		defer ffi.Send(h.panel, selRelease)
		s.close()
		select {
		case <-h.done:
			stopped = s.hud == nil && s.perf == nil
		default:
		}
		_, kept := perfTraces[h.trace]
		forgotten = !kept
		removed = ffi.GetID(h.panel, sel("superview")) == 0
	})
	return stopped, forgotten, removed
}
