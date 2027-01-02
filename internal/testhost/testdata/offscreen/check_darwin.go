//go:build darwin && !ios

package offscreen_test

import (
	"testing"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func checkHidden(t *testing.T, _ *nsgotest.App) {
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

func windowFrame(_ *testing.T, _ *nsgotest.App) core.WindowFrame {
	var frame apple.CGRect
	apple.OnMainSync(func() {
		app := objc.ID(apple.Class("NSApplication")).Send(apple.Sel("sharedApplication"))
		windows := app.Send(apple.Sel("windows"))
		for i := range objc.Send[uint](windows, apple.Sel("count")) {
			if w := windows.Send(apple.Sel("objectAtIndex:"), i); objc.Send[bool](w, apple.Sel("isKindOfClass:"), apple.Class("NsgoWindow")) {
				frame = objc.Send[apple.CGRect](w, apple.Sel("frame"))
			}
		}
	})
	return core.WindowFrame{
		Move:   true,
		X:      core.Points(frame.Origin.X),
		Y:      core.Points(frame.Origin.Y),
		Width:  core.Points(frame.Size.Width),
		Height: core.Points(frame.Size.Height),
	}
}
