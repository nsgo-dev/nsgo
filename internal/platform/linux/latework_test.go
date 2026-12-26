//go:build linux && !android

package linux

import (
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestLateWorkRunsOnceInItsOrder checks the queue on its own: work that has waited runs after a frame in the order it was queued, its sources then find it done, and what is queued again waits its turn.
func TestLateWorkRunsOnceInItsOrder(t *testing.T) {
	origAdd, origFull := gIdleAdd, gIdleAddFull
	t.Cleanup(func() { gIdleAdd, gIdleAddFull = origAdd, origFull })
	var sources int
	var asked []int32
	gIdleAdd = func(uintptr, uintptr) uint32 { sources++; return 1 }
	gIdleAddFull = func(p int32, _, _, _ uintptr) uint32 { asked = append(asked, p); return 1 }

	var q loopQueue
	var ran []uintptr
	run := func(data uintptr) int32 { ran = append(ran, data); return 0 }
	add := func(data uintptr) { q.add(gPriorityDefaultIdle, 1, data, run) }
	add(1)
	add(2)
	add(1)
	if sources != 3 || len(q.tasks) != 2 {
		t.Fatalf("two callbacks woken three times have %d sources and %d tasks", sources, len(q.tasks))
	}
	q.checkLate(time.Now())
	if len(asked) != 0 {
		t.Fatal("work that has just been queued counts as late")
	}
	late := time.Now().Add(lateAfter)
	q.checkLate(late)
	q.checkLate(late)
	if want := []int32{gPriorityHigh}; !slices.Equal(asked, want) {
		t.Fatalf("late work is scheduled at %v, want %v", asked, want)
	}
	q.runLate()
	if want := []uintptr{1, 2}; !slices.Equal(ran, want) {
		t.Fatalf("late work ran as %v, want %v", ran, want)
	}

	// Queued again before its source fires, it is the source's work.
	add(1)
	if sources != 3 || !q.start(1, 1) || q.start(1, 2) || len(q.tasks) != 0 {
		t.Fatalf("after late work: %d sources, %d tasks left", sources, len(q.tasks))
	}
	add(2)
	if sources != 4 || !q.start(1, 2) {
		t.Fatal("work queued after its source fired has no source")
	}
}

// TestCommitsShowWhileEveryFrameIsSlow draws a window whose frames each take longer than the display shows one, so GDK's redraw is always ready, and checks that a commit and a posted call still get through (#5863).
func TestCommitsShowWhileEveryFrameIsSlow(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	title := "nsgo-native-" + t.Name()
	var set func(string)
	ready := make(chan struct{})
	app := func(cx *core.Scope) core.Node {
		shown := core.NewSignal(cx, title)
		set = func(s string) { cx.Post(func() { shown.Set(s) }) }
		cx.Effect(func() { cx.SetTitle(shown.Get()) })
		close(ready)
		return core.View{Style: core.Style{Width: driver.Pt(100), Height: driver.Pt(100)}}
	}
	w := startTestWindow(t, app, Options{Title: title, Width: 200, Height: 200})
	<-ready
	waitForTitle(t, w, title)

	var slow atomic.Bool
	var frames atomic.Int64
	var now atomic.Value
	now.Store("")
	slow.Store(true)
	tick := newCallback(func(widget, _, _ uintptr) int32 {
		if !slow.Load() {
			return 0
		}
		frames.Add(1)
		now.Store(goString(gtkWindowGetTitle(w.win)))
		time.Sleep(40 * time.Millisecond)
		gtkWidgetQueueDraw(widget)
		return 1
	})
	w.onLoop(t, func() { gtkWidgetAddTickCallback(w.surface, tick, 0, 0) })
	defer slow.Store(false)
	time.Sleep(200 * time.Millisecond)

	// Nothing here may use onLoop, which applies the window's commits itself.
	from := frames.Load()
	posted := make(chan struct{})
	w.post(func() { close(posted) })
	set(title + "|new")
	deadline := time.After(10 * time.Second)
	for now.Load() != title+"|new" {
		select {
		case <-deadline:
			t.Fatalf("after %d slow frames the window still shows the title %q", frames.Load()-from, now.Load())
		case <-time.After(5 * time.Millisecond):
		}
	}
	select {
	case <-posted:
	case <-deadline:
		t.Fatal("the posted call never ran")
	}
	if n := frames.Load() - from; n > 10 {
		t.Errorf("the commit took %d frames to show", n)
	}
}
