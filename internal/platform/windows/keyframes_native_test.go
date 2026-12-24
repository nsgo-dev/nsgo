//go:build windows

package windows

import (
	"slices"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestReducedMotionKeyframes checks that keyframes that stopped for reduced motion run again once the setting turns off.
func TestReducedMotionKeyframes(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	if !systemFlag(spiGetClientAreaAnimation, true) {
		t.Skip("Windows' animation effects are off")
	}
	hwnd := startApp(t, "nsgo-reduced-motion-keyframes", func(cx *core.Scope) core.Node {
		return core.View{Style: core.Style{Width: core.Pt(50), Height: core.Pt(50), Background: core.RGB(0xff0000),
			Animation: core.KeyframeAnimation{Keyframes: core.KeyframesSpin}}}
	}, 200, 200)
	want := func(what string, runs bool) {
		t.Helper()
		var got bool
		for deadline := time.Now().Add(3 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
			onMain(t, hwnd, func(w *window) {
				got = slices.ContainsFunc(w.animating, func(v *view) bool { return v.viewStyle().Animation.Active() })
			})
			if got == runs {
				return
			}
		}
		t.Errorf("%s, the keyframes tick: %v", what, got)
	}
	want("at first", true)
	// The setting is the whole desktop's, so only the window's view of it changes: pinned, then its own again.
	onMain(t, hwnd, func(w *window) {
		w.envPin = func(e driver.Environment) driver.Environment { e.ReduceMotion = true; return e }
	})
	want("under reduced motion", false)
	onMain(t, hwnd, func(w *window) {
		w.envPin = nil
		w.env.ReduceMotion = true
		w.updateEnvironment()
	})
	want("after it turned off", true)
}
