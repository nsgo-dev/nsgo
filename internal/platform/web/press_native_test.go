//go:build js && wasm && nsgotest

package web

import (
	"fmt"
	"strings"
	"syscall/js"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
)

const pageHTML = "<body style='background:#eee'>page</body>"

// pans is a view that logs the pans it hears.
func (p *probe) pans(st core.Style) core.Node {
	return core.View{Style: st, OnPan: func(e core.PanEvent) {
		if e.Phase != core.GestureChanged {
			p.add("pan%d", e.Phase)
		}
	}}
}

// touches is a view that logs the touches it hears, moves aside.
func (p *probe) touches(st core.Style) core.View {
	return core.View{Style: st, OnTouch: func(e core.TouchEvent) {
		if e.Phase != core.TouchMove {
			p.add("touch%d", e.Phase)
		}
	}}
}

// A pointer let go outside the app's element is up: the next drag is the first again.
func TestReleaseOutsideTheHost(t *testing.T) {
	p := newProbe(t, func(p *probe, _ *core.Scope) core.Node {
		return stage(p.pans(boxStyle(0, 0, 150, 150)), p.touches(boxStyle(200, 200, 100, 100)), p.presses("b", boxStyle(0, 200, 100, 100)))
	})
	p.path("drag", 20, 20, 100, 100)
	pan := p.take()
	if pan == "" {
		t.Fatal("no pan")
	}
	p.path("drag", 160, 100, 320, 320)
	p.take()
	p.path("drag", 20, 20, 100, 100)
	p.want("a pan after a release outside", pan)
	if n := len(p.s.gestures.pointers); n != 0 {
		t.Errorf("%d pointers still down", n)
	}
	for range 2 {
		p.path("drag", 250, 250, 320, 320)
		p.want("a touch let go outside", "touch1 touch3")
	}
	p.path("drag", 50, 296, 50, 303)
	p.want("a press let go outside", "down-b up-b")
}

// The browser drags no selection out of a view that follows the drag, which would cancel its pointer.
func TestFollowedDragIsNoBrowserDrag(t *testing.T) {
	newProbe(t, func(p *probe, _ *core.Scope) core.Node {
		return stage(p.pans(boxStyle(0, 0, 100, 100)), p.touches(boxStyle(100, 0, 100, 100)), p.presses("b", boxStyle(200, 0, 100, 100)))
	})
	doc := js.Global().Get("document")
	for x, want := range map[int]bool{50: true, 150: true, 250: false} {
		ev := js.Global().Get("DragEvent").New("dragstart", map[string]any{"bubbles": true, "cancelable": true})
		doc.Call("elementFromPoint", 40+x, 90).Call("dispatchEvent", ev)
		if got := ev.Get("defaultPrevented").Bool(); got != want {
			t.Errorf("a browser drag at %d: prevented %v, want %v", x, got, want)
		}
	}
}

// A drag goes on over a web page, whose document would take the pointer.
func TestDragOverAWebView(t *testing.T) {
	p := newProbe(t, func(p *probe, _ *core.Scope) core.Node {
		return stage(core.WebView{Source: core.WebHTML(pageHTML, ""), Style: boxStyle(106, 0, 194, 300)},
			p.pans(boxStyle(100, 0, 6, 300)), p.touches(boxStyle(0, 0, 100, 300)))
	})
	time.Sleep(300 * time.Millisecond)
	p.path("drag", 103, 100, 60, 100)
	pan := p.take()
	p.path("drag", 103, 100, 200, 100)
	p.want("a divider's drag over the page", pan)
	p.path("drag", 50, 100, 200, 100)
	p.want("a drag ending over the page", "touch1 touch3")
	if js.Global().Get("document").Get("documentElement").Get("classList").Call("contains", "nsgo-pointer-held").Bool() {
		t.Error("the page is still kept from the pointer")
	}
}

// Two fingers press two buttons, each its own.
func TestTwoFingersPressTwoButtons(t *testing.T) {
	p := newProbe(t, func(p *probe, _ *core.Scope) core.Node {
		return stage(p.presses("a", boxStyle(50, 100, 50, 50)), p.presses("b", boxStyle(100, 100, 50, 50)))
	})
	p.op("pinch", 100, 125, "scales", []float32{1})
	got := p.take()
	for _, name := range []string{"a", "b"} {
		if strings.Count(got, "down-"+name) != 1 || strings.Count(got, "up-"+name) != 1 {
			t.Errorf("heard %q, want %s down and up once", got, name)
		}
	}
}

