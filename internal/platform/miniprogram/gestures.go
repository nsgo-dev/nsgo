package miniprogram

import (
	"math"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// A mini game reports raw touches on the whole screen, and nothing recognizes them as a mini program's render layer does. screenInput does it in Go: it hands every touch to the mounter's touch handling (pans, pinches, EventTouch), recognizes taps, long presses and presses going in and out on the views under the finger, and scrolls scroll views as the finger drags them, gliding on with inertia when it lets go and springing back from past an edge. It is plain Go over the mounter, so tests drive it with touches and times.

const (
	// pressSlop is how far a finger moves before it is a drag, no longer a press.
	pressSlop = 10
	// longPressDelay is how long a finger stays down for a long press, unless the view's DelayLongPress says otherwise.
	longPressDelay = 500 * time.Millisecond
	// scrollRest is the speed, in points per second, a fling stops below.
	scrollRest = 20
	// scrollReturn is how long a scroll view takes to come back from past its edge, or to scroll where the app asked with animation.
	scrollReturn = 300 * time.Millisecond
	// refreshPull is how far past its top a refreshable scroll view is pulled for a refresh, and refreshHold how far open it is held while the app refreshes.
	refreshPull = 64
	refreshHold = 48
)

type screenInput struct {
	m   *mounter
	seq int
	// press is the finger being recognized as a press, nil for none.
	press *pressing
	// drag is the finger scrolling a scroll view, nil for none.
	drag *scrollDrag
	// moving are the scroll views gliding, springing back or scrolling to where the app asked.
	moving map[*view]*scrollMotion
	// tapField, when set, is told of a tap on a text field: the keyboard's seam.
	tapField func(v *view)
	// dismissKeyboard, when set, closes the host software keyboard and blurs its
	// focused input (KeyboardDismissMode, KeyboardShouldPersistTaps).
	dismissKeyboard func()
	// changed are the scroll views whose content size, frame or refreshing changed, brought to rest at the next frame.
	changed map[*view]bool
}

type pressing struct {
	finger    int
	start, at driver.Point
	began     time.Duration
	// tap, inOut and long take the press, its going in and out and its long press: the nearest of the views under the finger that ask for each.
	tap, inOut, long *view
	// field is the text field under the finger; scroll is the innermost enclosing scroll view for KeyboardShouldPersistTaps.
	field, scroll                       *view
	onInput, handled, pressedIn, longed bool
}

type scrollDrag struct {
	finger int
	view   *view
	// candidates are the scroll views under the finger, innermost first, until a drag picks one.
	candidates []*view
	start      driver.Point
	from       driver.Point
	dragging   bool
}

type scrollMotion struct {
	// velocity is the glide's, in points per second; to and from, with start and dur, a timed move's.
	velocity driver.Point
	timed    bool
	from, to driver.Point
	start    time.Duration
	dur      time.Duration
	last     time.Duration
	// settle reports EventScrollEnd when the motion ends.
	settle bool
}

func newScreenInput(m *mounter) *screenInput {
	return &screenInput{m: m, moving: map[*view]*scrollMotion{}, changed: map[*view]bool{}}
}

// touch handles a raw touch event: phase, the fingers that changed and every finger still down, at now.
func (in *screenInput) touch(phase driver.GesturePhase, changed, all []finger, now time.Duration) {
	m := in.m
	if len(changed) == 0 {
		return
	}
	in.seq++
	target := m.root
	if phase == driver.GestureBegan {
		if h := m.hitAt(changed[0].page); h != nil {
			target = h.id
		}
	}
	switch phase {
	case driver.GestureBegan:
		m.touch(target, in.seq, phase, changed, all, now)
		in.began(changed, all, now)
	case driver.GestureChanged:
		m.touch(target, in.seq, phase, changed, all, now)
		in.moved(changed)
	default:
		// Before the mounter forgets the fingers, whose samples give a glide its speed.
		in.ended(phase, changed, now)
		m.touch(target, in.seq, phase, changed, all, now)
	}
	m.flush()
}

func (in *screenInput) began(changed, all []finger, now time.Duration) {
	m := in.m
	if len(all) > 1 || len(changed) > 1 {
		// A second finger is no press and no scroll.
		in.cancelPress()
		in.endDrag(now)
		return
	}
	f := changed[0]
	hit := m.hitAt(f.page)
	if hit == nil {
		return
	}
	p := &pressing{finger: f.id, start: f.page, at: f.page, began: now,
		tap: m.nearest(hit, driver.EventPress), inOut: m.nearest(hit, driver.EventPressDown, driver.EventPressUp),
		long: m.nearest(hit, driver.EventLongPress)}
	for v := hit; v != nil && v.kind != driver.KindModal; v = v.parent {
		if p.long == nil && isSelectionTrigger(v) {
			p.long = v
		}
		if p.field == nil && v.kind == driver.KindInput && !v.inputDisabled {
			p.field = v
		}
		if p.scroll == nil && v.kind == driver.KindScroll {
			p.scroll = v
		}
	}
	if p.scroll != nil {
		for v := hit; v != nil && v != p.scroll && v.kind != driver.KindModal; v = v.parent {
			if v.kind == driver.KindInput {
				p.onInput = true
			}
			if v.events.Has(driver.EventPress) || v.events.Has(driver.EventLongPress) ||
				v.events.Has(driver.EventPressDown) || v.events.Has(driver.EventPan) ||
				v.viewProps().TouchResponder {
				p.handled = true
			}
		}
	}
	in.press = p
	if p.inOut != nil {
		p.pressedIn = true
		m.press(p.inOut.id, driver.EventPressDown, f.page)
	}
	if p.long != nil {
		m.startTicking()
	}
	var scrolls []*view
	for v := hit; v != nil; v = v.parent {
		if v.kind == driver.KindScroll && !v.scrollConfig().Behavior.NoScroll && v.viewProps().PointerEvents != driver.PointerEventsNone {
			scrolls = append(scrolls, v)
		}
		if v.kind == driver.KindModal {
			break
		}
	}
	if len(scrolls) > 0 {
		in.drag = &scrollDrag{finger: f.id, candidates: scrolls, start: f.page}
		// A finger on a gliding view stops it.
		for _, v := range scrolls {
			if mv := in.moving[v]; mv != nil && !mv.timed {
				delete(in.moving, v)
			}
		}
	}
}

func (in *screenInput) moved(changed []finger) {
	for _, f := range changed {
		if p := in.press; p != nil && p.finger == f.id {
			p.at = f.page
			if math.Hypot(float64(f.page.X-p.start.X), float64(f.page.Y-p.start.Y)) > pressSlop || in.panning(f.id) {
				in.cancelPress()
			}
		}
		if d := in.drag; d != nil && d.finger == f.id {
			in.dragTo(d, f.page)
		}
	}
}

func (in *screenInput) ended(phase driver.GesturePhase, changed []finger, now time.Duration) {
	m := in.m
	for _, f := range changed {
		if p := in.press; p != nil && p.finger == f.id {
			in.press = nil
			if p.pressedIn {
				m.press(p.inOut.id, driver.EventPressUp, f.page)
			}
			if phase == driver.GestureEnded && !p.longed {
				if p.scroll != nil && !p.onInput && in.dismissKeyboard != nil && m.focused != nil && m.focused.kind == driver.KindInput {
					switch p.scroll.scrollConfig().Behavior.KeyboardShouldPersistTaps {
					case driver.KeyboardTapsAlways:
					case driver.KeyboardTapsHandled:
						if !p.handled {
							in.dismissKeyboard()
						}
					default:
						in.dismissKeyboard()
					}
				}
				if p.tap != nil {
					m.press(p.tap.id, driver.EventPress, f.page)
				}
				if p.field != nil && in.tapField != nil && m.view(p.field.id) == p.field {
					in.tapField(p.field)
				}
			}
		}
		if d := in.drag; d != nil && d.finger == f.id {
			in.endDrag(now)
		}
	}
}

// panning reports whether finger's pan has begun, which takes the drag from presses and scroll views.
func (in *screenInput) panning(finger int) bool {
	p := in.m.touches.pointer(finger)
	return p != nil && p.pan != nil && p.panState == 1
}

// capturing reports whether finger may still start a pan that keeps its drags, as a mini program's touchCapture does.
func (in *screenInput) capturing(finger int) bool {
	p := in.m.touches.pointer(finger)
	if p == nil || p.pan == nil || p.panState < 0 {
		return false
	}
	pa := p.pan.viewProps().PanActivation
	return p.panState == 1 || pa.FailOffsetY == 0 && pa.ActiveOffsetX == 0
}

// cancelPress gives up the press under way: it went out, and no tap or long press follows.
func (in *screenInput) cancelPress() {
	p := in.press
	if p == nil {
		return
	}
	in.press = nil
	if p.pressedIn {
		in.m.press(p.inOut.id, driver.EventPressUp, p.at)
	}
}

// dragTo scrolls the drag's scroll view for the finger at page, picking the innermost that scrolls along the drag once it passes pressSlop.
func (in *screenInput) dragTo(d *scrollDrag, page driver.Point) {
	m := in.m
	dx, dy := float64(page.X-d.start.X), float64(page.Y-d.start.Y)
	if !d.dragging {
		if math.Hypot(dx, dy) <= pressSlop || in.capturing(d.finger) {
			return
		}
		horizontal := math.Abs(dx) > math.Abs(dy)
		for _, v := range d.candidates {
			if m.view(v.id) != v || v.horizontal != horizontal {
				continue
			}
			if m.blocking.within(v) {
				// A responder inside keeps its touches from it.
				return
			}
			d.view = v
			break
		}
		if d.view == nil {
			in.drag = nil
			return
		}
		d.dragging = true
		d.from = d.view.offset
		delete(in.moving, d.view)
		in.cancelPress()
		m.cancelTouches(d.finger)
		if d.view.scrollConfig().Behavior.KeyboardDismissMode != 0 && in.dismissKeyboard != nil && m.focused != nil && m.focused.kind == driver.KindInput {
			in.dismissKeyboard()
		}
		m.scrollPhase(d.view.id, driver.EventScrollDragStart)
	}
	v := d.view
	if m.view(v.id) != v {
		in.drag = nil
		return
	}
	to := v.offset
	if v.horizontal {
		to.X = driver.Points(in.rubber(v, float64(d.from.X)-dx, true))
	} else {
		to.Y = driver.Points(in.rubber(v, float64(d.from.Y)-dy, false))
	}
	if to != v.offset {
		m.scrolled(v.id, to)
	}
}

// endDrag lets the drag's scroll view go at now: it glides on at the finger's speed, pages, snaps or springs back.
func (in *screenInput) endDrag(now time.Duration) {
	d := in.drag
	in.drag = nil
	if d == nil || !d.dragging || in.m.view(d.view.id) != d.view {
		return
	}
	m, v := in.m, d.view
	m.scrollPhase(v.id, driver.EventScrollDragEnd)
	var vel driver.Point
	if p := m.touches.pointer(d.finger); p != nil {
		vx, vy := velocity(p.samples)
		vel = driver.Point{X: driver.Points(-vx), Y: driver.Points(-vy)}
	}
	if v.horizontal {
		vel.Y = 0
	} else {
		vel.X = 0
	}
	lo := in.start(v)
	if v.refreshable && !v.horizontal && !v.refreshing && v.offset.Y <= lo.Y-refreshPull {
		// Pulled far enough to refresh: the app is told, and holds the view open by reporting it refreshing.
		m.send(v, driver.Event{Kind: driver.EventRefresh})
		vel = driver.Point{}
	}
	if to, ok := in.snap(v, vel); ok {
		in.moveTo(v, to, now)
		return
	}
	if math.Hypot(float64(vel.X), float64(vel.Y)) < scrollRest {
		if to := in.rest(v, v.offset); to != v.offset {
			in.moveTo(v, to, now)
			return
		}
		m.scrollPhase(v.id, driver.EventScrollEnd)
		return
	}
	in.moving[v] = &scrollMotion{velocity: vel, last: now, settle: true}
	m.startTicking()
}

// scrollChanged takes a scroll view whose content size, frame or refreshing changed, which the next frame brings to rest.
func (in *screenInput) scrollChanged(v *view) {
	in.changed[v] = true
	in.m.startTicking()
}

// settle brings the scroll views whose scrolling changed to rest at now, as a render layer clamps a scroll view's offset when its content shrinks: one the finger holds or that glides is left to come to rest by itself, a move the app asked for kept within the new scrolling, a view refreshing or done refreshing opened or closed over scrollReturn, and any other put back within its scrolling at once.
func (in *screenInput) settle(now time.Duration) {
	m := in.m
	for v := range in.changed {
		delete(in.changed, v)
		if m.view(v.id) != v || in.drag != nil && in.drag.view == v {
			continue
		}
		hold := v.refreshing && !v.horizontal
		lo := in.start(v)
		if mv := in.moving[v]; mv != nil {
			if !mv.timed {
				continue
			}
			to := in.rest(v, mv.to)
			if hold && v.offset.Y < lo.Y {
				to.Y = lo.Y - refreshHold
			}
			if to != mv.to {
				if mv.start >= 0 {
					mv.from, mv.start = v.offset, now
				}
				mv.to = to
			}
			continue
		}
		to := in.rest(v, v.offset)
		if hold && v.offset.Y <= lo.Y {
			to.Y = lo.Y - refreshHold
		}
		switch {
		case to == v.offset:
		case v.offset.Y < lo.Y || to.Y < lo.Y:
			in.moveTo(v, to, now)
		default:
			m.scrolled(v.id, to)
		}
	}
}

// scrollTo takes a scroll the app asked for, applied at the next frame.
func (in *screenInput) scrollTo(v *view, to driver.Point, animated bool) {
	to = in.clamp(v, to)
	if animated && !in.m.reduce {
		in.moving[v] = &scrollMotion{timed: true, to: to, start: -1, dur: scrollReturn}
	} else {
		in.moving[v] = &scrollMotion{timed: true, to: to, start: -1}
	}
	in.m.startTicking()
}

// scrollBy moves v by d at once, unclamped, carrying the finger's drag, a glide or a timed move along, so content the engine anchors stays under the finger; the view comes back within its scrolling as when its content changes.
func (in *screenInput) scrollBy(v *view, d driver.Point) {
	if dr := in.drag; dr != nil && dr.dragging && dr.view == v {
		dr.from.X += d.X
		dr.from.Y += d.Y
	}
	if mv := in.moving[v]; mv != nil && mv.timed {
		mv.to.X += d.X
		mv.to.Y += d.Y
		if mv.start >= 0 {
			mv.from.X += d.X
			mv.from.Y += d.Y
		}
	}
	in.m.scrolled(v.id, driver.Point{X: v.offset.X + d.X, Y: v.offset.Y + d.Y})
	in.scrollChanged(v)
}

// moveTo moves v to to over scrollReturn from now.
func (in *screenInput) moveTo(v *view, to driver.Point, now time.Duration) {
	in.moving[v] = &scrollMotion{timed: true, from: v.offset, to: to, start: now, dur: scrollReturn, settle: true}
	in.m.startTicking()
}

// step moves on what moves by itself at now: the long press under way and the scroll views in motion. It reports whether it needs another frame.
func (in *screenInput) step(now time.Duration) bool {
	m := in.m
	more := false
	in.settle(now)
	if p := in.press; p != nil && p.long != nil && !p.longed {
		delay := longPressDelay
		if d := p.long.viewProps().DelayLongPress; d > 0 {
			delay = d
		}
		if now-p.began >= delay {
			p.longed = true
			if p.pressedIn {
				p.pressedIn = false
				m.press(p.inOut.id, driver.EventPressUp, p.at)
			}
			if m.view(p.long.id) == p.long {
				m.press(p.long.id, driver.EventLongPress, p.at)
			}
		} else {
			more = true
		}
	}
	for v, mv := range in.moving {
		if m.view(v.id) != v {
			delete(in.moving, v)
			continue
		}
		if in.stepMotion(v, mv, now) {
			more = true
			continue
		}
		delete(in.moving, v)
		if mv.settle {
			m.scrollPhase(v.id, driver.EventScrollEnd)
		}
	}
	m.flush()
	return more
}

// stepMotion moves v at now, reporting whether it moves on.
func (in *screenInput) stepMotion(v *view, mv *scrollMotion, now time.Duration) bool {
	m := in.m
	if mv.timed {
		if mv.start < 0 {
			mv.start, mv.from = now, v.offset
		}
		t := 1.0
		if mv.dur > 0 {
			t = math.Min(float64(now-mv.start)/float64(mv.dur), 1)
		}
		e := driver.EaseInOut.At(t)
		if mv.dur > 0 && mv.settle {
			e = driver.EaseOut.At(t)
		}
		to := driver.Point{X: mv.from.X + driver.Points(e)*(mv.to.X-mv.from.X), Y: mv.from.Y + driver.Points(e)*(mv.to.Y-mv.from.Y)}
		if to != v.offset {
			m.scrolled(v.id, to)
		}
		return t < 1
	}
	dt := now - mv.last
	mv.last = now
	if dt <= 0 {
		return true
	}
	ms := float64(dt) / float64(time.Millisecond)
	keep := math.Pow(float64(v.scrollConfig().Behavior.Deceleration()), ms)
	to := v.offset
	to.X += driver.Points(float64(mv.velocity.X) * dt.Seconds())
	to.Y += driver.Points(float64(mv.velocity.Y) * dt.Seconds())
	mv.velocity.X = driver.Points(float64(mv.velocity.X) * keep)
	mv.velocity.Y = driver.Points(float64(mv.velocity.Y) * keep)
	inside := in.rest(v, to)
	if inside != to {
		if v.scrollConfig().Behavior.NoBounces {
			to = inside
			mv.velocity = driver.Point{}
		} else {
			// Past the edge the glide is held back hard, then springs back.
			past := math.Hypot(float64(to.X-inside.X), float64(to.Y-inside.Y))
			hold := math.Pow(0.9, ms) / (1 + past/50)
			mv.velocity.X = driver.Points(float64(mv.velocity.X) * hold)
			mv.velocity.Y = driver.Points(float64(mv.velocity.Y) * hold)
		}
	}
	if to != v.offset {
		m.scrolled(v.id, to)
	}
	if math.Hypot(float64(mv.velocity.X), float64(mv.velocity.Y)) >= scrollRest {
		return true
	}
	if back := in.rest(v, v.offset); back != v.offset {
		*mv = scrollMotion{timed: true, from: v.offset, to: back, start: now, dur: scrollReturn, settle: mv.settle}
		return true
	}
	return false
}

// start is v's resting offset at its start, negative when ContentInset leads it.
func (in *screenInput) start(v *view) driver.Point {
	ci := v.scrollConfig().Behavior.ContentInset
	return driver.Point{X: -ci.Left, Y: -ci.Top}
}

// limit is how far v scrolls along each axis. The content's size counts v's border, as its frame does.
func (in *screenInput) limit(v *view) driver.Point {
	ci := v.scrollConfig().Behavior.ContentInset
	return driver.Point{
		X: max(v.contentSize.Width+ci.Right-v.frame.Size.Width, -ci.Left),
		Y: max(v.contentSize.Height+ci.Bottom-v.frame.Size.Height, -ci.Top),
	}
}

// clamp returns to within v's scrolling.
func (in *screenInput) clamp(v *view, to driver.Point) driver.Point {
	lo, hi := in.start(v), in.limit(v)
	return driver.Point{X: min(max(to.X, lo.X), hi.X), Y: min(max(to.Y, lo.Y), hi.Y)}
}

// rest returns where v comes to rest from to: within its scrolling, or held open above its top while it refreshes.
func (in *screenInput) rest(v *view, to driver.Point) driver.Point {
	lo := in.start(v)
	r := in.clamp(v, to)
	if v.refreshing && !v.horizontal && to.Y < lo.Y {
		r.Y = lo.Y - refreshHold
	}
	return r
}

// rubber returns where a drag to offset puts v along one axis: as far within its scrolling, and less and less past an edge, as iOS's rubber band; not past it for a view that does not bounce.
func (in *screenInput) rubber(v *view, offset float64, horizontal bool) float64 {
	lo, hi := in.start(v), in.limit(v)
	start, end, size := float64(lo.Y), float64(hi.Y), float64(v.frame.Size.Height)
	if horizontal {
		start, end, size = float64(lo.X), float64(hi.X), float64(v.frame.Size.Width)
	}
	if v.scrollConfig().Behavior.NoBounces || size <= 0 {
		return math.Min(math.Max(offset, start), end)
	}
	band := func(past float64) float64 { return (1 - 1/(past*0.55/size+1)) * size }
	switch {
	case offset < start:
		return start - band(start-offset)
	case offset > end:
		return end + band(offset-end)
	}
	return offset
}

// snap is where a scroll view that pages or snaps settles, let go at its offset with vel, in points per second, and false for one that does neither.
func (in *screenInput) snap(v *view, vel driver.Point) (driver.Point, bool) {
	behavior := &v.scrollConfig().Behavior
	if !behavior.Snaps() {
		return driver.Point{}, false
	}
	ci := behavior.ContentInset
	along := func(offset, speed, viewport, content driver.Points) driver.Points {
		perMS := float32(speed) / 1000
		to, ok := behavior.SnapTarget(offset, driver.Projected(offset, perMS, behavior.Deceleration()), perMS, viewport, content)
		if !ok {
			return offset
		}
		return to
	}
	to := v.offset
	if v.horizontal {
		to.X = along(v.offset.X, vel.X, v.frame.Size.Width, v.contentSize.Width+ci.Right)
	} else {
		to.Y = along(v.offset.Y, vel.Y, v.frame.Size.Height, v.contentSize.Height+ci.Bottom)
	}
	return in.clamp(v, to), true
}
