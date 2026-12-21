//go:build linux && !android

package linux

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/linux/ffi"
)

// TestVfuncObserverCountsAWindowsCallbacks watches a window of a grid of
// views lay out and draw again: the observer counts
// the NsgoViews' size_allocate and snapshot callbacks with their Go time,
// and the crossing into Go costs something.
func TestVfuncObserverCountsAWindowsCallbacks(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	if err := openLibs(); err != nil {
		t.Skip(err)
	}
	app := func(cx *core.Scope) core.Node {
		var cells []core.Node
		for i := range 40 {
			cells = append(cells, core.View{Style: core.Style{Width: driver.Pt(30), Height: driver.Pt(30),
				Background: driver.RGB(uint32(0x101010 * (i%15 + 1)))}})
		}
		return core.View{Style: core.Style{Width: driver.Pt(320), Height: driver.Pt(200), Direction: core.Row, Wrap: core.Wrap,
			Background: driver.RGB(0xffffff)}, Children: cells}
	}
	w := startTestWindow(t, app, Options{Title: "vfunc-perf", Width: 320, Height: 200})
	var p *vfuncPerf
	w.onLoop(t, func() {
		p = &vfuncPerf{dispatch: measureDispatch()}
		vfuncObserver = p
	})
	t.Cleanup(func() { w.onLoop(t, func() { vfuncObserver = nil }) })
	if p.dispatch <= 0 {
		t.Fatalf("a crossing into Go cost %v", p.dispatch)
	}
	w.onLoop(t, func() {
		for _, v := range w.views {
			if v != nil && v.widget != 0 {
				ffi.GtkWidgetQueueAllocate(v.widget)
				gtkWidgetQueueDraw(v.widget)
			}
		}
	})
	var allocs, snaps int
	var allocGo, snapGo time.Duration
	for deadline := time.Now().Add(5 * time.Second); allocs == 0 || snaps == 0; time.Sleep(20 * time.Millisecond) {
		w.onLoop(t, func() { allocs, snaps, allocGo, snapGo = p.allocs, p.snaps, p.allocGo, p.snapGo })
		if time.Now().After(deadline) {
			t.Fatalf("the observer saw %d size_allocate and %d snapshot callbacks", allocs, snaps)
		}
	}
	if allocGo <= 0 || snapGo <= 0 {
		t.Errorf("the callbacks took %v and %v in Go", allocGo, snapGo)
	}
	w.onLoop(t, func() { t.Log(p.reading()) })
}
