//go:build darwin && !ios

package offscreen_test

import (
	"sync/atomic"
	"testing"

	"github.com/ebitengine/purego/objc"

	_ "github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestMain(m *testing.M) { nsgotest.Main(m) }

// Run with nsgo test -target macos -offscreen. A headless substitution
// cannot supply a native NSWindow, deliver its click or draw its pixels.
func TestOffscreenPress(t *testing.T) {
	var pressed, down atomic.Bool
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		return core.View{TestID: "red", Style: core.Style{
			Width: core.Pt(200), Height: core.Pt(160), Background: core.RGB(0xff0000),
		}, OnPress: func(core.PressEvent) { pressed.Store(true) },
			OnMouseDown: func(core.MouseButtonEvent) { down.Store(true) }}
	}, nsgotest.Size(200, 160))
	checkHidden(t)
	app.Press("id:red")
	if !pressed.Load() {
		t.Fatal("the native view did not receive the press")
	}
	if !down.Load() {
		t.Error("the surface's event monitor did not see the mouse down")
	}
	img := app.Capture()
	b := img.Bounds()
	if r, g, blue, _ := img.At(b.Dx()/2, b.Dy()/2).RGBA(); r < 0xc000 || g > 0x4000 || blue > 0x4000 {
		t.Errorf("center pixel = (%d, %d, %d), want red", r, g, blue)
	}
	checkHidden(t)
}

func checkHidden(t *testing.T) {
	t.Helper()
	apple.OnMainSync(func() {
		app := objc.ID(apple.Class("NSApplication")).Send(apple.Sel("sharedApplication"))
		const accessory = 1
		if objc.Send[int](app, apple.Sel("activationPolicy")) != accessory {
			t.Error("offscreen host can appear in the Dock")
		}
		if objc.Send[bool](app, apple.Sel("isActive")) || app.Send(apple.Sel("keyWindow")) != 0 {
			t.Error("offscreen host took focus")
		}
		windows := app.Send(apple.Sel("windows"))
		found := false
		for i := range objc.Send[uint](windows, apple.Sel("count")) {
			w := windows.Send(apple.Sel("objectAtIndex:"), i)
			if objc.Send[bool](w, apple.Sel("isVisible")) {
				t.Error("offscreen host showed a window")
			}
			if objc.Send[bool](w, apple.Sel("isKindOfClass:"), apple.Class("NsgoWindow")) {
				found = true
			}
		}
		if !found {
			t.Error("no native NSGo window")
		}
	})
}
