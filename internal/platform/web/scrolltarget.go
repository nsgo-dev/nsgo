//go:build js && wasm

package web

import (
	"math"
	"slices"
	"syscall/js"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/scrollbar"
)

// Scroll targets (View.ScrollTarget): a view laid over a sibling scroll view
// hands both wheel events (wheel.go) and touch-pan drags here to that scroll
// view and its scroll ancestors without setting PointerEventsNone, so presses
// on the overlay keep working. Touch drags claim after scrollbar.TouchSlop
// along an axis the target chain can scroll, yield to inner scroll views and
// active pans or blocking touch responders, drive pull-to-refresh when
// applicable, and glide with scrollbar.Motion on release.

type handDrag struct {
	pointerID    int
	startX       float64
	startY       float64
	startTime    float64
	dragX        float64
	dragY        float64
	lastX        float64
	lastY        float64
	overlay      *view
	inner        []*view // scroll views strictly inside overlay under the touch
	candidates   []*view // redirected target scroll views, innermost first
	target       *view
	stoppedGlide *view
	from         [2]float64
	speed        scrollbar.Velocity
	active       bool
	failed       bool
	pulling      bool
}

type handGlide struct {
	target   *view
	cfg      driver.ScrollConfig
	motion   scrollbar.Motion
	cross    scrollbar.Motion
	hasCross bool
	startMs  float64
	frame    js.Value
	step     js.Func
}

func msTime(ms float64) time.Time {
	return time.Time{}.Add(time.Duration(ms * float64(time.Millisecond)))
}

func msDuration(ms float64) time.Duration {
	if ms < 0 {
		return 0
	}
	return time.Duration(ms * float64(time.Millisecond))
}

// liveScrollTarget returns the live, connected, visible KindScroll view named
// by v's ViewProps.ScrollTarget, or nil.
func (s *surface) liveScrollTarget(v *view) *view {
	if v == nil {
		return nil
	}
	tid := v.viewProps().ScrollTarget
	if tid == 0 {
		return nil
	}
	t := s.view(tid)
	if t == nil || t == v || t.kind != driver.KindScroll || t.sc == nil || t.viewStyle().Hidden || !t.el.Get("isConnected").Bool() {
		return nil
	}
	if s.root != nil && !s.inPage(t) {
		return nil
	}
	return t
}

// parentViewOf returns the nearest DOM ancestor of v that is a mounted view
// within s.host, or nil.
func (s *surface) parentViewOf(v *view) *view {
	if v == nil || !v.el.Truthy() {
		return nil
	}
	for el := v.el.Get("parentElement"); el.Truthy() && !el.Equal(s.host); el = el.Get("parentElement") {
		if p := s.viewOf(el); p != nil {
			return p
		}
	}
	return nil
}

// scrollTargetScrolls returns the live scrollable views reachable from v's
// ScrollTarget and its DOM ancestors, innermost first.
func (s *surface) scrollTargetScrolls(v *view) []*view {
	target := s.liveScrollTarget(v)
	if target == nil {
		return nil
	}
	var out []*view
	seen := map[*view]bool{v: true}
	for cur := target; cur != nil; {
		if seen[cur] {
			break
		}
		seen[cur] = true
		if cur.kind == driver.KindScroll && cur.sc != nil {
			if !cur.sc.config.Behavior.NoScroll && (s.root == nil || s.inPage(cur)) {
				out = append(out, cur)
			}
		} else if next := s.liveScrollTarget(cur); next != nil && !seen[next] {
			cur = next
			continue
		}
		cur = s.parentViewOf(cur)
	}
	return out
}

// scrollTargetAxes reports which axes v's ScrollTarget chain can scroll along.
func (s *surface) scrollTargetAxes(v *view) (horiz, vert bool) {
	for _, sc := range s.scrollTargetScrolls(v) {
		if sc.sc.config.Zooms() {
			return true, true
		}
		if sc.sc.config.Horizontal {
			horiz = true
		} else {
			vert = true
		}
		if horiz && vert {
			return true, true
		}
	}
	return horiz, vert
}

// touchActionWith combines v's own touch-action with any axes reserved for its
// ScrollTarget touch handoff.
func (v *view) touchActionWith(s *surface) string {
	base := v.touchAction()
	if s == nil || v.kind == driver.KindScroll || v.viewProps().ScrollTarget == 0 {
		return base
	}
	h, vt := s.scrollTargetAxes(v)
	return combineTouchAction(base, h, vt)
}

func (s *surface) trackScrollTarget(v *view) {
	if !slices.Contains(s.scrollTargets, v) {
		s.scrollTargets = append(s.scrollTargets, v)
	}
}

