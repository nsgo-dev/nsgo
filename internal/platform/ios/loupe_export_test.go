//go:build ios && nsgotest

package ios

import (
	"slices"
	"strings"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

// NativeLoupeTrace summarizes UITextLoupeSession lifecycle events observed on
// the iOS main thread during a gesture.
type NativeLoupeTrace struct {
	Began        int
	Moved        int
	Ended        int
	VisibleViews []string
	LastPoint    driver.Point
	LastCaret    driver.Bounds
}

// NativeLoupeAvailableForTest reports whether UITextLoupeSession is available
// on the running iOS runtime (iOS 17+ and not tvOS).
func NativeLoupeAvailableForTest() (ok bool) {
	onMainSync(func() {
		ok = !onTV() && apple.Class("UITextLoupeSession") != 0
	})
	return
}

// NativeLoupeActiveForTest reports whether the surface currently holds an
// active UITextLoupeSession.
func NativeLoupeActiveForTest() (active bool) {
	onMainSync(func() {
		active = runner != nil && runner.loupe.session != 0
	})
	return
}

// RecordNativeLoupeForTest installs a main-thread observer of
// UITextLoupeSession transitions and returns a stop function yielding the
// recorded trace.
func RecordNativeLoupeForTest() func() NativeLoupeTrace {
	var trace NativeLoupeTrace
	onMainSync(func() {
		loupeTestMoveHook = func(inView objc.ID, point driver.Point, caret driver.Bounds) {
			if runner == nil || runner.native == 0 || inView == 0 {
				return
			}
			pt := objc.Send[apple.CGPoint](runner.native, selConvertPointFrom, cgPoint(point), inView)
			trace.LastPoint = driverPoint(pt)
			if caret.Size.Width > 0 || caret.Size.Height > 0 {
				r := objc.Send[apple.CGRect](runner.native, selConvertRectFrom, apple.BoundsRect(caret), inView)
				trace.LastCaret = boundsFromRect(r)
			}
		}
		loupeTestHook = func(phase string) {
			switch phase {
			case "begin":
				trace.Began++
			case "move":
				trace.Moved++
				for _, cls := range loupeWindowViewsOnMain() {
					if !slices.Contains(trace.VisibleViews, cls) {
						trace.VisibleViews = append(trace.VisibleViews, cls)
					}
				}
			case "end":
				trace.Ended++
			}
		}
	})
	return func() (out NativeLoupeTrace) {
		onMainSync(func() {
			loupeTestHook = nil
			loupeTestMoveHook = nil
			out = trace
		})
		return
	}
}

func loupeWindowViewsOnMain() (names []string) {
	var visit func(objc.ID)
	visit = func(view objc.ID) {
		if objc.Send[bool](view, sel("isHidden")) || objc.Send[float64](view, sel("alpha")) <= 0 {
			return
		}
		cls := apple.GoString(objc.ID(view.Class()).Send(sel("description")))
		if strings.Contains(cls, "Loupe") || strings.Contains(cls, "Magnif") {
			names = append(names, cls)
		}
		apple.ForEach(view.Send(sel("subviews")), visit)
	}
	app := objc.ID(apple.Class("UIApplication")).Send(sel("sharedApplication"))
	apple.ForEach(app.Send(sel("windows")), visit)
	return
}

// NativeSelectionHandleBoundsForTest returns the surface-coordinate bounds of
// the active SelectionArea's start (end=false) or end (end=true) handle view.
func NativeSelectionHandleBoundsForTest(end bool) (b driver.Bounds, ok bool) {
	onMainSync(func() {
		if runner == nil || runner.selecting == nil {
			return
		}
		idx := 0
		if end {
			idx = 1
		}
		h := runner.selecting.handles[idx]
		if h == 0 || h.Send(selSuperview) == 0 {
			return
		}
		r := objc.Send[apple.CGRect](runner.native, sel("convertRect:fromView:"),
			objc.Send[apple.CGRect](h, selBounds), h)
		b = driver.Bounds{
			Origin: driver.Point{X: driver.Points(r.Origin.X), Y: driver.Points(r.Origin.Y)},
			Size:   driver.Size{Width: driver.Points(r.Size.Width), Height: driver.Points(r.Size.Height)},
		}
		ok = true
	})
	return
}

// NativeSelectionMenuRectForTest returns the active SelectionArea's edit menu
// target rectangle converted into surface coordinates.
func NativeSelectionMenuRectForTest() (b driver.Bounds, ok bool) {
	onMainSync(func() {
		if runner == nil || runner.selecting == nil || runner.selecting.area == nil {
			return
		}
		r, valid := runner.selecting.selectionRect()
		if !valid {
			return
		}
		sr := objc.Send[apple.CGRect](runner.native, selConvertRectFrom, r, runner.selecting.area.native)
		b = boundsFromRect(sr)
		ok = true
	})
	return
}

// NativeTextPointInSurfaceForTest converts a point in text view id's content
// box (relative to its box origin) into surface coordinates as drawn.
func NativeTextPointInSurfaceForTest(id driver.NodeID, local driver.Point) (p driver.Point, ok bool) {
	onMainSync(func() {
		if runner == nil || int(id) >= len(runner.views) {
			return
		}
		v := runner.views[id]
		if v == nil || v.native == 0 {
			return
		}
		pt := apple.CGPoint{X: float64(v.box.Origin.X + local.X), Y: float64(v.box.Origin.Y + local.Y)}
		p = driverPoint(objc.Send[apple.CGPoint](runner.native, selConvertPointFrom, pt, v.native))
		ok = true
	})
	return
}

// NativeTextWordBoundsInSurfaceForTest returns the drawn surface bounding box
// of UTF-16 range [start, end) in text view id, plus its start and end caret
// midpoints in surface coordinates.
func NativeTextWordBoundsInSurfaceForTest(id driver.NodeID, start, end int) (box driver.Bounds, startMid, endMid driver.Point, ok bool) {
	onMainSync(func() {
		if runner == nil || int(id) >= len(runner.views) {
			return
		}
		v := runner.views[id]
		if v == nil || v.native == 0 || v.layout == nil {
			return
		}
		var rects []driver.Bounds
		for _, r := range v.rangeRects(start, end) {
			sr := objc.Send[apple.CGRect](runner.native, selConvertRectFrom, r, v.native)
			rects = append(rects, boundsFromRect(sr))
		}
		u, valid := unionSelectionRects(rects)
		if !valid {
			return
		}
		caretMid := func(offset int, aff driver.Affinity) (driver.Point, bool) {
			cr, found := v.layout.CaretRect(driver.Caret{Offset: offset, Affinity: aff})
			if !found {
				return driver.Point{}, false
			}
			p0 := apple.CGPoint{X: float64(v.box.Origin.X + cr.Origin.X), Y: float64(v.box.Origin.Y + cr.Origin.Y)}
			p1 := apple.CGPoint{X: p0.X, Y: p0.Y + float64(cr.Size.Height)}
			q0 := driverPoint(objc.Send[apple.CGPoint](runner.native, selConvertPointFrom, p0, v.native))
			q1 := driverPoint(objc.Send[apple.CGPoint](runner.native, selConvertPointFrom, p1, v.native))
			c, cOK := newSelectionCaret(q0, q1)
			if !cOK {
				return driver.Point{}, false
			}
			return c.mid(), true
		}
		sm, ok0 := caretMid(start, driver.Downstream)
		em, ok1 := caretMid(end, driver.Upstream)
		if !ok0 || !ok1 {
			return
		}
		box, startMid, endMid, ok = u, sm, em, true
	})
	return
}
