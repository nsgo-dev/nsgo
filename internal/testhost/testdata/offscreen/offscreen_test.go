//go:build darwin && !ios

package offscreen_test

import (
	"slices"
	"sync/atomic"
	"testing"

	"github.com/ebitengine/purego/objc"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"

	_ "github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestMain(m *testing.M) { nsgotest.Main(m) }

// Run with nsgo test -target macos -offscreen. A headless substitution
// cannot supply a native NSWindow, deliver its click or draw its pixels.
func TestOffscreenPress(t *testing.T) {
	var pressed, down atomic.Bool
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		return core.View{TestID: "red", Style: core.Style{
			Width: core.Pt(200), Height: core.Pt(160), Background: core.RGB(0xff0000),
		}, OnPress: func(core.PressEvent) { pressed.Store(true) },
			OnMouseDown: func(core.MouseButtonEvent) { down.Store(true) }}
	}, nsgotest.Size(200, 160))
	checkHidden(t)
	app.Press("id:red")
	if !pressed.Load() {
		t.Fatal("the native view did not receive the press")
	}
	if !down.Load() {
		t.Error("the surface's event monitor did not see the mouse down")
	}
	img := app.Capture()
	b := img.Bounds()
	if r, g, blue, _ := img.At(b.Dx()/2, b.Dy()/2).RGBA(); r < 0xc000 || g > 0x4000 || blue > 0x4000 {
		t.Errorf("center pixel = (%d, %d, %d), want red", r, g, blue)
	}
	checkHidden(t)
}

func checkHidden(t *testing.T) {
	t.Helper()
	apple.OnMainSync(func() {
		app := ffi.GetID(objc.ID(apple.Class("NSApplication")), apple.Sel("sharedApplication"))
		const accessory = 1
		if ffi.GetInt(app, apple.Sel("activationPolicy")) != accessory {
			t.Error("offscreen host can appear in the Dock")
		}
		if ffi.GetBool(app, apple.Sel("isActive")) || ffi.GetID(app, apple.Sel("keyWindow")) != 0 {
			t.Error("offscreen host took focus")
		}
		windows := ffi.GetID(app, apple.Sel("windows"))
		found := false
		for i := range ffi.GetUint(windows, apple.Sel("count")) {
			w := ffi.GetIDOfUint(windows, apple.Sel("objectAtIndex:"), i)
			if ffi.GetBool(w, apple.Sel("isVisible")) {
				t.Error("offscreen host showed a window")
			}
			if ffi.GetBoolOfClass(w, apple.Sel("isKindOfClass:"), apple.Class("NsgoWindow")) {
				found = true
			}
		}
		if !found {
			t.Error("no native NSGo window")
		}
	})
}

// A press moves the same pointer as Hover. Entering one view by a press
// must also leave it on HoverOut, even without a preceding Hover.
func TestOffscreenPointerSequence(t *testing.T) {
	var moves []string
	var enter, leave, down, up, outside int
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		return core.View{Style: core.Style{Width: core.Pt(300), Height: core.Pt(150)},
			OnMouseMove: func(core.MouseEvent) { moves = append(moves, "parent") },
			Children: []core.Node{
				core.Overlay{Style: core.Style{Left: core.Pt(180), Top: core.Pt(10), Width: core.Pt(80), Height: core.Pt(50)},
					OnPressOutside: func(core.Point) { outside++ },
					Children:       []core.Node{core.View{TestID: "other", Style: core.Style{FlexGrow: 1}, OnPress: func(core.PressEvent) {}}}},
				core.View{TestID: "button", Style: core.Style{Width: core.Pt(100), Height: core.Pt(50)},
					OnMouseEnter: func(core.MouseEvent) { enter++ },
					OnMouseLeave: func(core.MouseEvent) { leave++ },
					OnMouseMove: func(e core.MouseEvent) {
						if e.Modifiers.Shift {
							moves = append(moves, "shift")
						} else {
							moves = append(moves, "button")
						}
					},
					OnMouseDown: func(core.MouseButtonEvent) { down++ },
					OnMouseUp:   func(core.MouseButtonEvent) { up++ },
					OnPress:     func(core.PressEvent) {},
				},
			}}
	}, nsgotest.Size(300, 150))
	app.PressWith("id:button", core.Modifiers{Shift: true})
	app.HoverOut()
	if enter != 1 || leave != 1 || down != 1 || up != 1 || outside != 1 {
		t.Errorf("enter=%d leave=%d down=%d up=%d outside=%d, want one of each", enter, leave, down, up, outside)
	}
	if !slices.Equal(moves, []string{"shift", "parent"}) {
		t.Errorf("press moves = %v, want [shift parent]", moves)
	}
	app.Hover("id:button")
	app.Press("id:other")
	moves = nil
	app.Hover("id:button")
	app.HoverOut()
	if enter != 3 || leave != 3 || !slices.Equal(moves, []string{"button", "parent"}) {
		t.Errorf("return after press elsewhere: enter=%d leave=%d moves=%v, want 3, 3, [button parent]", enter, leave, moves)
	}
	checkHidden(t)
}

// A move outside the parent's bounds would normally be synthesized by
// the surface as well as sent to the hit path by the offscreen host.
func TestOffscreenOverflowMove(t *testing.T) {
	var moves []string
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		return core.View{Style: core.Style{Width: core.Pt(280), Height: core.Pt(180)}, Children: []core.Node{
			core.View{Style: core.Style{Width: core.Pt(80), Height: core.Pt(40), Overflow: core.Visible},
				OnMouseMove: func(core.MouseEvent) { moves = append(moves, "parent") },
				Children: []core.Node{
					core.View{TestID: "child", Style: core.Style{Width: core.Pt(80), Height: core.Pt(40), Transform: core.Transform{TranslateX: 120}},
						OnPress:     func(core.PressEvent) {},
						OnMouseMove: func(core.MouseEvent) { moves = append(moves, "child") }},
				}},
		}}
	}, nsgotest.Size(280, 180))
	app.Press("id:child")
	if !slices.Equal(moves, []string{"child", "parent"}) {
		t.Fatalf("overflow moves = %v, want [child parent]", moves)
	}
}
