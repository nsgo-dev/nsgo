//go:build darwin && !ios

package macos

import (
	"math"
	"time"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/scrollbar"
)

// A scroll view whose MaxZoomScale is above its MinZoomScale zooms, as
// iOS's zoom view does. The container's bounds hold the zoom, so AppKit
// scales the content and hit tests it where it shows; a new zoom commits
// at once, while offsets alone move as other scroll views' do. The view
// moves along both axes: trackpads rubber-band past the edges unless
// NoBounces, and the view glides on by itself as the system's momentum
// starts. Trackpad pinches zoom around the pointer, past the limits by a
// rubber band unless NoBouncesZoom, and spring back.

// zoomEase is a zooming view's easing: the content point (unzoomed) at
// viewport point focus goes from from to to as the zoom goes from scale
// to target, the offset within the limits on the way when clamped.
type zoomEase struct {
	from, to, focus driver.Point
	scale, target   float64
	clamped         bool
}

// zooms reports whether the view zooms its content.
func (v *view) zooms() bool { return v.sc.config.Zooms() }

// zoomValue is the zoom events report: 0 for views that do not zoom.
func (v *view) zoomValue() float32 {
	if v.zooms() {
		return float32(v.sc.zoom)
	}
	return 0
}

// clampAt returns offset p within the view's limits at zoom z.
func (v *view) clampAt(p driver.Point, z float64) driver.Point {
	xlo, xhi := v.axisLimits(true, z)
	ylo, yhi := v.axisLimits(false, z)
	return driver.Point{X: min(max(p.X, xlo), xhi), Y: min(max(p.Y, ylo), yhi)}
}

// limitZoom keeps scale within the view's zoom scales, past them by a
// rubber band while pinching unless NoBouncesZoom.
func (v *view) limitZoom(scale float64, rubber bool) float64 {
	c := &v.sc.config
	lo, hi := float64(c.MinZoomScale), float64(c.MaxZoomScale)
	rubber = rubber && !c.NoBouncesZoom
	switch {
	case scale > hi && rubber:
		return hi * math.Pow(scale/hi, 0.3)
	case scale > hi:
		return hi
	case scale < lo && rubber:
		return lo * math.Pow(scale/lo, 0.3)
	case scale < lo:
		return lo
	}
	return scale
}

// center is the middle of the viewport.
func (v *view) center() driver.Point {
	return driver.Point{X: v.frame.Size.Width / 2, Y: v.frame.Size.Height / 2}
}

// contentAt returns the content point (unzoomed) at viewport point f.
func (v *view) contentAt(f driver.Point) driver.Point {
	s := v.sc
	z := driver.Points(s.zoom)
	return driver.Point{X: (s.at.X + f.X) / z, Y: (s.at.Y + f.Y) / z}
}

// offsetFor returns the offset that shows content point c at viewport
// point f at zoom z.
func offsetFor(c, f driver.Point, z float64) driver.Point {
	return driver.Point{X: c.X*driver.Points(z) - f.X, Y: c.Y*driver.Points(z) - f.Y}
}

// clampZoom keeps a resting view within its limits, as the content or
// the viewport changes.
func (v *view) clampZoom() {
	s := v.sc
	if s.phase.kind == atRest {
		v.moveZoom(v.clampAt(s.at, s.zoom), s.zoom)
	}
}

// zoomTo follows ItemZoomTo: the view zooms to r.Scale with content point
// r.Center, or the one in the middle now, in the middle of the viewport.
func (v *view) zoomTo(r *driver.ZoomRequest, animated bool) {
	if !v.zooms() {
		return
	}
	f := v.center()
	c := v.contentAt(f)
	if r.Center != nil {
		c = *r.Center
	}
	v.interrupt()
	v.easeZoomTo(c, f, v.limitZoom(float64(r.Scale), false), animated)
}

// panTo moves the view to offset at, within its limits, at its zoom.
func (v *view) panTo(at driver.Point, animated bool) {
	f := v.center()
	z := driver.Points(v.sc.zoom)
	v.easeZoomTo(driver.Point{X: (at.X + f.X) / z, Y: (at.Y + f.Y) / z}, f, v.sc.zoom, animated)
}

// settleZoom springs the view back within its zoom scales around viewport point f, and its offset within the limits, after the user's pinch or gesture.
func (v *view) settleZoom(f driver.Point) {
	v.easeZoomTo(v.contentAt(f), f, v.limitZoom(v.sc.zoom, false), true)
	v.sc.phase.user = v.sc.phase.kind == easing
}

