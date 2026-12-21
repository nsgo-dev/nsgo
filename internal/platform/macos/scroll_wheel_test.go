//go:build darwin && !ios

package macos

import (
	"testing"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
	"github.com/nsgo-dev/nsgo/internal/platform/scrollbar"
)

// TestPhaselessMouseWheelMovesDirectly verifies that phaseless mouse-wheel
// events in a macOS scroll view — both discrete line turns and precise
// pixel-delta streams — move the offset directly without artificial easing,
// matching AppKit's native scroll feel, and settle once idle.
func TestPhaselessMouseWheelMovesDirectly(t *testing.T) {
	onMain(func() {
		loadAppKit()
		loadTestScrollCG()
		window := ffi.GetIDOfRectUintUintBool(ffi.GetID(objc.ID(apple.Class("NSWindow")), selAlloc), sel("initWithContentRect:styleMask:backing:defer:"), apple.Rect(40, 40, 100, 200), uint(0), uint(2), false)
		ffi.SendBool(window, sel("setReleasedWhenClosed:"), false)
		s := &surface{native: ffi.GetID(objc.ID(classView), selNew), animator: driver.NewAnimator(nil)}
		ffi.SendID(window, sel("setContentView:"), s.native)
		defer func() {
			ffi.Send(window, sel("close"))
			ffi.Send(window, selRelease)
			ffi.Send(s.native, selRelease)
		}()
		defer func() { s.closed = true }() // what the moves put off stays undone
		v := s.create(driver.KindScroll, 1)
		defer ffi.Send(v.native, selRelease)
		defer delete(views, v.native)
		ffi.SendID(s.native, selAddSubview, v.native)
		s.views = []*view{nil, v}
		s.wheels.chain = []*view{v}
		v.frame = driver.Bounds{Size: driver.Size{Width: 100, Height: 200}}
		v.sc.content = driver.Size{Width: 100, Height: 2000}
		v.sc.ticking = true // the test steps the frames
		v.moveTo(300)

		makePhaseless := func(dy int32, continuous bool) objc.ID {
			const unitPixel, unitLine = 0, 1
			const fieldContinuous = 88
			unit := uint32(unitLine)
			if continuous {
				unit = unitPixel
			}
			cg := ffi.CGEventCreateScrollWheelEvent2(0, unit, 2, dy, 0, 0)
			defer apple.Release(cg)
			if continuous {
				ffi.CGEventSetIntegerValueField(cg, fieldContinuous, 1)
			}
			return ffi.GetIDOfUintptr(objc.ID(apple.Class("NSEvent")), sel("eventWithCGEvent:"), cg)
		}

		// Precise pixel-delta events (negative CG dy scrolls down) move directly.
		for _, step := range []struct {
			dy   int32
			want driver.Points
		}{
			{-12, 312},
			{-10, 322},
			{6, 316},
		} {
			ev := makePhaseless(step.dy, true)
			if !ffi.GetBool(ev, sel("hasPreciseScrollingDeltas")) {
				t.Fatal("pixel scroll event reported hasPreciseScrollingDeltas = false")
			}
			if !s.wheelEvent(ev) {
				t.Fatalf("wheelEvent(precise dy=%d) = false, want true", step.dy)
			}
			if p := v.sc.phase; v.pos() != step.want || p.kind != wheeling || p.duration != 0 {
				t.Fatalf("after precise dy=%d: offset %v, phase %+v; want %v direct (duration 0)", step.dy, v.pos(), p, step.want)
			}
		}

		// Discrete line turns also move directly (40 pt per line) without easing.
		for _, step := range []struct {
			dy   int32
			want driver.Points
		}{
			{-1, 356},
			{-2, 436},
			{1, 396},
		} {
			ev := makePhaseless(step.dy, false)
			if ffi.GetBool(ev, sel("hasPreciseScrollingDeltas")) {
				t.Fatal("line scroll event reported hasPreciseScrollingDeltas = true")
			}
			if !s.wheelEvent(ev) {
				t.Fatalf("wheelEvent(line dy=%d) = false, want true", step.dy)
			}
			if p := v.sc.phase; v.pos() != step.want || p.kind != wheeling || p.duration != 0 {
				t.Fatalf("after line dy=%d: offset %v, phase %+v; want %v direct (duration 0)", step.dy, v.pos(), p, step.want)
			}
		}

		last := v.sc.phase.last
		v.tickScroll(last + scrollbar.WheelIdle/2)
		if v.pos() != 396 || v.sc.phase.kind != wheeling {
			t.Fatalf("drifted before idle: offset %v, phase %v; want 396 still wheeling", v.pos(), v.sc.phase.kind)
		}
		v.tickScroll(last + scrollbar.WheelIdle + 1)
		if v.pos() != 396 || v.sc.phase.kind != atRest {
			t.Fatalf("after wheel idle: offset %v, phase %v; want 396 atRest", v.pos(), v.sc.phase.kind)
		}
	})
}