// A press names what made it, one the page completes without the browser's click included.
func TestPressNamesItsPointer(t *testing.T) {
	for _, replaced := range []bool{false, true} {
		t.Run(fmt.Sprintf("replaced %v", replaced), func(t *testing.T) {
			p := newProbe(t, func(p *probe, cx *core.Scope) core.Node {
				down := core.NewSignal(cx, false)
				child := func(*core.Scope) core.Node { return core.View{Style: boxStyle(0, 0, 100, 100)} }
				return stage(core.View{Style: boxStyle(50, 50, 100, 100),
					OnPressDown: func(e core.PressEvent) { p.add("down%d", e.Pointer); down.Set(replaced) },
					OnPressUp:   func(e core.PressEvent) { p.add("up%d", e.Pointer) },
					OnPress:     func(e core.PressEvent) { p.add("press%d", e.Pointer); down.Set(false) },
					Children:    []core.Node{core.Show{When: down.Get, Then: child, Else: child}}})
			})
			for _, c := range []struct {
				kind  core.PointerKind
				press func()
			}{{core.PointerMouse, func() { p.op("press", 100, 100) }}, {core.PointerTouch, func() { p.tap(100, 100) }}} {
				c.press()
				time.Sleep(400 * time.Millisecond)
				p.want("a press", fmt.Sprintf("down%d up%[1]d press%[1]d", c.kind))
			}
		})
	}
}

// A press whose element the app replaces as it goes down or comes up completes, once.
func TestPressCompletesOnAReplacedElement(t *testing.T) {
	for name, node := range map[string]func(down *core.Signal[bool]) core.Node{
		"view": func(down *core.Signal[bool]) core.Node {
			child := func(*core.Scope) core.Node { return core.View{Style: boxStyle(0, 0, 100, 100)} }
			return core.Show{When: down.Get, Then: child, Else: child}
		},
		"spans": func(down *core.Signal[bool]) core.Node {
			return core.Text{Style: core.Style{FontSize: 30}, SpansFunc: func() []core.Span {
				c := core.RGB(0xff0000)
				if down.Get() {
					c = core.RGB(0x0000ff)
				}
				return []core.Span{{Content: "Press ", Style: core.Style{Color: c}}, {Content: "me"}}
			}}
		},
	} {
		t.Run(name, func(t *testing.T) {
			p := newProbe(t, func(p *probe, cx *core.Scope) core.Node {
				down := core.NewSignal(cx, false)
				return stage(core.View{Style: boxStyle(50, 50, 200, 100),
					OnPressDown: func(core.PressEvent) { p.add("down"); down.Set(true) },
					OnPressUp:   func(core.PressEvent) { p.add("up"); down.Set(false) },
					OnPress:     func(core.PressEvent) { p.add("press") },
					Children:    []core.Node{node(down)}})
			})
			p.op("press", 70, 68, "hold", 100)
			p.want("a click", "down up press")
			p.tap(70, 68)
			time.Sleep(400 * time.Millisecond)
			p.want("a tap", "down up press")
		})
	}
}

// A finger is no mouse: it hovers over nothing and holds no button.
func TestTouchIsNoMouse(t *testing.T) {
	p := newProbe(t, func(p *probe, _ *core.Scope) core.Node {
		return stage(core.View{Style: boxStyle(50, 50, 100, 100),
			OnMouseEnter: func(core.MouseEvent) { p.add("enter") },
			OnMouseLeave: func(core.MouseEvent) { p.add("leave") },
			OnMouseMove:  func(core.MouseEvent) { p.add("move") },
			OnMouseDown:  func(core.MouseButtonEvent) { p.add("down") },
			OnMouseUp:    func(core.MouseButtonEvent) { p.add("up") }})
	})
	p.tap(100, 100)
	time.Sleep(400 * time.Millisecond)
	p.want("a tap", "")
	p.op("press", 100, 100)
	if got := p.take(); !strings.HasPrefix(got, "enter ") || !strings.HasSuffix(got, "down up") {
		t.Errorf("a click after it: heard %q", got)
	}
}

