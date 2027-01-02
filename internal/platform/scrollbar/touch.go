package scrollbar

import (
	"math"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// Touch scrolling on the desktops that keep offsets of their own, as
// NSH's nsh_core::scroll drags them: a finger that moves past TouchSlop
// along a scroll view's axis drags its content, rubber-banding past the
// edges where the view bounces; let go, the view glides by its
// deceleration, bouncing at the edge it reaches, snaps, or springs back
// to its edge. Pulled far enough past its top, a refreshable view
// refreshes and keeps room above its content while it does. Mouse drags
// never scroll.

// TouchSlop is how far a finger moves before it drags a scroll view.
const TouchSlop driver.Points = 10

// glideStop is the speed, in points per millisecond, a glide stops at.
const glideStop = 0.01

// Along returns p's coordinate along the view's axis.
func Along(c *driver.ScrollConfig, p driver.Point) driver.Points {
	if c.Horizontal {
		return p.X
	}
	return p.Y
}

// SetAlong sets p's coordinate along the view's axis to v.
func SetAlong(c *driver.ScrollConfig, p *driver.Point, v driver.Points) {
	if c.Horizontal {
		p.X = v
	} else {
		p.Y = v
	}
}

// across returns p's coordinate across the view's axis.
func across(c *driver.ScrollConfig, p driver.Point) driver.Points {
	if c.Horizontal {
		return p.Y
	}
	return p.X
}

func setAcross(c *driver.ScrollConfig, p *driver.Point, v driver.Points) {
	if c.Horizontal {
		p.Y = v
	} else {
		p.X = v
	}
}

// Limits returns the offsets along its axis a view of size frame showing
// content rests within: from its leading content inset to the end of the
// content and its trailing inset, with the refresh room above the content
// while it refreshes.
func Limits(c *driver.ScrollConfig, frame, content driver.Size, refreshing bool) (lo, hi driver.Points) {
	in := c.Behavior.ContentInset
	lo, hi = -in.Top, content.Height+in.Bottom-frame.Height
	if c.Horizontal {
		lo, hi = -in.Left, content.Width+in.Right-frame.Width
	}
	hi = max(hi, lo)
	if refreshing && !c.Horizontal {
		lo -= c.Behavior.RefreshInset()
	}
	return lo, hi
}

// Pulled returns how far offset is pulled past the top of a vertical
// view: what values bound to its pull follow.
func Pulled(c *driver.ScrollConfig, offset driver.Point) driver.Points {
	if c.Horizontal {
		return 0
	}
	return max(-c.Behavior.ContentInset.Top-offset.Y, 0)
}

// Refreshes reports whether a view let go at offset refreshes: it is
// refreshable, not refreshing yet, and pulled past its threshold.
func Refreshes(c *driver.ScrollConfig, offset driver.Point, refreshing bool) bool {
	return c.Refreshable && !c.Horizontal && !refreshing && Pulled(c, offset) >= c.Behavior.RefreshThreshold()
}

// TouchDrag follows a finger on a scroll view from where it went down.
type TouchDrag struct {
	down    driver.Point // where the finger went down, then where it took the view
	at      driver.Point // the finger's latest position
	from    driver.Point // the offset the finger took the view at, before rubber banding
	raw     driver.Point // the latest offset before rubber banding
	start   time.Time
	claimed bool
	speed   Velocity
}

// NewTouchDrag starts following a finger down at at.
func NewTouchDrag(at driver.Point, now time.Time) *TouchDrag {
	d := &TouchDrag{down: at, at: at, start: now}
	d.speed.Add(0, at)
	return d
}

// Claimed reports whether the drag took the finger.
func (d *TouchDrag) Claimed() bool { return d.claimed }

// Claims reports whether a finger now at at drags view v: moved past
// TouchSlop along its axis, and more along it than across. A zooming view
// goes either way it has room. Once it does, the drag starts from where the
// finger is and what the view shows, so the content does not jump.
func (d *TouchDrag) Claims(v *TouchView, at driver.Point) bool {
	if d.claimed {
		return true
	}
	c := v.Config
	dx, dy := abs(at.X-d.down.X), abs(at.Y-d.down.Y)
	if horizontal := dx > dy; max(dx, dy) < TouchSlop || horizontal != c.Horizontal && dx != dy && !v.crosses(horizontal) {
		return false
	}
	d.claimed, d.down, d.at = true, at, at
	d.from.X, d.from.Y = v.undrag(v.Offset.X, true), v.undrag(v.Offset.Y, false)
	d.raw = d.from
	d.speed.Reset()
	return true
}

// Move records the finger at at and returns the offset it puts v at, rubber-banding past the edges where v bounces.
func (d *TouchDrag) Move(v *TouchView, at driver.Point, now time.Time) driver.Point {
	d.speed.Add(now.Sub(d.start), at)
	d.at = at
	d.raw = driver.Point{X: d.from.X - (at.X - d.down.X), Y: d.from.Y - (at.Y - d.down.Y)}
	return driver.Point{X: v.drag(d.raw.X, true), Y: v.drag(d.raw.Y, false)}
}

// Shift carries the drag by, as an ItemScrollBy moves the content under the
// finger, so the next move goes on from there.
func (d *TouchDrag) Shift(by driver.Point) {
	d.from = shiftOffset(d.from, by)
	d.raw = shiftOffset(d.raw, by)
}

// Refreshes reports whether releasing the finger refreshes, using the pull before rubber banding so the threshold does not depend on the viewport's size or whether the content bounces.
func (d *TouchDrag) Refreshes(c *driver.ScrollConfig, refreshing bool) bool {
	return Refreshes(c, d.raw, refreshing)
}

// Velocity returns the offset's speed as the finger lifts at now, in points
// per millisecond: the finger's, reversed. A finger that rested before it
// lifted has none.
func (d *TouchDrag) Velocity(now time.Time) driver.Point {
	speed := d.speed
	speed.Add(now.Sub(d.start), d.at)
	x, y := speed.Speed()
	return driver.Point{X: -driver.Points(x), Y: -driver.Points(y)}
}

// Motion is where a released view goes along its axis: an eased move to
// a point, or a glide that slows by the view's deceleration.
type Motion struct {
	// cross is a zooming view's motion along its other axis, nil without one.
	cross    *Motion
	from, to driver.Points
	start    time.Time
	duration time.Duration
	// A glide's speed at the start and what it keeps per millisecond,
	// within lo and hi. One that bounces hits edge after hits at hitSpeed;
	// bouncy is whether it may, which Limit needs to bound it anew.
	glide       bool
	bouncy      bool
	speed, rate float32
	lo, hi      driver.Points
	stopsAfter  time.Duration
	bounces     bool
	edge        driver.Points
	hits        time.Duration
	hitSpeed    float32
}

// Release returns how a view of size frame showing content, let go at
// offset with velocity, comes to rest: back to its edge when past one,
// to its snap point, or gliding. lo and hi are Limits'.
func Release(c *driver.ScrollConfig, frame, content driver.Size, offset driver.Point, velocity float32, lo, hi driver.Points, now time.Time) Motion {
	at := Along(c, offset)
	m := Motion{from: at, start: now}
	b := &c.Behavior
	viewport, length := frame.Height, content.Height+b.ContentInset.Bottom
	if c.Horizontal {
		viewport, length = frame.Width, content.Width+b.ContentInset.Right
	}
	switch {
	case at < lo || at > hi:
		m.to = min(max(at, lo), hi)
		m.duration = Animation
	case b.Snaps():
		rate := float64(b.Deceleration())
		projected := at + driver.Points(float64(velocity)*rate/(1-rate))
		to, ok := b.SnapTarget(at, projected, velocity, viewport, length)
		if !ok {
			to = at
		}
		m.to = min(max(to, lo), hi)
		m.duration = SnapDuration(m.to-at, velocity)
	case abs(driver.Points(velocity)) > glideStop:
		m.glide, m.bouncy, m.speed, m.rate, m.lo, m.hi = true, !b.NoBounces, velocity, b.Deceleration(), lo, hi
		// The speed falls as rate^t: it is glideStop after that long.
		m.stopsAfter = time.Duration(math.Log(glideStop/math.Abs(float64(velocity)))/math.Log(float64(m.rate))) * time.Millisecond
		m.bound()
	default:
		m.to = at
	}
	return m
}

// glideAt is where a glide is t after it started, unclamped.
func (m *Motion) glideAt(t time.Duration) driver.Points {
	ms := float64(t) / float64(time.Millisecond)
	ln := math.Log(float64(m.rate))
	return m.from + driver.Points(float64(m.speed)*(math.Pow(float64(m.rate), ms)-1)/ln)
}

// bounceAt makes the glide bounce at edge, which it reaches: where it
// gets there, rate^ms is 1 + (edge-from)·ln(rate)/speed, and so is the
// share of its speed left.
func (m *Motion) bounceAt(edge driver.Points) {
	ln := math.Log(float64(m.rate))
	left := 1 + float64(edge-m.from)*ln/float64(m.speed)
	m.bounces, m.edge = true, edge
	m.hits = time.Duration(math.Log(max(left, 1e-9)) / ln * float64(time.Millisecond))
	m.hitSpeed = m.speed * float32(left)
	m.duration = m.hits + 20*bounceTime
}

// bound makes a glide stop where it would, bouncing at the edge it
// passes when it may.
func (m *Motion) bound() {
	m.to, m.duration, m.bounces = m.glideAt(m.stopsAfter), m.stopsAfter, false
	if m.bouncy && (m.to < m.lo || m.to > m.hi) {
		m.bounceAt(min(max(m.to, m.lo), m.hi))
	}
}

// Shift carries the motion of a view of config c by, as an ItemScrollBy
// moves the content under it, so the view goes on from where it was moved
// to. The content's edges stay where Fit puts them.
func (m *Motion) Shift(c *driver.ScrollConfig, by driver.Point) {
	m.shift(Along(c, by))
	if m.cross != nil {
		m.cross.shift(across(c, by))
	}
}

func (m *Motion) shift(by driver.Points) {
	m.from += by
	m.to += by
	m.edge += by
}

// Fit bounds the motion by v's limits as they are now, such as after a
// Shift for rows inserted above: a glide stops or bounces at them instead of
// the edges it was let go within, and a move ends within them. A bounce
// under way keeps its edge while that is still within them. A hidden view (Unlaid)
// has no limits to fit: the motion goes on within those it had.
func (m *Motion) Fit(v TouchView, now time.Time) {
	if Unlaid(v.Frame) {
		return
	}
	lo, hi := v.limits(v.Config.Horizontal)
	m.fit(lo, hi, now)
	if m.cross != nil {
		lo, hi = v.limits(!v.Config.Horizontal)
		m.cross.fit(lo, hi, now)
	}
}

func (m *Motion) fit(lo, hi driver.Points, now time.Time) {
	if !m.glide {
		m.to = min(max(m.to, lo), hi)
		return
	}
	if m.lo == lo && m.hi == hi {
		return
	}
	m.lo, m.hi = lo, hi
	if m.bounces && now.Sub(m.start) >= m.hits {
		m.edge = min(max(m.edge, lo), hi)
		return
	}
	m.bound()
}

// Moves reports whether the motion goes anywhere.
func (m *Motion) Moves() bool {
	return m.duration > 0 && (m.to != m.from || m.glide) || m.cross != nil && m.cross.Moves()
}

// Cross returns the cross-axis motion of a zooming scroll view, or nil.
func (m *Motion) Cross() *Motion {
	if m == nil {
		return nil
	}
	return m.cross
}

// EdgeHit reports whether a non-bouncing glide reaches its lo or hi boundary
// with remaining speed above glideStop, returning the time it hits and its
// velocity there in points per millisecond.
func (m *Motion) EdgeHit() (at time.Time, velocity float32, ok bool) {
	if m == nil || !m.glide || m.bounces || m.speed == 0 || m.hi <= m.lo {
		return time.Time{}, 0, false
	}
	var edge driver.Points
	switch {
	case m.to < m.lo && m.speed < 0:
		edge = m.lo
	case m.to > m.hi && m.speed > 0:
		edge = m.hi
	default:
		return time.Time{}, 0, false
	}
	ln := math.Log(float64(m.rate))
	left := 1 + float64(edge-m.from)*ln/float64(m.speed)
	if left <= 0 {
		return time.Time{}, 0, false
	}
	hitSpeed := m.speed * float32(left)
	if abs(driver.Points(hitSpeed)) <= glideStop {
		return time.Time{}, 0, false
	}
	hits := time.Duration(math.Log(min(left, 1)) / ln * float64(time.Millisecond))
	return m.start.Add(max(hits, 0)), hitSpeed, true
}

// Offset returns where the motion has a view of config c at now, one at
// offset, and whether it came to rest.
func (m *Motion) Offset(c *driver.ScrollConfig, offset driver.Point, now time.Time) (driver.Point, bool) {
	at, done := m.At(now)
	SetAlong(c, &offset, at)
	if m.cross != nil {
		at, crossed := m.cross.At(now)
		setAcross(c, &offset, at)
		done = done && crossed
	}
	return offset, done
}

// At returns where the view is along its axis at now, and whether it came to rest. A
// glide bounces at the edge it reaches, or stops there when the view does
// not bounce.
func (m *Motion) At(now time.Time) (driver.Points, bool) {
	t := now.Sub(m.start)
	if m.bounces && t >= m.hits {
		over, back := Bounce(m.hitSpeed, t-m.hits)
		if back || t >= m.duration {
			return m.edge, true
		}
		return m.edge + over, false
	}
	if t >= m.duration {
		if m.glide {
			return min(max(m.to, m.lo), m.hi), true
		}
		return m.to, true
	}
	if m.glide {
		p := m.glideAt(t)
		if p <= m.lo || p >= m.hi {
			return min(max(p, m.lo), m.hi), !m.bounces
		}
		return p, false
	}
	return m.from + (m.to-m.from)*driver.Points(EaseOut(float64(t)/float64(m.duration))), false
}

func abs(p driver.Points) driver.Points {
	if p < 0 {
		return -p
	}
	return p
}
