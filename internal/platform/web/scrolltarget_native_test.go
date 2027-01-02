//go:build js && wasm && nsgotest

package web

import (
	"sync"
	"syscall/js"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestScrollTargetNativeTouchDragAndWheel drives real Chromium CDP touch drags
// (Input.dispatchTouchEvent) and wheel turns over a View.ScrollTarget overlay
// with the production `* { touch-action: pan-x pan-y; }` rule active, verifying
// zero pointercancel, zero page scroll, sibling target scrolling, inner
// cross-axis scroll precedence, and press cancellation (#2610, #5794).
func TestScrollTargetNativeTouchDragAndWheel(t *testing.T) {
	g := js.Global()
	doc := g.Get("document")
	if !doc.Truthy() || g.Get("nsgoTest").Type() != js.TypeFunction {
		t.Skip("requires the browser test host: run with nsgo test -target web")
	}

	style := doc.Call("createElement", "style")
	style.Set("textContent", "* { touch-action: pan-x pan-y; }\nhtml, body { margin: 0; height: auto; min-height: 2000px; }")
	doc.Get("head").Call("appendChild", style)
	defer style.Call("remove")

	mount := doc.Call("createElement", "div")
	mount.Set("id", "nsgo-scrolltarget-native-test")
	setStyle(mount, map[string]string{"width": "360px", "height": "420px", "position": "relative"})
	doc.Get("body").Call("appendChild", mount)
	defer mount.Call("remove")

	g.Call("scrollTo", 0, 0)

	var (
		mu         sync.Mutex
		btnPresses int
		pCancels   int
	)
	listRef := new(core.Ref)
	s := open(func(*core.Scope) core.Node {
		return core.View{
			Style: core.Style{Width: core.Pt(360), Height: core.Pt(420)},
			Children: []core.Node{
				core.Scroll{
					TestID: "list",
					Ref:    listRef,
					Style:  core.Style{Position: core.Absolute, Left: core.Pt(0), Top: core.Pt(0), Width: core.Pt(360), Height: core.Pt(420)},
					Children: []core.Node{
						core.View{Style: core.Style{Width: core.Pt(360), Height: core.Pt(2000)}},
					},
				},
				core.View{
					TestID:       "overlay",
					Style:        core.Style{Position: core.Absolute, Left: core.Pt(0), Top: core.Pt(0), Width: core.Pt(360), Height: core.Pt(180), Direction: core.Column},
					ScrollTarget: func() *core.Ref { return listRef },
					Children: []core.Node{
						core.View{
							TestID: "btn",
							Style:  core.Style{Width: core.Pt(360), Height: core.Pt(90)},
							OnPress: func(core.PressEvent) {
								mu.Lock()
								btnPresses++
								mu.Unlock()
							},
						},
						core.Scroll{
							TestID:     "tabs",
							Horizontal: true,
							Style:      core.Style{Width: core.Pt(360), Height: core.Pt(90)},
							Children: []core.Node{
								core.View{Style: core.Style{Width: core.Pt(1200), Height: core.Pt(90)}},
							},
						},
					},
				},
			},
		}
	}, Options{Mount: "#nsgo-scrolltarget-native-test"}, nil)
	defer s.engine.Close()

	list := waitViewByTestID(t, s, mount, "list")
	overlay := waitViewByTestID(t, s, mount, "overlay")
	btn := waitViewByTestID(t, s, mount, "btn")
	tabs := waitViewByTestID(t, s, mount, "tabs")

	waitUntil(t, 3*time.Second, "ScrollTarget native test layout and touch-action", func() bool {
		return list.kind == driver.KindScroll &&
			overlay.viewProps().ScrollTarget == list.id &&
			list.el.Get("scrollHeight").Float() >= 1800 &&
			tabs.el.Get("scrollWidth").Float() >= 1000 &&
			g.Call("getComputedStyle", overlay.el).Get("touchAction").String() == "pan-x"
	})
	s.engine.Sync()

	cancelListener := js.FuncOf(func(js.Value, []js.Value) any {
		mu.Lock()
		pCancels++
		mu.Unlock()
		return nil
	})
	s.host.Call("addEventListener", "pointercancel", cancelListener, true)
	defer func() {
		s.host.Call("removeEventListener", "pointercancel", cancelListener, true)
		cancelListener.Release()
	}()

	touchDrag := func(x0, y0, x1, y1 float64) {
		t.Helper()
		err := new(testSurface).do(map[string]any{
			"op": "touchDrag",
			"path": []map[string]any{
				{"x": x0, "y": y0},
				{"x": x1, "y": y1},
			},
		})
		if err != nil {
			t.Fatalf("touchDrag failed: %v", err)
		}
		s.engine.Sync()
	}

	// 1. Vertical CDP touch drag across the button on the overlay scrolls the sibling list.
	br := btn.el.Call("getBoundingClientRect")
	bx := br.Get("left").Float() + 180
	by := br.Get("top").Float() + 75
	touchDrag(bx, by, bx, by-70)

	waitUntil(t, 2*time.Second, "sibling list scrolled by CDP touch drag", func() bool {
		return list.el.Get("scrollTop").Float() >= 40
	})
	mu.Lock()
	gotCancels, gotPresses := pCancels, btnPresses
	mu.Unlock()
	if gotCancels != 0 {
		t.Fatalf("vertical ScrollTarget touch drag saw %d pointercancel events, want 0", gotCancels)
	}
	if gotPresses != 0 {
		t.Fatalf("vertical ScrollTarget touch drag fired %d button presses, want 0", gotPresses)
	}
	if sy := g.Get("scrollY").Float(); sy != 0 {
		t.Fatalf("page scrolled during ScrollTarget touch drag: window.scrollY = %v, want 0", sy)
	}

	// Wait for any glide from the drag to settle before checking cross-axis drag.
	waitUntil(t, 3*time.Second, "handGlide to settle", func() bool {
		return s.gestures.handGlide == nil
	})

	// 2. Horizontal CDP touch drag on inner horizontal Scroll scrolls tabs without moving list.
	beforeListTop := list.el.Get("scrollTop").Float()
	tr := tabs.el.Call("getBoundingClientRect")
	tx := tr.Get("left").Float() + 260
	ty := tr.Get("top").Float() + 45
	touchDrag(tx, ty, tx-140, ty)

	waitUntil(t, 2*time.Second, "inner horizontal tabs scrolled by CDP touch drag", func() bool {
		return tabs.el.Get("scrollLeft").Float() >= 40
	})
	if got := list.el.Get("scrollTop").Float(); got != beforeListTop {
		t.Fatalf("list moved during inner horizontal tabs drag: got %v, want %v", got, beforeListTop)
	}

	// 3. Real CDP mouse wheel turn over the overlay scrolls the sibling list further.
	beforeWheelTop := list.el.Get("scrollTop").Float()
	if err := new(testSurface).do(map[string]any{
		"op": "wheel", "x": bx, "y": by, "dx": 0, "dy": 120,
	}); err != nil {
		t.Fatalf("CDP wheel failed: %v", err)
	}
	waitUntil(t, 3*time.Second, "sibling list scrolled by CDP wheel", func() bool {
		return list.el.Get("scrollTop").Float() >= beforeWheelTop+100
	})
}
