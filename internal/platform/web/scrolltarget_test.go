//go:build js && wasm

package web

import (
	"math"
	"strings"
	"sync"
	"syscall/js"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

func waitUntil(t *testing.T, timeout time.Duration, desc string, cond func() bool) {
	t.Helper()
	for deadline := time.Now().Add(timeout); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		if cond() {
			return
		}
	}
	t.Fatalf("timed out waiting for %s", desc)
}

func dispatchTouchPointer(target js.Value, typ string, id int, x, y float64) js.Value {
	ev := js.Global().Get("PointerEvent").New(typ, map[string]any{
		"bubbles":     true,
		"cancelable":  true,
		"pointerId":   id,
		"button":      0,
		"pointerType": "touch",
		"clientX":     x,
		"clientY":     y,
	})
	target.Call("dispatchEvent", ev)
	return ev
}

// Discrete mouse-wheel notches move directly on Apple hosts (macOS/iOS) without
// scheduling a multi-frame glide, and glide on non-Apple hosts whose browsers
// ease mouse-wheel turns (#4945, #5794).
func TestWheelNotchDirectOnAppleHost(t *testing.T) {
	origDirect := wheelNotchesDirect
	t.Cleanup(func() { wheelNotchesDirect = origDirect })

	var mu sync.Mutex
	var scrollEnds int

	s, mount := mountTestApp(t, "nsgo-wheel-direct-test", 320, 420, func(*core.Scope) core.Node {
		return core.View{
			Style: core.Style{Width: core.Pt(320), Height: core.Pt(420), Direction: core.Column},
			Children: []core.Node{
				core.Scroll{
					TestID: "list",
					Style:  core.Style{Width: core.Pt(320), Height: core.Pt(240)},
					OnScrollEnd: func(core.ScrollEvent) {
						mu.Lock()
						scrollEnds++
						mu.Unlock()
					},
					Children: []core.Node{
						core.View{Style: core.Style{Width: core.Pt(320), Height: core.Pt(1200)}},
					},
				},
				core.Input{
					TestID:       "notes",
					Multiline:    true,
					DefaultValue: strings.Repeat("line of text\n", 80),
					Style:        core.Style{Width: core.Pt(320), Height: core.Pt(140)},
				},
			},
		}
	})

	list := waitViewByTestID(t, s, mount, "list")
	notes := waitViewByTestID(t, s, mount, "notes")
	waitUntil(t, 3*time.Second, "list scroll extent", func() bool {
		return list.el.Get("scrollHeight").Float() > 800 && notes.inner.Get("scrollHeight").Float() > 400
	})

	lr := list.el.Call("getBoundingClientRect")
	lx, ly := lr.Get("left").Float()+80, lr.Get("top").Float()+80
	nr := notes.inner.Call("getBoundingClientRect")
	nx, ny := nr.Get("left").Float()+80, nr.Get("top").Float()+40

	t.Run("apple host moves directly without glide", func(t *testing.T) {
		wheelNotchesDirect = true
		s.gestures.scroll = nil
		list.el.Set("scrollTop", 0)
		notes.inner.Set("scrollTop", 0)
		mu.Lock()
		beforeEnds := scrollEnds
		mu.Unlock()

		ev := dispatchWheel(list.el, map[string]any{
			"clientX": lx, "clientY": ly, "deltaX": 0, "deltaY": 120, "deltaMode": 0,
		})
		if !ev.Get("defaultPrevented").Bool() {
			t.Fatal("expected wheel event to be prevented")
		}
		if got := list.el.Get("scrollTop").Float(); got != 120 {
			t.Fatalf("immediate scrollTop after direct notch = %v, want 120", got)
		}
		if g := *list.gliding(); g == nil || g.frame.Truthy() {
			t.Fatalf("expected direct notch to schedule no glide animation frame (glide=%+v)", g)
		}

		// A second consecutive notch also lands immediately.
		dispatchWheel(list.el, map[string]any{
			"clientX": lx, "clientY": ly, "deltaX": 0, "deltaY": 80, "deltaMode": 0,
		})
		if got := list.el.Get("scrollTop").Float(); got != 200 {
			t.Fatalf("immediate scrollTop after second direct notch = %v, want 200", got)
		}
		if g := *list.gliding(); g == nil || g.frame.Truthy() {
			t.Fatalf("expected second direct notch to schedule no glide animation frame")
		}

		waitUntil(t, 2*time.Second, "OnScrollEnd after direct notches", func() bool {
			mu.Lock()
			defer mu.Unlock()
			return scrollEnds > beforeEnds
		})

		// Multiline textarea also moves directly on Apple hosts.
		s.gestures.scroll = nil
		dispatchWheel(notes.inner, map[string]any{
			"clientX": nx, "clientY": ny, "deltaX": 0, "deltaY": 100, "deltaMode": 0,
		})
		if got := notes.inner.Get("scrollTop").Float(); got != 100 {
			t.Fatalf("immediate multiline input scrollTop = %v, want 100", got)
		}
		if g := *notes.gliding(); g == nil || g.frame.Truthy() {
			t.Fatalf("expected direct notch on multiline input to schedule no glide frame")
		}
		s.dropGlide(notes)
	})

	t.Run("non-apple host glides notches", func(t *testing.T) {
		wheelNotchesDirect = false
		s.gestures.scroll = nil
		s.dropGlide(list)
		list.el.Set("scrollTop", 0)
		mu.Lock()
		beforeEnds := scrollEnds
		mu.Unlock()

		dispatchWheel(list.el, map[string]any{
			"clientX": lx, "clientY": ly, "deltaX": 0, "deltaY": 120, "deltaMode": 0,
		})
		if got := list.el.Get("scrollTop").Float(); got != 0 {
			t.Fatalf("non-apple notch jumped immediately to %v before glide frame, want 0", got)
		}
		if g := *list.gliding(); g == nil || !g.frame.Truthy() {
			t.Fatalf("expected non-apple notch to schedule glide animation frame")
		}
		waitUntil(t, 3*time.Second, "non-apple glide settle", func() bool {
			mu.Lock()
			ends := scrollEnds
			mu.Unlock()
			return math.Abs(list.el.Get("scrollTop").Float()-120) <= 1 && ends > beforeEnds
		})
	})
}

