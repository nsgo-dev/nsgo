package tui

import (
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// styleOf is v's style with its animated values in place: opacity, which
// hides it below 0.03, its colors and its translation, which moves it by
// whole cells as it draws.
func (t *tree) styleOf(v *view) driver.ViewStyle {
	if vals, ok := t.animator.Values(v.id); ok {
		return vals.Apply(*v.viewStyle())
	}
	return *v.viewStyle()
}

// textColor is the animated color of v's text, if any.
func (t *tree) textColor(v *view) (driver.Color, bool) {
	vals, ok := t.animator.Values(v.id)
	if !ok || !vals.Has(driver.PropTextColor) {
		return 0, false
	}
	return vals.TextColor, true
}

// step moves the animations to now, a monotonic time, and reports whether
// they go on, for the next frame.
func (t *tree) step(now time.Duration) bool {
	t.animator.Step(now)
	t.animator.ChangedCanvases(func(id driver.NodeID) {
		if v := t.views[id]; v != nil {
			v.dots = nil
		}
	})
	t.animator.ChangedNatives(func(id driver.NodeID, b driver.NativeBinding, num float64, col driver.Color) {
		if v := t.views[id]; v != nil && v.native != nil && v.native.comp != nil {
			driver.SetAnimatedProp(v.native.comp, b, num, col)
		}
	})
	return t.animator.Running()
}