// easeZoomTo eases the view to zoom z with content point c at viewport
// point f, or as near as the limits let it.
func (v *view) easeZoomTo(c, f driver.Point, z float64, animated bool) {
	s := v.sc
	at := v.clampAt(offsetFor(c, f, z), z)
	if !animated || abs(at.X-s.at.X) < 0.5 && abs(at.Y-s.at.Y) < 0.5 && math.Abs(z-s.zoom) < 1e-3 {
		moved := at != s.at || z != s.zoom
		s.phase = scrollPhase{}
		v.moveZoom(at, z)
		if moved {
			v.scrollEnded()
		}
		return
	}
	zf := driver.Points(z)
	s.phase = scrollPhase{kind: easing, start: mediaTime(), duration: scrollbar.Animation, settles: true,
		zoom: zoomEase{from: v.contentAt(f), to: driver.Point{X: (at.X + f.X) / zf, Y: (at.Y + f.Y) / zf}, focus: f,
			scale: s.zoom, target: z, clamped: v.clampAt(s.at, s.zoom) == s.at}}
	v.tickOn()
}

// easeZoom shows easing e at progress k.
func (v *view) easeZoom(e *zoomEase, k float64) {
	z := e.scale + (e.target-e.scale)*k
	kp := driver.Points(k)
	c := driver.Point{X: e.from.X + (e.to.X-e.from.X)*kp, Y: e.from.Y + (e.to.Y-e.from.Y)*kp}
	at := offsetFor(c, e.focus, z)
	if e.clamped {
		at = v.clampAt(at, z)
	}
	v.moveZoom(at, z)
}

// zoomCanScroll is canScroll's for a zooming view: it is not at the edge
// along either axis the deltas go.
func (v *view) zoomCanScroll(dx, dy driver.Points) bool {
	at, z := v.sc.at, v.sc.zoom
	xlo, xhi := v.axisLimits(true, z)
	ylo, yhi := v.axisLimits(false, z)
	return dx > 0 && at.X < xhi-0.5 || dx < 0 && at.X > xlo+0.5 ||
		dy > 0 && at.Y < yhi-0.5 || dy < 0 && at.Y > ylo+0.5
}

// zoomWheelBy is wheelBy's for a zooming view.
func (v *view) zoomWheelBy(dx, dy driver.Points, at time.Duration) {
	s := v.sc
	p := &s.phase
	to := v.zoomWheelTo(dx, dy)
	if p.gesture {
		// Trackpads stretch past the edges, as macOS's do.
		p.rawAt.X, p.rawAt.Y = p.rawAt.X+dx, p.rawAt.Y+dy
		p.speed.add(dx, dy, at)
		bounces := !s.config.Behavior.NoBounces
		xlo, xhi := v.axisLimits(true, s.zoom)
		ylo, yhi := v.axisLimits(false, s.zoom)
		to = driver.Point{X: stretched(p.rawAt.X, xlo, xhi, bounces), Y: stretched(p.rawAt.Y, ylo, yhi, bounces)}
	}
	p.last = mediaTime()
	v.moveZoom(to, s.zoom)
	v.tickOn()
}

// zoomStretch is how much of what the fingers move past an edge a zooming view goes, about NSScrollView's.
const zoomStretch = 0.08

// stretched is where a gesture that moved to raw shows an axis with limits lo and hi.
func stretched(raw, lo, hi driver.Points, bounces bool) driver.Points {
	in := min(max(raw, lo), hi)
	if !bounces {
		return in
	}
	return in + (raw-in)*zoomStretch
}

// zoomWheelTo is where wheel deltas (dx, dy) move a zooming view: past an
// edge, only back.
func (v *view) zoomWheelTo(dx, dy driver.Points) driver.Point {
	at, z := v.sc.at, v.sc.zoom
	xlo, xhi := v.axisLimits(true, z)
	ylo, yhi := v.axisLimits(false, z)
	return driver.Point{X: min(max(at.X+dx, min(xlo, at.X)), max(xhi, at.X)),
		Y: min(max(at.Y+dy, min(ylo, at.Y)), max(yhi, at.Y))}
}

// zoomWheelEnd is wheelEnd's for a zooming view: it waits for the system's
// momentum after a gesture, an axis past its edge springing back meanwhile,
// or springs back along both.
func (v *view) zoomWheelEnd(gesture bool, speed zoomSpeed) {
	s := v.sc
	in := v.clampAt(s.at, s.zoom)
	over := driver.Point{X: s.at.X - in.X, Y: s.at.Y - in.Y}
	if gesture && (over.X == 0 || over.Y == 0) {
		now := mediaTime()
		s.phase = scrollPhase{kind: awaitingMomentum, last: now}
		s.phase.glide.speed = [2]float64{speed.x, speed.y}
		if over.X != 0 {
			s.phase.springs[0] = zoomSpring{from: over.X, start: now}
		}
		if over.Y != 0 {
			s.phase.springs[1] = zoomSpring{from: over.Y, start: now}
		}
		v.tickOn()
		return
	}
	v.settleZoom(v.center())
}

