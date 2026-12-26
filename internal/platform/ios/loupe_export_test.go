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
