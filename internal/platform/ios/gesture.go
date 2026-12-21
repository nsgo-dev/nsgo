//go:build ios

package ios

import (
	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

// Gestures, as NSH's touch.rs gates pans: a view's pan is a recognizer of
// its own that activates once the finger passes its PanActivation and
// fails once it passes a fail offset first. The pans of the scroll views
// around it wait for it to fail, so a drag it fails still scrolls them;
// once it activates, UIKit cancels the touches of the views below,
// which ends their presses. A pan that hands off (PanScrollHandoff, a
// bottom sheet's) recognizes with the pan of the scroll view inside its
// view where the finger went down, as NSH's pan_scroll_handoff: the drag
// scrolls it back to its top first, and what goes on past that moves the
// pan while the scroll view stays pinned there. Pinches and rotations are
// UIKit's recognizers, which recognize together.

// panGate is the Go side of a view's pan recognizer.
type panGate struct {
	view     *view
	finger   objc.ID // the touch followed, retained
	start    apple.CGPoint
	at       driver.Point
	local    driver.Point
	page     driver.Point
	screen   driver.Point
	velocity driver.Point
	time     float64
	pointer  driver.PointerKind
	active   bool // GestureBegan was delivered and no terminal phase has followed
	// scroll is the scroll view a handing off pan's finger went down in,
	// retained, and offset how far it was from its top; consuming is set
	// while the drag is past that and moves the pan.
	scroll    objc.ID
	offset    driver.Points
	consuming bool
}

// gates maps pan recognizers to their Go side; handoffs the scroll views
// handing a drag off to the pans of the views around them.
var (
	gates    = map[objc.ID]*panGate{}
	handoffs = map[objc.ID]*panGate{}
)

var (
	selState, selSetState = sel("state"), sel("setState:")
	selTimestamp          = sel("timestamp")
	selType               = sel("type")
	selView               = sel("view")
	selPanAction          = sel("nsgoPan:")
	selPinchAction        = sel("nsgoPinch:")
	selRotateAction       = sel("nsgoRotate:")
	selHoverAction        = sel("nsgoHover:")
	selWheelAction        = sel("nsgoWheel:")
	classPanGate          objc.Class
)

func registerGestures() {
	classPanGate = register("NsgoPanGate", apple.Class("UIGestureRecognizer"), nil, []objc.MethodDef{
		{Cmd: sel("touchesBegan:withEvent:"), Fn: gateBegan},
		{Cmd: sel("touchesMoved:withEvent:"), Fn: gateMoved},
		{Cmd: sel("touchesEnded:withEvent:"), Fn: func(self objc.ID, _ objc.SEL, touches, _ objc.ID) {
			gateLifted(self, touches, stateEnded)
		}},
		{Cmd: sel("touchesCancelled:withEvent:"), Fn: func(self objc.ID, _ objc.SEL, touches, _ objc.ID) {
			gateLifted(self, touches, stateCancelled)
		}},
		{Cmd: sel("reset"), Fn: func(self objc.ID, cmd objc.SEL) {
			apple.Super(self, cmd)
			if g := gates[self]; g != nil {
				if g.active {
					g.active = false
					g.report(driver.GestureCancelled, driver.Point{})
				}
				g.release()
			}
		}},
		// The pans of the scroll views around the view wait for the gate.
		{Cmd: sel("shouldBeRequiredToFailByGestureRecognizer:"), Fn: gateHoldsBack},
		// Recognizers on the same view (pinch, rotation) go on with it, and
		// so does the pan of a scroll view handing off to it.
		{Cmd: sel("canPreventGestureRecognizer:"), Fn: func(self objc.ID, _ objc.SEL, other objc.ID) bool {
			return ffi.GetID(self, selView) != ffi.GetID(other, selView) && !gates[self].sharesWith(other)
		}},
		{Cmd: sel("canBePreventedByGestureRecognizer:"), Fn: func(self objc.ID, cmd objc.SEL, other objc.ID) bool {
			return !gates[self].sharesWith(other) && apple.SuperGetBoolOfID(self, cmd, other)
		}},
	})
}

// handOff finds, for a view whose pan hands off (PanScrollHandoff), the
// scroll view inside it that touch went down in and that scrolls
// vertically: the drag first scrolls it back to its top.
func (g *panGate) handOff(touch objc.ID) {
	g.endHandoff()
	if !g.view.handoff {
		return
	}
	scrollClass := apple.Class("UIScrollView")
	for n := ffi.GetID(touch, selView); n != 0 && n != g.view.native; n = ffi.GetID(n, selSuperview) {
		if !ffi.GetBoolOfClass(n, selIsKindOf, scrollClass) || !ffi.GetBool(n, sel("isScrollEnabled")) {
			continue
		}
		size := ffi.GetSize(n, sel("contentSize"))
		if size.Height <= ffi.GetRect(n, selBounds).Size.Height && !ffi.GetBool(n, sel("alwaysBounceVertical")) {
			continue
		}
		in := getEdgeInsets(n, sel("adjustedContentInset"))
		g.scroll = ffi.GetID(n, sel("retain"))
		g.offset = driver.Points(max(ffi.GetPoint(n, selContentOffset).Y+in.Top, 0))
		handoffs[g.scroll] = g
		return
	}
}

// release lets go of the touch g follows and ends its handoff.
func (g *panGate) release() {
	g.active = false
	if g.finger != 0 {
		ffi.Send(g.finger, selRelease)
		g.finger = 0
	}
	g.endHandoff()
}

// forgetGate forgets pan recognizer r, releasing what its gate holds, as
// UIKit's reset of a recognizer removed mid-drag finds no gate left.
func forgetGate(r objc.ID) {
	if g := gates[r]; g != nil {
		g.release()
		delete(gates, r)
	}
}

func (g *panGate) endHandoff() {
	if g.scroll != 0 {
		delete(handoffs, g.scroll)
		ffi.Send(g.scroll, selRelease)
		g.scroll, g.consuming = 0, false
	}
}

// sharesWith reports whether other is the pan of the scroll view the
// gate shares a drag with.
func (g *panGate) sharesWith(other objc.ID) bool {
	return g != nil && g.scroll != 0 && ffi.GetID(g.scroll, selPanRecognizer) == other
}

// pinTop keeps a scroll view handing a drag off at its top while the
// drag moves the pan instead, so it neither scrolls nor bounces under the
// moving view. It reports whether it did.
func pinTop(scroll objc.ID) bool {
	g := handoffs[scroll]
	if g == nil || !g.consuming {
		return false
	}
	at := ffi.GetPoint(scroll, selContentOffset)
	top := -getEdgeInsets(scroll, sel("adjustedContentInset")).Top
	if at.Y != top {
		ffi.SendPoint(scroll, sel("setContentOffset:"), apple.CGPoint{X: at.X, Y: top})
	}
	return true
}

// gestureMethods are the views' methods for their pinch and rotation
// recognizers, whose target and delegate they are.
func gestureMethods() []objc.MethodDef {
	return []objc.MethodDef{
		{Cmd: selPanAction, Fn: panned},
		{Cmd: selPinchAction, Fn: func(self objc.ID, _ objc.SEL, r objc.ID) {
			transformed(self, r, driver.EventPinch, sel("scale"))
		}},
		{Cmd: selRotateAction, Fn: func(self objc.ID, _ objc.SEL, r objc.ID) {
			transformed(self, r, driver.EventRotation, sel("rotation"))
		}},
		{Cmd: selHoverAction, Fn: hovered},
		{Cmd: selWheelAction, Fn: wheeled},
		{Cmd: sel("gestureRecognizer:shouldRecognizeSimultaneouslyWithGestureRecognizer:"),
			Fn: func(self objc.ID, _ objc.SEL, r, other objc.ID) bool {
				if v := views[self]; v != nil && v.hand != nil && (r == v.hand.pan || other == v.hand.pan) {
					return false
				}
				return ffi.GetID(other, selView) == self
			}},
		// OnWheel takes scrolls before outer UIScrollViews, while an inner UIScrollView takes its own first.
		{Cmd: sel("gestureRecognizerShouldBegin:"), Fn: wheelShouldBegin},
		{Cmd: sel("gestureRecognizer:shouldBeRequiredToFailByGestureRecognizer:"), Fn: wheelHoldsBack},
	}
}

// wheelShouldBegin refuses a scroll-only pan recognizer when the pointer lands
// inside a descendant UIScrollView, which takes its own scrolls first.
func wheelShouldBegin(self objc.ID, _ objc.SEL, r objc.ID) bool {
	v := views[self]
	if v != nil && v.hand != nil && r == v.hand.pan {
		return handShouldBegin(v, r)
	}
	if v == nil || (r != v.scrolls && r != v.notches) {
		return true
	}
	if r == v.scrolls && !driver.TakesWheel(v.events, v.viewProps(), true) {
		return false
	}
	at := ffi.GetPointOfID(r, selLocationInView, self)
	hit := ffi.GetIDOfPointID(self, sel("hitTest:withEvent:"), at, objc.ID(0))
	scrollClass := apple.Class("UIScrollView")
	for n := hit; n != 0 && n != self; n = ffi.GetID(n, selSuperview) {
		if ffi.GetBoolOfClass(n, selIsKindOf, scrollClass) && ffi.GetBool(n, sel("isScrollEnabled")) {
			return false
		}
	}
	return v.wheelAnswer(self, r)
}

// wheelAnswer asks v's OnWheel whether it takes the scroll r is about to begin, by its translation so far, and reports whether it did. One it declines fails r, so the scroll views around v, whose pans wait for r to fail (wheelHoldsBack), take the scroll, as though v had no OnWheel. The event asked is the gesture's first: wheeled reports the rest.
func (v *view) wheelAnswer(self, r objc.ID) bool {
	ev, ok := v.wheelEvent(self, r, stateBegan)
	if !ok {
		return true
	}
	ev.ID = v.id
	if !v.surface.engine.DispatchWheel(ev, apple.KeyDownWait) {
		return false
	}
	v.wheelAsked = r
	return true
}

// wheelEvent is the EventWheel scroll-only pan r of v's native view self reports in state, taking the translation it moved by since.
func (v *view) wheelEvent(self, r objc.ID, state int) (driver.Event, bool) {
	at := ffi.GetPointOfID(r, selLocationInView, self)
	page := ffi.GetPointOfID(r, selLocationInView, v.surface.native)
	t := ffi.GetPointOfID(r, sel("translationInView:"), self)
	ffi.SendPointID(r, sel("setTranslation:inView:"), apple.CGPoint{}, self)
	continuous := r == v.scrolls
	var vel driver.Point
	if continuous && state == stateEnded {
		raw := ffi.GetPointOfID(r, sel("velocityInView:"), self)
		vel = driver.Point{X: driver.Points(raw.X), Y: driver.Points(raw.Y)}
	}
	return wheelGestureEvent(
		state,
		continuous,
		driver.Point{X: driver.Points(at.X), Y: driver.Points(at.Y)},
		driver.Point{X: driver.Points(page.X), Y: driver.Points(page.Y)},
		driver.Point{X: driver.Points(t.X), Y: driver.Points(t.Y)},
		vel,
		apple.Modifiers(ffi.GetUint(r, sel("modifierFlags"))),
	)
}

// wheelHoldsBack holds back ancestor UIScrollViews' pan recognizers while a
// view's scroll-only pan recognizer evaluates a wheel or trackpad scroll.
func wheelHoldsBack(self objc.ID, _ objc.SEL, r, other objc.ID) bool {
	v := views[self]
	if v == nil || (r != v.scrolls && r != v.notches) {
		return false
	}
	scroll := ffi.GetID(other, selView)
	if scroll == 0 || scroll == self || !ffi.GetBoolOfClass(scroll, selIsKindOf, apple.Class("UIScrollView")) {
		return false
	}
	return ffi.GetID(scroll, selPanRecognizer) == other && ffi.GetBoolOfID(self, sel("isDescendantOfView:"), scroll)
}

// setGestures adds and removes v's recognizers for the gestures m follows.
func (v *view) setGestures(m driver.EventMask) {
	toggle := func(want bool, r *objc.ID, make func() objc.ID) {
		switch {
		case want && *r == 0:
			if *r = make(); *r == 0 {
				return
			}
			ffi.SendID(v.native, sel("addGestureRecognizer:"), *r)
			ffi.Send((*r), selRelease)
		case !want && *r != 0:
			ffi.SendID(v.native, sel("removeGestureRecognizer:"), *r)
			forgetGate(*r)
			*r = 0
		}
	}
	newRecognizer := func(class objc.Class, action objc.SEL) objc.ID {
		if class == 0 {
			// tvOS has no pinch, rotation or hover recognizers.
			return 0
		}
		target, a := v.native, action
		if action == 0 {
			target = 0
		}
		return ffi.GetIDOfIDSel(ffi.GetID(objc.ID(class), selAlloc), sel("initWithTarget:action:"), target, a)
	}
	toggle(m.Has(driver.EventPan), &v.pan, func() objc.ID {
		r := newRecognizer(classPanGate, selPanAction)
		// The views below keep their touches until the pan activates.
		ffi.SendBool(r, sel("setDelaysTouchesEnded:"), false)
		gates[r] = &panGate{view: v}
		return r
	})
	toggle(m.Has(driver.EventPinch), &v.pinch, func() objc.ID {
		r := newRecognizer(apple.Class("UIPinchGestureRecognizer"), selPinchAction)
		ffi.SendID(r, selSetDeleg, v.native)
		return r
	})
	toggle(m.Has(driver.EventRotation), &v.rotation, func() objc.ID {
		r := newRecognizer(apple.Class("UIRotationGestureRecognizer"), selRotateAction)
		ffi.SendID(r, selSetDeleg, v.native)
		return r
	})
	// UIScrollTypeMask: continuous (1<<1) for a trackpad, discrete (1<<0) for a wheel.
	scrollOnly := func(mask int) func() objc.ID {
		return func() objc.ID {
			r := newRecognizer(apple.Class("UIPanGestureRecognizer"), selWheelAction)
			if r == 0 {
				return 0
			}
			setMask := sel("setAllowedScrollTypesMask:")
			if !ffi.GetBoolOfSel(r, sel("respondsToSelector:"), setMask) {
				ffi.Send(r, selRelease)
				return 0
			}
			ffi.SendInt(r, setMask, mask)
			ffi.SendID(r, sel("setAllowedTouchTypes:"), ffi.GetID(objc.ID(apple.Class("NSArray")), sel("array")))
			ffi.SendID(r, selSetDeleg, v.native)
			return r
		}
	}
	toggle(m.Has(driver.EventWheel), &v.scrolls, scrollOnly(scrollTypeMaskContinuous))
	toggle(m.Has(driver.EventWheel), &v.notches, scrollOnly(scrollTypeMaskDiscrete))
	hover := m.Has(driver.EventMouseEnter) || m.Has(driver.EventMouseLeave) || m.Has(driver.EventMouseMove)
	toggle(hover, &v.hover, func() objc.ID {
		return newRecognizer(apple.Class("UIHoverGestureRecognizer"), selHoverAction)
	})
}

// hovered follows a pointer over a view, an iPad's trackpad or mouse or a
// pencil held above the screen, as the desktops' hovers: it comes in,
// moves and goes out.
func hovered(self objc.ID, _ objc.SEL, r objc.ID) {
	v := views[self]
	if v == nil {
		return
	}
	at := ffi.GetPointOfID(r, selLocationInView, self)
	page := ffi.GetPointOfID(r, selLocationInView, v.surface.native)
	ev := driver.Event{Point: driver.Point{X: driver.Points(at.X), Y: driver.Points(at.Y)},
		Page: driver.Point{X: driver.Points(page.X), Y: driver.Points(page.Y)}}
	report := func(kind driver.EventKind) {
		ev.Kind = kind
		v.report(ev)
	}
	switch ffi.GetInt(r, selState) {
	case stateBegan:
		report(driver.EventMouseEnter)
		fallthrough
	case stateChanged:
		report(driver.EventMouseMove)
	case stateEnded, stateCancelled:
		report(driver.EventMouseLeave)
	}
}

func (g *panGate) updateLocations() {
	if g.finger == 0 || g.view == nil || g.view.surface == nil {
		return
	}
	local := ffi.GetPointOfID(g.finger, selLocationInView, g.view.native)
	page := ffi.GetPointOfID(g.finger, selLocationInView, g.view.surface.native)
	win := ffi.GetPointOfID(g.finger, selLocationInView, objc.ID(0))
	g.local = driver.Point{X: driver.Points(local.X), Y: driver.Points(local.Y)}
	g.page = driver.Point{X: driver.Points(page.X), Y: driver.Points(page.Y)}
	g.screen = driver.Point{X: driver.Points(win.X), Y: driver.Points(win.Y)}
}

func (g *panGate) report(phase driver.GesturePhase, velocity driver.Point) {
	if g.view == nil {
		return
	}
	g.updateLocations()
	at := g.at
	if phase == driver.GestureBegan || phase == driver.GestureChanged {
		at = g.handedOff(at)
	} else if g.scroll != 0 {
		at.Y = max(at.Y-g.offset, 0)
	}
	g.view.report(driver.Event{
		Kind:           driver.EventPan,
		Phase:          phase,
		Point:          at,
		Position:       g.local,
		PagePosition:   g.page,
		ScreenPosition: g.screen,
		Velocity:       velocity,
		Pointer:        g.pointer,
	})
}

func panned(self objc.ID, _ objc.SEL, r objc.ID) {
	g := gates[r]
	if g == nil {
		return
	}
	phase, nextActive, ok := panGatePhase(ffi.GetInt(r, selState), g.active)
	if !ok {
		return
	}
	g.active = nextActive
	velocity := g.velocity
	if phase == driver.GestureCancelled {
		velocity = driver.Point{}
	}
	g.report(phase, velocity)
}

func gateBegan(self objc.ID, _ objc.SEL, touches, _ objc.ID) {
	g := gates[self]
	if g == nil || g.finger != 0 {
		return
	}
	touch := ffi.GetID(touches, selAnyObject)
	g.finger = ffi.GetID(touch, sel("retain"))
	g.pointer = touchPointerKind(ffi.GetInt(touch, selType))
	g.start = ffi.GetPointOfID(touch, selLocationInView, objc.ID(0))
	g.at, g.local, g.page, g.screen, g.velocity = driver.Point{}, driver.Point{}, driver.Point{}, driver.Point{}, driver.Point{}
	g.active = false
	g.time = ffi.GetFloat(touch, selTimestamp)
	g.updateLocations()
	g.handOff(touch)
}

func gateMoved(self objc.ID, _ objc.SEL, _, _ objc.ID) {
	g := gates[self]
	if g == nil || g.finger == 0 {
		return
	}
	state := ffi.GetInt(self, selState)
	if state != statePossible && state != stateBegan && state != stateChanged {
		return
	}
	at := ffi.GetPointOfID(g.finger, selLocationInView, objc.ID(0))
	d := driver.Point{X: driver.Points(at.X - g.start.X), Y: driver.Points(at.Y - g.start.Y)}
	now := ffi.GetFloat(g.finger, selTimestamp)
	if dt := now - g.time; dt > 0 {
		inst := driver.Point{X: (d.X - g.at.X) / driver.Points(dt), Y: (d.Y - g.at.Y) / driver.Points(dt)}
		// Smoothed, so one uneven sample does not throw a flick.
		g.velocity = driver.Point{X: inst.X*0.7 + g.velocity.X*0.3, Y: inst.Y*0.7 + g.velocity.Y*0.3}
	}
	g.at, g.time = d, now
	g.updateLocations()
	if state == statePossible {
		switch g.view.activation.Decide(d) {
		case 1:
			ffi.SendInt(self, selSetState, stateBegan)
		case -1:
			ffi.SendInt(self, selSetState, stateFailed)
		}
		return
	}
	ffi.SendInt(self, selSetState, stateChanged)
}

// handedOff is how far drag d moves the pan: past what the scroll view it
// shares the drag with scrolls back first, never the other way.
func (g *panGate) handedOff(d driver.Point) driver.Point {
	if g.scroll == 0 {
		return d
	}
	g.consuming = d.Y > g.offset
	pinTop(g.scroll)
	d.Y = max(d.Y-g.offset, 0)
	return d
}

func gateLifted(self, touches objc.ID, how int) {
	g := gates[self]
	if g == nil || g.finger == 0 {
		return
	}
	followed := false
	apple.ForEach(touches, func(t objc.ID) { followed = followed || t == g.finger })
	if !followed {
		return
	}
	state := ffi.GetInt(self, selState)
	if state != stateBegan && state != stateChanged {
		ffi.SendInt(self, selSetState, stateFailed)
		return
	}
	// A drag that stopped before the finger lifted is no flick.
	if ffi.GetFloat(g.finger, selTimestamp)-g.time > 0.05 {
		g.velocity = driver.Point{}
	}
	g.updateLocations()
	ffi.SendInt(self, selSetState, how)
}

// gateHoldsBack reports whether other is the pan of a scroll view around
// the gate's view.
func gateHoldsBack(self objc.ID, _ objc.SEL, other objc.ID) bool {
	view, scroll := ffi.GetID(self, selView), ffi.GetID(other, selView)
	if view == 0 || scroll == 0 || !ffi.GetBoolOfClass(scroll, sel("isKindOfClass:"), apple.Class("UIScrollView")) {
		return false
	}
	return ffi.GetID(scroll, sel("panGestureRecognizer")) == other && ffi.GetBoolOfID(view, sel("isDescendantOfView:"), scroll)
}

// transformed reports a pinch's scale or a rotation's angle (value)
// as its recognizer r moves.
func transformed(self, r objc.ID, kind driver.EventKind, value objc.SEL) {
	v := views[self]
	if v == nil {
		return
	}
	var phase driver.GesturePhase
	switch ffi.GetInt(r, selState) {
	case stateBegan:
		phase = driver.GestureBegan
	case stateChanged:
		phase = driver.GestureChanged
	case stateEnded:
		phase = driver.GestureEnded
	case stateCancelled, stateFailed:
		phase = driver.GestureCancelled
	default:
		return
	}
	ev := driver.Event{Kind: kind, Phase: phase, Value: float32(ffi.GetFloat(r, value)),
		Velocity: driver.Point{X: driver.Points(ffi.GetFloat(r, sel("velocity")))}}
	if kind == driver.EventPinch {
		at := ffi.GetPointOfID(r, selLocationInView, self)
		touches := ffi.GetUint(r, sel("numberOfTouches"))
		v.pinchAt = pinchLocation(touches, driver.Point{X: driver.Points(at.X), Y: driver.Points(at.Y)}, v.pinchAt)
		ev.Point = v.pinchAt
	}
	v.report(ev)
}

// wheeled follows a scroll-only pan, a trackpad's two fingers or a mouse
// wheel's turns, as wheel events: the translation's steps move the
// content, and the fingers let go at their velocity, which no momentum
// of UIKit's follows.
func wheeled(self objc.ID, _ objc.SEL, r objc.ID) {
	v := views[self]
	if v == nil {
		return
	}
	state := ffi.GetInt(r, selState)
	ev, ok := v.wheelEvent(self, r, state)
	if state == stateBegan && v.wheelAsked == r {
		// wheelAnswer reported the gesture's first event: what moved since is more of it.
		v.wheelAsked = 0
		ev.Phase = driver.GestureChanged
		ok = ok && (ev.Delta.X != 0 || ev.Delta.Y != 0)
	}
	if !ok {
		return
	}
	v.report(ev)
}

// touchPointerKind maps UIKit's UITouchType to driver.PointerKind.
func touchPointerKind(kind int) driver.PointerKind {
	switch kind {
	case 0: // UITouchTypeDirect
		return driver.PointerTouch
	case 1: // UITouchTypeIndirect
		return driver.PointerTouchpad
	case 2: // UITouchTypePencil
		return driver.PointerPen
	case 3: // UITouchTypeIndirectPointer
		return driver.PointerMouse
	default:
		return driver.PointerTouch
	}
}
