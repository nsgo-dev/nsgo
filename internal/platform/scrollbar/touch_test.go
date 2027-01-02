package scrollbar

import (
	"math"
	"slices"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestTouchDragClaimsAlongTheAxisAndGlides(t *testing.T) {
	c := &driver.ScrollConfig{Behavior: driver.ScrollBehavior{}}
	frame, content := driver.Size{Width: 100, Height: 100}, driver.Size{Width: 100, Height: 1000}
	view := &TouchView{Config: c, Frame: frame, Content: content}
	now := time.Unix(0, 0)
	d := NewTouchDrag(driver.Point{X: 50, Y: 80}, now)
	if d.Claims(view, driver.Point{X: 70, Y: 75}) {
		t.Error("a sideways move claims a vertical view")
	}
	if !d.Claims(view, driver.Point{X: 50, Y: 60}) {
		t.Fatal("a move past the slop does not claim")
	}
	for i := range 6 {
		now = now.Add(10 * time.Millisecond)
		at := d.Move(view, driver.Point{X: 50, Y: 60 - driver.Points(i+1)*10}, now)
		if want := (driver.Point{Y: driver.Points(i+1) * 10}); at != want {
			t.Fatalf("move %d: offset %v, want %v", i, at, want)
		}
	}
	v := float32(d.Velocity(now).Y)
	if v < 0.9 || v > 1.1 {
		t.Fatalf("velocity %v, want 1 point/ms", v)
	}
	lo, hi := Limits(c, frame, content, false)
	m := Release(c, frame, content, driver.Point{Y: 60}, v, lo, hi, now)
	if !m.glide || m.to <= 60 {
		t.Fatalf("release = %+v, want a glide down the content", m)
	}
	at, done := m.At(now.Add(m.duration))
	if !done || at != min(m.to, hi) {
		t.Errorf("glide ends at %v (%v), want %v", at, done, m.to)
	}
}

func TestTouchRefreshUsesThePullBeforeRubberBanding(t *testing.T) {
	for _, tc := range []struct {
		name     string
		behavior driver.ScrollBehavior
	}{
		{name: "spinner"},
		{name: "inset", behavior: driver.ScrollBehavior{ContentInset: driver.Edges{Top: 24}}},
		{name: "custom indicator", behavior: driver.ScrollBehavior{RefreshIndicator: 96}},
		{name: "no bounces", behavior: driver.ScrollBehavior{NoBounces: true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := &driver.ScrollConfig{Refreshable: true, Behavior: tc.behavior}
			now := time.Unix(0, 0)
			top := -c.Behavior.ContentInset.Top
			view := &TouchView{Config: c, Offset: driver.Point{Y: top}, Frame: driver.Size{Width: 200, Height: 200}, Content: driver.Size{Width: 200, Height: 1100}}
			d := NewTouchDrag(driver.Point{Y: 50}, now)
			if !d.Claims(view, driver.Point{Y: 70}) {
				t.Fatal("the finger did not claim the scroll view")
			}
			threshold := c.Behavior.RefreshThreshold()
			shown := d.Move(view, driver.Point{Y: 70 + threshold}, now.Add(10*time.Millisecond))
			if Refreshes(c, shown, false) {
				t.Fatal("the displayed offset must remain below the threshold in this regression")
			}
			if !d.Refreshes(c, false) {
				t.Error("releasing at the finger's pull threshold did not refresh")
			}
			if d.Refreshes(c, true) {
				t.Error("an active refresh restarted")
			}
			c.Refreshable = false
			if d.Refreshes(c, false) {
				t.Error("a view without a refresh handler refreshed")
			}
			c.Refreshable = true
			d.Move(view, driver.Point{Y: 70 + threshold - 1}, now.Add(20*time.Millisecond))
			if d.Refreshes(c, false) {
				t.Error("pulling back below the threshold still refreshed")
			}
		})
	}
}

func TestHorizontalTouchDragDoesNotRefresh(t *testing.T) {
	c := &driver.ScrollConfig{Horizontal: true, Refreshable: true}
	now := time.Unix(0, 0)
	view := &TouchView{Config: c, Frame: driver.Size{Width: 200, Height: 200}, Content: driver.Size{Width: 1100, Height: 200}}
	d := NewTouchDrag(driver.Point{X: 50}, now)
	d.Claims(view, driver.Point{X: 70})
	d.Move(view, driver.Point{X: 270}, now.Add(10*time.Millisecond))
	if d.Refreshes(c, false) {
		t.Error("a horizontal pull refreshed")
	}
}

func TestReleasePastTheTopSpringsBackOrRefreshes(t *testing.T) {
	c := &driver.ScrollConfig{Refreshable: true}
	frame, content := driver.Size{Width: 100, Height: 100}, driver.Size{Width: 100, Height: 1000}
	at := driver.Point{Y: -80}
	if !Refreshes(c, at, false) || Refreshes(c, driver.Point{Y: -20}, false) || Refreshes(c, at, true) {
		t.Error("Refreshes decides wrongly")
	}
	if p := Pulled(c, at); p != 80 {
		t.Errorf("pulled %v, want 80", p)
	}
	lo, hi := Limits(c, frame, content, true)
	if lo != -c.Behavior.RefreshInset() || hi != 900 {
		t.Errorf("refreshing limits %v..%v", lo, hi)
	}
	m := Release(c, frame, content, at, 0, lo, hi, time.Unix(0, 0))
	if m.to != lo || m.duration != Animation {
		t.Errorf("release past the top = %+v, want to the refresh room", m)
	}
	if got := Dragged(-80, 0, 900, 100, true); got >= 0 || got <= -80 {
		t.Errorf("rubber band %v", got)
	}
}

func TestAGlideIntoTheEndBouncesUnlessTheViewDoesNot(t *testing.T) {
	c := &driver.ScrollConfig{}
	frame, content := driver.Size{Width: 100, Height: 100}, driver.Size{Width: 100, Height: 1000}
	lo, hi := Limits(c, frame, content, false)
	now := time.Unix(0, 0)
	m := Release(c, frame, content, driver.Point{Y: 850}, 2, lo, hi, now)
	if !m.bounces || m.edge != hi || m.hitSpeed <= 0 || m.hitSpeed >= 2 {
		t.Fatalf("release = %+v, want a bounce at the end", m)
	}
	if at, done := m.At(now.Add(m.hits + bounceTime)); done || at <= hi {
		t.Fatalf("after the hit it is at %v (%v), want past the end", at, done)
	}
	if at, done := m.At(now.Add(m.duration)); !done || at != hi {
		t.Fatalf("it ends at %v (%v), want the end", at, done)
	}
	c.Behavior.NoBounces = true
	m = Release(c, frame, content, driver.Point{Y: 850}, 2, lo, hi, now)
	if at, done := m.At(now.Add(m.hits + bounceTime)); m.bounces || !done || at != hi {
		t.Fatalf("without bounces it is at %v (%v), want stopped at the end", at, done)
	}
	hitAt, hitVel, ok := m.EdgeHit()
	if !ok || !hitAt.After(now) || hitVel <= 0 || hitVel >= 2 {
		t.Fatalf("EdgeHit() = (%v, %v, %v), want hit after start with 0 < vel < 2", hitAt, hitVel, ok)
	}
	if at, _ := m.At(hitAt); math.Abs(float64(at-hi)) > 0.5 {
		t.Fatalf("At(hitAt) = %v, want ~%v", at, hi)
	}
	// Gliding into the top edge reports negative velocity.
	topGlide := Release(c, frame, content, driver.Point{Y: 50}, -2, lo, hi, now)
	if topAt, topVel, ok := topGlide.EdgeHit(); !ok || !topAt.After(now) || topVel >= 0 {
		t.Fatalf("top EdgeHit() = (%v, %v, %v), want negative velocity after start", topAt, topVel, ok)
	}
	// Gliding that stops before any edge reports no hit.
	short := Release(c, frame, content, driver.Point{Y: 400}, 0.2, lo, hi, now)
	if _, _, ok := short.EdgeHit(); ok {
		t.Fatal("EdgeHit() reported hit for glide stopping mid-content")
	}
}

func TestAShiftedGlideGoesOnFromTheShiftAndStopsAtTheNewEdges(t *testing.T) {
	c := &driver.ScrollConfig{}
	frame, content := driver.Size{Width: 100, Height: 400}, driver.Size{Width: 100, Height: 3000}
	lo, hi := Limits(c, frame, content, false)
	now := time.Unix(0, 0)
	down := Release(c, frame, content, driver.Point{Y: 1300}, 3, lo, hi, now)
	up := Release(c, frame, content, driver.Point{Y: 1300}, -3, lo, hi, now)
	if !down.bounces || !up.bounces {
		t.Fatalf("releases = %+v, %+v, want glides that bounce at both ends", down, up)
	}
	// 100 points of rows land above the viewport 50 ms in: the glide up
	// still reaches the top, which stays at 0.
	content.Height += 100
	lo, hi = Limits(c, frame, content, false)
	shifted := now.Add(50 * time.Millisecond)
	for _, m := range []*Motion{&down, &up} {
		before, _ := m.At(shifted)
		m.Shift(c, driver.Point{Y: 100})
		m.Fit(TouchView{Config: c, Frame: frame, Content: content}, shifted)
		if after, _ := m.At(shifted); math.Abs(float64(after-before-100)) > 0.01 {
			t.Fatalf("shifted by 100 at %v, want %v", after, before+100)
		}
		next, _ := m.At(shifted.Add(16 * time.Millisecond))
		if step := next - before - 100; step*driver.Points(m.speed) <= 0 || math.Abs(float64(step)) > 60 {
			t.Fatalf("the next frame moved %v from the shifted offset", step)
		}
	}
	if down.edge != hi {
		t.Errorf("the glide down bounces at %v, want the new end %v", down.edge, hi)
	}
	if up.edge != lo {
		t.Errorf("the glide up bounces at %v, want the top %v", up.edge, lo)
	}
	for _, m := range []*Motion{&down, &up} {
		if at, done := m.At(now.Add(m.duration)); !done || at != m.edge {
			t.Errorf("it ends at %v (%v), want %v", at, done, m.edge)
		}
	}
}

func TestAShiftedBouncingGlideKeepsItsEdge(t *testing.T) {
	c := &driver.ScrollConfig{}
	frame, content := driver.Size{Width: 100, Height: 100}, driver.Size{Width: 100, Height: 1000}
	lo, hi := Limits(c, frame, content, false)
	now := time.Unix(0, 0)
	m := Release(c, frame, content, driver.Point{Y: 850}, 2, lo, hi, now)
	bouncing := now.Add(m.hits + bounceTime)
	before, _ := m.At(bouncing)
	m.Shift(c, driver.Point{Y: 100})
	content.Height += 100
	m.Fit(TouchView{Config: c, Frame: frame, Content: content}, bouncing)
	if after, _ := m.At(bouncing); math.Abs(float64(after-before-100)) > 0.01 || m.edge != hi+100 {
		t.Fatalf("shifted while bouncing to %v at edge %v, want %v at %v", after, m.edge, before+100, hi+100)
	}
}

func TestAShiftedMoveKeepsItsEnds(t *testing.T) {
	c := &driver.ScrollConfig{}
	frame, content := driver.Size{Width: 100, Height: 100}, driver.Size{Width: 100, Height: 1000}
	now := time.Unix(0, 0)
	m := Release(c, frame, content, driver.Point{Y: -50}, 0, 0, 900, now)
	m.Shift(c, driver.Point{Y: 40})
	content.Height += 40
	m.Fit(TouchView{Config: c, Frame: frame, Content: content}, now)
	if m.from != -10 || m.to != 40 {
		t.Fatalf("shifted move = %v to %v, want -10 to 40", m.from, m.to)
	}
}

func TestAShiftedTouchDragGoesOnFromTheShift(t *testing.T) {
	view := &TouchView{Config: &driver.ScrollConfig{}, Offset: driver.Point{Y: 2500}, Frame: driver.Size{Width: 100, Height: 100}, Content: driver.Size{Width: 100, Height: 9000}}
	now := time.Unix(0, 0)
	d := NewTouchDrag(driver.Point{Y: 300}, now)
	if !d.Claims(view, driver.Point{Y: 250}) {
		t.Fatal("the move does not claim")
	}
	if got := d.Move(view, driver.Point{Y: 240}, now); got.Y != 2510 {
		t.Fatalf("the drag asks %v, want 2510", got)
	}
	d.Shift(driver.Point{Y: 960})
	if got := d.Move(view, driver.Point{Y: 230}, now); got.Y != 3480 {
		t.Fatalf("after a shift of 960 the drag asks %v, want 3480", got)
	}
}

// touchRig is one scroll view and what a finger did to it.
type touchRig struct {
	view   TouchView
	now    time.Time
	events []string
	motion *Motion
	touch  *TouchSession[int]
}

func newTouchRig(config driver.ScrollConfig, offset driver.Point) *touchRig {
	return &touchRig{now: time.Unix(0, 0), view: TouchView{Config: &config, Offset: offset, Zoom: 1,
		Frame: driver.Size{Width: 300, Height: 400}, Content: driver.Size{Width: 300, Height: 6000}}}
}

func (r *touchRig) host() TouchHost[int] {
	say := func(what string) { r.events = append(r.events, what) }
	return TouchHost[int]{
		State:     func(int) TouchView { return r.view },
		Interrupt: func(int) { r.view.Moving, r.motion = false, nil },
		Begin:     func(int, bool) { say("begin") },
		Move:      func(_ int, at driver.Point) { r.view.Offset = at },
		End:       func(_ int, refresh bool) { say(map[bool]string{true: "refresh", false: "end"}[refresh]) },
		Glide:     func(_ int, m Motion) { say("glide"); r.motion = &m },
		Rest:      func(int) { say("rest") },
	}
}

func (r *touchRig) down(at driver.Point) { r.touch = NewTouchSession([]int{1}, at, r.now, r.host()) }

func (r *touchRig) move(at driver.Point) {
	r.now = r.now.Add(8 * time.Millisecond)
	r.touch.Move(at, r.now, r.host())
}

func (r *touchRig) up() bool { return r.touch.Release(r.now, r.host()) }

// end is where the view comes to rest.
func (r *touchRig) end() driver.Point {
	if r.motion == nil {
		return r.view.Offset
	}
	at, done := r.motion.Offset(r.view.Config, r.view.Offset, r.now.Add(time.Minute))
	if !done {
		panic("still moving after a minute")
	}
	return at
}

// A tap that stops a spring back or a snap sends the view on to its edge or its page, and one that stops a glide leaves it there.
func TestATapThatStopsAViewLetsItSettle(t *testing.T) {
	for _, tc := range []struct {
		name     string
		behavior driver.ScrollBehavior
		at, want driver.Points
	}{
		{"spring back at the top", driver.ScrollBehavior{}, -80, 0},
		{"spring back at the end", driver.ScrollBehavior{}, 5680, 5600},
		{"snap", driver.ScrollBehavior{Paging: true}, 250, 400},
		{"glide", driver.ScrollBehavior{}, 1234, 1234},
	} {
		r := newTouchRig(driver.ScrollConfig{Behavior: tc.behavior}, driver.Point{Y: tc.at})
		r.view.Moving = true
		r.down(driver.Point{X: 100, Y: 200})
		if !r.touch.Holds(1) || r.view.Offset.Y != tc.at {
			t.Errorf("%s: the finger does not hold the view", tc.name)
		}
		if !r.up() {
			t.Errorf("%s: the tap was not the scroll view's", tc.name)
		}
		if got := r.end().Y; got != tc.want {
			t.Errorf("%s: tapped at %v it rests at %v, want %v", tc.name, tc.at, got, tc.want)
		}
	}
}

// A finger that catches content past an edge moves it on from where it shows.
func TestCatchingABounceKeepsTheContentUnderTheFinger(t *testing.T) {
	for _, at := range []driver.Points{-80, 5680} {
		r := newTouchRig(driver.ScrollConfig{}, driver.Point{Y: at})
		r.view.Moving = true
		r.down(driver.Point{X: 100, Y: 200})
		r.move(driver.Point{X: 100, Y: 211})
		if d := math.Abs(float64(r.view.Offset.Y - at)); d > 0.01 {
			t.Errorf("caught at %v the content jumped to %v", at, r.view.Offset.Y)
		}
		r.move(driver.Point{X: 100, Y: 212})
		if d := at - r.view.Offset.Y; d <= 0 || d > 1 {
			t.Errorf("a point down took the content from %v to %v", at, r.view.Offset.Y)
		}
	}
}

// Only a finger still moving as it lifts flings.
func TestAFingerThatRestsBeforeItLiftsDoesNotFling(t *testing.T) {
	for _, rest := range []time.Duration{0, 500 * time.Millisecond} {
		r := newTouchRig(driver.ScrollConfig{}, driver.Point{Y: 1000})
		r.down(driver.Point{X: 100, Y: 350})
		for y := driver.Points(330); y >= 200; y -= 10 {
			r.move(driver.Point{X: 100, Y: y})
		}
		r.now = r.now.Add(rest)
		r.up()
		if flung := r.motion != nil; flung != (rest == 0) {
			t.Errorf("lifted after resting %v, flung = %v", rest, flung)
		}
	}
}

// A finger drags and flings a zoomed view both ways within its zoomed content.
func TestAZoomedViewFollowsTheFingerBothWays(t *testing.T) {
	zoomed := driver.ScrollConfig{MinZoomScale: 1, MaxZoomScale: 4}
	r := newTouchRig(zoomed, driver.Point{X: 200, Y: 400})
	r.view.Content, r.view.Zoom = r.view.Frame, 3
	r.down(driver.Point{X: 150, Y: 300})
	r.move(driver.Point{X: 130, Y: 298}) // sideways, across the view's own axis
	for i := range 5 {
		r.move(driver.Point{X: 130 - driver.Points(i+1)*4, Y: 298 - driver.Points(i+1)*4})
	}
	if want := (driver.Point{X: 220, Y: 420}); r.view.Offset != want {
		t.Fatalf("dragged by (-20, -20) the view is at %v, want %v", r.view.Offset, want)
	}
	r.up()
	// Three times 300x400 in 300x400 leaves 600x800 to scroll.
	if end := r.end(); end.X <= 300 || end.X > 600 || end.Y <= 500 || end.Y > 800 {
		t.Errorf("flung on both ways it rests at %v", end)
	}

	// Not zoomed in, it leaves a sideways drag to the views around it.
	r = newTouchRig(zoomed, driver.Point{})
	r.view.Content = r.view.Frame
	r.down(driver.Point{X: 150, Y: 300})
	r.move(driver.Point{X: 100, Y: 298})
	if r.touch.Taken != 0 {
		t.Error("a view that fits took a sideways drag")
	}
}

// NoScroll turned on in the middle of a drag ends it: the finger moves the view no more, and presses nothing as it lifts.
func TestNoScrollEndsADrag(t *testing.T) {
	r := newTouchRig(driver.ScrollConfig{}, driver.Point{})
	r.down(driver.Point{X: 100, Y: 200})
	r.move(driver.Point{X: 100, Y: 220})
	r.move(driver.Point{X: 100, Y: 300})
	if r.view.Offset.Y >= 0 {
		t.Fatal("the finger did not pull the view past its top")
	}
	r.view.Config.Behavior.NoScroll = true
	r.move(driver.Point{X: 100, Y: 320})
	if got := r.end().Y; got != 0 {
		t.Errorf("the view goes to %v, want back to its top", got)
	}
	at := r.view.Offset
	r.move(driver.Point{X: 100, Y: 100})
	if r.view.Offset != at || r.touch.Holds(1) || !r.up() {
		t.Error("the finger still moves the view, or its lift is a press")
	}
	if want := []string{"begin", "end", "glide"}; !slices.Equal(r.events, want) {
		t.Errorf("events %v, want %v", r.events, want)
	}
}

// A touch the system takes away ends its drag without a fling or a refresh.
func TestACancelledTouchSettles(t *testing.T) {
	r := newTouchRig(driver.ScrollConfig{Refreshable: true}, driver.Point{})
	r.down(driver.Point{X: 100, Y: 100})
	r.move(driver.Point{X: 100, Y: 120})
	r.move(driver.Point{X: 100, Y: 350})
	r.touch.Cancel(r.now, r.host())
	if got := r.end().Y; got != 0 {
		t.Errorf("the view goes to %v, want back to its top", got)
	}
	if want := []string{"begin", "end", "glide"}; !slices.Equal(r.events, want) {
		t.Errorf("events %v, want %v", r.events, want)
	}
}

// Content that shrinks under a view springing back to an edge or snapping ends the move within what is left.
func TestAMoveEndsWithinContentThatShrank(t *testing.T) {
	r := newTouchRig(driver.ScrollConfig{Behavior: driver.ScrollBehavior{Paging: true}}, driver.Point{Y: 5000})
	m := r.view.Release(driver.Point{Y: 1}, r.now)
	r.view.Content.Height = 5000
	m.Fit(r.view, r.now)
	if at, _ := m.Offset(r.view.Config, r.view.Offset, r.now.Add(time.Minute)); at.Y != 4600 {
		t.Errorf("the snap ends at %v, want the new end 4600", at.Y)
	}
}

// A view hidden while a finger drags it, or while it glides, keeps its offset: it has no viewport to measure its limits in until it is laid out again.
func TestAHiddenViewKeepsItsOffsetUnderAFinger(t *testing.T) {
	r := newTouchRig(driver.ScrollConfig{}, driver.Point{Y: 1000})
	frame, content := r.view.Frame, r.view.Content
	r.down(driver.Point{X: 100, Y: 300})
	r.move(driver.Point{X: 100, Y: 280})
	r.move(driver.Point{X: 100, Y: 250})
	if r.view.Offset.Y != 1030 {
		t.Fatalf("dragged, the view is at %v", r.view.Offset.Y)
	}
	r.view.Frame, r.view.Content = driver.Size{}, driver.Size{}
	r.move(driver.Point{X: 100, Y: 240})
	if r.view.Offset.Y != 1030 || !r.touch.Holds(1) {
		t.Errorf("hidden, the view under the finger is at %v, want 1030 and still held", r.view.Offset.Y)
	}
	r.view.Frame, r.view.Content = frame, content
	r.move(driver.Point{X: 100, Y: 230})
	if r.view.Offset.Y != 1050 {
		t.Errorf("shown again, the view is at %v, want 1050, under the finger", r.view.Offset.Y)
	}
	r.view.Frame, r.view.Content = driver.Size{}, driver.Size{}
	r.up()
	if r.motion != nil || r.view.Offset.Y != 1050 {
		t.Errorf("let go hidden, the view is at %v and glides %v, want 1050 at rest", r.view.Offset.Y, r.motion != nil)
	}

	r = newTouchRig(driver.ScrollConfig{}, driver.Point{Y: 1000})
	m := r.view.Release(driver.Point{Y: 1}, r.now)
	want, _ := m.Offset(r.view.Config, r.view.Offset, r.now.Add(time.Minute))
	r.view.Frame, r.view.Content = driver.Size{}, driver.Size{}
	m.Fit(r.view, r.now.Add(8*time.Millisecond))
	if at, _ := m.Offset(r.view.Config, r.view.Offset, r.now.Add(time.Minute)); at != want {
		t.Errorf("hidden, the glide ends at %v, want %v", at, want)
	}
}
