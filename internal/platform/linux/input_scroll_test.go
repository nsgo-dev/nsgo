//go:build linux && !android

package linux

import (
	"math"
	"sync"
	"testing"
	"time"
	"unsafe"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/engine"
	"github.com/nsgo-dev/nsgo/internal/platform/scrollbar"
)

func TestLinuxInputAnimatedScrollToLogic(t *testing.T) {
	var mu sync.Mutex
	var events []driver.Event
	eng := engine.Start(noopPlatform{}, func(*core.Scope) core.Node { return core.View{} }, engine.Options{
		Event: func(_ uint32, ev driver.Event) {
			if ev.Kind == driver.EventScroll {
				mu.Lock()
				events = append(events, ev)
				mu.Unlock()
			}
		},
	})
	t.Cleanup(eng.Close)

	drain := func() []driver.Event {
		eng.Sync()
		mu.Lock()
		defer mu.Unlock()
		out := append([]driver.Event(nil), events...)
		events = nil
		return out
	}

	// Stub GTK adjustment accessors and buffer text reader for deterministic logic testing.
	var lower, upper, page, val float64 = 0, 500, 100, 0
	var adjCallback func()
	prevLower := gtkAdjustmentGetLower
	prevUpper := gtkAdjustmentGetUpper
	prevPage := gtkAdjustmentGetPageSize
	prevVal := gtkAdjustmentGetValue
	prevSet := gtkAdjustmentSetValue
	prevBounds := gtkTextBufferGetBounds
	prevText := gtkTextBufferGetText
	prevFree := gFree
	t.Cleanup(func() {
		gtkAdjustmentGetLower = prevLower
		gtkAdjustmentGetUpper = prevUpper
		gtkAdjustmentGetPageSize = prevPage
		gtkAdjustmentGetValue = prevVal
		gtkAdjustmentSetValue = prevSet
		gtkTextBufferGetBounds = prevBounds
		gtkTextBufferGetText = prevText
		gFree = prevFree
	})
	gtkAdjustmentGetLower = func(uintptr) float64 { return lower }
	gtkAdjustmentGetUpper = func(uintptr) float64 { return upper }
	gtkAdjustmentGetPageSize = func(uintptr) float64 { return page }
	gtkAdjustmentGetValue = func(uintptr) float64 { return val }
	gtkAdjustmentSetValue = func(_ uintptr, next float64) {
		clamped := min(max(next, lower), max(upper-page, lower))
		changed := clamped != val
		val = clamped
		if changed && adjCallback != nil {
			adjCallback()
		}
	}
	gtkTextBufferGetBounds = func(uintptr, *textIter, *textIter) {}
	sampleBuf := append([]byte("line1\nline2\nline3"), 0)
	gtkTextBufferGetText = func(uintptr, *textIter, *textIter, int32) uintptr {
		return uintptr(unsafe.Pointer(&sampleBuf[0]))
	}
	gFree = func(uintptr) {}

	w := &window{
		engine:   eng,
		animator: driver.NewAnimator(nil),
		ticking:  true,
		entries:  map[uintptr]*view{},
	}
	w.handle = registerWindow(w)
	t.Cleanup(func() { windowHandles.Delete(w.handle) })
	v := &view{
		id:       1,
		kind:     driver.KindInput,
		frame:    driver.Bounds{Size: driver.Size{Width: 200, Height: 100}},
		style:    &driver.ViewStyle{Opacity: 1},
		input:    &driver.InputConfig{Multiline: true},
		textView: 0x101,
		buffer:   0x102,
		vadj:     0x103,
	}
	w.entries[v.textView] = v
	w.entries[v.buffer] = v
	w.entries[v.vadj] = v
	adjCallback = func() { inputScrollCallback(v.vadj, w.handle) }

	// 1. Animated scrollInputTo eases with cubic ease-out over scrollbar.Animation.
	w.scrollInputTo(v, driver.Point{Y: 200}, true)
	if v.scrolling == nil || v.scrolling.From.Y != 0 || v.scrolling.To.Y != 200 {
		t.Fatalf("animated scrollInputTo did not start OffsetAnimation: %+v", v.scrolling)
	}
	if val != 0 {
		t.Fatalf("animated scrollInputTo jumped immediately to %v", val)
	}
	start := v.scrolling.Start
	if !w.step(v, start.Add(scrollbar.Animation/2), true) {
		t.Fatal("mid-animation step returned keep=false")
	}
	wantMid := 200 * scrollbar.EaseOut(0.5)
	if math.Abs(val-wantMid) > 0.5 || v.scrolling == nil {
		t.Fatalf("mid-animation val = %.2f (scrolling=%v), want %.2f", val, v.scrolling != nil, wantMid)
	}
	if w.step(v, start.Add(scrollbar.Animation), true) {
		t.Fatal("completed step returned keep=true")
	}
	if v.scrolling != nil || math.Abs(val-200) > 0.5 {
		t.Fatalf("completed animation val = %.2f (scrolling=%v), want 200 and nil", val, v.scrolling != nil)
	}
	if got := drain(); len(got) < 2 || math.Abs(float64(got[len(got)-1].Point.Y-200)) > 0.5 || got[len(got)-1].Count != 1 {
		t.Fatalf("animated scroll events = %+v, want final Y=200 Count=1", got)
	}

	// 2. Clamping and no-op animated ScrollTo.
	w.scrollInputTo(v, driver.Point{Y: 9999}, true)
	if v.scrolling == nil || v.scrolling.To.Y != 400 {
		t.Fatalf("clamped scrollInputTo = %+v, want To.Y=400", v.scrolling)
	}
	w.step(v, v.scrolling.Start.Add(scrollbar.Animation), true)
	drain()
	w.scrollInputTo(v, driver.Point{Y: 400}, true)
	if v.scrolling != nil {
		t.Fatal("no-op animated scrollInputTo started an animation")
	}
	if got := drain(); len(got) != 1 || got[0].Count != v.inputScrollApplied {
		t.Fatalf("no-op animated scrollInputTo events = %+v, want 1 event with Count=%d", got, v.inputScrollApplied)
	}

	// 3. ReduceMotion jumps immediately.
	w.env.ReduceMotion = true
	w.scrollInputTo(v, driver.Point{Y: 50}, true)
	if v.scrolling != nil || val != 50 {
		t.Fatalf("ReduceMotion scrollInputTo: val=%v scrolling=%v, want 50 and nil", val, v.scrolling != nil)
	}
	drain()
	w.env.ReduceMotion = false

	// 4. External adjustment change (e.g. user scrollbar drag) cancels in-flight animation,
	// whereas "changed" without value change does not.
	w.scrollInputTo(v, driver.Point{Y: 300}, true)
	inputScrollCallback(v.vadj, w.handle) // unchanged val ("changed" signal)
	if v.scrolling == nil {
		t.Fatal("unchanged adjustment callback spuriously cancelled scrollInputTo")
	}
	gtkAdjustmentSetValue(v.vadj, 80) // external user change
	if v.scrolling != nil {
		t.Fatal("external adjustment change did not cancel animated scrollInputTo")
	}
	if got := drain(); len(got) == 0 || got[len(got)-1].Point.Y != 80 || got[len(got)-1].Count != v.inputScrollApplied {
		t.Fatalf("external cancel events = %+v, want Y=80 Count=%d", got, v.inputScrollApplied)
	}

	// 5. User wheel cancels in-flight animation (even at edge without moving).
	w.scrollInputTo(v, driver.Point{Y: 0}, false)
	drain()
	w.scrollInputTo(v, driver.Point{Y: 200}, true)
	if w.wheelInput(v, -1, true) {
		t.Fatal("upward wheel at top unexpectedly moved")
	}
	if v.scrolling != nil {
		t.Fatal("wheel at top did not cancel in-flight animated scrollInputTo")
	}
	if got := drain(); len(got) != 1 || got[0].Count != v.inputScrollApplied {
		t.Fatalf("edge wheel cancel did not acknowledge Count=%d: %+v", v.inputScrollApplied, got)
	}

	// 6. Key press cancels in-flight animation (modifiers do not).
	w.scrollInputTo(v, driver.Point{Y: 200}, true)
	areaKeyCallback(v.textView, gdkShiftL, 0, gdkShift, w.handle)
	if v.scrolling == nil {
		t.Fatal("Shift key spuriously cancelled animated scrollInputTo")
	}
	areaKeyCallback(v.textView, 'a', 0, 0, w.handle)
	if v.scrolling != nil {
		t.Fatal("typing key did not cancel animated scrollInputTo")
	}
	drain()

	// 7. Mid-flight ReduceMotion snaps to target; deleted view stops stepping.
	w.scrollInputTo(v, driver.Point{Y: 250}, true)
	w.env.ReduceMotion = true
	if w.step(v, v.scrolling.Start.Add(10*time.Millisecond), true) || v.scrolling != nil || val != 250 {
		t.Fatalf("mid-flight ReduceMotion: val=%v scrolling=%v, want 250 and nil", val, v.scrolling != nil)
	}
	w.env.ReduceMotion = false
	drain()

	w.scrollInputTo(v, driver.Point{Y: 0}, true)
	v.deleted = true
	if w.step(v, v.scrolling.Start.Add(10*time.Millisecond), true) || v.scrolling != nil {
		t.Fatal("deleted view kept animated input scroll running")
	}
}