// View.ScrollTarget redirects wheel and touchpad events over a sibling overlay
// to the target scroll view while keeping overlay presses, inner scroll views,
// dynamic target switches, and ancestor OnWheel isolation intact (#2610, #5794).
func TestScrollTargetWheelHandoff(t *testing.T) {
	origDirect := wheelNotchesDirect
	wheelNotchesDirect = true
	t.Cleanup(func() { wheelNotchesDirect = origDirect })

	var mu sync.Mutex
	var outerWheelHits int
	var btnPresses int
	var targetSig *core.Signal[string]
	listARef, listBRef := new(core.Ref), new(core.Ref)

	s, mount := mountTestApp(t, "nsgo-scrolltarget-wheel-test", 360, 360, func(cx *core.Scope) core.Node {
		targetSig = core.NewSignal(cx, "a")
		return core.View{
			TestID: "outer-window",
			Style:  core.Style{Width: core.Pt(360), Height: core.Pt(360)},
			OnWheel: func(core.WheelEvent) bool {
				mu.Lock()
				outerWheelHits++
				mu.Unlock()
				return true
			},
			Children: []core.Node{
				core.Scroll{
					TestID: "list-a",
					Ref:    listARef,
					Style:  core.Style{Position: core.Absolute, Left: core.Pt(0), Top: core.Pt(0), Width: core.Pt(180), Height: core.Pt(360)},
					Children: []core.Node{
						core.View{Style: core.Style{Width: core.Pt(180), Height: core.Pt(1200)}},
					},
				},
				core.Scroll{
					TestID: "list-b",
					Ref:    listBRef,
					Style:  core.Style{Position: core.Absolute, Left: core.Pt(180), Top: core.Pt(0), Width: core.Pt(180), Height: core.Pt(360)},
					Children: []core.Node{
						core.View{Style: core.Style{Width: core.Pt(180), Height: core.Pt(1200)}},
					},
				},
				core.View{
					TestID: "overlay",
					Style:  core.Style{Position: core.Absolute, Left: core.Pt(0), Top: core.Pt(0), Width: core.Pt(360), Height: core.Pt(120), Direction: core.Column},
					ScrollTarget: func() *core.Ref {
						switch targetSig.Get() {
						case "a":
							return listARef
						case "b":
							return listBRef
						default:
							return nil
						}
					},
					Children: []core.Node{
						core.View{
							TestID: "overlay-btn",
							Style:  core.Style{Width: core.Pt(120), Height: core.Pt(40)},
							OnPress: func(core.PressEvent) {
								mu.Lock()
								btnPresses++
								mu.Unlock()
							},
						},
						core.Scroll{
							TestID:     "inner-tabs",
							Horizontal: true,
							Style:      core.Style{Width: core.Pt(200), Height: core.Pt(40)},
							Children: []core.Node{
								core.View{TestID: "inner-tabs-content", Style: core.Style{Width: core.Pt(800), Height: core.Pt(40)}},
							},
						},
					},
				},
			},
		}
	})

	listA := waitViewByTestID(t, s, mount, "list-a")
	listB := waitViewByTestID(t, s, mount, "list-b")
	overlay := waitViewByTestID(t, s, mount, "overlay")
	overlayBtn := waitViewByTestID(t, s, mount, "overlay-btn")
	innerTabs := waitViewByTestID(t, s, mount, "inner-tabs")
	innerContent := waitViewByTestID(t, s, mount, "inner-tabs-content")

	waitUntil(t, 3*time.Second, "ScrollTarget resolved on overlay", func() bool {
		return overlay.viewProps().ScrollTarget == listA.id &&
			listA.el.Get("scrollHeight").Float() > 800 &&
			innerTabs.el.Get("scrollWidth").Float() > 400
	})

	// 1. Vertical wheel notch over overlay button scrolls list-a, not swallowed by outer OnWheel.
	br := overlayBtn.el.Call("getBoundingClientRect")
	bx, by := br.Get("left").Float()+40, br.Get("top").Float()+20
	ev := dispatchWheel(overlayBtn.el, map[string]any{
		"clientX": bx, "clientY": by, "deltaX": 0, "deltaY": 100, "deltaMode": 0,
	})
	if !ev.Get("defaultPrevented").Bool() {
		t.Fatal("ScrollTarget wheel did not preventDefault")
	}
	if got := listA.el.Get("scrollTop").Float(); got != 100 {
		t.Fatalf("list-a scrollTop after overlay wheel = %v, want 100", got)
	}
	mu.Lock()
	if outerWheelHits != 0 {
		mu.Unlock()
		t.Fatalf("outer OnWheel received %d events when ScrollTarget handled wheel, want 0", outerWheelHits)
	}
	mu.Unlock()

	// 2. Small touchpad wheel delta over overlay also redirects directly to list-a.
	s.gestures.scroll = nil
	ev = dispatchWheel(overlay.el, map[string]any{
		"clientX": bx, "clientY": by, "deltaX": 0, "deltaY": 16, "deltaMode": 0,
	})
	if !ev.Get("defaultPrevented").Bool() {
		t.Fatal("ScrollTarget touchpad wheel did not preventDefault")
	}
	if got := listA.el.Get("scrollTop").Float(); got != 116 {
		t.Fatalf("list-a scrollTop after overlay touchpad delta = %v, want 116", got)
	}

	// 3. Pressing the button on the overlay still works.
	overlayBtn.el.Call("dispatchEvent", js.Global().Get("PointerEvent").New("pointerdown", map[string]any{
		"bubbles": true, "cancelable": true, "pointerId": 1, "button": 0, "pointerType": "mouse", "clientX": bx, "clientY": by,
	}))
	overlayBtn.el.Call("dispatchEvent", js.Global().Get("PointerEvent").New("pointerup", map[string]any{
		"bubbles": true, "cancelable": true, "pointerId": 1, "button": 0, "pointerType": "mouse", "clientX": bx, "clientY": by,
	}))
	overlayBtn.el.Call("dispatchEvent", js.Global().Get("MouseEvent").New("click", map[string]any{
		"bubbles": true, "cancelable": true, "detail": 1, "clientX": bx, "clientY": by,
	}))
	waitUntil(t, 2*time.Second, "overlay button press", func() bool {
		mu.Lock()
		defer mu.Unlock()
		return btnPresses == 1
	})

	// 4. Inner horizontal scroll view inside overlay keeps horizontal wheels ahead of ScrollTarget,
	// while vertical wheels over inner-tabs fall through to list-a.
	s.gestures.scroll = nil
	tr := innerContent.el.Call("getBoundingClientRect")
	tx, ty := tr.Get("left").Float()+40, tr.Get("top").Float()+20
	dispatchWheel(innerContent.el, map[string]any{
		"clientX": tx, "clientY": ty, "deltaX": 80, "deltaY": 0, "deltaMode": 0,
	})
	if got := innerTabs.el.Get("scrollLeft").Float(); got != 80 {
		t.Fatalf("inner-tabs scrollLeft = %v, want 80", got)
	}
	if got := listA.el.Get("scrollTop").Float(); got != 116 {
		t.Fatalf("list-a moved during inner-tabs horizontal wheel: %v", got)
	}
	s.gestures.scroll = nil
	dispatchWheel(innerContent.el, map[string]any{
		"clientX": tx, "clientY": ty, "deltaX": 0, "deltaY": 60, "deltaMode": 0,
	})
	if got := listA.el.Get("scrollTop").Float(); got != 176 {
		t.Fatalf("list-a scrollTop after vertical wheel on inner-tabs = %v, want 176", got)
	}

	// 5. Switching ScrollTarget dynamically breaks the lock on list-a and scrolls list-b.
	targetSig.Set("b")
	waitUntil(t, 2*time.Second, "ScrollTarget switched to list-b", func() bool {
		return overlay.viewProps().ScrollTarget == listB.id
	})
	dispatchWheel(overlayBtn.el, map[string]any{
		"clientX": bx, "clientY": by, "deltaX": 0, "deltaY": 90, "deltaMode": 0,
	})
	if got := listB.el.Get("scrollTop").Float(); got != 90 {
		t.Fatalf("list-b scrollTop after dynamic switch = %v, want 90", got)
	}
	if got := listA.el.Get("scrollTop").Float(); got != 176 {
		t.Fatalf("list-a moved after dynamic switch to list-b: %v", got)
	}

	// 6. Clearing ScrollTarget stops redirecting wheels to list-b.
	targetSig.Set("")
	waitUntil(t, 2*time.Second, "ScrollTarget cleared", func() bool {
		return overlay.viewProps().ScrollTarget == 0
	})
	dispatchWheel(overlayBtn.el, map[string]any{
		"clientX": bx, "clientY": by, "deltaX": 0, "deltaY": 50, "deltaMode": 0,
	})
	if got := listB.el.Get("scrollTop").Float(); got != 90 {
		t.Fatalf("list-b moved after ScrollTarget cleared: %v", got)
	}
}

