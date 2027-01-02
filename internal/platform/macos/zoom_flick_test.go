//go:build darwin && !ios

package macos

import (
	"math"
	"testing"
	"time"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// flick lets a zooming view go at x and y points per millisecond, and returns when its glide started.
func flick(t *testing.T, v *view, x, y driver.Points) time.Duration {
	t.Helper()
	const every = 8 * time.Millisecond
	now := mediaTime()
	v.wheelBegin()
	for i := range 5 {
		v.wheelBy(x*8, y*8, now+time.Duration(i)*every)
	}
	v.wheelEnd(0, 0)
	if !v.momentumBegin() {
		t.Fatal("the view dropped the momentum")
	}
	return mediaTime()
}

// A flick glides as far as NSScrollView's from the same speed, whatever the system's momentum adds up to, and along one axis also when the fingers drifted past the edge of the other, which springs back meanwhile.
func TestZoomFlickGlides(t *testing.T) {
	onMain(func() {
		v := newZoomFlickView(t)
		start := flick(t, v, -0.2, 2.4)
		from := v.sc.at
		if math.Abs(float64(from.X+0.64)) > 0.01 {
			t.Fatalf("pulled 8 points past the edge, x is at %v, want -0.64", from.X)
		}
		v.momentumBy(0, 500, mediaTime())
		for _, want := range []struct {
			after time.Duration
			far   float64
		}{{74, 138}, {174, 289}, {341, 427}, {666, 490}} {
			v.tickScroll(start + want.after*time.Millisecond)
			if far := float64(v.sc.at.Y - from.Y); math.Abs(far-want.far) > 20 {
				t.Errorf("%d ms on, the view glided %.0f points, want about %.0f", want.after, far, want.far)
			}
		}
		v.tickScroll(start + 2*time.Second)
		if v.sc.at.X != 0 || v.sc.phase.kind != atRest {
			t.Errorf("the view rests at x %v in phase %v, want the edge, at rest", v.sc.at.X, v.sc.phase.kind)
		}
	})
}

// Fingers put down during a glide, which ends the system's momentum, stop the view where it is.
func TestZoomGlideStopsWithTheMomentum(t *testing.T) {
	onMain(func() {
		v := newZoomFlickView(t)
		start := flick(t, v, 0, 3)
		v.tickScroll(start + 50*time.Millisecond)
		at := v.sc.at
		v.momentumEnd()
		v.tickScroll(start + 200*time.Millisecond)
		if v.sc.at != at || v.sc.phase.kind != atRest {
			t.Errorf("the view went from %v to %v in phase %v, want it to stay, at rest", at, v.sc.at, v.sc.phase.kind)
		}
	})
}

// A glide goes past the edge it reaches and comes back once, as NSScrollView's. In a corner the axis it goes along most does, and the other ends on its edge.
func TestZoomGlideBouncesAtTheEdge(t *testing.T) {
	for _, tc := range []struct {
		name      string
		x, y      driver.Points
		noBounces bool
		pastY     driver.Points
	}{{"top", 0, -4, false, -36}, {"corner", -2, -4, false, -36}, {"NoBounces", 0, -4, true, 0}} {
		t.Run(tc.name, func(t *testing.T) {
			onMain(func() {
				v := newZoomFlickView(t)
				v.sc.config.Behavior.NoBounces = tc.noBounces
				v.sc.at = driver.Point{X: 200, Y: 200}
				start := flick(t, v, tc.x, tc.y)
				var least driver.Point
				turns, out := 0, false
				last := v.sc.at.Y
				for ms := range 2000 {
					v.tickScroll(start + time.Duration(ms)*time.Millisecond)
					least.X, least.Y = min(least.X, v.sc.at.X), min(least.Y, v.sc.at.Y)
					if away := v.sc.at.Y < 0 && v.sc.at.Y < last; away != out {
						turns, out = turns+1, away
					}
					last = v.sc.at.Y
				}
				if math.Abs(float64(least.Y-tc.pastY)) > 6 || least.X < -0.01 {
					t.Errorf("the view went %v past the corner, want about %v past the top only", least, tc.pastY)
				}
				if turns > 2 {
					t.Errorf("the view turned %d times past the edge, want out and back once", turns)
				}
				want := driver.Point{X: 200}
				if tc.x != 0 {
					want.X = 0
				}
				if d := v.sc.at; math.Abs(float64(d.X-want.X)) > 0.5 || d.Y != 0 || v.sc.phase.kind != atRest {
					t.Errorf("the view ends at %v in phase %v, want %v, at rest", d, v.sc.phase.kind, want)
				}
			})
		})
	}
}

// A slanted flick's glide ends along both axes at once, as NSScrollView's does, though the slower one alone would end sooner.
func TestZoomGlideEndsAlongBothAxesAtOnce(t *testing.T) {
	onMain(func() {
		v := newZoomFlickView(t)
		start := flick(t, v, 1, 3)
		v.tickScroll(start + 500*time.Millisecond)
		at := v.sc.at
		v.tickScroll(start + 2*time.Second)
		if left := v.sc.at.X - at.X; left < 4 || left > 10 {
			t.Errorf("x has %.1f points left after 500 ms, want about 7", left)
		}
	})
}

// newZoomFlickView returns a zooming view of 100 by 200 on 400 by 2000.
func newZoomFlickView(t *testing.T) *view {
	loadAppKit()
	s := &surface{native: objc.ID(classView).Send(selNew), animator: driver.NewAnimator(nil)}
	v := s.create(driver.KindScroll, 1)
	t.Cleanup(func() {
		onMain(func() {
			s.closed = true
			delete(views, v.native)
			v.native.Send(selRelease)
			s.native.Send(selRelease)
		})
	})
	v.frame = driver.Bounds{Size: driver.Size{Width: 100, Height: 200}}
	v.sc.config.MinZoomScale, v.sc.config.MaxZoomScale = 0.5, 2
	v.sc.content = driver.Size{Width: 400, Height: 2000}
	return v
}
