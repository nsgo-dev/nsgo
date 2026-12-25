//go:build android && nsgotest

package android

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/testhost"
)

func wheelAndTouchpadMomentumNative(t *testing.T) {
	var mu sync.Mutex
	var events []core.WheelEvent
	var box core.Ref
	var scope *core.Scope
	focused := make(chan struct{}, 1)
	surface, err := testhost.Current().Open(func(cx *core.Scope) core.Node {
		scope = cx
		return core.View{
			Style: core.Style{Width: core.Pct(100), Height: core.Pct(100)},
			Children: []core.Node{
				core.View{
					TestID:    "wheel-box",
					Style:     core.Style{Position: core.Absolute, Left: core.Pt(40), Top: core.Pt(60), Width: core.Pt(240), Height: core.Pt(200)},
					Ref:       &box,
					Focusable: func() bool { return true },
					OnFocus:   func() { focused <- struct{}{} },
					OnWheel: func(e core.WheelEvent) bool {
						mu.Lock()
						events = append(events, e)
						mu.Unlock()
						return true
					},
				},
			},
		}
	}, testhost.Options{})
	if err != nil {
		t.Fatal(err)
	}
	s := surface.(*testSurface)
	s.Sync()
	// The runtime focuses a view once it is laid out, so from here on both events find it.
	scope.Post(box.Focus)
	select {
	case <-focused:
	case <-time.After(5 * time.Second):
		t.Fatal("the view never took the focus")
	}

	// 1. Discrete mouse wheel notch at (140, 150) -> local (100, 90).
	if err := s.do(map[string]any{"op": "wheel", "x": 140, "y": 150, "v": -1, "h": 0, "touchpad": false}); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for {
		mu.Lock()
		n := len(events)
		mu.Unlock()
		if n >= 1 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("mouse wheel event never arrived")
		}
		time.Sleep(20 * time.Millisecond)
	}
	mu.Lock()
	m := events[0]
	mu.Unlock()
	if math.Abs(float64(m.Position.X-100)) > 3 || math.Abs(float64(m.Position.Y-90)) > 3 {
		t.Errorf("mouse wheel Position = %+v, want (100, 90)", m.Position)
	}
	if math.Abs(float64(m.Delta.Y+99)) > 1 || m.Touchpad || m.Phase != core.GestureChanged {
		t.Errorf("mouse wheel = %+v, want Delta.Y=-99 Touchpad=false GestureChanged", m)
	}

	// 2. Touchpad scroll sequence -> GestureBegan, GestureChanged, then GestureEnded with momentum Velocity! Android sends ACTION_SCROLL from SOURCE_TOUCHPAD to the focused view, wherever the pointer is.
	if err := s.do(map[string]any{
		"op": "wheel", "x": 140, "y": 150, "touchpad": true,
		"steps": []map[string]any{
			{"h": 0, "v": 12, "dt": 16},
			{"h": 0, "v": 12, "dt": 16},
			{"h": 0, "v": 12, "dt": 16},
			{"h": 0, "v": 12, "dt": 16},
		},
	}); err != nil {
		t.Fatal(err)
	}
	var began, ended *core.WheelEvent
	deadline = time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		mu.Lock()
		for i := 1; i < len(events); i++ {
			ev := events[i]
			if ev.Touchpad && ev.Phase == core.GestureBegan && began == nil {
				cp := ev
				began = &cp
			}
			if ev.Touchpad && ev.Phase == core.GestureEnded {
				cp := ev
				ended = &cp
			}
		}
		mu.Unlock()
		if began != nil && ended != nil {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if began == nil || ended == nil {
		t.Fatalf("touchpad sequence incomplete: began=%v ended=%v", began, ended)
	}
	if ended.Velocity.Y <= 100 {
		t.Errorf("touchpad release Velocity = %+v, want positive Y momentum > 100 pt/s", ended.Velocity)
	}
}

