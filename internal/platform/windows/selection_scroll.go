//go:build windows

package windows

import (
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/textselect"
)

// selectionAutoScroll belongs to one press. Keep its original view so an area
// around several scroll views follows the one where the drag began.
type selectionAutoScroll struct {
	source  *view
	point   driver.Point
	ticking bool
}

func (w *window) autoScrollSelection(p driver.Point) {
	s := w.selectionAutoScroll
	if s == nil {
		return
	}
	s.point = p
	if s.ticking {
		return
	}
	if v, _ := w.selectionScrollTarget(s.source, p, frameInterval); v == nil {
		return
	}
	s.ticking = true
	last := time.Now()
	w.onFrame(func(now time.Time) bool {
		sl := w.textSelection
		if w.destroying || w.selectionAutoScroll != s || sl == nil || !sl.Dragging {
			s.ticking = false
			return false
		}
		dt := min(now.Sub(last), textselect.AutoScrollMaxDelta)
		last = now
		if dt <= 0 {
			return true
		}
		v, to := w.selectionScrollTarget(s.source, s.point, dt)
		if v == nil {
			s.ticking = false
			return false
		}
		w.interruptScroll(v)
		if w.scrollTo(v, to) {
			w.showBar(v)
		}
		// The pointer stayed put, but the text underneath it moved.
		w.listSelection()
		sl.Model.Drag(sl, s.point)
		w.showSelection()
		return true
	})
}

func (w *window) selectionScrollTree() textselect.ScrollTree[*view] {
	return textselect.ScrollTree[*view]{
		Parent:        func(v *view) (*view, bool) { return v.parent, v.parent != nil },
		Deleted:       func(v *view) bool { return v.deleted },
		IsScroll:      func(v *view) bool { return v.kind == driver.KindScroll },
		Style:         func(v *view) *driver.ViewStyle { return v.viewStyle() },
		Config:        func(v *view) *driver.ScrollConfig { return v.scrollConfig() },
		Offset:        func(v *view) driver.Point { return v.offset },
		ClampOffset:   func(v *view, offset driver.Point) driver.Point { return v.clampOffset(offset, false) },
		SurfaceBounds: w.surfaceBounds,
	}
}

// selectionScrollTarget chooses the innermost ancestor that can move toward
// the pointer. A clipped inner view uses its visible port, and an exhausted
// one leaves an outer scroll view a chance to move at its own edge.
func (w *window) selectionScrollTarget(source *view, p driver.Point, dt time.Duration) (*view, driver.Point) {
	return w.selectionScrollTree().ScrollTarget(source, p, dt)
}

// selectionScrollPort clips the viewport to the window and clipping ancestors.
// Its coordinates match the surface-space text boxes used by listSelection.
func (w *window) selectionScrollPort(v *view) (rectF, bool) {
	port, ok := w.selectionScrollTree().ScrollPort(v)
	return rectF{float32(port.Left), float32(port.Top), float32(port.Right), float32(port.Bottom)}, ok
}
