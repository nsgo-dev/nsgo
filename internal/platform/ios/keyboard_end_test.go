//go:build ios && nsgotest

package ios_test

import (
	"math"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/platform/ios"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

var (
	keyboardFill  = core.Style{FlexGrow: 1, FlexBasis: core.Pt(0)}
	keyboardField = core.Input{TestID: "field", Style: core.Style{Height: core.Pt(48)}}
	keyboardEnd   = core.View{TestID: "end", Style: core.Style{Height: core.Pt(20), Background: core.RGB(0x3366cc)}}
)

// keyboardRowType keeps the last row from recycling another.
func keyboardRowType(row int) any { return row == 59 }

func keyboardRow(_ *core.Scope, r core.ListRow) core.Node {
	if r.Index() == 59 {
		return keyboardEnd
	}
	return core.View{Style: core.Style{Height: core.Pt(40)}}
}

// The keyboard adds to the content inset of the scroll view around the focused input, so the end the core asks for has to count it: short of that, ScrollToEnd leaves the last row behind the keyboard.
func TestScrollToEndStopsAboveKeyboard(t *testing.T) {
	testScrollToEndAboveKeyboard(t, false, func(ref, _ *core.Ref) core.Node {
		return core.Scroll{Ref: ref, Style: keyboardFill, Children: []core.Node{
			keyboardField, core.View{Style: core.Style{Height: core.Pt(2000)}}, keyboardEnd,
		}}
	})
}

func TestListScrollToEndStopsAboveKeyboard(t *testing.T) {
	testScrollToEndAboveKeyboard(t, false, func(ref, _ *core.Ref) core.Node {
		return core.List{Ref: ref, Style: keyboardFill, Header: keyboardField, Count: func() int { return 60 }, EstimatedSize: 25, RowType: keyboardRowType, Row: keyboardRow}
	})
}

func TestParentViewportListScrollToEndStopsAboveKeyboard(t *testing.T) {
	testScrollToEndAboveKeyboard(t, true, func(ref, view *core.Ref) core.Node {
		return core.Scroll{Ref: view, Style: keyboardFill, Children: []core.Node{
			keyboardField,
			core.List{Ref: ref, Viewport: core.ListViewportParent, Count: func() int { return 60 }, EstimatedSize: 40, RowType: keyboardRowType, Row: keyboardRow},
		}}
	})
}

// testScrollToEndAboveKeyboard shows page, with ref on what scrolls to its end and, when that is in its parent's viewport, view on the parent.
func testScrollToEndAboveKeyboard(t *testing.T, parent bool, page func(ref, view *core.Ref) core.Node) {
	t.Helper()
	var ref, view core.Ref
	var covered, height atomic.Uint32
	var dismiss func()
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		dismiss = cx.DismissKeyboard
		cx.Effect(func() { covered.Store(math.Float32bits(float32(cx.Env().KeyboardHeight()))) })
		cx.Effect(func() { height.Store(math.Float32bits(float32(cx.Env().Window().Height))) })
		return core.View{Style: core.Style{FlexGrow: 1}, Children: []core.Node{page(&ref, &view)}}
	})
	app.WaitFor("id:field", 5*time.Second)
	keyboard := func() float32 { return math.Float32frombits(covered.Load()) }
	within := func(done func() bool) bool {
		for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
			if app.Settle(); done() {
				return true
			}
		}
		return false
	}
	app.Press("id:field")
	if !within(func() bool { return keyboard() > 0 }) {
		t.Skip("the simulator shows no software keyboard")
	}
	endsAboveKeyboard := func(what string) {
		t.Helper()
		var bottom, want float32
		if !within(func() bool {
			b, ok := ios.ViewBoundsForTest("end")
			bottom, want = float32(b.Origin.Y+b.Size.Height), math.Float32frombits(height.Load())-keyboard()
			return ok && math.Abs(float64(bottom-want)) <= 1
		}) {
			t.Errorf("%s, the last row ends at %v, want %v", what, bottom, want)
		}
	}
	scroller := &ref
	if parent {
		scroller = &view
	}
	top := func() {
		app.Post(func() { scroller.ScrollTo(core.Point{}, false) })
		app.Settle()
	}
	for _, animated := range []bool{false, true} {
		top()
		app.Post(func() { ref.ScrollToEnd(animated) })
		endsAboveKeyboard("scrolled to the end")
	}
	// UIKit holds the furthest scroll, as it does a drag, to the same place.
	top()
	app.Post(func() { scroller.ScrollTo(core.Point{Y: 100000}, false) })
	endsAboveKeyboard("scrolled as far as it goes")
	app.Post(dismiss)
	if !within(func() bool { return keyboard() == 0 }) {
		t.Fatal("the keyboard stayed up")
	}
	top()
	app.Post(func() { ref.ScrollToEnd(false) })
	endsAboveKeyboard("scrolled to the end without the keyboard")
}
