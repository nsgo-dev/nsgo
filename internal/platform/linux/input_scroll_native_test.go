//go:build linux && !android

package linux

import (
	"fmt"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/scrollbar"
)

// TestMultilineInputAnimatedScrollTo verifies smooth animated Ref.ScrollTo on
// a real GTK 4 GtkScrolledWindow + GtkTextView, including intermediate easing,
// cancellation on user wheel scrolling, and ReduceMotion immediate jumps (#5748).
func TestMultilineInputAnimatedScrollTo(t *testing.T) {
	const title = "nsgo-input-animated-scroll"
	var ref core.Ref
	var root *core.Scope
	w := startTestWindow(t, func(cx *core.Scope) core.Node {
		root = cx
		cx.SetTitle(title)
		return core.Input{
			Ref:          &ref,
			Multiline:    true,
			DefaultValue: strings.Repeat("Animated multiline scroll line.\n", 80),
			Style:        core.Style{Width: core.Pt(320), Height: core.Pt(100)},
		}
	}, Options{Title: title, Width: 320, Height: 100})
	waitForTitle(t, w, title)
	waitSurfaceMapped(t, w)

	var v *view
	waitFrameCondition(t, "multiline input adjustment to overflow", func() bool {
		var ok bool
		w.onLoop(t, func() {
			for _, entry := range w.entries {
				if entry.textView != 0 && entry.vadj != 0 {
					v = entry
					upper := gtkAdjustmentGetUpper(v.vadj)
					lower := gtkAdjustmentGetLower(v.vadj)
					page := gtkAdjustmentGetPageSize(v.vadj)
					ok = upper-lower-page >= 400
					return
				}
			}
		})
		return ok
	})

	stepID := 0
	run := func(fn func()) {
		t.Helper()
		stepID++
		nextTitle := fmt.Sprintf("%s|%d", title, stepID)
		root.Post(func() { fn(); root.SetTitle(nextTitle) })
		waitForTitle(t, w, nextTitle)
	}

	// Ensure ReduceMotion is off for animated checks.
	w.onLoop(t, func() {
		w.envPin = func(e driver.Environment) driver.Environment { e.ReduceMotion = false; return e }
		w.env.ReduceMotion = false
	})

	// 1. Animated Ref.ScrollTo eases smoothly rather than jumping immediately.
	run(func() { ref.ScrollTo(core.Point{Y: 300}, true) })
	var sawIntermediate bool
	waitFrameCondition(t, "animated input scroll to arrive at 300", func() bool {
		var done bool
		w.onLoop(t, func() {
			y := gtkAdjustmentGetValue(v.vadj) - gtkAdjustmentGetLower(v.vadj)
			if y > 1 && y < 295 {
				sawIntermediate = true
			}
			done = v.scrolling == nil && math.Abs(y-300) <= 1.5
		})
		return done
	})
	if !sawIntermediate {
		// Even on a fast headless frame clock, verify deterministic midpoint easing directly.
		w.onLoop(t, func() {
			w.scrollInputTo(v, driver.Point{Y: 0}, false)
			w.scrollInputTo(v, driver.Point{Y: 300}, true)
			if v.scrolling == nil {
				t.Error("scrollInputTo(300, true) did not start OffsetAnimation")
				return
			}
			w.step(v, v.scrolling.Start.Add(scrollbar.Animation/2), true)
			mid := gtkAdjustmentGetValue(v.vadj) - gtkAdjustmentGetLower(v.vadj)
			want := 300 * scrollbar.EaseOut(0.5)
			if math.Abs(mid-want) > 2 {
				t.Errorf("midpoint offset = %.1f, want %.1f", mid, want)
			}
			w.step(v, v.scrolling.Start.Add(scrollbar.Animation), true)
		})
	}

	// 2. User wheel cancels in-flight animated scroll and stays at the user offset.
	var afterWheel float64
	w.onLoop(t, func() {
		w.scrollInputTo(v, driver.Point{Y: 0}, true)
		if v.scrolling == nil {
			t.Error("expected active animation before wheel cancel")
			return
		}
		if !w.wheelInput(v, 1, true) {
			t.Error("wheelInput(1, true) did not move")
			return
		}
		if v.scrolling != nil {
			t.Error("wheelInput did not cancel animated scrollInputTo")
		}
		afterWheel = gtkAdjustmentGetValue(v.vadj) - gtkAdjustmentGetLower(v.vadj)
	})
	time.Sleep(scrollbar.Animation + 50*time.Millisecond)
	w.onLoop(t, func() {
		got := gtkAdjustmentGetValue(v.vadj) - gtkAdjustmentGetLower(v.vadj)
		if math.Abs(got-afterWheel) > 1.5 {
			t.Errorf("cancelled animation moved offset from %.1f to %.1f", afterWheel, got)
		}
	})

	// 3. ReduceMotion makes animated Ref.ScrollTo jump immediately.
	w.onLoop(t, func() {
		w.envPin = func(e driver.Environment) driver.Environment { e.ReduceMotion = true; return e }
		w.env.ReduceMotion = true
		w.scrollInputTo(v, driver.Point{Y: 0}, true)
		if v.scrolling != nil {
			t.Error("ReduceMotion animated scrollInputTo started an animation")
		}
		got := gtkAdjustmentGetValue(v.vadj) - gtkAdjustmentGetLower(v.vadj)
		if got > 1 {
			t.Errorf("ReduceMotion animated scrollInputTo left offset at %.1f, want 0", got)
		}
	})
}
