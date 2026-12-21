//go:build ios

package ios

import (
	"slices"
	"time"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

// Touches for the views that listen to them: a tracker on the surface
// sees every finger, as the views do, and reports it as core.EventTouch
// without recognizing anything. A scroll view that starts dragging
// cancels them, and the touch responder disables the pans of the scroll
// views around it.

var classTracker objc.Class

// fingers are the touches down, in order, with the ids reported.
type fingers struct {
	geometry driver.TouchTracker
	down     []objc.ID
	ids      []int
	next     int
	touching bool
	blocked  []objc.ID // the pan recognizers the responder disabled
}

func registerTouches() {
	report := func(phase driver.GesturePhase) func(objc.ID, objc.SEL, objc.ID, objc.ID) {
		return func(self objc.ID, cmd objc.SEL, touches, event objc.ID) {
			apple.SuperIDID(self, cmd, touches, event)
			if v := views[ffi.GetID(self, sel("view"))]; v != nil {
				v.surface.touched(phase, touches, event)
			}
			if phase == driver.GestureEnded || phase == driver.GestureCancelled {
				failLifted(self, event)
			}
		}
	}
	no := func(objc.ID, objc.SEL, objc.ID) bool { return false }
	classTracker = register("NsgoTouchTracker", apple.Class("UIGestureRecognizer"), nil, []objc.MethodDef{
		{Cmd: sel("touchesBegan:withEvent:"), Fn: report(driver.GestureBegan)},
		{Cmd: sel("touchesMoved:withEvent:"), Fn: report(driver.GestureChanged)},
		{Cmd: sel("touchesEnded:withEvent:"), Fn: report(driver.GestureEnded)},
		{Cmd: sel("touchesCancelled:withEvent:"), Fn: report(driver.GestureCancelled)},
		// It recognizes nothing, so it holds no other recognizer back.
		{Cmd: sel("canPreventGestureRecognizer:"), Fn: no},
		{Cmd: sel("canBePreventedByGestureRecognizer:"), Fn: no},
	})
}

// failLifted fails the tracker once the last of its fingers lifts, so
// UIKit resets it. Left possible, it keeps tracking the touches' event,
// and iOS 27 then resets none of the recognizers that share a gesture
// subgraph with it: a scroll view's pan stays failed and never scrolls
// again.
func failLifted(tracker, event objc.ID) {
	down := false
	apple.ForEach(ffi.GetIDOfID(event, sel("touchesForGestureRecognizer:"), tracker), func(t objc.ID) {
		if p := ffi.GetInt(t, sel("phase")); p != touchEnded && p != touchCancelled {
			down = true
		}
	})
	if !down {
		ffi.SendInt(tracker, selSetState, stateFailed)
	}
}

// UITouchPhase values.
const (
	touchMoved     = 1
	touchEnded     = 3
	touchCancelled = 4
)

// addTracker puts the tracker on the surface.
func (s *surface) addTracker() {
	t := ffi.GetIDOfIDSel(ffi.GetID(objc.ID(classTracker), selAlloc), sel("initWithTarget:action:"), objc.ID(0), objc.SEL(0))
	ffi.SendBool(t, sel("setCancelsTouchesInView:"), false)
	ffi.SendBool(t, sel("setDelaysTouchesEnded:"), false)
	ffi.SendID(s.native, sel("addGestureRecognizer:"), t)
	ffi.Send(t, selRelease)
}

// touched reports the touches of phase that changed, with the others
// down, while a view listens.
func (s *surface) touched(phase driver.GesturePhase, touches, event objc.ID) {
	f := &s.fingers
	if s.engine == nil {
		return
	}
	if phase == driver.GestureBegan && len(f.down) == 0 {
		f.touching = s.listensTouches()
	}
	var changed []objc.ID
	apple.ForEach(touches, func(t objc.ID) {
		changed = append(changed, t)
		if phase == driver.GestureBegan && !slices.Contains(f.down, t) {
			f.down = append(f.down, t)
			f.ids = append(f.ids, f.next)
			f.next++
		}
	})
	// The fingers are followed while nothing is reported too, after a
	// scroll view took them, so the next touch asks again.
	if f.touching {
		var out []driver.Touch
		var at float64
		for i, t := range f.down {
			p := ffi.GetPointOfID(t, selLocationInView, s.native)
			at = ffi.GetFloat(t, sel("timestamp"))
			c := slices.Contains(changed, t)
			lifted := c && (phase == driver.GestureEnded || phase == driver.GestureCancelled)
			touch := driver.Touch{ID: f.ids[i], PagePosition: driver.Point{X: driver.Points(p.X), Y: driver.Points(p.Y)},
				Changed: c, PointerState: s.touchState(t, !lifted)}
			if c && phase == driver.GestureChanged && event != 0 {
				touch.SetCoalesced(s.coalescedTouches(event, t))
			}
			out = append(out, touch)
		}
		ev := driver.Event{Kind: driver.EventTouch, Phase: phase, Touches: out,
			Time: time.Duration(at * float64(time.Second))}
		s.captureTouches(&ev)
		s.engine.Dispatch(ev)
	}
	if phase == driver.GestureEnded || phase == driver.GestureCancelled {
		for _, t := range changed {
			if i := slices.Index(f.down, t); i >= 0 {
				f.down = slices.Delete(f.down, i, i+1)
				f.ids = slices.Delete(f.ids, i, i+1)
			}
		}
	}
}

// touchesTaken cancels the touches a scroll view started dragging with.
func (s *surface) touchesTaken() {
	f := &s.fingers
	if !f.touching || len(f.blocked) > 0 || len(f.down) == 0 {
		return
	}
	var out []driver.Touch
	for i, t := range f.down {
		p := ffi.GetPointOfID(t, selLocationInView, s.native)
		out = append(out, driver.Touch{ID: f.ids[i], PagePosition: driver.Point{X: driver.Points(p.X), Y: driver.Points(p.Y)},
			Changed: true, PointerState: s.touchState(t, false)})
	}
	f.touching = false
	ev := driver.Event{Kind: driver.EventTouch, Phase: driver.GestureCancelled, Touches: out}
	s.captureTouches(&ev)
	s.engine.Dispatch(ev)
}

func (s *surface) captureTouches(e *driver.Event) {
	viewOf := func(native objc.ID) *view {
		for ; native != 0; native = ffi.GetID(native, selSuperview) {
			if v := views[native]; v != nil && v.surface == s {
				return v
			}
			if native == s.native {
				break
			}
		}
		return nil
	}
	s.fingers.geometry.Capture(e, func(p driver.Point) driver.NodeID {
		native := ffi.GetIDOfPointID(s.native, sel("hitTest:withEvent:"), apple.CGPoint{X: float64(p.X), Y: float64(p.Y)}, objc.ID(0))
		if v := viewOf(native); v != nil {
			return v.id
		}
		return 0
	}, func(id driver.NodeID) (driver.NodeID, driver.EventMask) {
		v := s.views[id]
		if v == nil {
			return 0, 0
		}
		var up driver.NodeID
		if p := viewOf(ffi.GetID(v.native, selSuperview)); p != nil {
			up = p.id
		}
		return up, v.events
	}, func(id driver.NodeID, p driver.Point) (driver.Point, bool) {
		v := s.views[id]
		if v == nil {
			return driver.Point{}, false
		}
		layer, root := ffi.GetID(v.native, selLayer), ffi.GetID(s.native, selLayer)
		// UIView's conversion reads the model; layer presentations also include a running Core Animation keyframe or layout transition.
		if a, b := ffi.GetID(layer, sel("presentationLayer")), ffi.GetID(root, sel("presentationLayer")); a != 0 && b != 0 {
			layer, root = a, b
		}
		at := ffi.GetPointOfPointID(layer, sel("convertPoint:fromLayer:"), apple.CGPoint{X: float64(p.X), Y: float64(p.Y)}, root)
		bounds := ffi.GetRect(layer, selBounds)
		return driver.Point{X: driver.Points(at.X - bounds.Origin.X), Y: driver.Points(at.Y - bounds.Origin.Y)}, true
	})
}

// blockNative disables the pans of the scroll views around v, the touch
// responder, or enables them again with nil.
func (s *surface) blockNative(v *view) {
	f := &s.fingers
	for _, pan := range f.blocked {
		ffi.SendBool(pan, sel("setEnabled:"), true)
		ffi.Send(pan, selRelease)
	}
	f.blocked = nil
	if v == nil {
		return
	}
	for n := ffi.GetID(v.native, selSuperview); n != 0; n = ffi.GetID(n, selSuperview) {
		if ffi.GetBoolOfClass(n, sel("isKindOfClass:"), apple.Class("UIScrollView")) {
			pan := ffi.GetID(n, sel("panGestureRecognizer"))
			ffi.SendBool(pan, sel("setEnabled:"), false)
			f.blocked = append(f.blocked, ffi.GetID(pan, sel("retain")))
		}
	}
}

// listensTouches reports whether a view listens to touches.
func (s *surface) listensTouches() bool {
	for _, v := range s.views {
		if v != nil && v.events.Has(driver.EventTouch) {
			return true
		}
	}
	return false
}

// touchState is UITouch t's device: its type, its force as pressure, and
// an Apple Pencil's tilt from its altitude and azimuth. Pencils have no
// eraser end or barrel button UIKit reports as either.
func (s *surface) touchState(t objc.ID, down bool) driver.PointerState {
	st := driver.PointerState{Pointer: touchPointerKind(ffi.GetInt(t, selType))}
	st.Pressure = touchPressure(ffi.GetFloat(t, sel("force")), ffi.GetFloat(t, sel("maximumPossibleForce")), down)
	if st.Pointer == driver.PointerPen {
		st.TiltX, st.TiltY = driver.TiltFromAngles(ffi.GetFloat(t, sel("altitudeAngle")),
			ffi.GetFloatOfID(t, sel("azimuthAngleInView:"), s.native))
	}
	return st
}

// touchPressure is a UITouch's force out of its maximum, from 0 to 1; a
// screen that senses no force reports the DOM's default.
func touchPressure(force, maxForce float64, down bool) float32 {
	if !down {
		return 0
	}
	if maxForce <= 0 {
		return driver.DefaultPressure(true)
	}
	return float32(min(max(force/maxForce, 0), 1))
}

// coalescedTouches is what UIKit merged into t's move (the event's
// coalescedTouchesForTouch:, without the last, which is t).
func (s *surface) coalescedTouches(event, t objc.ID) []driver.PointerSample {
	list := ffi.GetIDOfID(event, sel("coalescedTouchesForTouch:"), t)
	if list == 0 {
		return nil
	}
	n := ffi.GetInt(list, sel("count")) - 1
	if n <= 0 {
		return nil
	}
	out := make([]driver.PointerSample, n)
	for i := range n {
		c := ffi.GetIDOfInt(list, sel("objectAtIndex:"), i)
		p := ffi.GetPointOfID(c, selLocationInView, s.native)
		out[i] = s.touchState(c, true).Sample(driver.Point{X: driver.Points(p.X), Y: driver.Points(p.Y)},
			time.Duration(ffi.GetFloat(c, sel("timestamp"))*float64(time.Second)))
	}
	return out
}
