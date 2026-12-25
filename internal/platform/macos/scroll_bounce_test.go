//go:build darwin && !ios

package macos

import (
	"testing"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// A trackpad gesture only bounces a view whose content overflows the
// viewport along the gesture's axis.
func TestBounceNeedsOverflowAlongTheGesture(t *testing.T) {
	onMain(func() {
		loadAppKit()
		s := &surface{native: objc.ID(classView).Send(selNew), animator: driver.NewAnimator(nil)}
		defer s.native.Send(selRelease)
		defer func() { s.closed = true }()
		v := s.create(driver.KindScroll, 1)
		defer v.native.Send(selRelease)
		defer delete(views, v.native)
		v.frame = driver.Bounds{Size: driver.Size{Width: 100, Height: 200}}

		v.sc.config.Horizontal = true
		v.sc.content = driver.Size{Width: 100, Height: 1000}
		if v.canBounce(-10, 0) {
			t.Error("a fitting horizontal view bounces sideways")
		}
		if v.canBounce(0, -10) {
			t.Error("a horizontal view bounced a vertical gesture")
		}
		v.sc.content.Width = 300
		if !v.canBounce(-10, 0) {
			t.Error("an overflowing horizontal view did not bounce sideways")
		}
		v.sc.config.Behavior.NoBounces = true
		if v.canBounce(-10, 0) {
			t.Error("NoBounces still bounced")
		}
		v.sc.config.Behavior.NoBounces = false
		v.sc.config.Behavior.NoScroll = true
		if v.canBounce(-10, 0) {
			t.Error("NoScroll still bounced")
		}
		v.sc.config.Behavior.NoScroll = false

		v.sc.config.Horizontal = false
		v.sc.content = driver.Size{Width: 100, Height: 200}
		if v.canBounce(0, -10) {
			t.Error("a fitting vertical view bounces vertically")
		}
		v.sc.config.Refreshable = true
		if !v.canBounce(0, -10) {
			t.Error("a fitting refreshable vertical view did not allow pulling down to refresh")
		}
		if v.canBounce(0, 10) {
			t.Error("a fitting refreshable vertical view bounced upward")
		}
		v.sc.config.Refreshable = false
		v.sc.content.Height = 1000
		if !v.canBounce(0, -10) {
			t.Error("an overflowing vertical view did not bounce vertically")
		}

		v.sc.config.MinZoomScale, v.sc.config.MaxZoomScale = 1, 4
		v.sc.content = driver.Size{Width: 100, Height: 200}
		if v.canBounce(10, 0) || v.canBounce(0, 10) {
			t.Error("a fitting zooming view bounces")
		}
		v.sc.content = driver.Size{Width: 400, Height: 200}
		if !v.canBounce(-10, 0) {
			t.Error("an overflowing zooming view did not bounce sideways")
		}
		if v.canBounce(0, -10) {
			t.Error("a zooming view bounced a vertical gesture that fits")
		}
	})
}
