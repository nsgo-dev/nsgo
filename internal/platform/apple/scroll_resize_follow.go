package apple

import "github.com/nsgo-dev/nsgo/internal/driver"

// ScrollResizeFollow carries an unclamped non-animated ItemScrollTo across a shrinking layout motion. While a scroll view's frame is still animating smaller, scroll limits clamp to the in-flight frame; holding the requested target until the viewport reaches it lets a list pinned to its end track a shrinking viewport frame by frame instead of stopping at the old end. This file builds on every system, so its tests run on any host.
type ScrollResizeFollow struct {
	active  bool
	target  [2]float64
	pending uint32
}

// Active reports whether follow is tracking a deferred ItemScrollTo across a shrinking layout motion.
func (f *ScrollResizeFollow) Active() bool { return f.active }

func clampScrollTarget(target, start, end [2]float64) [2]float64 {
	return [2]float64{
		min(max(target[0], start[0]), end[0]),
		min(max(target[1], start[1]), end[1]),
	}
}

func scrollMotionShrinking(motionActive bool, currentSize, targetSize [2]float64) (x, y bool) {
	if !motionActive {
		return false, false
	}
	return targetSize[0] < currentSize[0], targetSize[1] < currentSize[1]
}

// ScrollTo records an ItemScrollTo command. It returns the immediate clamped offset, how many commands to add to scrollState.applied right away, and whether follow stays active to finish on later motion frames.
func (f *ScrollResizeFollow) ScrollTo(
	target driver.Point,
	animated bool,
	start, end [2]float64,
	motionActive bool,
	currentSize, targetSize [2]float64,
) (applyTo [2]float64, appliedDelta uint32, active bool) {
	t := [2]float64{float64(target.X), float64(target.Y)}
	applyTo = clampScrollTarget(t, start, end)
	shrinkX, shrinkY := scrollMotionShrinking(motionActive, currentSize, targetSize)
	if !animated && ((shrinkX && t[0] > end[0]) || (shrinkY && t[1] > end[1])) {
		f.active = true
		f.target = t
		f.pending++
		return applyTo, 0, true
	}
	appliedDelta = f.pending + 1
	*f = ScrollResizeFollow{}
	return applyTo, appliedDelta, false
}

// ScrollBy shifts an active follow target by d and defers its applied count behind the pending ItemScrollTo so scroll tracking stays ordered. It reports whether follow absorbed the applied count.
func (f *ScrollResizeFollow) ScrollBy(d driver.Point) bool {
	if !f.active {
		return false
	}
	f.target[0] += float64(d.X)
	f.target[1] += float64(d.Y)
	f.pending++
	return true
}

// Step advances an active follow after the layout motion steps. It returns the clamped offset for this frame, any settled command count to add to scrollState.applied, and whether follow stays active.
func (f *ScrollResizeFollow) Step(
	start, end [2]float64,
	motionActive bool,
	currentSize, targetSize [2]float64,
) (applyTo [2]float64, appliedDelta uint32, active bool) {
	if !f.active {
		return [2]float64{}, 0, false
	}
	applyTo = clampScrollTarget(f.target, start, end)
	shrinkX, shrinkY := scrollMotionShrinking(motionActive, currentSize, targetSize)
	if (shrinkX && f.target[0] > end[0]) || (shrinkY && f.target[1] > end[1]) {
		return applyTo, 0, true
	}
	appliedDelta = f.pending
	*f = ScrollResizeFollow{}
	return applyTo, appliedDelta, false
}

// Cancel aborts any active follow and returns the deferred command count to flush into scrollState.applied.
func (f *ScrollResizeFollow) Cancel() uint32 {
	if !f.active {
		return 0
	}
	n := f.pending
	*f = ScrollResizeFollow{}
	return n
}