func (s *surface) untrackScrollTarget(v *view) {
	if i := slices.Index(s.scrollTargets, v); i >= 0 {
		s.scrollTargets = slices.Delete(s.scrollTargets, i, i+1)
	}
}

func (s *surface) syncScrollTargetFeel() {
	s.scrollTargetsDirty = false
	for _, v := range s.scrollTargets {
		if s.view(v.id) == v {
			s.setFeel(v)
		}
	}
}

// handScrolling reports whether a ScrollTarget touch drag is actively driving
// a target scroll view.
func (s *surface) handScrolling() bool {
	return s.gestures.handDrag != nil && s.gestures.handDrag.active
}

// handDown begins tracking a touch pointer on a view with a ScrollTarget
// ancestor so a drag past TouchSlop can scroll its sibling target.
func (s *surface) handDown(e js.Value, p *pointer) {
	g := &s.gestures
	if p.kind != driver.PointerTouch || s.touch.blocked != 0 {
		return
	}
	if len(g.pointers) > 1 {
		// A second finger starts two-finger gestures; cancel any pending handoff.
		if g.handDrag != nil && !g.handDrag.active {
			g.handDrag = nil
		}
		return
	}
	target := e.Get("target")
	if editing(target) || onThumb(target) {
		return
	}
	var inner []*view
	var overlay *view
	for el := target; el.Truthy() && !el.Equal(s.host); el = el.Get("parentElement") {
		if editing(el) {
			return
		}
		v := s.viewOf(el)
		if v == nil {
			continue
		}
		if v.kind == driver.KindInput {
			return
		}
		if v.kind == driver.KindScroll {
			inner = append(inner, v)
			continue
		}
		if v.takesTouches() {
			return
		}
		if s.liveScrollTarget(v) != nil {
			overlay = v
			break
		}
	}
	if overlay == nil {
		return
	}
	cands := s.scrollTargetScrolls(overlay)
	if len(cands) == 0 {
		return
	}
	var stoppedGlide *view
	if hg := g.handGlide; hg != nil && slices.Contains(cands, hg.target) {
		stoppedGlide = hg.target
		s.stopHandGlide(hg.target, true)
		s.takePress(p.id)
	}
	g.handDrag = &handDrag{
		pointerID:    p.id,
		startX:       p.x,
		startY:       p.y,
		startTime:    p.started,
		lastX:        p.x,
		lastY:        p.y,
		overlay:      overlay,
		inner:        inner,
		candidates:   cands,
		stoppedGlide: stoppedGlide,
	}
}

func (s *surface) canHandScroll(v *view, dx, dy float64) (canH, canV bool) {
	if v == nil || s.view(v.id) != v || v.sc == nil || v.sc.config.Behavior.NoScroll || !v.el.Get("isConnected").Bool() {
		return false, false
	}
	if s.root != nil && !s.inPage(v) {
		return false, false
	}
	const eps = 0.5
	el := v.el
	maxX := max(el.Get("scrollWidth").Float()-el.Get("clientWidth").Float(), 0)
	maxY := max(el.Get("scrollHeight").Float()-el.Get("clientHeight").Float(), 0)
	left, top := el.Get("scrollLeft").Float(), el.Get("scrollTop").Float()
	moveX := (dx < 0 && left < maxX-eps) || (dx > 0 && left > eps)
	moveY := (dy < 0 && top < maxY-eps) || (dy > 0 && top > eps)
	pullY := dy > 0 && !v.sc.config.Horizontal && v.sc.config.Refreshable && !v.sc.refreshing && top <= eps
	if v.sc.config.Zooms() {
		return moveX, moveY || pullY
	}
	if v.sc.config.Horizontal {
		return moveX, false
	}
	return false, moveY || pullY
}

func (s *surface) pickHandTarget(cands []*view, dx, dy float64) *view {
	slop := float64(scrollbar.TouchSlop)
	for _, c := range cands {
		canH, canV := s.canHandScroll(c, dx, dy)
		if _, _, ok := scrollTargetClaimAxis(dx, dy, slop, canH, canV); ok {
			return c
		}
	}
	return nil
}