// A glide that hits an edge goes past it as scrollbar.Bounce has it, from zoomBounce of its speed however fast that is, as measured on NSScrollView.
const (
	zoomBounce     = 0.306
	zoomBounceTime = 80 * time.Millisecond
)

// zoomSpring brings one axis back to its edge: from where a gesture let it go past it, or out and back where the momentum hit it at velocity, in points per millisecond.
type zoomSpring struct {
	from     driver.Points
	velocity float32
	start    time.Duration
}

// past is how far past the edge the axis is at t, and whether it is back.
func (z zoomSpring) past(t time.Duration) (driver.Points, bool) {
	if z.velocity != 0 {
		k := max(float64(t-z.start)/float64(zoomBounceTime), 0)
		past := zoomBounce * float64(z.velocity) * k * math.Exp(-k) * float64(zoomBounceTime/time.Millisecond)
		return driver.Points(past), k > 1 && math.Abs(past) < 0.5
	}
	k := min(max(float64(t-z.start)/float64(scrollbar.Animation), 0), 1)
	return z.from * driver.Points(1-scrollbar.EaseOut(k)), k >= 1
}

// springBack moves the axes with a spring to where it has them at t.
func (v *view) springBack(t time.Duration) {
	s := v.sc
	springs := &s.phase.springs
	if *springs == [2]zoomSpring{} {
		return
	}
	in, to := v.clampAt(s.at, s.zoom), s.at
	for i, axis := range []struct{ to, edge *driver.Points }{{&to.X, &in.X}, {&to.Y, &in.Y}} {
		if springs[i] == (zoomSpring{}) {
			continue
		}
		past, back := springs[i].past(t)
		*axis.to = *axis.edge + past
		if back {
			*axis.to, springs[i] = *axis.edge, zoomSpring{}
		}
	}
	v.moveZoom(to, s.zoom)
}

// zoomSpeed follows how fast a gesture moves, in points per millisecond.
type zoomSpeed struct {
	x, y float64
	at   time.Duration
}

// add takes an event at at that moved by dx and dy: the newest counts for most, as measured on NSScrollView.
func (z *zoomSpeed) add(dx, dy driver.Points, at time.Duration) {
	const newest = 0.8
	if z.at > 0 {
		ms := max(float64(at-z.at)/float64(time.Millisecond), 1)
		z.x += (float64(dx)/ms - z.x) * newest
		z.y += (float64(dy)/ms - z.y) * newest
	}
	z.at = at
}

// A zooming view glides as NSScrollView does, by a curve of its own, where the deltas of the system's momentum go on for longer: a speed v falls by glideDrag*v^glidePower each millisecond, in points per millisecond.
const (
	glideDrag  = 0.00485
	glidePower = 0.7
	// glideCurve is the power of the time left by which the way left shrinks.
	glideCurve = (2 - glidePower) / (1 - glidePower)
)

// glideFar is how far a glide at speed goes, in points.
func glideFar(speed float64) float64 {
	return math.Copysign(math.Pow(math.Abs(speed), 2-glidePower)/(glideDrag*(2-glidePower)), speed)
}

// glideTime is how long a glide that goes far takes, in milliseconds.
func glideTime(far float64) float64 {
	return math.Pow(far*glideDrag*(2-glidePower), 1/glideCurve) / (glideDrag * (1 - glidePower))
}

// zoomGlide is a glide from from since start, at speed: each axis goes as far as its own speed takes it, both in time milliseconds.
type zoomGlide struct {
	start time.Duration
	from  driver.Point
	speed [2]float64
	far   [2]float64
	time  float64
	// stopped are the axes that reached their edge.
	stopped [2]bool
	// steered says the system's momentum told which axes it goes along.
	steered bool
}

// at returns how far the glide is along axis i at t and its speed there.
func (g *zoomGlide) at(i int, t time.Duration) (far, speed float64) {
	left := min(max(1-float64(t-g.start)/float64(time.Millisecond)/g.time, 0), 1)
	return g.far[i] * (1 - math.Pow(left, glideCurve)), g.far[i] * glideCurve / g.time * math.Pow(left, glideCurve-1)
}

// over reports whether the glide is over at t.
func (g *zoomGlide) over(t time.Duration) bool {
	done := func(i int) bool { return g.stopped[i] || g.far[i] == 0 }
	return done(0) && done(1) || float64(t-g.start)/float64(time.Millisecond) >= g.time
}

// steer keeps the glide to the axes the system's momentum takes, as its first event moves by dx and dy: macOS drops a flick's drift.
func (g *zoomGlide) steer(dx, dy driver.Points) {
	if g.steered || dx == 0 && dy == 0 {
		return
	}
	g.steered = true
	if dx == 0 {
		g.far[0] = 0
	}
	if dy == 0 {
		g.far[1] = 0
	}
}

