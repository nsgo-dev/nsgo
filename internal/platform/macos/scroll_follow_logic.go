package macos

import (
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

// macScrollFollow adapts apple.ScrollResizeFollow to macOS scroll views, where
// non-zooming views scroll along a single axis while zooming views scroll
// along both axes, and active virtual scrollbar thumb drags keep ownership
// across window-jump ItemScrollTo commands. This file builds on every system,
// so its tests run on any host.
type macScrollFollow struct {
	follow apple.ScrollResizeFollow
	moved  bool
}

func (f *macScrollFollow) active() bool { return f.follow.Active() }

func scrollFollowPoint(p driver.Point, horizontal, zooms bool) driver.Point {
	if zooms {
		return p
	}
	if horizontal {
		return driver.Point{X: p.X}
	}
	return driver.Point{Y: p.Y}
}

func scrollFollowLimits(horizontal, zooms bool, xlo, xhi, ylo, yhi driver.Points) (start, end [2]float64) {
	if zooms {
		return [2]float64{float64(xlo), float64(ylo)}, [2]float64{float64(xhi), float64(yhi)}
	}
	if horizontal {
		return [2]float64{float64(xlo), 0}, [2]float64{float64(xhi), 0}
	}
	return [2]float64{0, float64(ylo)}, [2]float64{0, float64(yhi)}
}

// scrollTo records an ItemScrollTo command on macOS. When draggingVirtual is
// true, follow never activates and any prior follow is flushed so the active
// virtual thumb drag stays uninterrupted. hadMoved reports whether a prior
// follow moved the offset before this command settled it.
func (f *macScrollFollow) scrollTo(
	target driver.Point,
	animated, draggingVirtual, horizontal, zooms bool,
	start, end [2]float64,
	motionActive bool,
	currentSize, targetSize [2]float64,
) (applyTo driver.Point, appliedDelta uint32, active, hadMoved bool) {
	if draggingVirtual {
		motionActive = false
	}
	pt := scrollFollowPoint(target, horizontal, zooms)
	raw, appliedDelta, active := f.follow.ScrollTo(pt, animated, start, end, motionActive, currentSize, targetSize)
	if !active {
		hadMoved = f.moved
		f.moved = false
	}
	return driver.Point{X: driver.Points(raw[0]), Y: driver.Points(raw[1])}, appliedDelta, active, hadMoved
}

// recordMove notes that the offset moved while follow was active, so settling
// follow still reports EventScrollEnd even if the final frame did not change
// the offset further.
func (f *macScrollFollow) recordMove(moved bool) {
	if moved && f.follow.Active() {
		f.moved = true
	}
}

// scrollBy shifts an active follow target along the active scroll axis (or
// both axes when zooming) and absorbs its applied count behind the deferred
// ItemScrollTo.
func (f *macScrollFollow) scrollBy(d driver.Point, horizontal, zooms bool) bool {
	return f.follow.ScrollBy(scrollFollowPoint(d, horizontal, zooms))
}

// step advances an active follow after layout motions step. When userBusy is
// true, follow cancels immediately so user input keeps ownership.
func (f *macScrollFollow) step(
	start, end [2]float64,
	motionActive bool,
	currentSize, targetSize [2]float64,
	userBusy bool,
) (applyTo driver.Point, appliedDelta uint32, active, cancelled, hadMoved bool) {
	if !f.follow.Active() {
		return driver.Point{}, 0, false, false, false
	}
	if userBusy {
		return driver.Point{}, f.cancel(), false, true, false
	}
	raw, appliedDelta, active := f.follow.Step(start, end, motionActive, currentSize, targetSize)
	if !active {
		hadMoved = f.moved
		f.moved = false
	}
	return driver.Point{X: driver.Points(raw[0]), Y: driver.Points(raw[1])}, appliedDelta, active, false, hadMoved
}

// cancel aborts any active follow and returns the deferred command count to
// flush into scrollState.applied.
func (f *macScrollFollow) cancel() uint32 {
	f.moved = false
	return f.follow.Cancel()
}