// touchpadSwipeNative scrolls with two fingers on a touchpad as Android's own touchpad driver reports them, a touch classified as a two-finger swipe (#6124), over views side by side.
func touchpadSwipeNative(t *testing.T) {
	const width, height = 180, 240 // of each view, in two columns
	var mu sync.Mutex
	var wheels []core.WheelEvent
	var other []string     // presses, pans, touches and mouse moves
	var offsets [6]float32 // of the scroll view in each view
	note := func(what string) {
		mu.Lock()
		other = append(other, what)
		mu.Unlock()
	}
	onWheel := func(e core.WheelEvent) bool {
		mu.Lock()
		wheels = append(wheels, e)
		mu.Unlock()
		return true
	}
	full := core.Style{Width: core.Pct(100), Height: core.Pct(100)}
	tall := core.Style{Width: core.Pct(100), Height: core.Pt(4000)}
	near := func(a, b core.Point) bool { return math.Hypot(float64(a.X-b.X), float64(a.Y-b.Y)) < 0.5 }
	scroll := func(view int, child core.Node) core.Node {
		return core.Scroll{Style: full, Children: []core.Node{child}, OnScroll: func(e core.ScrollEvent) {
			mu.Lock()
			offsets[view] = float32(e.Offset.Y)
			mu.Unlock()
		}}
	}
	views := []core.Node{
		core.View{
			Style:       full,
			OnWheel:     onWheel,
			OnPress:     func(core.PressEvent) { note("press") },
			OnPressDown: func(core.PressEvent) { note("press down") },
			OnPan:       func(core.PanEvent) { note("pan") },
			OnTouch:     func(core.TouchEvent) { note("touch") },
			OnMouseMove: func(e core.MouseEvent) {
				if !near(e.Position, core.Point{X: width / 2, Y: height / 2}) {
					note(fmt.Sprintf("mouse move to %v", e.Position))
				}
			},
		},
		core.View{Style: full, OnWheel: onWheel, Children: []core.Node{scroll(1, core.View{Style: tall})}},
		scroll(2, core.View{Style: tall, OnWheel: onWheel}),
		scroll(3, core.View{Style: tall, OnWheel: onWheel, WheelActivation: core.WheelActivation{Source: core.WheelNotches}}),
		scroll(4, core.View{Style: tall, OnWheel: onWheel, WheelActivation: core.WheelActivation{MinHorizontalRatio: 1}}),
		scroll(5, core.View{Style: tall}),
	}
	place := func(i int) core.Point {
		return core.Point{X: core.Points(10 + i%2*(width+10)), Y: core.Points(40 + i/2*(height+10))}
	}
	surface, err := testhost.Current().Open(func(*core.Scope) core.Node {
		var cells []core.Node
		for i, v := range views {
			at := place(i)
			cells = append(cells, core.View{
				Style:    core.Style{Position: core.Absolute, Left: core.Pt(at.X), Top: core.Pt(at.Y), Width: core.Pt(width), Height: core.Pt(height)},
				Children: []core.Node{v},
			})
		}
		return core.View{Style: full, Children: cells}
	}, testhost.Options{})
	if err != nil {
		t.Fatal(err)
	}
	s := surface.(*testSurface)
	s.Sync()
	middle := func(view int) map[string]any {
		at := place(view)
		return map[string]any{"x": at.X + width/2, "y": at.Y + height/2}
	}
	// The last view has been laid out once it scrolls, and so have the others.
	for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		op := middle(len(views) - 1)
		op["op"] = "scroll-ready"
		if ready, err := s.ask(op); err != nil {
			t.Fatal(err)
		} else if ready == "true" {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the scroll views were never laid out")
		}
	}

	up := []core.Point{{Y: -20}, {X: 5, Y: -20}, {Y: -20}, {Y: -20}, {Y: -20}}
	left := []core.Point{{X: -20, Y: 5}, {Y: 30}, {Y: 30}, {Y: 30}}
	// swipe goes by steps from the middle of a view, resting for rest ms before the fingers lift, and returns what came of it, waiting for a scroll view to scroll when scrolls. One of no steps is cancelled rather than lifted.
	swipe := func(view int, path []core.Point, rest int, scrolls bool) ([]core.WheelEvent, []string, float32) {
		t.Helper()
		mu.Lock()
		wheels, other = nil, nil
		mu.Unlock()
		op := middle(view)
		op["op"], op["rest"] = "touchpad-swipe", rest
		steps := []map[string]any{}
		for _, p := range path {
			steps = append(steps, map[string]any{"x": p.X, "y": p.Y})
		}
		op["steps"] = steps
		if err := s.do(op); err != nil {
			if strings.Contains(err.Error(), "needs API 34") {
				t.Skip(err)
			}
			t.Fatal(err)
		}
		s.Sync()
		deadline := time.Now().Add(5 * time.Second)
		for {
			mu.Lock()
			w, o, y := slices.Clone(wheels), slices.Clone(other), offsets[view]
			mu.Unlock()
			if !scrolls || y != 0 || time.Now().After(deadline) {
				return w, o, y
			}
			time.Sleep(20 * time.Millisecond)
		}
	}

	// whole reports whether events are one touchpad gesture of all of path. The engine adds up changes it is behind with, so their number varies.
	whole := func(events []core.WheelEvent, path []core.Point) bool {
		var moved, want core.Point
		for _, p := range path {
			want.X, want.Y = want.X+p.X, want.Y+p.Y
		}
		for i, e := range events {
			phase := core.GestureChanged
			switch i {
			case 0:
				phase = core.GestureBegan
			case len(events) - 1:
				phase = core.GestureEnded
			}
			if e.Phase != phase || !e.Touchpad {
				return false
			}
			moved.X, moved.Y = moved.X+e.Delta.X, moved.Y+e.Delta.Y
		}
		return len(events) >= 3 && near(moved, want)
	}
	got, others, _ := swipe(0, up, 0, false)
	if !whole(got, up) {
		t.Fatalf("the swipe gave %+v, want one gesture of %+v; other events: %v", got, up, others)
	}
	for _, e := range got { // The pointer stays where it is as the fingers move.
		if !near(e.Position, core.Point{X: width / 2, Y: height / 2}) {
			t.Errorf("wheel event at %+v, want it in the middle of the view", e.Position)
		}
	}
	if v := got[len(got)-1].Velocity; v.Y > -500 {
		t.Errorf("release velocity = %+v, want the content going up at over 500 points a second", v)
	}
	if len(others) != 0 {
		t.Errorf("the swipe was also taken for %v", others)
	}
	if got, _, _ := swipe(0, up, 300, false); !whole(got, up) || got[len(got)-1].Velocity != (core.Point{}) {
		t.Errorf("fingers resting before they lift gave %+v, want one gesture ending at rest", got)
	}
	if got, _, y := swipe(1, up, 0, true); y <= 0 || len(got) != 0 {
		t.Errorf("over a scroll view inside a view with OnWheel, it scrolled to %v and the view heard %+v, want only the scroll", y, got)
	}
	if got, _, y := swipe(2, up, 0, false); y != 0 || !whole(got, up) {
		t.Errorf("over a view with OnWheel in a scroll view, that scrolled to %v and the view heard %+v, want only the view to hear it", y, got)
	}
	if got, _, y := swipe(3, up, 0, true); y <= 0 || len(got) != 0 {
		t.Errorf("over a view that takes only a wheel's notches in a scroll view, that scrolled to %v and the view heard %+v, want only the scroll", y, got)
	}
	// A view that takes only sideways scrolls keeps one that began sideways, whichever way it turns, and leaves one that began upwards.
	if got, _, y := swipe(4, left, 0, false); y != 0 || !whole(got, left) {
		t.Errorf("sideways over a view that takes only that in a scroll view, that scrolled to %v and the view heard %+v, want only the view to hear it", y, got)
	}
	if got, _, y := swipe(4, up, 0, true); y <= 0 || len(got) != 0 {
		t.Errorf("upwards over a view that takes only sideways scrolls in a scroll view, that scrolled to %v and the view heard %+v, want only the scroll", y, got)
	}
	if _, _, y := swipe(5, up, 0, true); y <= 0 {
		t.Errorf("a scroll view with no OnWheel around scrolled to %v, want it to scroll", y)
	}
	// Android 15 stops a fling with a swipe that never moves, which has to reach the scroll views even over a view with OnWheel.
	if got, others, _ := swipe(0, nil, 0, false); len(got) != 0 || !slices.Contains(others, "touch") {
		t.Errorf("a swipe cancelled before it moved gave %+v and %v, want no wheel event but a touch", got, others)
	}
}