// glideZoom starts the glide of the gesture that ended. The axis it goes along most bounces at its edge; the other ends on its own, as NSScrollView does in a corner.
func (v *view) glideZoom() {
	s := v.sc
	g := &s.phase.glide
	g.start, g.from = mediaTime(), s.at
	most := v.glideAxis(g.speed[0], g.speed[1])
	for i, from := range []driver.Points{g.from.X, g.from.Y} {
		lo, hi := v.axisLimits(i == 0, s.zoom)
		if g.stopped[i] = s.phase.springs[i] != (zoomSpring{}) || hi <= lo; g.stopped[i] {
			continue
		}
		g.far[i] = glideFar(g.speed[i])
		if i != most {
			g.far[i] = float64(min(max(from+driver.Points(g.far[i]), lo), hi) - from)
		}
	}
	g.time = glideTime(math.Hypot(g.far[0], g.far[1]))
	v.tickOn()
}

// glideAxis is the axis that a glide at x and y goes along most, 0 for x, of those that scroll.
func (v *view) glideAxis(x, y float64) int {
	xlo, xhi := v.axisLimits(true, v.sc.zoom)
	ylo, yhi := v.axisLimits(false, v.sc.zoom)
	if xhi > xlo && (math.Abs(x) > math.Abs(y) || yhi <= ylo) {
		return 0
	}
	return 1
}

// glideBy moves the view to where its glide is at t.
func (v *view) glideBy(t time.Duration) {
	s := v.sc
	p := &s.phase
	if p.kind != inMomentum {
		return
	}
	g := &p.glide
	to := s.at
	for i, axis := range []struct {
		at   *driver.Points
		from driver.Points
	}{{&to.X, g.from.X}, {&to.Y, g.from.Y}} {
		if g.stopped[i] || g.far[i] == 0 {
			continue
		}
		lo, hi := v.axisLimits(i == 0, s.zoom)
		far, hit := g.at(i, t)
		next := axis.from + driver.Points(far)
		*axis.at = min(max(next, lo), hi)
		past := float64(next - *axis.at)
		if math.Abs(past) < 0.01 {
			continue
		}
		g.stopped[i] = true
		if !s.config.Behavior.NoBounces && math.Abs(hit) > 0.01 {
			// It reached the edge a little before this frame.
			ago := min(time.Duration(past/hit*float64(time.Millisecond)), t-g.start)
			p.springs[i] = zoomSpring{velocity: float32(hit), start: t - ago}
			back, _ := p.springs[i].past(t)
			*axis.at += back
		}
	}
	v.moveZoom(to, s.zoom)
	if g.over(t) {
		v.endZoomMomentum(p.springs, true)
	}
}

// endZoomMomentum rests a zooming view as its momentum ends, or as none came after a gesture, once its springs are back.
func (v *view) endZoomMomentum(springs [2]zoomSpring, momentum bool) {
	s := v.sc
	if springs != [2]zoomSpring{} {
		s.phase = scrollPhase{kind: bouncing, springs: springs}
		if !momentum {
			v.emit(driver.EventMomentumStart)
		}
		v.tickOn()
		return
	}
	s.phase = scrollPhase{}
	if momentum {
		v.emit(driver.EventMomentumEnd)
	}
	if v.clampAt(s.at, s.zoom) != s.at {
		v.settleZoom(v.center())
		return
	}
	v.scrollEnded()
}

// pinchZoomView returns the zooming scroll view a trackpad pinch over
// native zooms: the nearest around it, unless a view nearer follows
// pinches itself.
func pinchZoomView(native objc.ID) *view {
	for n := native; n != 0; n = n.Send(selSuperview) {
		v := views[n]
		if v == nil || v.native != n {
			continue
		}
		if v.events.Has(driver.EventPinch) {
			return nil
		}
		if v.sc != nil && v.zooms() && !v.sc.config.NoPinchZoom {
			return v
		}
	}
	return nil
}

// pinchBy follows a trackpad pinch's event, magnified by m since the
// last: the view zooms around the pointer.
func (v *view) pinchBy(sample trackpadSample, m float64) {
	s, phase := v.sc, sample.phase
	if s.phase.kind != pinching {
		if phase&(phaseBegan|phaseChanged) == 0 {
			return
		}
		v.interrupt()
		s.phase = scrollPhase{kind: pinching, rawZoom: s.zoom}
	}
	p := fromWindow(v.native, sample.at)
	f := driver.Point{X: driver.Points(p.X), Y: driver.Points(p.Y)}
	c := v.contentAt(f)
	s.phase.rawZoom *= max(1+m, 0.01)
	z := v.limitZoom(s.phase.rawZoom, true)
	v.moveZoom(v.clampAt(offsetFor(c, f, z), z), z)
	if phase&(phaseEnded|phaseCancelled) != 0 {
		s.phase = scrollPhase{}
		v.settleZoom(f)
	}
}
