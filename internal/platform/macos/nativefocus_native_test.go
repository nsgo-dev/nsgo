//go:build darwin && !ios

package macos

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

// focusBox is a component with a text field of its own, which it focuses
// when the focus reaches its view.
type focusBox struct {
	ctx         *driver.NativeContext
	view, field objc.ID
	heard       *[]string
}

func (b *focusBox) View() any           { return b.view }
func (b *focusBox) SetProp(string, any) {}
func (b *focusBox) Command(string, any) {}
func (b *focusBox) Close()              {}
func (b *focusBox) Blur()               { *b.heard = append(*b.heard, "blur") }
func (b *focusBox) Focus(d driver.NativeFocusDirection) bool {
	*b.heard = append(*b.heard, "focus "+d.String())
	return ffi.GetBoolOfID(ffi.GetID(b.view, selWindow), selMakeFirstResponer, b.field)
}

// A Focusable native component is one stop of Tab: Tab reaches its view
// and its component focuses a field of its own while the element keeps
// the engine's focus, FocusNext hands the focus on past that field, and
// Shift+Tab and FocusPrevious come back and leave the same way. Read from
// the window's first responder in a live window, so the test gets a
// process of its own.
func TestNativeComponentTakesPartInTab(t *testing.T) {
	if os.Getenv("NSGO_TEST_FOCUS_PROCESS") != t.Name() {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^"+t.Name()+"$", "-test.v")
		cmd.Env = append(os.Environ(), "NSGO_TEST_FOCUS_PROCESS="+t.Name(), "HOME="+t.TempDir())
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		return
	}
	const title = "nsgo-native-focus"
	var heard []string
	var box *focusBox
	components := driver.NativeComponents{"focus-test.box": func(ctx *driver.NativeContext) driver.NativeComponent {
		view := ffi.GetID(objc.ID(apple.Class("NSView")), selNew)
		field := ffi.GetIDOfID(objc.ID(apple.Class("NSTextField")), sel("textFieldWithString:"), apple.NSString("inner"))
		ffi.SendRect(field, selSetFrame, apple.CGRect{Size: apple.CGSize{Width: 120, Height: 24}})
		ffi.SendID(view, selAddSubview, field)
		box = &focusBox{ctx: ctx, view: view, field: field, heard: &heard}
		return box
	}}
	app := func(cx *core.Scope) core.Node {
		focused := core.NewSignal(cx, "ready")
		cx.Effect(func() { cx.SetTitle(title + "|" + focused.Get()) })
		cx.OnKeyWith("mod+q", core.KeyOptions{When: core.KeyAlways}, cx.Quit)
		field := func(id string) core.Node {
			return core.Input{TestID: id, Style: core.Style{Width: core.Pt(200), Height: core.Pt(28)},
				OnFocus: func() { focused.Set(id) }}
		}
		return core.View{Style: core.Style{Padding: core.All(12), Gap: 6}, Children: []core.Node{
			field("first"),
			core.Native{Component: "focus-test.box", TestID: "box", Focusable: func() bool { return true },
				Style:   core.Style{Width: core.Pt(200), Height: core.Pt(28)},
				OnFocus: func() { focused.Set("box") }, OnBlur: func() { focused.Set(focused.Get() + "-blur") }},
			field("last"),
		}}
	}
	done := make(chan error, 1)
	go func() {
		var live *surface
		main := func(fn func()) {
			barrier := make(chan struct{})
			apple.OnMain(func() { defer close(barrier); fn() })
			<-barrier
		}
		until := func(what string, ok func() bool) error {
			deadline := time.Now().Add(5 * time.Second)
			for time.Now().Before(deadline) {
				var got bool
				main(func() { got = ok() })
				if got {
					return nil
				}
				time.Sleep(10 * time.Millisecond)
			}
			return fmt.Errorf("%s never happened", what)
		}
		state := func() (s string) {
			main(func() { s = strings.TrimPrefix(apple.GoString(ffi.GetID(live.window, sel("title"))), title+"|") })
			return s
		}
		fieldOf := func(id string) objc.ID {
			for _, v := range live.views {
				if v != nil && v.input != nil && v.viewProps().TestID == id {
					return v.input.field
				}
			}
			return 0
		}
		edits := func(field objc.ID) func() bool {
			return func() bool {
				r := live.firstResponder()
				return field != 0 && r != 0 && ffi.GetID(field, sel("currentEditor")) == r
			}
		}
		tab := func(backward bool) {
			main(func() {
				// Shift+Tab types the back tab character.
				flags, chars := uint(0), "\t"
				if backward {
					flags, chars = flagShift, "\x19"
				}
				ev := apple.KeyEvent(evKeyDown, flags, uptime(), ffi.GetInt(live.window, sel("windowNumber")), chars, chars, false, 48)
				if ev = live.filter(ev); ev != 0 {
					ffi.SendID(live.firstResponder(), sel("keyDown:"), ev)
				}
			})
		}
		take := func() (h []string) {
			main(func() { h, heard = heard, nil })
			return h
		}
		step := func(what string, wantField func() objc.ID, wantHeard []string, wantState string) error {
			if err := until(what, func() bool { return edits(wantField())() }); err != nil {
				var r string
				main(func() {
					n := live.firstResponder()
					r = apple.GoString(ffi.GetID(n, sel("className")))
					if ffi.GetBoolOfSel(n, sel("respondsToSelector:"), sel("delegate")) {
						r += " of " + apple.GoString(ffi.GetID(ffi.GetID(n, sel("delegate")), sel("className")))
					}
				})
				return fmt.Errorf("%w: the first responder is a %s, the component heard %q, the engine has %q", err, r, take(), state())
			}
			// The engine hears the focus after the window has it.
			if err := until(what+": the engine's focus", func() bool {
				return strings.TrimPrefix(apple.GoString(ffi.GetID(live.window, sel("title"))), title+"|") == wantState
			}); err != nil {
				return fmt.Errorf("%w: %q", err, state())
			}
			if h := take(); !slices.Equal(h, wantHeard) {
				return fmt.Errorf("%s: the component heard %q, want %q", what, h, wantHeard)
			}
			return nil
		}
		check := func() error {
			if err := until("the window", func() bool {
				for s := range surfaces {
					if s.window != 0 && strings.HasPrefix(apple.GoString(ffi.GetID(s.window, sel("title"))), title) {
						live = s
					}
				}
				return live != nil && fieldOf("last") != 0 && box != nil && ffi.GetID(box.view, selWindow) != 0
			}); err != nil {
				return err
			}
			var first, last objc.ID
			main(func() {
				first, last = fieldOf("first"), fieldOf("last")
				live.makeFirstResponder(first)
			})
			inner := func() objc.ID { return box.field }
			if err := step("the first field edits", func() objc.ID { return first }, nil, "first"); err != nil {
				return err
			}
			tab(false)
			if err := step("Tab reaches the component's field", inner, []string{"focus forward"}, "box"); err != nil {
				return err
			}
			box.ctx.FocusNext()
			if err := step("FocusNext reaches the last field", func() objc.ID { return last }, []string{"blur"}, "last"); err != nil {
				return err
			}
			tab(true)
			if err := step("Shift+Tab reaches the component's field", inner, []string{"focus backward"}, "box"); err != nil {
				return err
			}
			box.ctx.FocusPrevious()
			return step("FocusPrevious reaches the first field", func() objc.ID { return first }, []string{"blur"}, "first")
		}
		err := check()
		done <- err
		apple.OnMain(func() {
			if live != nil {
				for _, b := range live.keys {
					if b.Key == "mod+q" {
						live.engine.Dispatch(driver.Event{Kind: driver.EventKey, Count: b.ID})
					}
				}
			} else {
				finish()
			}
		})
	}()
	onMain(func() {
		Run(core.AppRoot(func(cx *core.Scope) { cx.SetMainView(app) }),
			Options{Title: title, Width: 240, Height: 160, Components: components})
	})
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}