// touchpadPinchNative pinches on a touchpad as Android's own touchpad driver reports it, a touch classified as a pinch whose fingers land 100 pixels to either side of the pointer (#6198).
func touchpadPinchNative(t *testing.T) {
	var mu sync.Mutex
	var pinches []core.GestureEvent
	var other []string // presses, pans, touches and scrolls
	zoomed := float32(1)
	note := func(what string) {
		mu.Lock()
		other = append(other, what)
		mu.Unlock()
	}
	onPinch := func(e core.GestureEvent) {
		mu.Lock()
		pinches = append(pinches, e)
		mu.Unlock()
	}
	follower := func(onPinch func(core.GestureEvent)) core.View {
		return core.View{
			Style:       core.Style{Width: core.Pct(100), Height: core.Pct(100)},
			OnPinch:     onPinch,
			OnPan:       func(core.PanEvent) { note("pan") },
			OnPress:     func(core.PressEvent) { note("press") },
			OnPressDown: func(core.PressEvent) { note("press down") },
			OnLongPress: func(core.PressEvent) { note("long press") },
			OnTouch:     func(core.TouchEvent) { note("touch") },
		}
	}
	cell := func(left, top, width, height int, child core.Node) core.Node {
		return core.View{
			Style:    core.Style{Position: core.Absolute, Left: core.Pt(core.Points(left)), Top: core.Pt(core.Points(top)), Width: core.Pt(core.Points(width)), Height: core.Pt(core.Points(height))},
			Children: []core.Node{child},
		}
	}
	surface, err := testhost.Current().Open(func(*core.Scope) core.Node {
		return core.View{Style: core.Style{Width: core.Pct(100), Height: core.Pct(100)}, Children: []core.Node{
			// The first is narrower than the fingers are apart, so neither lands on it, and the second holds both.
			cell(20, 40, 40, 100, follower(onPinch)),
			cell(120, 40, 230, 100, follower(onPinch)),
			cell(10, 160, 340, 100, follower(nil)),
			cell(10, 280, 340, 100, core.Scroll{
				Horizontal: true,
				Style:      core.Style{Width: core.Pct(100), Height: core.Pct(100)},
				OnScroll:   func(core.ScrollEvent) { note("scroll") },
				Children:   []core.Node{core.View{Style: core.Style{Width: core.Pt(2000), Height: core.Pct(100)}}},
			}),
			cell(10, 400, 340, 200, core.View{
				Style:   core.Style{Width: core.Pct(100), Height: core.Pct(100)},
				OnPinch: onPinch,
				Children: []core.Node{core.Scroll{
					TestID:       "zoom",
					MaxZoomScale: 4,
					Style:        core.Style{Width: core.Pct(100), Height: core.Pct(100)},
					OnScroll: func(e core.ScrollEvent) {
						mu.Lock()
						zoomed = e.ZoomScale
						mu.Unlock()
					},
					Children: []core.Node{core.View{Style: core.Style{Width: core.Pt(340), Height: core.Pt(400)}}},
				}},
			}),
		}}
	}, testhost.Options{})
	if err != nil {
		t.Fatal(err)
	}
	s := surface.(*testSurface)
	s.Sync()
	// The last view has been laid out once it scrolls, and so have the others.
	for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		if ready, err := s.ask(map[string]any{"op": "scroll-ready", "x": 180, "y": 500}); err != nil {
			t.Fatal(err)
		} else if ready == "true" {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the scroll views were never laid out")
		}
	}
	pinch := func(x, y int, scales ...float32) ([]core.GestureEvent, []string) {
		t.Helper()
		mu.Lock()
		pinches, other = nil, nil
		mu.Unlock()
		if err := s.do(map[string]any{"op": "touchpad-pinch", "x": x, "y": y, "scales": scales}); err != nil {
			if strings.Contains(err.Error(), "needs API 34") {
				t.Skip(err)
			}
			t.Fatal(err)
		}
		s.Sync()
		mu.Lock()
		defer mu.Unlock()
		return slices.Clone(pinches), slices.Clone(other)
	}

	for i, scales := range [][]float32{{0.95, 0.8, 0.5, 0.2}, {1.05, 1.3, 1.8, 2.5}, {0.95, 0.8, 0.5, 0.2}, {1.05, 1.3, 1.8, 2.5}} {
		x, middle := 40, 20.0
		if i >= 2 {
			x, middle = 235, 115
		}
		got, others := pinch(x, 90, scales...)
		if len(got) < 3 || got[0].Phase != core.GestureBegan || got[len(got)-1].Phase != core.GestureEnded {
			t.Fatalf("pinching to %v gave %+v, want it begun, changed and ended; other events: %v", scales, got, others)
		}
		for i, e := range got {
			if i > 0 && i < len(got)-1 && e.Phase != core.GestureChanged {
				t.Errorf("event %d of a pinch = %+v, want a change", i, e)
			}
			if math.Abs(float64(e.Position.X)-middle) > 1 || math.Abs(float64(e.Position.Y-50)) > 1 {
				t.Errorf("pinch event at %+v, want the pointer's place, (%v, 50)", e.Position, middle)
			}
		}
		if got[0].Value != 1 {
			t.Errorf("the pinch began at scale %v, want 1", got[0].Value)
		}
		if last, want := got[len(got)-1].Value, scales[len(scales)-1]; math.Abs(float64(last-want)) > 0.01 {
			t.Errorf("the pinch ended at scale %v, want %v", last, want)
		}
		if len(others) != 0 {
			t.Errorf("the pinch was also taken for %v", others)
		}
	}
	if got, others := pinch(180, 210, 1.3, 1.8, 2.5); len(got)+len(others) != 0 {
		t.Errorf("a pinch over a view that follows only pans and presses gave %+v and %v, want nothing", got, others)
	}
	if got, others := pinch(180, 330, 1.3, 1.8, 2.5); len(got)+len(others) != 0 {
		t.Errorf("a pinch over a horizontal scroll view gave %+v and %v, want nothing", got, others)
	}
	got, _ := pinch(180, 500, 1.3, 1.8, 2.5)
	for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		mu.Lock()
		zoom := zoomed
		mu.Unlock()
		if zoom > 1.2 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("the zooming scroll view stayed at scale %v", zoom)
		}
	}
	if len(got) != 0 {
		t.Errorf("over a zooming scroll view, the view around it heard %+v, want only the scroll view to zoom", got)
	}
}

