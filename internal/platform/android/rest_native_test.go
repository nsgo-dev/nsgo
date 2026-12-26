//go:build android && nsgotest

package android

import (
	"math"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/testhost"
)

// restStage is a scroll view 300 by 400 points at the top left, and what it reported.
type restStage struct {
	t        *testing.T
	s        *testSurface
	mu       sync.Mutex
	heard    []string
	at       core.Point
	momentum chan bool // hears each momentum start and, false, end
}

// scroll is the stage's scroll view over children.
func (r *restStage) scroll(horizontal bool, behavior core.ScrollBehavior, children ...core.Node) core.Scroll {
	hear := func(name string) func(core.ScrollEvent) {
		return func(e core.ScrollEvent) {
			r.mu.Lock()
			r.heard, r.at = append(r.heard, name), e.Offset
			r.mu.Unlock()
			switch name {
			case "momentum":
				r.momentum <- true
			case "momentum end":
				r.momentum <- false
			}
		}
	}
	return core.Scroll{
		Style: core.Style{Width: core.Pt(300), Height: core.Pt(400)}, Horizontal: horizontal, Behavior: behavior, HideIndicator: true,
		OnScroll: func(e core.ScrollEvent) {
			r.mu.Lock()
			r.at = e.Offset
			r.mu.Unlock()
		},
		OnScrollDragStart: hear("start"), OnScrollDragEnd: hear("drag end"),
		OnMomentumStart: hear("momentum"), OnMomentumEnd: hear("momentum end"), OnScrollEnd: hear("end"),
		Children: children,
	}
}

func openRestStage(t *testing.T, app func(r *restStage) core.Node) *restStage {
	t.Helper()
	r := &restStage{t: t, momentum: make(chan bool, 100)}
	surface, err := testhost.Current().Open(func(*core.Scope) core.Node { return app(r) }, testhost.Options{})
	if err != nil {
		t.Fatal(err)
	}
	r.s = surface.(*testSurface)
	awaitScroll(t, r.s, driver.Point{X: 100, Y: 100}, "true")
	return r
}

func (r *restStage) take() ([]string, core.Point) {
	r.mu.Lock()
	defer r.mu.Unlock()
	heard := r.heard
	r.heard = nil
	return heard, r.at
}

// swipe flings from from to to, step points a frame, and waits for the momentum to start.
func (r *restStage) swipe(from, to driver.Point, step driver.Points) {
	r.t.Helper()
	if err := r.s.do(map[string]any{"op": "swipe", "path": []driver.Point{from, to}, "step": step}); err != nil {
		r.t.Fatal(err)
	}
	r.await(true)
}

func (r *restStage) await(moving bool) {
	r.t.Helper()
	for timeout := time.After(5 * time.Second); ; {
		select {
		case m := <-r.momentum:
			if m == moving {
				return
			}
		case <-timeout:
			r.t.Fatalf("no momentum event of %v", moving)
		}
	}
}

// A tap that stops a paging view on its way to a page sends it on to one, where it comes to rest, and one that stops a plain glide leaves it there.
func TestScrollTouchTapSettlesSnap(t *testing.T) {
	tapStops(t, false, core.ScrollBehavior{Paging: true}, 400)
}

func TestScrollTouchTapSettlesSidewaysSnap(t *testing.T) {
	tapStops(t, true, core.ScrollBehavior{Paging: true}, 300)
}

func TestScrollTouchTapLeavesGlide(t *testing.T) { tapStops(t, false, core.ScrollBehavior{}, 0) }

func tapStops(t *testing.T, horizontal bool, behavior core.ScrollBehavior, page float64) {
	size := core.Style{Width: core.Pt(300), Height: core.Pt(8000)}
	from, to := driver.Point{X: 200, Y: 300}, driver.Point{X: 200, Y: 210}
	if horizontal {
		size = core.Style{Width: core.Pt(6000), Height: core.Pt(400)}
		from, to = driver.Point{X: 200, Y: 200}, driver.Point{X: 110, Y: 200}
	}
	r := openRestStage(t, func(r *restStage) core.Node { return r.scroll(horizontal, behavior, core.View{Style: size}) })
	r.swipe(from, to, 10)
	// Lands, holds the view for 20 frames and lifts.
	if drift, err := r.s.ask(map[string]any{"op": "hold-scroll", "x": 100, "y": 200}); err != nil || drift != "0" {
		t.Fatalf("under the finger it moved %s pixels, %v", drift, err)
	}
	time.Sleep(time.Second)
	r.s.Sync()
	want := []string{"start", "drag end", "momentum", "momentum end"}
	if page > 0 {
		want = append(want, "momentum", "momentum end", "end")
	}
	heard, at := r.take()
	if !slices.Equal(heard, want) {
		t.Errorf("heard %q, want %q", heard, want)
	}
	along := float64(at.X + at.Y)
	if page > 0 && math.Abs(along-math.Round(along/page)*page) > 0.6 {
		t.Errorf("it rests at %v, between pages of %v", along, page)
	}
}
