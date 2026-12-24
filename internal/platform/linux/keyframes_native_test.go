//go:build linux && !android

package linux

import (
	"slices"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
)

// TestReducedMotionKeyframes checks that running keyframes stop when reduced motion turns on and run again when it turns off.
func TestReducedMotionKeyframes(t *testing.T) {
	const title = "nsgo-reduced-motion-keyframes"
	w := startTestWindow(t, func(cx *core.Scope) core.Node {
		cx.SetTitle(title + "|ready")
		return core.View{Style: core.Style{Width: core.Pt(50), Height: core.Pt(50), Background: core.RGB(0xff0000),
			Animation: core.KeyframeAnimation{Keyframes: core.KeyframesSpin}}}
	}, Options{Title: title, Width: 200, Height: 200})
	waitForTitle(t, w, title+"|ready")
	want := func(what string, runs bool) {
		t.Helper()
		var got bool
		for deadline := time.Now().Add(3 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
			w.onLoop(t, func() {
				got = slices.ContainsFunc(w.animating, func(v *view) bool { return v.viewStyle().Animation.Active() })
			})
			if got == runs {
				return
			}
		}
		t.Errorf("%s, the keyframes tick: %v", what, got)
	}
	reduce := func(on bool) {
		w.onLoop(t, func() { gObjectSetBool(gtkSettingsGetDefault(), cstr("gtk-enable-animations"), boolInt(!on), 0) })
	}
	t.Cleanup(func() {
		w.onLoop(t, func() { gtkSettingsResetProperty(gtkSettingsGetDefault(), cstr("gtk-enable-animations")) })
	})
	reduce(false)
	want("at first", true)
	reduce(true)
	want("after reduced motion turned on", false)
	reduce(false)
	want("after it turned off", true)
}