func pinchPositionNative(t *testing.T) {
	var mu sync.Mutex
	var pinches []core.GestureEvent
	surface, err := testhost.Current().Open(func(cx *core.Scope) core.Node {
		return core.View{
			Style: core.Style{Width: core.Pct(100), Height: core.Pct(100)},
			Children: []core.Node{
				core.View{
					TestID: "pinch-box",
					Style:  core.Style{Position: core.Absolute, Left: core.Pt(40), Top: core.Pt(60), Width: core.Pt(240), Height: core.Pt(200)},
					OnPinch: func(e core.GestureEvent) {
						mu.Lock()
						pinches = append(pinches, e)
						mu.Unlock()
					},
				},
			},
		}
	}, testhost.Options{})
	if err != nil {
		t.Fatal(err)
	}
	s := surface.(*testSurface)
	s.Sync()

	// Real two-finger spread centered at surface (160, 150) -> local (120, 90). The agent scales it from a span past the device's minimum for pinches.
	if err := s.do(map[string]any{"op": "pinch", "x": 160, "y": 150, "scales": []float32{1, 1.25, 1.5, 1.75, 2}}); err != nil {
		t.Fatal(err)
	}
	var began, changed, ended *core.GestureEvent
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		mu.Lock()
		for _, g := range pinches {
			cp := g
			switch g.Phase {
			case core.GestureBegan:
				if began == nil {
					began = &cp
				}
			case core.GestureChanged:
				changed = &cp
			case core.GestureEnded:
				ended = &cp
			}
		}
		mu.Unlock()
		if began != nil && changed != nil && ended != nil {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if began == nil || changed == nil || ended == nil {
		t.Fatalf("pinch incomplete: began=%v changed=%v ended=%v", began, changed, ended)
	}
	for name, g := range map[string]*core.GestureEvent{"began": began, "changed": changed, "ended": ended} {
		if math.Abs(float64(g.Position.X-120)) > 8 || math.Abs(float64(g.Position.Y-90)) > 8 {
			t.Errorf("pinch %s Position = %+v, want near (120, 90)", name, g.Position)
		}
	}
	if changed.Value <= 1.2 {
		t.Errorf("pinch spread Value = %v, want > 1.2", changed.Value)
	}
}

func pinchStaysActiveBelowMinimumSpanNative(t *testing.T) {
	var mu sync.Mutex
	var phases []core.GesturePhase
	surface, err := testhost.Current().Open(func(cx *core.Scope) core.Node {
		return core.View{Style: core.Style{Width: core.Pct(100), Height: core.Pct(100)}, OnPinch: func(e core.GestureEvent) {
			mu.Lock()
			phases = append(phases, e.Phase)
			mu.Unlock()
		}}
	}, testhost.Options{})
	if err != nil {
		t.Fatal(err)
	}
	s := surface.(*testSurface)
	s.Sync()
	if err := s.do(map[string]any{"op": "pinch", "x": 160, "y": 150, "scales": []float32{1, 0.5, 0.1, 0.2, 1}}); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		mu.Lock()
		ended := slices.Contains(phases, core.GestureEnded)
		mu.Unlock()
		if ended {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	mu.Lock()
	defer mu.Unlock()
	var began, ended int
	for _, phase := range phases {
		switch phase {
		case core.GestureBegan:
			began++
		case core.GestureEnded:
			ended++
		}
	}
	if began != 1 || ended != 1 {
		t.Fatalf("pinch phases = %v, want one began and one ended", phases)
	}
}
