//go:build android && nsgotest

package android

import (
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/testhost"
)

// pullStage is a refreshable scroll view, 400 points tall over 2000 points of content, and what it reported.
type pullStage struct {
	t          *testing.T
	s          *testSurface
	ref        core.Ref
	scope      *core.Scope
	refreshing *core.Signal[bool]
	mu         sync.Mutex
	heard      []string
	at, top    core.Points // the offset, and the least one since take
}

func openPullStage(t *testing.T) *pullStage {
	t.Helper()
	p := &pullStage{t: t}
	hear := func(name string) func(core.ScrollEvent) {
		return func(core.ScrollEvent) { p.add(name) }
	}
	surface, err := testhost.Current().Open(func(cx *core.Scope) core.Node {
		p.scope, p.refreshing = cx, core.NewSignal(cx, false)
		return core.Scroll{
			Ref: &p.ref, Style: core.Style{Width: core.Pt(300), Height: core.Pt(400)},
			Refreshing: p.refreshing.Get, OnRefresh: func() { p.add("refresh") },
			OnScroll: func(e core.ScrollEvent) {
				p.mu.Lock()
				defer p.mu.Unlock()
				p.at, p.top = e.Offset.Y, min(p.top, e.Offset.Y)
			},
			OnScrollDragStart: hear("start"), OnScrollDragEnd: hear("drag end"), OnScrollEnd: hear("end"),
			Children: []core.Node{core.View{Style: core.Style{Height: core.Pt(2000)}}},
		}
	}, testhost.Options{})
	if err != nil {
		t.Fatal(err)
	}
	p.s = surface.(*testSurface)
	awaitScroll(t, p.s, driver.Point{X: 100, Y: 100}, "true")
	return p
}

func (p *pullStage) add(name string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.heard = append(p.heard, name)
}

func (p *pullStage) take() []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	heard := p.heard
	p.heard, p.top = nil, p.at
	return heard
}

// do runs f on the engine's thread and lets what it moved come to rest.
func (p *pullStage) do(f func()) {
	p.scope.Post(f)
	p.rest()
}

func (p *pullStage) rest() {
	time.Sleep(600 * time.Millisecond)
	p.s.Sync()
}

// want holds the offset to y, within the pixel the platform rounds to.
func (p *pullStage) want(when string, y core.Points) {
	p.t.Helper()
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.at < y-1 || p.at > y+1 {
		p.t.Errorf("%s the offset is %v, want %v", when, p.at, y)
	}
}

// drag moves a finger from from to to, 10 points a frame, holds it there and lifts it.
func (p *pullStage) drag(from, to driver.Points) {
	p.t.Helper()
	var frames [][]pointer
	step := driver.Points(10)
	if to < from {
		step = -step
	}
	for y := from; y != to; y += step {
		frames = append(frames, []pointer{{0, 100, y}})
	}
	for range 10 {
		frames = append(frames, []pointer{{0, 100, to}})
	}
	doFingers(p.t, p.s, frames)
	p.rest()
}

// TestScrollTouchPullsPastTheTop scrolls up to the top and goes on in one drag: what is past the top pulls, not the whole drag, and the drag starts once.
func TestScrollTouchPullsPastTheTop(t *testing.T) {
	p := openPullStage(t)
	p.do(func() { p.ref.ScrollTo(core.Point{Y: 250}, false) })
	p.want("before the drag", 250)
	p.take()
	p.drag(50, 350)
	p.mu.Lock()
	top := p.top
	p.mu.Unlock()
	if top > -20 || top < -50 {
		t.Errorf("a drag about 42 points past the top pulled the content to %v", top)
	}
	if heard := p.take(); slices.Contains(heard, "refresh") || len(heard) < 2 || heard[0] != "start" || heard[1] != "drag end" {
		t.Errorf("heard %q, want one start, its end and no refresh", heard)
	}
}

// TestScrollTouchEndsReleasedPull lets a pull go short of refreshing, then past it with an app that does not keep the spinner: each ends the scroll once, with the content back at its top.
func TestScrollTouchEndsReleasedPull(t *testing.T) {
	p := openPullStage(t)
	p.drag(50, 90)
	p.want("after the pull", 0)
	if heard, want := p.take(), []string{"start", "drag end", "end"}; !slices.Equal(heard, want) {
		t.Errorf("a short pull reported %q, want %q", heard, want)
	}
	p.drag(50, 250)
	p.want("after the refresh", 0)
	if heard, want := p.take(), []string{"start", "drag end", "refresh", "end"}; !slices.Equal(heard, want) {
		t.Errorf("a pull that refreshes reported %q, want %q", heard, want)
	}
}

// refreshRoom is the room of the spinner.
const refreshRoom core.Points = 56

// TestScrollTouchRefreshingKeepsContent turns Refreshing on and off by the app: further down the content stays and its end is within reach, at the top it makes room, and closing leaves none.
func TestScrollTouchRefreshingKeepsContent(t *testing.T) {
	p := openPullStage(t)
	on := func(is bool) { p.do(func() { p.refreshing.Set(is) }) }
	p.do(func() { p.ref.ScrollTo(core.Point{Y: 500}, false) })
	on(true)
	p.want("refreshing further down", 500)
	p.do(func() { p.ref.ScrollToEnd(false) })
	p.want("refreshing at the end", 1600)
	on(false)
	p.want("refreshed at the end", 1600)
	on(true)
	p.do(func() { p.ref.ScrollTo(core.Point{}, false) })
	p.want("scrolled to the top while refreshing", 0)
	on(false)
	p.want("refreshed at the top", 0)
	on(true)
	p.want("refreshing at the top", -refreshRoom)
	p.do(func() { p.ref.ScrollBy(core.Point{Y: 30}) })
	p.want("with half the room scrolled away", 30-refreshRoom)
	on(false)
	p.want("refreshed with half the room in sight", 0)
}
