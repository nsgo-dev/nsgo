//go:build linux && !android

package linux

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/linux/ffi"
)

// focusBox is a component whose widget is a GtkEntry, which it focuses
// when the focus reaches its view.
type focusBox struct {
	ctx    *driver.NativeContext
	widget uintptr
	heard  *[]string
}

func (b *focusBox) View() any           { return b.widget }
func (b *focusBox) SetProp(string, any) {}
func (b *focusBox) Command(string, any) {}
func (b *focusBox) Close()              {}
func (b *focusBox) Blur()               { *b.heard = append(*b.heard, "blur") }
func (b *focusBox) Focus(d driver.NativeFocusDirection) bool {
	*b.heard = append(*b.heard, "focus "+d.String())
	return ffi.GtkWidgetGrabFocus(b.widget) != 0
}

// A Focusable native component is one stop of Tab: Tab reaches its view
// and its component focuses its own entry while the element keeps the
// engine's focus, Tab from that entry and FocusNext hand the focus on,
// and Shift+Tab and FocusPrevious come back and leave the same way. A
// click in the component's entry gives its element the focus without
// asking the component.
func TestNativeComponentTakesPartInTab(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	const title = "nsgo-native-focus"
	var heard []string
	var box *focusBox
	components := driver.NativeComponents{"box": func(ctx *driver.NativeContext) driver.NativeComponent {
		box = &focusBox{ctx: ctx, widget: ffi.GtkEntryNew(), heard: &heard}
		return box
	}}
	app := func(cx *core.Scope) core.Node {
		focused := core.NewSignal(cx, "ready")
		cx.Effect(func() { cx.SetTitle(title + "|" + focused.Get()) })
		field := func(id string) core.Node {
			return core.Input{TestID: id, Style: core.Style{Width: driver.Pt(200), Height: driver.Pt(28)},
				OnFocus: func() { focused.Set(id) }}
		}
		return core.View{Style: core.Style{Padding: driver.All(12), Gap: 6, Background: driver.RGB(0xffffff)}, Children: []core.Node{
			field("first"),
			core.Native{Component: "box", TestID: "box", Focusable: func() bool { return true },
				Style:   core.Style{Width: driver.Pt(200), Height: driver.Pt(28)},
				OnFocus: func() { focused.Set("box") }, OnBlur: func() { focused.Set(focused.Get() + "-blur") }},
			field("last"),
		}}
	}
	w := startTestWindow(t, app, Options{Title: title, Width: 260, Height: 180, Components: components})
	waitForTitle(t, w, title+"|ready")

	inBox := func() (in bool) {
		w.onLoop(t, func() {
			for f := gtkWindowGetFocus(w.toplevel()); f != 0; f = gtkWidgetGetParent(f) {
				if f == box.widget {
					in = true
				}
			}
		})
		return in
	}
	step := func(what string, act func(), wantState string, wantHeard []string, wantIn bool) {
		t.Helper()
		w.onLoop(t, act)
		waitForTitle(t, w, title+"|"+wantState)
		deadline := time.Now().Add(5 * time.Second)
		for {
			var h []string
			w.onLoop(t, func() { h = slices.Clone(heard) })
			in := inBox()
			if slices.Equal(h, wantHeard) && in == wantIn {
				w.onLoop(t, func() { heard = nil })
				return
			}
			if time.Now().After(deadline) {
				t.Fatalf("%s: the component heard %q, want %q; the focus is in it: %v", what, h, wantHeard, in)
			}
			time.Sleep(20 * time.Millisecond)
		}
	}
	tab := func(back bool) func() {
		return func() {
			if back {
				keyPressedCallback(0, gdkISOLeftTab, 0, gdkShift, w.handle)
			} else {
				keyPressedCallback(0, gdkTab, 0, 0, w.handle)
			}
		}
	}
	field := func(id string) *view {
		for _, v := range w.views {
			if v != nil && v.entry != 0 && v.viewProps().TestID == id {
				return v
			}
		}
		var seen []string
		for _, v := range w.views {
			if v != nil {
				seen = append(seen, fmt.Sprintf("%v:%q:%v", v.kind, v.viewProps().TestID, v.entry != 0))
			}
		}
		t.Fatalf("no field %q in %v", id, seen)
		return nil
	}
	step("the first field", func() { w.focusEntry(field("first")) }, "first", nil, false)
	step("Tab", tab(false), "box", []string{"focus forward"}, true)
	step("Tab from the component's entry", tab(false), "last", []string{"blur"}, false)
	step("Shift+Tab", tab(true), "box", []string{"focus backward"}, true)
	step("FocusPrevious", box.ctx.FocusPrevious, "first", []string{"blur"}, false)
	step("Tab", tab(false), "box", []string{"focus forward"}, true)
	step("FocusNext", box.ctx.FocusNext, "last", []string{"blur"}, false)
	step("a click in the component", func() { ffi.GtkWidgetGrabFocus(box.widget) }, "box", nil, true)
	step("another field", func() { w.focusEntry(field("first")) }, "first", []string{"blur"}, false)
}
