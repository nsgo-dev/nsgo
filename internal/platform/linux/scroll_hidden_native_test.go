//go:build linux && !android

package linux

import (
	"sync"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestScrollKeepsItsOffsetWhileHidden scrolls a list down, hides its column
// with Display: None and shows it again: hidden, the list is laid out at no
// size, but it is not scrolled to its start, and the app hears no scroll.
// Before, the clamp after the layout moved it to 0 and reported that as a
// scroll, which an app took for the user reaching the top.
func TestScrollKeepsItsOffsetWhileHidden(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	var hidden *core.Signal[bool]
	var root *core.Scope
	var mu sync.Mutex
	var scrolls []core.Point
	ready := make(chan struct{})
	app := func(cx *core.Scope) core.Node {
		hidden, root = core.NewSignal(cx, false), cx
		close(ready)
		rows := make([]core.Node, 40)
		for i := range rows {
			rows[i] = core.View{Style: core.Style{Height: core.Pt(50), FlexShrink: core.NoShrink, Background: driver.RGB(uint32(0x101010 * (i%8 + 1)))}}
		}
		return core.View{Style: core.Style{FlexGrow: 1, Direction: core.Column}, Children: []core.Node{
			core.View{
				StyleFunc: func() core.Style {
					st := core.Style{FlexGrow: 1, MinHeight: core.Pt(0), Direction: core.Column}
					if hidden.Get() {
						st.Display = core.DisplayNone
					}
					return st
				},
				Children: []core.Node{
					core.Scroll{TestID: "list", Style: core.Style{FlexGrow: 1, FlexBasis: core.Pt(0), MinHeight: core.Pt(0)},
						OnScroll: func(e core.ScrollEvent) {
							mu.Lock()
							scrolls = append(scrolls, e.Offset)
							mu.Unlock()
						},
						Children: []core.Node{core.View{Style: core.Style{Direction: core.Column}, Children: rows}}},
				},
			},
		}}
	}
	w := startTestWindow(t, app, Options{Title: "nsgo-scroll-hidden", Width: 300, Height: 200})
	<-ready

	var list *view
	waitFor := func(what string, cond func() bool) {
		t.Helper()
		for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(20 * time.Millisecond) {
			ok := false
			w.onLoop(t, func() {
				if list == nil {
					for _, v := range w.views {
						if v != nil && v.viewProps().TestID == "list" {
							list = v
						}
					}
				}
				ok = list != nil && cond()
			})
			if ok {
				return
			}
			if time.Now().After(deadline) {
				t.Fatal(what)
			}
		}
	}
	waitFor("the list was not laid out", func() bool { return list.frame.Size.Height > 0 && list.size.Height > list.frame.Size.Height })
	want := driver.Point{Y: 300}
	w.onLoop(t, func() { w.scrollTo(list, want) })
	waitFor("the list did not scroll", func() bool {
		mu.Lock()
		defer mu.Unlock()
		return list.offset == want && len(scrolls) > 0 && scrolls[len(scrolls)-1] == core.Point(want)
	})
	mu.Lock()
	scrolls = nil
	mu.Unlock()

	root.Post(func() { hidden.Set(true) })
	waitFor("the list was not hidden", func() bool { return list.frame.Size.Height == 0 })
	// A batch or two for a clamp to run and its report to reach the app.
	time.Sleep(200 * time.Millisecond)
	w.onLoop(t, func() {
		if list.offset != want {
			t.Errorf("hidden, the list is at %v, want %v", list.offset, want)
		}
	})

	root.Post(func() { hidden.Set(false) })
	waitFor("the list was not shown again", func() bool { return list.frame.Size.Height > 0 })
	time.Sleep(200 * time.Millisecond)
	w.onLoop(t, func() {
		if list.offset != want {
			t.Errorf("shown again, the list is at %v, want %v", list.offset, want)
		}
	})
	mu.Lock()
	defer mu.Unlock()
	for _, at := range scrolls {
		if at != core.Point(want) {
			t.Errorf("hiding and showing the list scrolled it to %v; reports %v", at, scrolls)
			break
		}
	}
}
