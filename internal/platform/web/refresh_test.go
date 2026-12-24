//go:build js && wasm

package web

import (
	"fmt"
	"syscall/js"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
)

// Turning Refreshing on while the user reads further down leaves what they read in place.
func TestRefreshingWhileScrolledKeepsTheContent(t *testing.T) {
	var root *core.Scope
	var on *core.Signal[bool]
	s, mount := mountTestApp(t, "nsgo-audit-refresh", 200, 300, func(cx *core.Scope) core.Node {
		root = cx
		on = core.NewSignal(cx, false)
		return core.Scroll{TestID: "scroll", Style: core.Style{Width: core.Pt(200), Height: core.Pt(300)},
			OnRefresh: func() {}, Refreshing: on.Get,
			Children: []core.Node{core.View{TestID: "content", Style: core.Style{Height: core.Pt(2000)}}}}
	})
	v := waitViewByTestID(t, s, mount, "scroll")
	c := waitViewByTestID(t, s, mount, "content")
	time.Sleep(200 * time.Millisecond)
	v.el.Set("scrollTop", 500)
	time.Sleep(100 * time.Millisecond)
	top := func() float64 { return c.el.Call("getBoundingClientRect").Get("top").Float() }
	before := top()
	root.Post(func() { on.Set(true) })
	for deadline := time.Now().Add(3 * time.Second); !v.sc.refreshing && time.Now().Before(deadline); {
		time.Sleep(10 * time.Millisecond)
	}
	if !v.sc.refreshing {
		t.Fatal("never refreshed")
	}
	if after := top(); after != before {
		t.Errorf("refreshing moved the content being read by %v points", after-before)
	}
	if at := v.offset().Y; at != 500 {
		t.Errorf("refreshing reports the offset %v, want 500", at)
	}
	root.Post(func() { on.Set(false) })
	for deadline := time.Now().Add(3 * time.Second); v.sc.refreshing && time.Now().Before(deadline); {
		time.Sleep(10 * time.Millisecond)
	}
	if after := top(); after != before {
		t.Errorf("the refresh's end moved the content being read by %v points", after-before)
	}
}

// A pull let go short of the threshold ends the scroll it began.
func TestReleasedPullEndsTheScroll(t *testing.T) {
	var log []string
	s, mount := mountTestApp(t, "nsgo-audit-pull", 200, 300, func(cx *core.Scope) core.Node {
		return core.Scroll{TestID: "scroll", Style: core.Style{Width: core.Pt(200), Height: core.Pt(300)},
			OnRefresh:         func() { log = append(log, "refresh") },
			OnScrollDragStart: func(core.ScrollEvent) { log = append(log, "dragstart") },
			OnScrollDragEnd:   func(core.ScrollEvent) { log = append(log, "dragend") },
			OnScrollEnd:       func(core.ScrollEvent) { log = append(log, "end") },
			Children:          []core.Node{core.View{Style: core.Style{Height: core.Pt(2000)}}}}
	})
	v := waitViewByTestID(t, s, mount, "scroll")
	time.Sleep(200 * time.Millisecond)
	touch := func(kind string, y float64) {
		points := []any{}
		if kind != "touchend" {
			points = append(points, js.Global().Get("Touch").New(map[string]any{"identifier": 1, "target": v.el, "clientX": 100, "clientY": y}))
		}
		v.el.Call("dispatchEvent", js.Global().Get("TouchEvent").New(kind, map[string]any{"bubbles": true, "cancelable": true, "touches": points, "targetTouches": points}))
	}
	touch("touchstart", 100)
	for y := 110.0; y <= 160; y += 10 {
		touch("touchmove", y)
	}
	pulled := v.sc.pull
	touch("touchend", 0)
	time.Sleep(time.Second)
	if pulled == 0 {
		t.Fatal("nothing was pulled")
	}
	if got := fmt.Sprint(log); got != "[dragstart dragend end]" {
		t.Errorf("a released pull reported %v, want [dragstart dragend end]", got)
	}
}
