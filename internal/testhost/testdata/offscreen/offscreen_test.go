//go:build (darwin && !ios) || (linux && !android) || windows

package offscreen_test

import (
	"fmt"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	_ "github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/nsgo-dev/nsgo/ui"
)

func TestMain(m *testing.M) { nsgotest.Main(m) }

// Run with nsgo test -target <macos|windows|linux> -offscreen. A headless
// substitution cannot supply a native desktop window, deliver its click or
// draw its pixels.
func TestOffscreenPress(t *testing.T) {
	var pressed, down atomic.Bool
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		return core.View{TestID: "red", Style: core.Style{
			Width: core.Pt(200), Height: core.Pt(160), Background: core.RGB(0xff0000),
		}, OnPress: func(core.PressEvent) { pressed.Store(true) },
			OnMouseDown: func(core.MouseButtonEvent) { down.Store(true) }}
	}, nsgotest.Size(200, 160))
	checkHidden(t, app)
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
	checkHidden(t, app)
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
	checkHidden(t, app)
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
	want := []string{"child"}
	if runtime.GOOS == "darwin" {
		want = []string{"child", "parent"}
	}
	if !slices.Equal(moves, want) {
		t.Fatalf("overflow moves = %v, want %v", moves, want)
	}
}

// The shell hides the title bar, and its headers are window drag areas. They mount and take presses, but move, zoom or minimize nothing.
func TestOffscreenSidebarShell(t *testing.T) {
	t.Run("plain", func(t *testing.T) { testSidebarShell(t, ui.SidebarShellPlain) })
	t.Run("inset", func(t *testing.T) { testSidebarShell(t, ui.SidebarShellInset) }) // moves the window controls too
}

func testSidebarShell(t *testing.T, variant ui.SidebarShellVariant) {
	var pressed atomic.Int32
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		return ui.SidebarShell{
			Variant: variant,
			Sidebar: []core.Node{core.View{TestID: "red", Style: core.Style{Height: core.Pt(120), Background: core.RGB(0xff0000)}}},
			Header: []core.Node{core.View{TestID: "handle", Style: core.Style{Width: core.Pt(80), Height: core.Pt(20)},
				// The step presses only views that listen, and this one leaves the press to the drag area.
				OnTouch: func(core.TouchEvent) {}}},
			Content: []core.Node{core.View{TestID: "blue", Style: core.Style{Height: core.Pt(120), Background: core.RGB(0x0000ff)},
				OnPress: func(core.PressEvent) { pressed.Add(1) }}},
		}
	}, nsgotest.Size(700, 400))
	before := windowFrame(t, app)
	app.DoublePress("id:handle") // zooms or minimizes a window on screen
	if after := windowFrame(t, app); after != before {
		t.Errorf("the window went from %v to %v", before, after)
	}
	app.Press("id:blue")
	if n := pressed.Load(); n != 1 {
		t.Errorf("the content took %d presses, want 1", n)
	}
	img := app.Capture()
	scale := float64(img.Bounds().Dx()) / 700
	for id, blue := range map[string]bool{"id:red": false, "id:blue": true} {
		f := app.Find(id).WindowFrame()
		x := int(float64(f.Origin.X+f.Size.Width/2) * scale)
		y := int(float64(f.Origin.Y+f.Size.Height/2) * scale)
		if r, _, b, _ := img.At(x, y).RGBA(); (b > r) != blue || max(r, b) < 0xc000 || min(r, b) > 0x4000 {
			t.Errorf("%s at (%d, %d) is red %#x, blue %#x", id, x, y, r, b)
		}
	}
	checkHidden(t, app)
}

// expectedFailure stands in for a test that must fail: Errorf, which the host calls on the main thread, only records, and Fatalf ends the goroutine that runs the test.
type expectedFailure struct {
	testing.TB
	mu              sync.Mutex
	reported, ended string
}