func (s *surface) handMove(e js.Value, p *pointer) {
	g := &s.gestures
	d := g.handDrag
	if d == nil || d.pointerID != p.id || d.failed {
		return
	}
	if s.touch.blocked != 0 || g.two != nil {
		s.cancelHandDrag()
		return
	}
	if !d.active {
		if p.pan != nil && p.panState == 1 {
			d.failed = true
			return
		}
		dx, dy := p.x-d.startX, p.y-d.startY
		slop := float64(scrollbar.TouchSlop)
		if max(math.Abs(dx), math.Abs(dy)) < slop {
			return
		}
		if s.scrollTakes(d.inner, dx, dy) {
			d.failed = true
			return
		}
		if s.view(d.overlay.id) != d.overlay {
			d.failed = true
			return
		}
		// Re-resolve candidates in case ScrollTarget changed after pointerdown.
		cands := s.scrollTargetScrolls(d.overlay)
		target := s.pickHandTarget(cands, dx, dy)
		if target == nil {
			d.failed = true
			return
		}
		if d.stoppedGlide != nil && d.stoppedGlide != target && s.view(d.stoppedGlide.id) == d.stoppedGlide && d.stoppedGlide.sc != nil {
			s.ownEnd(d.stoppedGlide)
		}
		d.stoppedGlide = nil
		// Stop any in-flight animations or glides on target before taking over.
		s.stopHandGlide(target, true)
		target.sc.smooth = nil
		s.dropEase(target)
		s.dropGlide(target)
		s.interruptMomentum(target)
		// Claim the gesture: cancel pending press and any pending pan.
		s.takePress(p.id)
		if p.pan != nil && p.panState == 0 {
			p.pan = nil
			p.panState = -1
		}
		d.active = true
		d.target = target
		// Subtract only the slop distance along the dominant axis so incremental
		// drags have no jump while single-step drags still travel cleanly.
		d.dragX, d.dragY = d.startX, d.startY
		if math.Abs(dx) > math.Abs(dy) {
			d.dragX += math.Copysign(slop, dx)
		} else {
			d.dragY += math.Copysign(slop, dy)
		}
		d.from = target.scrolledTo()
		d.speed.Reset()
		d.speed.Add(0, driver.Point{X: driver.Points(d.startX), Y: driver.Points(d.startY)})
		target.sc.driven++
		target.setSnapSuspended(true)
		s.scrollEvent(target, driver.EventScrollDragStart)
	}
	target := d.target
	if target == nil || s.view(target.id) != target || target.sc == nil || !target.el.Get("isConnected").Bool() {
		s.dropHandScroll(target)
		return
	}
	e.Call("preventDefault")
	d.lastX, d.lastY = p.x, p.y
	d.speed.Add(msDuration(p.now-d.startTime), driver.Point{X: driver.Points(p.x), Y: driver.Points(p.y)})
	s.applyHandDragOffset(d, p.x, p.y)
}

func (s *surface) applyHandDragOffset(d *handDrag, x, y float64) {
	target := d.target
	el := target.el
	sc := target.sc
	wantX := d.from[0] - (x - d.dragX)
	wantY := d.from[1] - (y - d.dragY)
	maxX := max(el.Get("scrollWidth").Float()-el.Get("clientWidth").Float(), 0)
	maxY := max(el.Get("scrollHeight").Float()-el.Get("clientHeight").Float(), 0)

	if sc.config.Zooms() {
		el.Set("scrollLeft", min(max(wantX, 0), maxX))
		el.Set("scrollTop", min(max(wantY, 0), maxY))
		return
	}
	if sc.config.Horizontal {
		el.Set("scrollLeft", min(max(wantX, 0), maxX))
		return
	}
	// Vertical scroll view (with pull-to-refresh support matching scrollTouchMove).
	if sc.config.Refreshable && !sc.refreshing && wantY < 0 {
		el.Set("scrollTop", 0)
		d.pulling = true
		dim := max(float64(target.size.Height), 1)
		sc.pull = max((1-1/((-wantY)*0.55/dim+1))*dim, 0)
		target.placeContent()
		if s.pulled(target) {
			s.applyAnimated()
		}
		s.scrollEvent(target, driver.EventScroll)
		return
	}
	if d.pulling {
		d.pulling = false
		sc.pull = 0
		target.placeContent()
		if s.pulled(target) {
			s.applyAnimated()
		}
	}
	el.Set("scrollTop", min(max(wantY, 0), maxY))
}