// View.ScrollTarget touch drags scroll the sibling target past TouchSlop,
// cancel pending presses on the overlay, yield to inner cross-axis scrolls,
// emit drag/momentum/end events, brake glides on touch down, and shift with
// ItemScrollBy (#2610, #5794).
func TestScrollTargetTouchDragAndGlide(t *testing.T) {
	var mu sync.Mutex
	var dragStarts, dragEnds, momentumStarts, momentumEnds, scrollEnds, btnPresses int

	s, mount := mountTestApp(t, "nsgo-scrolltarget-touch-test", 360, 360, func(cx *core.Scope) core.Node {
		listRef := new(core.Ref)
		return core.View{
			Style: core.Style{Width: core.Pt(360), Height: core.Pt(360)},
			Children: []core.Node{
				core.Scroll{
					TestID: "list",
					Ref:    listRef,
					Style:  core.Style{Position: core.Absolute, Left: core.Pt(0), Top: core.Pt(0), Width: core.Pt(360), Height: core.Pt(360)},
					OnScrollDragStart: func(core.ScrollEvent) {
						mu.Lock()
						dragStarts++
						mu.Unlock()
					},
					OnScrollDragEnd: func(core.ScrollEvent) {
						mu.Lock()
						dragEnds++
						mu.Unlock()
					},
					OnMomentumStart: func(core.ScrollEvent) {
						mu.Lock()
						momentumStarts++
						mu.Unlock()
					},
					OnMomentumEnd: func(core.ScrollEvent) {
						mu.Lock()
						momentumEnds++
						mu.Unlock()
					},
					OnScrollEnd: func(core.ScrollEvent) {
						mu.Lock()
						scrollEnds++
						mu.Unlock()
					},
					Children: []core.Node{
						core.View{Style: core.Style{Width: core.Pt(360), Height: core.Pt(2400)}},
					},
				},
				core.View{
					TestID:       "overlay",
					Style:        core.Style{Position: core.Absolute, Left: core.Pt(0), Top: core.Pt(0), Width: core.Pt(360), Height: core.Pt(140), Direction: core.Column},
					ScrollTarget: func() *core.Ref { return listRef },
					Children: []core.Node{
						core.View{
							TestID: "btn",
							Style:  core.Style{Width: core.Pt(160), Height: core.Pt(50)},
							OnPress: func(core.PressEvent) {
								mu.Lock()
								btnPresses++
								mu.Unlock()
							},
						},
						core.Scroll{
							TestID:     "tabs",
							Horizontal: true,
							Style:      core.Style{Width: core.Pt(240), Height: core.Pt(50)},
							Children: []core.Node{
								core.View{TestID: "tabs-content", Style: core.Style{Width: core.Pt(800), Height: core.Pt(50)}},
							},
						},
					},
				},
			},
		}
	})

	list := waitViewByTestID(t, s, mount, "list")
	overlay := waitViewByTestID(t, s, mount, "overlay")
	btn := waitViewByTestID(t, s, mount, "btn")
	tabs := waitViewByTestID(t, s, mount, "tabs")
	tabsContent := waitViewByTestID(t, s, mount, "tabs-content")

	waitUntil(t, 3*time.Second, "ScrollTarget touch-action synced", func() bool {
		return overlay.viewProps().ScrollTarget == list.id &&
			list.el.Get("scrollHeight").Float() > 1500 &&
			js.Global().Call("getComputedStyle", overlay.el).Get("touchAction").String() == "pan-x"
	})

	br := btn.el.Call("getBoundingClientRect")
	bx, by := br.Get("left").Float()+40, br.Get("top").Float()+25

	// 1. Tap on button inside overlay fires OnPress and does not scroll list.
	dispatchTouchPointer(btn.el, "pointerdown", 21, bx, by)
	dispatchTouchPointer(btn.el, "pointerup", 21, bx, by)
	btn.el.Call("dispatchEvent", js.Global().Get("MouseEvent").New("click", map[string]any{
		"bubbles": true, "cancelable": true, "detail": 1, "clientX": bx, "clientY": by,
	}))
	waitUntil(t, 2*time.Second, "touch tap press on overlay button", func() bool {
		mu.Lock()
		defer mu.Unlock()
		return btnPresses == 1
	})
	if got := list.el.Get("scrollTop").Float(); got != 0 {
		t.Fatalf("list scrolled on tap: %v", got)
	}

	// 2. Vertical touch drag starting on button scrolls list, cancels press, and shifts with ItemScrollBy.
	dispatchTouchPointer(btn.el, "pointerdown", 22, bx, by+80)
	dispatchTouchPointer(btn.el, "pointermove", 22, bx, by+20) // dy = -60, slop = 10 -> scrollTop = 50
	if got := list.el.Get("scrollTop").Float(); math.Abs(got-50) > 1 {
		t.Fatalf("list scrollTop after drag = %v, want 50", got)
	}
	// ItemScrollBy during an active drag shifts the drag baseline without jumping back.
	s.mount(&driver.MountBatch{Items: []driver.MountItem{
		{Kind: driver.ItemScrollBy, ID: list.id, Point: driver.Point{Y: 40}},
	}})
	dispatchTouchPointer(btn.el, "pointermove", 22, bx, by) // extra -20 -> 50 + 40 + 20 = 110
	if got := list.el.Get("scrollTop").Float(); math.Abs(got-110) > 1 {
		t.Fatalf("list scrollTop after ItemScrollBy + drag = %v, want 110", got)
	}
	// Hold still past velocityWindow so release ends without glide.
	time.Sleep(120 * time.Millisecond)
	dispatchTouchPointer(btn.el, "pointerup", 22, bx, by)
	// Even if a click fires, cancelled press must not run OnPress.
	btn.el.Call("dispatchEvent", js.Global().Get("MouseEvent").New("click", map[string]any{
		"bubbles": true, "cancelable": true, "detail": 1, "clientX": bx, "clientY": by,
	}))
	waitUntil(t, 2*time.Second, "drag lifecycle events", func() bool {
		mu.Lock()
		defer mu.Unlock()
		return dragStarts >= 1 && dragEnds >= 1 && scrollEnds >= 1
	})
	mu.Lock()
	if btnPresses != 1 {
		mu.Unlock()
		t.Fatalf("btnPresses = %d after dragged touch, want 1", btnPresses)
	}
	mu.Unlock()

	// 3. Horizontal touch drag inside inner horizontal scroll yields and does not scroll list.
	tr := tabsContent.el.Call("getBoundingClientRect")
	tx, ty := tr.Get("left").Float()+80, tr.Get("top").Float()+25
	beforeTop := list.el.Get("scrollTop").Float()
	dispatchTouchPointer(tabsContent.el, "pointerdown", 23, tx, ty)
	dispatchTouchPointer(tabsContent.el, "pointermove", 23, tx-40, ty)
	dispatchTouchPointer(tabsContent.el, "pointerup", 23, tx-40, ty)
	if got := list.el.Get("scrollTop").Float(); got != beforeTop {
		t.Fatalf("list moved during horizontal drag over inner tabs: got %v, want %v", got, beforeTop)
	}
	if tabs.sc.driven != 0 {
		t.Fatalf("tabs.sc.driven = %d, want 0", tabs.sc.driven)
	}

	// 4. Fast flick starts momentum glide, and touching the overlay mid-glide brakes it without pressing.
	mu.Lock()
	baseMomStart := momentumStarts
	baseMomEnd := momentumEnds
	baseScrollEnd := scrollEnds
	mu.Unlock()

	dispatchTouchPointer(btn.el, "pointerdown", 24, bx, by+100)
	time.Sleep(12 * time.Millisecond)
	dispatchTouchPointer(btn.el, "pointermove", 24, bx, by+50)
	time.Sleep(12 * time.Millisecond)
	dispatchTouchPointer(btn.el, "pointermove", 24, bx, by-40)
	releaseTop := list.el.Get("scrollTop").Float()
	dispatchTouchPointer(btn.el, "pointerup", 24, bx, by-40)

	waitUntil(t, 2*time.Second, "momentum glide starts and advances scrollTop", func() bool {
		mu.Lock()
		ms := momentumStarts
		mu.Unlock()
		return ms > baseMomStart && list.el.Get("scrollTop").Float() > releaseTop+5
	})

	// Brake the glide with a tap on the overlay button: stops glide, does NOT fire press, emits ScrollEnd on lift.
	dispatchTouchPointer(btn.el, "pointerdown", 25, bx, by)
	if s.gestures.handGlide != nil {
		t.Fatal("touch down on overlay did not stop active handGlide")
	}
	dispatchTouchPointer(btn.el, "pointerup", 25, bx, by)
	btn.el.Call("dispatchEvent", js.Global().Get("MouseEvent").New("click", map[string]any{
		"bubbles": true, "cancelable": true, "detail": 1, "clientX": bx, "clientY": by,
	}))
	waitUntil(t, 2*time.Second, "momentum end and scroll end after braking glide", func() bool {
		mu.Lock()
		defer mu.Unlock()
		return momentumEnds > baseMomEnd && scrollEnds > baseScrollEnd
	})
	mu.Lock()
	if btnPresses != 1 {
		mu.Unlock()
		t.Fatalf("braking glide fired OnPress: btnPresses = %d, want 1", btnPresses)
	}
	mu.Unlock()
	if list.sc.driven != 0 {
		t.Fatalf("list.sc.driven leaked: %d", list.sc.driven)
	}
}

