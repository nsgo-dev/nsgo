//go:build android && nsgotest

package android

import (
	"encoding/json"
	"math"
	"sync/atomic"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/testhost"
)

func keyboardField() core.Node {
	return core.Input{TestID: "field", AutoFocus: true, Style: core.Style{Height: core.Pt(48)}}
}

func keyboardEnd() core.Node {
	return core.View{TestID: "end", Style: core.Style{Height: core.Pt(20), Background: core.RGB(0x3366cc)}}
}

// keyboardRowType keeps the last row from recycling another.
func keyboardRowType(row int) any { return row == 59 }

func keyboardRow(_ *core.Scope, r core.ListRow) core.Node {
	if r.Index() == 59 {
		return keyboardEnd()
	}
	return core.View{Style: core.Style{Height: core.Pt(40)}}
}

var fillStyle = core.Style{FlexGrow: 1, FlexBasis: core.Pt(0)}

// The runtime adds what the keyboard covers to the end of the scroll view around the focused field, so the end the core asks for has to count it: short of that, ScrollToEnd leaves the last row behind the keyboard.
func TestScrollToEndStopsAboveKeyboard(t *testing.T) {
	testScrollToEndAboveKeyboard(t, false, func(ref, _ *core.Ref) core.Node {
		return core.Scroll{Ref: ref, Style: fillStyle, Children: []core.Node{
			keyboardField(), core.View{Style: core.Style{Height: core.Pt(2000)}}, keyboardEnd(),
		}}
	})
}

func TestListScrollToEndStopsAboveKeyboard(t *testing.T) {
	testScrollToEndAboveKeyboard(t, false, func(ref, _ *core.Ref) core.Node {
		return core.List{Ref: ref, Style: fillStyle, Header: keyboardField(), Count: func() int { return 60 }, EstimatedSize: 25, RowType: keyboardRowType, Row: keyboardRow}
	})
}

func TestParentViewportListScrollToEndStopsAboveKeyboard(t *testing.T) {
	testScrollToEndAboveKeyboard(t, true, func(ref, view *core.Ref) core.Node {
		return core.Scroll{Ref: view, Style: fillStyle, Children: []core.Node{
			keyboardField(),
			core.List{Ref: ref, Viewport: core.ListViewportParent, Count: func() int { return 60 }, EstimatedSize: 40, RowType: keyboardRowType, Row: keyboardRow},
		}}
	})
}

// testScrollToEndAboveKeyboard shows page, with ref on what scrolls to its end and, when that is in its parent's viewport, view on the parent.
func testScrollToEndAboveKeyboard(t *testing.T, parent bool, page func(ref, view *core.Ref) core.Node) {
	t.Helper()
	var ref, view core.Ref
	var covered, height atomic.Uint64
	var post func(func())
	var dismiss func()
	live, err := testhost.Current().Open(func(cx *core.Scope) core.Node {
		post, dismiss = cx.Post, cx.DismissKeyboard
		cx.Effect(func() { covered.Store(math.Float64bits(float64(cx.Env().KeyboardHeight()))) })
		cx.Effect(func() { height.Store(math.Float64bits(float64(cx.Env().Window().Height))) })
		return core.View{Style: core.Style{FlexGrow: 1}, Children: []core.Node{page(&ref, &view)}}
	}, testhost.Options{})
	if err != nil {
		t.Fatal(err)
	}
	s := live.(*testSurface)
	keyboard := func() float64 { return math.Float64frombits(covered.Load()) }
	if !waitKeyboard(func() bool { return keyboard() > 0 }) {
		t.Skip("the device shows no keyboard")
	}
	var bottom float64
	endsAt := func(what string, want func() float64) {
		t.Helper()
		if !waitKeyboard(func() bool {
			data, err := s.ask(map[string]any{"op": "view-metrics", "testID": "end"})
			if err != nil {
				t.Fatal(err)
			}
			var boxes []struct{ Y, Height float64 }
			if err := json.Unmarshal([]byte(data), &boxes); err != nil {
				t.Fatal(err)
			}
			bottom = math.NaN()
			if len(boxes) == 1 {
				bottom = boxes[0].Y + boxes[0].Height
			}
			return math.Abs(bottom-want()) <= 1
		}) {
			t.Errorf("%s, the last row ends at %v, want %v", what, bottom, want())
		}
	}
	aboveKeyboard := func() float64 { return math.Float64frombits(height.Load()) - keyboard() }
	scroller := &ref
	if parent {
		scroller = &view
	}
	for _, animated := range []bool{false, true} {
		post(func() { scroller.ScrollTo(core.Point{}, false) })
		s.Sync()
		post(func() { ref.ScrollToEnd(animated) })
		endsAt("scrolled to the end", aboveKeyboard)
	}
	// The platform holds the furthest scroll, as it does a drag, to the same place.
	post(func() { scroller.ScrollTo(core.Point{}, false) })
	s.Sync()
	post(func() { scroller.ScrollTo(core.Point{Y: 100000}, false) })
	s.Sync()
	endsAt("scrolled as far as it goes", aboveKeyboard)
	post(dismiss)
	if !waitKeyboard(func() bool { return keyboard() == 0 }) {
		t.Fatal("the keyboard stayed up")
	}
	post(func() { scroller.ScrollTo(core.Point{}, false) })
	s.Sync()
	post(func() { ref.ScrollToEnd(false) })
	endsAt("scrolled to the end without the keyboard", aboveKeyboard)
}