func (e *expectedFailure) Helper() {}
func (e *expectedFailure) Errorf(format string, args ...any) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.reported = fmt.Sprintf(format, args...)
}
func (e *expectedFailure) Fatalf(format string, args ...any) {
	e.mu.Lock()
	e.ended = fmt.Sprintf(format, args...)
	e.mu.Unlock()
	runtime.Goexit()
}

// The host draws nothing after it refuses a text field or an anchored overlay, so the next step must end the test and name it, not capture a blank window or press a view that is not there (#6767).
func TestOffscreenRefusalEndsTheNextStep(t *testing.T) {
	button := core.View{TestID: "button", OnPress: func(core.PressEvent) {},
		Style: core.Style{Width: core.Pt(100), Height: core.Pt(40)}}
	input := func(*core.Scope) core.Node { return core.Input{Placeholder: "field"} }
	overlay := func(*core.Scope) core.Node {
		anchor := &core.Ref{}
		return core.View{Ref: anchor, Style: core.Style{Width: core.Pt(100), Height: core.Pt(20)}, Children: []core.Node{
			core.Overlay{Anchor: anchor, Placement: core.PlaceBottom, Children: []core.Node{core.Text{Content: "menu"}}},
		}}
	}
	for _, c := range []struct {
		name, op string
		refused  func(*core.Scope) core.Node
		next     func(*nsgotest.App)
	}{
		{"input then capture", "ItemCreate input", input, func(app *nsgotest.App) { app.Capture() }},
		{"input then press", "ItemCreate input", input, func(app *nsgotest.App) { app.Press("id:button") }},
		{"anchored overlay then capture", "ItemViewProps BeyondWindow", overlay, func(app *nsgotest.App) { app.Capture() }},
	} {
		t.Run(c.name, func(t *testing.T) {
			tb := &expectedFailure{TB: t}
			started, passed := false, false
			done := make(chan struct{})
			go func() {
				defer close(done)
				app := nsgotest.Start(tb, func(cx *core.Scope) core.Node {
					return core.View{Children: []core.Node{core.Text{Content: "text"}, c.refused(cx), button}}
				}, nsgotest.Size(200, 160))
				started = true
				c.next(app)
				passed = true
			}()
			<-done
			tb.mu.Lock()
			defer tb.mu.Unlock()
			if !started || passed {
				t.Errorf("started %v, step passed %v, want the step after Start to end the test", started, passed)
			}
			if !strings.Contains(tb.reported, c.op) {
				t.Errorf("the host reported %q, want %s", tb.reported, c.op)
			}
			if !strings.Contains(tb.ended, c.op) || !strings.Contains(tb.ended, "-offscreen") {
				t.Errorf("the step ended the test with %q, want %s and -offscreen", tb.ended, c.op)
			}
		})
	}
}

// Unsupported desktop input steps such as keyboard input and secondary clicks
// fail with an explicit -offscreen diagnostic on every desktop target.
func TestOffscreenUnsupportedSteps(t *testing.T) {
	for _, tc := range []struct {
		name string
		step func(*nsgotest.App)
	}{
		{"key", func(app *nsgotest.App) { app.Key("a") }},
		{"right click", func(app *nsgotest.App) { app.RightClick("id:target") }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tb := &expectedFailure{TB: t}
			passed := false
			done := make(chan struct{})
			go func() {
				defer close(done)
				app := nsgotest.Start(tb, func(*core.Scope) core.Node {
					return core.View{
						TestID:        "target",
						Style:         core.Style{Width: core.Pt(120), Height: core.Pt(80), Background: core.RGB(0x208040)},
						OnPress:       func(core.PressEvent) {},
						OnContextMenu: func(core.ContextMenuEvent) {},
					}
				}, nsgotest.Size(200, 160))
				checkHidden(t, app)
				tc.step(app)
				passed = true
			}()
			<-done
			tb.mu.Lock()
			defer tb.mu.Unlock()
			if passed || !strings.Contains(tb.ended, "-offscreen") {
				t.Errorf("passed=%v, ended=%q, want failure naming -offscreen", passed, tb.ended)
			}
		})
	}
}