// Dragging a ScrollTarget overlay over a paging scroll view suspends CSS
// scroll-snap during the drag/glide so it moves smoothly and snaps cleanly to
// the next page on release.
func TestScrollTargetPagingSnap(t *testing.T) {
	var mu sync.Mutex
	var scrollEnds int

	s, mount := mountTestApp(t, "nsgo-scrolltarget-paging-test", 300, 200, func(cx *core.Scope) core.Node {
		pagerRef := new(core.Ref)
		return core.View{
			Style: core.Style{Width: core.Pt(300), Height: core.Pt(200)},
			Children: []core.Node{
				core.Scroll{
					TestID:   "pager",
					Ref:      pagerRef,
					Style:    core.Style{Position: core.Absolute, Left: core.Pt(0), Top: core.Pt(0), Width: core.Pt(300), Height: core.Pt(200)},
					Behavior: core.ScrollBehavior{Paging: true},
					OnScrollEnd: func(core.ScrollEvent) {
						mu.Lock()
						scrollEnds++
						mu.Unlock()
					},
					Children: []core.Node{
						core.View{Style: core.Style{Width: core.Pt(300), Height: core.Pt(600)}},
					},
				},
				core.View{
					TestID:       "overlay",
					Style:        core.Style{Position: core.Absolute, Left: core.Pt(0), Top: core.Pt(0), Width: core.Pt(300), Height: core.Pt(80)},
					ScrollTarget: func() *core.Ref { return pagerRef },
				},
			},
		}
	})

	pager := waitViewByTestID(t, s, mount, "pager")
	overlay := waitViewByTestID(t, s, mount, "overlay")
	waitUntil(t, 3*time.Second, "paging scroll mounted", func() bool {
		return overlay.viewProps().ScrollTarget == pager.id && pager.snaps() && pager.el.Get("scrollHeight").Float() >= 600
	})

	or := overlay.el.Call("getBoundingClientRect")
	ox, oy := or.Get("left").Float()+100, or.Get("top").Float()+60

	// Drag upward 140pt (past half a 200pt page after 10pt slop -> 130pt) and hold before release.
	dispatchTouchPointer(overlay.el, "pointerdown", 31, ox, oy)
	dispatchTouchPointer(overlay.el, "pointermove", 31, ox, oy-140)
	if got := pager.el.Get("scrollTop").Float(); math.Abs(got-130) > 2 {
		t.Fatalf("pager scrollTop mid-drag = %v, want ~130 (CSS snap should be suspended during drag)", got)
	}
	time.Sleep(120 * time.Millisecond)
	dispatchTouchPointer(overlay.el, "pointerup", 31, ox, oy-140)

	waitUntil(t, 3*time.Second, "pager snaps to page 1", func() bool {
		mu.Lock()
		ends := scrollEnds
		mu.Unlock()
		return math.Abs(pager.el.Get("scrollTop").Float()-200) <= 1 && ends >= 1 && !pager.sc.snapSuspended
	})
	if pager.sc.driven != 0 {
		t.Fatalf("pager.sc.driven = %d, want 0", pager.sc.driven)
	}
}