func (s *surface) handUp(e js.Value, p *pointer, cancelled bool) {
	g := &s.gestures
	d := g.handDrag
	if d == nil || d.pointerID != p.id {
		return
	}
	g.handDrag = nil
	if !d.active {
		if d.stoppedGlide != nil && s.view(d.stoppedGlide.id) == d.stoppedGlide && d.stoppedGlide.sc != nil {
			s.ownEnd(d.stoppedGlide)
		}
		return
	}
	target := d.target
	if target == nil || s.view(target.id) != target || target.sc == nil {
		return
	}
	sc := target.sc
	s.scrollEvent(target, driver.EventScrollDragEnd)
	if d.pulling {
		d.pulling = false
		if !cancelled && sc.pull >= float64(sc.config.Behavior.RefreshThreshold()) && sc.config.Refreshable {
			s.scrollEvent(target, driver.EventRefresh)
			s.setRefreshing(target, true)
		} else {
			sc.pull = 0
			target.placeContent()
			if s.pulled(target) {
				s.applyAnimated()
			}
			s.scrollEvent(target, driver.EventScroll)
		}
		if sc.driven > 0 {
			sc.driven--
		}
		target.setSnapSuspended(false)
		s.ownEnd(target)
		return
	}
	if cancelled {
		if sc.driven > 0 {
			sc.driven--
		}
		target.setSnapSuspended(false)
		s.ownEnd(target)
		return
	}
	t := e.Get("timeStamp").Float()
	d.speed.Add(msDuration(t-d.startTime), driver.Point{X: driver.Points(d.lastX), Y: driver.Points(d.lastY)})
	vx, vy := d.speed.Speed()
	svx, svy := -vx, -vy
	if !s.startHandGlide(target, svx, svy) {
		if sc.driven > 0 {
			sc.driven--
		}
		target.setSnapSuspended(false)
		s.ownEnd(target)
	}
}

// startHandGlide begins a momentum glide or snap animation on target after a
// ScrollTarget touch drag release. It assumes target.sc.driven is already held
// by the drag and takes ownership of decrementing it when the glide ends.
func (s *surface) startHandGlide(target *view, svx, svy float32) bool {
	sc := target.sc
	el := target.el
	cfg := sc.config
	cfg.Behavior.NoBounces = true // DOM scroll offsets clamp to [0, max]
	in := cfg.Behavior.ContentInset
	maxX := driver.Points(max(el.Get("scrollWidth").Float()-el.Get("clientWidth").Float(), 0))
	maxY := driver.Points(max(el.Get("scrollHeight").Float()-el.Get("clientHeight").Float(), 0))
	loY := -in.Top - driver.Points(sc.pull)
	hiY := maxY - in.Top - driver.Points(sc.pull)
	offset := target.offset()
	startNow := now()
	start := msTime(startNow)

	var primary, cross scrollbar.Motion
	var hasCross bool
	if cfg.Zooms() {
		vCfg := cfg
		vCfg.Horizontal = false
		hCfg := cfg
		hCfg.Horizontal = true
		primary = scrollbar.Release(&vCfg, target.size, target.scroll, offset, svy, loY, hiY, start)
		cross = scrollbar.Release(&hCfg, target.size, target.scroll, offset, svx, -in.Left, maxX-in.Left, start)
		hasCross = cross.Moves()
	} else if cfg.Horizontal {
		primary = scrollbar.Release(&cfg, target.size, target.scroll, offset, svx, -in.Left, maxX-in.Left, start)
	} else {
		primary = scrollbar.Release(&cfg, target.size, target.scroll, offset, svy, loY, hiY, start)
	}
	if !primary.Moves() && !hasCross {
		return false
	}

	s.stopHandGlide(nil, false)
	target.setSnapSuspended(true)
	hg := &handGlide{
		target:   target,
		cfg:      cfg,
		motion:   primary,
		cross:    cross,
		hasCross: hasCross,
		startMs:  startNow,
	}
	hg.step = js.FuncOf(func(_ js.Value, args []js.Value) any {
		s.handGlideFrame(hg, args[0].Float())
		return nil
	})
	s.gestures.handGlide = hg
	s.scrollEvent(target, driver.EventMomentumStart)
	hg.frame = js.Global().Call("requestAnimationFrame", hg.step)
	return true
}

func (s *surface) handGlideFrame(hg *handGlide, t float64) {
	if s.gestures.handGlide != hg {
		return
	}
	hg.frame = js.Undefined()
	target := hg.target
	if target == nil || s.view(target.id) != target || target.sc == nil || !target.el.Get("isConnected").Bool() {
		s.dropHandGlide()
		return
	}
	at := msTime(max(t, hg.startMs))
	in := target.sc.config.Behavior.ContentInset
	done := true
	if hg.cfg.Zooms() {
		if hg.motion.Moves() {
			y, yDone := hg.motion.At(at)
			target.el.Set("scrollTop", float64(y+in.Top)+target.sc.pull)
			done = done && yDone
		}
		if hg.hasCross {
			x, xDone := hg.cross.At(at)
			target.el.Set("scrollLeft", float64(x+in.Left))
			done = done && xDone
		}
	} else if hg.cfg.Horizontal {
		x, xDone := hg.motion.At(at)
		target.el.Set("scrollLeft", float64(x+in.Left))
		done = xDone
	} else {
		y, yDone := hg.motion.At(at)
		target.el.Set("scrollTop", float64(y+in.Top)+target.sc.pull)
		done = yDone
	}
	if !done {
		hg.frame = js.Global().Call("requestAnimationFrame", hg.step)
		return
	}
	s.stopHandGlide(target, false)
}

