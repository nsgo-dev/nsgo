package ios

import "github.com/nsgo-dev/nsgo/internal/driver"

// This file builds on every system so tests check standalone window launch
// backdrop transitions on any host without UIKit.

// whiteBackdrop is opaque white, keeping unstyled default black text readable
// once the app mounts without an opaque root background of its own.
const whiteBackdrop driver.Color = 0xffffffff

// windowBackdropState tracks the standalone window's background color from the
// launch screen's color through the app's settled root view backdrops.
type windowBackdropState struct {
	hasBackdrop bool
	color       driver.Color
}

// showsLaunchColor reports whether the window still shows the launch screen's
// color (the app has not yet settled a backdrop).
func (b *windowBackdropState) showsLaunchColor() bool {
	return !b.hasBackdrop
}

// resolve computes the next standalone window backdrop color after a commit or
// animation settle. While the window still shows the launch screen's color and
// no opaque root backdrop is ready (nothing mounted yet, or the initial root
// view is still animating in), it keeps the launch screen's color so dark
// launches do not flash white. Once a frame settles without an opaque
// background, it transitions to whiteBackdrop so unstyled text stays readable.
func (b *windowBackdropState) resolve(mounted, waiting bool, color driver.Color) (driver.Color, bool) {
	if color == 0 && (waiting || !mounted) && b.showsLaunchColor() {
		return 0, false
	}
	next := color
	if next == 0 {
		next = whiteBackdrop
	}
	if b.hasBackdrop && b.color == next {
		return next, false
	}
	b.hasBackdrop = true
	b.color = next
	return next, true
}

// opaqueRootBackdrop returns bg when a visible, opaque view covers viewport,
// or 0 otherwise.
func opaqueRootBackdrop(bg driver.Color, opacity float32, hidden bool, frame, viewport driver.Bounds) driver.Color {
	if hidden || opacity < 1 || bg&0xff != 0xff {
		return 0
	}
	if viewport.Size.Width <= 0 || viewport.Size.Height <= 0 {
		return 0
	}
	const eps driver.Points = 0.5
	if frame.Origin.X > eps || frame.Origin.Y > eps ||
		frame.Origin.X+frame.Size.Width < viewport.Size.Width-eps ||
		frame.Origin.Y+frame.Size.Height < viewport.Size.Height-eps {
		return 0
	}
	return bg
}

// paintsBackground reports whether st draws anything behind a view's
// children, see-through or not.
func paintsBackground(st *driver.ViewStyle) bool {
	return st.Background&0xff != 0 || st.Effects != nil && (len(st.Effects.Gradients) > 0 || len(st.Effects.BackdropFilters) > 0)
}
