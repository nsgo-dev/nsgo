package capture_test

import (
	"strings"
	"sync"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// TestCanvasBackend checks that each target reports the 2D API its canvases play into, and that a headless run reports none.
func TestCanvasBackend(t *testing.T) {
	target := nsgotest.Target()
	var want core.CanvasBackend
	switch strings.TrimSuffix(target, "_simulator") {
	case "":
	case "macos", "ios", "tvos", "watchos":
		want = core.CanvasBackendCoreGraphics
	case "windows":
		want = core.CanvasBackendDirect2D
	case "linux":
		want = core.CanvasBackendCairo
	case "android":
		want = core.CanvasBackendSkia
	case "web", "harmonyos":
		want = core.CanvasBackendCanvas2D
	case "tui":
		want = core.CanvasBackendTerminal
	default:
		t.Fatalf("no canvas backend known for target %q", target)
	}
	var mu sync.Mutex
	var got core.CanvasBackend
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		cx.Effect(func() {
			backend := cx.Env().CanvasBackend()
			mu.Lock()
			got = backend
			mu.Unlock()
		})
		return core.Canvas{TestID: "canvas", Style: core.Style{Width: core.Pt(40), Height: core.Pt(40)}, Draw: func(d *core.Drawing, size core.Size) {
			d.SetFillColor(core.RGB(0x2060c0)).FillRect(0, 0, float32(size.Width), float32(size.Height))
		}}
	})
	app.Settle()
	mu.Lock()
	defer mu.Unlock()
	if got != want {
		t.Fatalf("Env.CanvasBackend() = %q on target %q, want %q", got, target, want)
	}
}