// stopHandGlide stops an active ScrollTarget momentum glide on v (or any
// target when v == nil), emitting EventMomentumEnd and (unless caught)
// EventScrollEnd, and reports whether a glide was stopped.
func (s *surface) stopHandGlide(v *view, caught bool) bool {
	hg := s.gestures.handGlide
	if hg == nil || (v != nil && hg.target != v) {
		return false
	}
	target := hg.target
	s.dropHandGlide()
	if target != nil && s.view(target.id) == target && target.sc != nil {
		s.scrollEvent(target, driver.EventMomentumEnd)
		if !caught {
			s.ownEnd(target)
		}
	}
	return true
}

func (s *surface) dropHandGlide() {
	hg := s.gestures.handGlide
	if hg == nil {
		return
	}
	s.gestures.handGlide = nil
	if hg.frame.Truthy() {
		js.Global().Call("cancelAnimationFrame", hg.frame)
		hg.frame = js.Undefined()
	}
	if !hg.step.IsUndefined() {
		hg.step.Release()
		hg.step = js.Func{}
	}
	if hg.target != nil && hg.target.sc != nil {
		if hg.target.sc.driven > 0 {
			hg.target.sc.driven--
		}
		hg.target.setSnapSuspended(false)
	}
}

func (s *surface) cancelHandDrag() {
	d := s.gestures.handDrag
	if d == nil {
		return
	}
	s.gestures.handDrag = nil
	if !d.active {
		if d.stoppedGlide != nil && s.view(d.stoppedGlide.id) == d.stoppedGlide && d.stoppedGlide.sc != nil {
			s.ownEnd(d.stoppedGlide)
		}
		return
	}
	target := d.target
	if target == nil || s.view(target.id) != target || target.sc == nil {
		return
	}
	sc := target.sc
	s.scrollEvent(target, driver.EventScrollDragEnd)
	if d.pulling {
		d.pulling = false
		sc.pull = 0
		target.placeContent()
		if s.pulled(target) {
			s.applyAnimated()
		}
		s.scrollEvent(target, driver.EventScroll)
	}
	if sc.driven > 0 {
		sc.driven--
	}
	target.setSnapSuspended(false)
	s.ownEnd(target)
}

// cancelHandScroll cancels any in-progress ScrollTarget touch drag when the
// surface loses focus or a blocking touch responder claims the gesture.
func (s *surface) cancelHandScroll() {
	s.cancelHandDrag()
}

// dropHandScroll silently cleans up ScrollTarget drag and glide state for a
// deleted view (or all views when v == nil) without emitting events.
func (s *surface) dropHandScroll(v *view) {
	if d := s.gestures.handDrag; d != nil && (v == nil || d.target == v || d.overlay == v) {
		s.gestures.handDrag = nil
		if d.active && d.target != nil && d.target.sc != nil {
			if d.target.sc.driven > 0 {
				d.target.sc.driven--
			}
			d.target.setSnapSuspended(false)
		}
	}
	if hg := s.gestures.handGlide; hg != nil && (v == nil || hg.target == v) {
		s.dropHandGlide()
	}
}

// handScrollBy shifts an active ScrollTarget drag or glide on v when
// ItemScrollBy anchors content under it.
func (s *surface) handScrollBy(v *view, d driver.Point) {
	if hd := s.gestures.handDrag; hd != nil && hd.active && hd.target == v {
		hd.from[0] += float64(d.X)
		hd.from[1] += float64(d.Y)
	}
	if hg := s.gestures.handGlide; hg != nil && hg.target == v {
		if hg.cfg.Zooms() {
			vCfg := hg.cfg
			vCfg.Horizontal = false
			hCfg := hg.cfg
			hCfg.Horizontal = true
			hg.motion.Shift(&vCfg, d)
			if hg.hasCross {
				hg.cross.Shift(&hCfg, d)
			}
		} else {
			hg.motion.Shift(&hg.cfg, d)
		}
	}
}
