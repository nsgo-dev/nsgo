package linux

import (
	"math"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// GTK4 GtkScrolledWindow overshoot constants (gtk/gtkscrolledwindow.c and
// gtk/gtkkineticscrolling.c): touchpad scrolling may overshoot up to
// MAX_OVERSHOOT_DISTANCE points past a scrollable boundary and springs back
// with a critically damped harmonic oscillator governed by OVERSHOOT_FRICTION.
const (
	touchpadMaxOvershoot      = 100.0
	touchpadOvershootFriction = 20.0
	touchpadOvershootGamma    = touchpadOvershootFriction / 2
	touchpadOvershootStop     = 0.1
	touchpadOvershootIdle     = 50 * time.Millisecond
)

// applyOvershootDelta advances one scrollable axis by delta (in content
// points), keeping the content offset clamped within [lo, hi] while absorbing
// excess past either boundary into overshoot up to ±touchpadMaxOvershoot when
// canOvershoot is true. Non-scrollable axes (hi <= lo) never overshoot.
func applyOvershootDelta(offset, overshoot, delta, lo, hi float64, canOvershoot bool) (newOffset, newOvershoot float64) {
	if hi <= lo {
		return offset, 0
	}
	unclamped := offset + overshoot + delta
	clamped := min(max(unclamped, lo), hi)
	if !canOvershoot {
		return clamped, 0
	}
	excess := unclamped - clamped
	return clamped, min(max(excess, -touchpadMaxOvershoot), touchpadMaxOvershoot)
}

// overshootPeak returns the peak displacement of the critically damped spring
// x(t) = (x0 + (v0 + gamma*x0)*t) * exp(-gamma*t) for t >= 0, along with the
// time tPeak >= 0 at which that peak occurs.
func overshootPeak(x0, v0 float64) (peak, tPeak float64) {
	c2 := v0 + touchpadOvershootGamma*x0
	if v0*c2 > 0 {
		tPeak = v0 / (touchpadOvershootGamma * c2)
		peak = (c2 / touchpadOvershootGamma) * math.Exp(-v0/c2)
		return peak, tPeak
	}
	return x0, 0
}

// capOvershootVelocity limits v0 (in points per second) so that a critically
// damped spring starting at x0 never exceeds ±touchpadMaxOvershoot.
func capOvershootVelocity(x0, v0 float64) float64 {
	if v0 == 0 {
		return 0
	}
	if x0 == 0 {
		maxV := touchpadOvershootGamma * math.E * touchpadMaxOvershoot
		return min(max(v0, -maxV), maxV)
	}
	if x0*v0 < 0 {
		return v0
	}
	if math.Abs(x0) >= touchpadMaxOvershoot {
		return 0
	}
	peak, _ := overshootPeak(x0, v0)
	if math.Abs(peak) <= touchpadMaxOvershoot {
		return v0
	}
	lo, hi := 0.0, math.Abs(v0)
	sign := 1.0
	if v0 < 0 {
		sign = -1.0
	}
	for range 28 {
		mid := (lo + hi) / 2
		p, _ := overshootPeak(x0, sign*mid)
		if math.Abs(p) > touchpadMaxOvershoot {
			hi = mid
		} else {
			lo = mid
		}
	}
	return sign * lo
}

// overshootAxis tracks one axis's GTK4-style overshoot distance and critically
// damped spring-back state.
type overshootAxis struct {
	pos      float64
	spring   bool
	c1, c2   float64
	tPeak    float64
	sign     float64
	start    time.Time
	idleWait bool
	lastAt   time.Time
}

func (a *overshootAxis) active() bool {
	return a.pos != 0 || a.spring || a.idleWait
}

func (a *overshootAxis) animating() bool {
	return a.spring || a.idleWait
}

func (a *overshootAxis) clear() bool {
	if !a.active() {
		return false
	}
	*a = overshootAxis{}
	return true
}

// setDrag updates the axis's live overshoot during touchpad dragging. Outside
// an active scroll-begin..scroll-end gesture, a non-zero overshoot arms a short
// idle settle timer (matching GTK4's 50 ms fallback) so it cannot stick.
func (a *overshootAxis) setDrag(pos float64, gesture bool, now time.Time) bool {
	pos = min(max(pos, -touchpadMaxOvershoot), touchpadMaxOvershoot)
	if math.Abs(pos) < touchpadOvershootStop {
		return a.clear()
	}
	changed := pos != a.pos || a.spring
	a.pos = pos
	a.spring = false
	a.c1, a.c2, a.tPeak, a.sign = 0, 0, 0, 0
	a.idleWait = !gesture
	a.lastAt = now
	return changed
}

// startSpring begins GTK4's critically damped spring-back from pos0 with
// initial velocity vel0 (points per second) at time start.
func (a *overshootAxis) startSpring(pos0, vel0 float64, start time.Time) bool {
	pos0 = min(max(pos0, -touchpadMaxOvershoot), touchpadMaxOvershoot)
	vel0 = capOvershootVelocity(pos0, vel0)
	peak, tPeak := overshootPeak(pos0, vel0)
	if math.Abs(pos0) < touchpadOvershootStop && math.Abs(peak) < touchpadOvershootStop {
		return a.clear()
	}
	sign := 0.0
	switch {
	case pos0 > 0:
		sign = 1
	case pos0 < 0:
		sign = -1
	case vel0 > 0:
		sign = 1
	case vel0 < 0:
		sign = -1
	}
	a.pos = pos0
	a.spring = true
	a.c1 = pos0
	a.c2 = vel0 + touchpadOvershootGamma*pos0
	a.tPeak = tPeak
	a.sign = sign
	a.start = start
	a.idleWait = false
	a.lastAt = start
	return true
}

// step advances the axis's overshoot state to now, returning whether the visual
// overshoot value changed and whether animation should keep ticking.
func (a *overshootAxis) step(now time.Time, holding bool) (changed, keep bool) {
	if !a.active() {
		return false, false
	}
	if a.idleWait && !a.spring {
		if holding {
			return false, false
		}
		settleAt := a.lastAt.Add(touchpadOvershootIdle)
		if now.Before(settleAt) {
			return false, true
		}
		if !a.startSpring(a.pos, 0, settleAt) {
			return true, false
		}
	}
	if !a.spring {
		return false, false
	}
	t := max(now.Sub(a.start).Seconds(), 0)
	pos := math.Exp(-touchpadOvershootGamma*t) * (a.c1 + a.c2*t)
	if (t > 0 && a.sign != 0 && pos*a.sign <= 0) || (t >= a.tPeak && math.Abs(pos) < touchpadOvershootStop) {
		prev := a.pos
		*a = overshootAxis{}
		return prev != 0, false
	}
	prev := a.pos
	a.pos = pos
	return pos != prev, true
}

// scrollOvershoot tracks a scroll view's horizontal and vertical GTK4-style
// touchpad overshoot state and spring-back animations.
type scrollOvershoot struct {
	x, y       overshootAxis
	hitX, hitY bool // prevents re-triggering edge overshoot for the same glide
}

func (s *scrollOvershoot) axis(horizontal bool) *overshootAxis {
	if horizontal {
		return &s.x
	}
	return &s.y
}

func (s *scrollOvershoot) offset() driver.Point {
	return driver.Point{X: driver.Points(s.x.pos), Y: driver.Points(s.y.pos)}
}

func (s *scrollOvershoot) active() bool {
	return s.x.active() || s.y.active()
}

func (s *scrollOvershoot) animating() bool {
	return s.x.animating() || s.y.animating()
}

func (s *scrollOvershoot) resetGlideHits() {
	s.hitX, s.hitY = false, false
}

func (s *scrollOvershoot) clear() bool {
	s.resetGlideHits()
	cx := s.x.clear()
	cy := s.y.clear()
	return cx || cy
}

func (s *scrollOvershoot) clearAxis(horizontal bool) bool {
	if horizontal {
		s.hitX = false
		return s.x.clear()
	}
	s.hitY = false
	return s.y.clear()
}

func (s *scrollOvershoot) setDrag(horizontal bool, pos float64, gesture bool, now time.Time) bool {
	return s.axis(horizontal).setDrag(pos, gesture, now)
}

func (s *scrollOvershoot) releaseAxis(horizontal bool, velSec float64, now time.Time) bool {
	ax := s.axis(horizontal)
	return ax.startSpring(ax.pos, velSec, now)
}

func (s *scrollOvershoot) release(vxSec, vySec float64, now time.Time) bool {
	started := false
	if s.x.active() {
		started = s.x.startSpring(s.x.pos, vxSec, now) || started
	}
	if s.y.active() {
		started = s.y.startSpring(s.y.pos, vySec, now) || started
	}
	return started
}

// hitEdge begins a critically damped overshoot spring when a touchpad glide
// reaches an edge at hitAt with remaining velocity velSec (points/sec), and
// advances it to now.
func (s *scrollOvershoot) hitEdge(horizontal bool, velSec float64, hitAt, now time.Time) (changed, keep bool) {
	if horizontal {
		if s.hitX {
			return false, false
		}
		s.hitX = true
	} else {
		if s.hitY {
			return false, false
		}
		s.hitY = true
	}
	ax := s.axis(horizontal)
	if !ax.startSpring(ax.pos, velSec, hitAt) {
		return false, false
	}
	return ax.step(now, false)
}

func (s *scrollOvershoot) step(now time.Time, holding bool) (changed, keep bool) {
	cx, kx := s.x.step(now, holding)
	cy, ky := s.y.step(now, holding)
	return cx || cy, kx || ky
}

// overshootStop is one color stop of a radial overshoot gradient.
type overshootStop struct {
	offset float32
	color  driver.Color
}

// overshootLayer describes one GSK radial gradient matching GTK4's
// GtkScrolledWindow overshoot CSS node (broad 50% glow + crisp 3% edge arc).
type overshootLayer struct {
	box              driver.Bounds
	center           driver.Point
	hradius, vradius float32
	stops            [3]overshootStop
	stopCount        int
}

// overshootLayers returns the GTK4-style radial gradient layers to paint for a
// viewport of size at the given overshoot distance and theme polarity.
func overshootLayers(size driver.Size, overshoot driver.Point, dark bool) []overshootLayer {
	if size.Width <= 0 || size.Height <= 0 {
		return nil
	}
	if overshoot.X == 0 && overshoot.Y == 0 {
		return nil
	}
	baseRGB := uint32(0x000000)
	bigAlpha, smallAlpha := float32(0.07), float32(0.14)
	if dark {
		baseRGB = 0xffffff
		bigAlpha, smallAlpha = 0.08, 0.16
	}
	bigStart := driver.RGBA(baseRGB, bigAlpha)
	smallStart := driver.RGBA(baseRGB, smallAlpha)
	clear := driver.RGBA(baseRGB, 0)

	var layers []overshootLayer
	appendEdge := func(horizontal, end bool, raw driver.Points) {
		extent := size.Height
		if horizontal {
			extent = size.Width
		}
		dist := min(max(raw, 0), min(driver.Points(touchpadMaxOvershoot), extent))
		if dist < driver.Points(touchpadOvershootStop) {
			return
		}
		// Broad 50% glow and crisp 3% edge arc matching GTK4's Default/Adwaita
		// @mixin overshoot radial-gradient(farthest-side at <edge>, ...).
		specs := [2]struct {
			frac  driver.Points
			small bool
		}{
			{0.50, false},
			{0.03, true},
		}
		for _, sp := range specs {
			depth := dist * sp.frac
			if depth <= 1e-3 {
				continue
			}
			var l overshootLayer
			if horizontal {
				x := driver.Points(0)
				cx := driver.Points(0)
				if end {
					x = size.Width - depth
					cx = size.Width
				}
				l.box = driver.Bounds{
					Origin: driver.Point{X: x, Y: 0},
					Size:   driver.Size{Width: depth, Height: size.Height},
				}
				l.center = driver.Point{X: cx, Y: size.Height / 2}
				l.hradius = float32(depth)
				l.vradius = float32(size.Height / 2)
			} else {
				y := driver.Points(0)
				cy := driver.Points(0)
				if end {
					y = size.Height - depth
					cy = size.Height
				}
				l.box = driver.Bounds{
					Origin: driver.Point{X: 0, Y: y},
					Size:   driver.Size{Width: size.Width, Height: depth},
				}
				l.center = driver.Point{X: size.Width / 2, Y: cy}
				l.hradius = float32(size.Width / 2)
				l.vradius = float32(depth)
			}
			if sp.small {
				l.stops = [3]overshootStop{
					{0, smallStart},
					{0.85, smallStart},
					{1, clear},
				}
				l.stopCount = 3
			} else {
				l.stops = [3]overshootStop{
					{0, bigStart},
					{1, clear},
				}
				l.stopCount = 2
			}
			layers = append(layers, l)
		}
	}

	if overshoot.Y < 0 {
		appendEdge(false, false, -overshoot.Y)
	} else if overshoot.Y > 0 {
		appendEdge(false, true, overshoot.Y)
	}
	if overshoot.X < 0 {
		appendEdge(true, false, -overshoot.X)
	} else if overshoot.X > 0 {
		appendEdge(true, true, overshoot.X)
	}
	return layers
}
