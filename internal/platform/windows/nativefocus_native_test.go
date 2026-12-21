//go:build windows

package windows

import (
	"slices"
	"testing"
	"time"
	"unsafe"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// focusBox is a component whose window is an EDIT control, which it
// focuses when the focus reaches its view.
type focusBox struct {
	ctx   *driver.NativeContext
	hwnd  uintptr
	heard *[]string
}

func (b *focusBox) View() any           { return b.hwnd }
func (b *focusBox) SetProp(string, any) {}
func (b *focusBox) Command(string, any) {}
func (b *focusBox) Close()              { destroyWindow.Call(b.hwnd) }
func (b *focusBox) Blur()               { *b.heard = append(*b.heard, "blur") }
func (b *focusBox) Focus(d driver.NativeFocusDirection) bool {
	*b.heard = append(*b.heard, "focus "+d.String())
	setFocus.Call(b.hwnd)
	return true
}

// A Focusable native component is one stop of Tab: Tab reaches its view
// and its component gives its window the native focus while the element
// keeps the engine's, FocusNext hands the focus on and the window takes
// the native focus back, and Shift+Tab and FocusPrevious come back and
// leave the same way. A click in the component's window gives its
// element the focus without asking the component.
func TestNativeComponentTakesPartInTab(t *testing.T) {
	const title = "nsgo-native-focus"
	var heard []string
	var box *focusBox
	factory := func(ctx *driver.NativeContext) driver.NativeComponent {
		const wsPopupT, wsVisible, wsBorder = 0x80000000, 0x10000000, 0x00800000
		hwnd, _, _ := createWindowExW.Call(0, uintptr(unsafe.Pointer(wide("EDIT"))),
			uintptr(unsafe.Pointer(wide("inner"))), wsPopupT|wsVisible|wsBorder, 0, 0, 120, 24, 0, 0, 0, 0)
		box = &focusBox{ctx: ctx, hwnd: hwnd, heard: &heard}
		return box
	}
	app := func(cx *core.Scope) core.Node {
		focused := core.NewSignal(cx, "ready")
		cx.Effect(func() { cx.SetTitle(title + "|" + focused.Get()) })
		field := func(id string) core.Node {
			return core.Input{TestID: id, Style: core.Style{Width: driver.Pt(200), Height: driver.Pt(28)},
				OnFocus: func() { focused.Set(id) }}
		}
		return core.View{Style: core.Style{Padding: core.All(12), Gap: 6, Background: driver.RGB(0xffffff)}, Children: []core.Node{
			field("first"),
			core.Native{Component: "box", TestID: "box", Focusable: func() bool { return true },
				Style:   core.Style{Width: driver.Pt(200), Height: driver.Pt(28)},
				OnFocus: func() { focused.Set("box") }, OnBlur: func() { focused.Set(focused.Get() + "-blur") }},
			field("last"),
		}}
	}
	hwnd := startWith(t, app, Options{Title: title + "|ready", Width: 260, Height: 180,
		Components: driver.NativeComponents{"box": factory}})
	waitForTitle(t, hwnd, title+"|ready", 5*time.Second)

	step := func(what string, act func(w *window), wantState string, wantHeard []string, inBox bool) {
		t.Helper()
		onMain(t, hwnd, act)
		if got := waitForTitle(t, hwnd, title+"|"+wantState, 5*time.Second); got != title+"|"+wantState {
			t.Fatalf("%s: title %q, want %q", what, got, wantState)
		}
		// FocusNext and FocusPrevious move the focus on the next turn.
		deadline := time.Now().Add(5 * time.Second)
		for {
			var h []string
			var focus uintptr
			onMain(t, hwnd, func(*window) { h, focus = slices.Clone(heard), focusedWindow() })
			holds := focus == box.hwnd
			if slices.Equal(h, wantHeard) && holds == inBox && (inBox || focus == hwnd) {
				onMain(t, hwnd, func(*window) { heard = nil })
				return
			}
			if time.Now().After(deadline) {
				t.Fatalf("%s: the component heard %q, want %q; the native focus is %#x (component %#x, window %#x)",
					what, h, wantHeard, focus, box.hwnd, hwnd)
			}
			time.Sleep(20 * time.Millisecond)
		}
	}
	field := func(w *window, id string) *textInput {
		for _, v := range w.views {
			if v != nil && v.field != nil && v.viewProps().TestID == id {
				return v.field
			}
		}
		t.Fatalf("no field %q", id)
		return nil
	}
	step("the first field", func(w *window) { w.setFocus(field(w, "first")) }, "first", nil, false)
	step("Tab", func(w *window) { w.tab(false) }, "box", []string{"focus forward"}, true)
	step("FocusNext", func(*window) { box.ctx.FocusNext() }, "last", []string{"blur"}, false)
	step("Shift+Tab", func(w *window) { w.tab(true) }, "box", []string{"focus backward"}, true)
	step("FocusPrevious", func(*window) { box.ctx.FocusPrevious() }, "first", []string{"blur"}, false)
	step("a click in the component", func(*window) { setFocus.Call(box.hwnd) }, "box", nil, true)
	step("another field", func(w *window) { w.setFocus(field(w, "last")) }, "last", []string{"blur"}, false)
}
