//go:build ios && !tvos && nsgotest

package ios

import (
	"time"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

// SheetTouchStateForTest describes the topmost presented sheet controller.
type SheetTouchStateForTest struct {
	Presented           bool
	ModalInPresentation bool
	OriginY             float64
}

// SheetStateForTest inspects the topmost presented NsgoSheetController on the main thread.
func SheetStateForTest() SheetTouchStateForTest {
	var st SheetTouchStateForTest
	onMainSync(func() {
		if runner == nil {
			return
		}
		for ctrl, v := range sheets {
			if v == nil || v.surface != runner || v.sheet == nil || v.sheet.gone {
				continue
			}
			view := ctrl.Send(sel("view"))
			if view == 0 || view.Send(sel("window")) == 0 {
				continue
			}
			origin := objc.Send[apple.CGPoint](view, sel("convertPoint:toView:"), apple.CGPoint{}, objc.ID(0))
			st = SheetTouchStateForTest{
				Presented:           true,
				ModalInPresentation: objc.Send[bool](ctrl, sel("isModalInPresentation")),
				OriginY:             origin.Y,
			}
			break
		}
	})
	return st
}

// WindowPointForTest converts a local point in view id into window coordinates.
func WindowPointForTest(id driver.NodeID, local driver.Point) (driver.Point, bool) {
	var out driver.Point
	var ok bool
	onMainSync(func() {
		if runner == nil || int(id) >= len(runner.views) || runner.views[id] == nil {
			return
		}
		native := runner.views[id].native
		if native == 0 || native.Send(sel("window")) == 0 {
			return
		}
		p := objc.Send[apple.CGPoint](native, sel("convertPoint:toView:"),
			apple.CGPoint{X: float64(local.X), Y: float64(local.Y)}, objc.ID(0))
		out = driver.Point{X: driver.Points(p.X), Y: driver.Points(p.Y)}
		ok = true
	})
	return out, ok
}

// NativePressWindowForTest sends a real simulator HID press at window coordinates at for hold.
func NativePressWindowForTest(at driver.Point, hold time.Duration) error {
	if err := loadHID(); err != nil {
		return err
	}
	var w objc.ID
	onMainSync(func() {
		if runner != nil {
			w = runner.window
		}
	})
	if w == 0 {
		return nil
	}
	touch(w, at, down)
	time.Sleep(hold)
	touch(w, at, up)
	return nil
}

// NativeDragWindowForTest sends a real simulator HID finger drag along path in window coordinates.
func NativeDragWindowForTest(path []driver.Point, hold time.Duration) error {
	if err := loadHID(); err != nil {
		return err
	}
	var w objc.ID
	onMainSync(func() {
		if runner != nil {
			w = runner.window
		}
	})
	if w == 0 || len(path) == 0 {
		return nil
	}
	fingerAlong(w, path, hold)
	return nil
}

// NativeSwipeWindowForTest sends a real simulator HID swipe without pausing before lifting,
// matching a natural downward swipe that triggers UIKit pageSheet pull-to-dismiss when unblocked.
func NativeSwipeWindowForTest(from, to driver.Point) error {
	if err := loadHID(); err != nil {
		return err
	}
	var w objc.ID
	onMainSync(func() {
		if runner != nil {
			w = runner.window
		}
	})
	if w == 0 {
		return nil
	}
	touch(w, from, down)
	time.Sleep(32 * time.Millisecond)
	const steps = 16
	for i := 1; i <= steps; i++ {
		f := driver.Points(i) / driver.Points(steps)
		touch(w, driver.Point{
			X: from.X + (to.X-from.X)*f,
			Y: from.Y + (to.Y-from.Y)*f,
		}, move)
		time.Sleep(12 * time.Millisecond)
	}
	touch(w, to, up)
	return nil
}