// What a finger's press uncovers, as by closing an overlay, takes nothing of it.
func TestPressDoesNotReachWhatItUncovers(t *testing.T) {
	var cover func()
	p := newProbe(t, func(p *probe, cx *core.Scope) core.Node {
		open := core.NewSignal(cx, true)
		cover = func() { cx.Post(func() { open.Set(true) }) }
		return stage(
			core.Input{Style: boxStyle(0, 0, 300, 100), OnFocus: func() { p.add("focus") }},
			core.View{Style: boxStyle(0, 200, 300, 100),
				OnPress:     func(core.PressEvent) { p.add("press") },
				OnMouseDown: func(core.MouseButtonEvent) { p.add("mousedown") }},
			core.Show{When: open.Get, Then: func(*core.Scope) core.Node {
				return core.View{Style: boxStyle(0, 0, 300, 300), OnPressDown: func(core.PressEvent) { p.add("close"); open.Set(false) }}
			}})
	})
	for _, y := range []float64{50, 250} {
		cover()
		time.Sleep(50 * time.Millisecond)
		p.tap(100, y)
		time.Sleep(400 * time.Millisecond)
		p.want("a tap on the cover", "close")
	}
	p.tap(100, 50)
	time.Sleep(400 * time.Millisecond)
	p.want("a tap on the field", "focus")
}

// A press the browser took for a scroll leaves nothing for a screen reader's click, which has no pointer, to complete.
func TestClickAfterACancelledPress(t *testing.T) {
	p := newProbe(t, func(p *probe, _ *core.Scope) core.Node {
		a := p.presses("a", core.Style{Height: core.Pt(100)})
		a.TestID = "a"
		return core.Scroll{Style: core.Style{Width: core.Pt(300), Height: core.Pt(300)},
			Children: []core.Node{a, core.View{Style: core.Style{Height: core.Pt(900)}}}}
	})
	p.path("touchDrag", 100, 80, 100, 20)
	p.want("a drag that scrolls", "down-a up-a")
	p.find("a").Call("click")
	p.want("a click without a pointer", "press-a")
}

// An overlay hears the presses in a web view and on the page around the app too.
func TestPressOutsideTheApp(t *testing.T) {
	for _, in := range []string{"root", "modal"} {
		t.Run(in, func(t *testing.T) {
			p := newProbe(t, func(p *probe, _ *core.Scope) core.Node {
				kids := []core.Node{core.WebView{Source: core.WebHTML(pageHTML, ""), Style: boxStyle(150, 0, 100, 100)},
					core.Overlay{Style: boxStyle(0, 0, 50, 50), AnchorBounds: func() core.Bounds { return core.Bounds{} },
						OnPressOutside: func(core.Point) { p.add("outside") }}}
				if in == "modal" {
					return stage(core.Modal{Animation: core.ModalNone, Children: []core.Node{stage(kids...)}})
				}
				return stage(kids...)
			})
			time.Sleep(300 * time.Millisecond)
			for _, at := range []struct {
				name string
				x, y float64
			}{{"in the app", 100, 250}, {"in the web view", 200, 50}, {"on the page around the app", 100, 380}} {
				p.op("press", at.x, at.y)
				p.want("a press "+at.name, "outside")
			}
			p.op("press", 25, 25)
			p.want("a press on the overlay", "")
		})
	}
}

// A Mac's Control-click opens the context menu and presses nothing.
func TestControlClickIsSecondaryOnAMac(t *testing.T) {
	defer func(was bool) { apple = was }(apple)
	p := newProbe(t, func(p *probe, _ *core.Scope) core.Node {
		v := p.presses("v", boxStyle(0, 0, 100, 100))
		v.TestID = "v"
		v.OnContextMenu = func(core.ContextMenuEvent) { p.add("menu") }
		return stage(v)
	})
	el := p.find("v")
	click := func() {
		for _, name := range []string{"pointerdown", "contextmenu", "pointerup"} {
			el.Call("dispatchEvent", js.Global().Get("PointerEvent").New(name, map[string]any{"bubbles": true, "cancelable": true,
				"pointerId": 1, "pointerType": "mouse", "button": 0, "ctrlKey": true, "clientX": 90, "clientY": 90}))
		}
	}
	apple = true
	click()
	p.want("Control-click on a Mac", "menu")
	apple = false
	click()
	p.want("Control-click elsewhere", "down-v menu up-v")
}
