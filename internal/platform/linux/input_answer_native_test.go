//go:build linux && !android

package linux

import (
	"fmt"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/linux/ffi"
)

// TestInputAnswerAppliesBeforePaint makes input whose commit lands a little
// after GDK started its frame apply inside that frame's before-paint, as
// NSH's answer_before_paint does, instead of waiting a whole refresh.
//
// The frame waits a few milliseconds at most, which a loaded runner's engine can miss (#4903), so the test lifts that bound and its handler takes longer than any frame's budget: what it checks is that the frame applies the answer, not how fast the machine is.
func TestInputAnswerAppliesBeforePaint(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	budget := inputAnswerBudget
	inputAnswerBudget = func(uintptr, bool) time.Duration { return 10 * time.Second }
	t.Cleanup(func() { inputAnswerBudget = budget })
	title := "nsgo-answer-" + t.Name()
	app := func(cx *core.Scope) core.Node {
		entered := core.NewSignal(cx, 0)
		cx.Effect(func() { cx.SetTitle(fmt.Sprintf("%s|%d", title, entered.Get())) })
		return core.View{
			Style: core.Style{Width: driver.Pt(200), Height: driver.Pt(120), Background: driver.RGB(0xffffff)},
			Children: []core.Node{
				core.View{
					TestID: "hover",
					Style:  core.Style{Width: driver.Pt(100), Height: driver.Pt(80), Background: driver.RGB(0x123456)},
					OnMouseEnter: func(core.MouseEvent) {
						time.Sleep(2 * idleAnswerMax)
						entered.Update(func(n int) int { return n + 1 })
					},
				},
			},
		}
	}
	w := startTestWindow(t, app, Options{Title: title, Width: 200, Height: 120})
	waitForTitle(t, w, title+"|0")
	// GTK can set the title before the first mount presents the window. Wait only for setup, never between input and before-paint.
	waitFrameCondition(t, "input surface did not acquire a frame clock", func() bool {
		var ready bool
		w.onLoop(t, func() { ready = ffi.GtkWidgetGetMapped(w.surface) != 0 && ffi.GtkWidgetGetFrameClock(w.surface) != 0 })
		return ready
	})

	var got, clock uintptr
	var handler uint64
	w.onLoop(t, func() {
		clock = ffi.GtkWidgetGetFrameClock(w.surface)
		motionCallback(0, 50, 40, w.handle)
		w.noteInput(0)
		handler = w.answer.handler
		// The frame clock's before-paint runs before GTK paints, without the main loop turning between the input and its answer.
		inputBeforePaintCallback(clock, w.handle)
		got = ffi.GtkWindowGetTitle(w.win)
	})
	if clock == 0 || handler == 0 || w.answer.clock != clock {
		t.Fatalf("frame clock %#x, before-paint handler %d, answer clock %#x: the input's frame is not watched", clock, handler, w.answer.clock)
	}
	if page := goString(got); page != title+"|1" {
		t.Fatalf("title at before-paint = %q, want %q: the input's answer missed the frame", page, title+"|1")
	}
}
