//go:build darwin && !ios

package macos

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

func programmaticFocusApp(title string) func(*core.Scope) core.Node {
	return func(cx *core.Scope) core.Node {
		var button, plain, explicit, field core.Ref
		focused, pressed := core.NewSignal(cx, "ready"), core.NewSignal(cx, 0)
		cx.Effect(func() { cx.SetTitle(fmt.Sprintf("%s|%s|%d", title, focused.Get(), pressed.Get())) })
		cx.OnKeyWith("mod+f", core.KeyOptions{When: core.KeyAlways}, field.Focus)
		cx.OnKeyWith("mod+b", core.KeyOptions{When: core.KeyAlways}, button.Focus)
		cx.OnKeyWith("mod+p", core.KeyOptions{When: core.KeyAlways}, plain.Focus)
		cx.OnKeyWith("mod+v", core.KeyOptions{When: core.KeyAlways}, explicit.Focus)
		cx.OnKeyWith("mod+n", core.KeyOptions{When: core.KeyAlways}, field.Blur)
		cx.OnKeyWith("mod+m", core.KeyOptions{When: core.KeyAlways}, func() { focused.Set(focused.Get() + "-checked") })
		cx.OnKeyWith("mod+q", core.KeyOptions{When: core.KeyAlways}, cx.Quit)
		return core.View{Style: core.Style{Width: core.Pt(200), Height: core.Pt(200)}, Children: []core.Node{
			core.Input{TestID: "field", Ref: &field, Style: core.Style{Height: core.Pt(30)},
				OnFocus: func() { focused.Set("field") }},
			core.View{TestID: "button", Ref: &button, Style: core.Style{Width: core.Pt(100), Height: core.Pt(40),
				Background: core.RGB(0xcc0000), FocusVisible: &core.Style{Background: core.RGB(0x123456)}},
				OnFocus: func() { focused.Set("button") }, OnBlur: func() { focused.Set("blur") },
				OnPress: func(core.PressEvent) { pressed.Update(func(n int) int { return n + 1 }) }},
			core.View{TestID: "explicit", Ref: &explicit, Style: core.Style{Height: core.Pt(30)},
				Focusable: func() bool { return true }, OnFocus: func() { focused.Set("explicit") }},
			core.View{TestID: "plain", Ref: &plain, Style: core.Style{Height: core.Pt(30)}},
			core.View{TestID: "trigger", NoFocus: true, Style: core.Style{Height: core.Pt(30)},
				OnPress: func(core.PressEvent) { button.Focus() }},
		}}
	}
}

// Run owns AppKit's process lifetime, so this test gets a process of its own. The assertions read AppKit's real first responder and the mounted focus style after the engine has handled its native focus reports.
func TestRefFocusUsesNativeKeyboardStops(t *testing.T) {
	if os.Getenv("NSGO_TEST_FOCUS_PROCESS") != t.Name() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^"+t.Name()+"$", "-test.v")
		cmd.Env = append(os.Environ(), "NSGO_TEST_FOCUS_PROCESS="+t.Name(), "HOME="+t.TempDir())
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		return
	}
	const title = "nsgo-ref-focus"
	done := make(chan error, 1)
	go func() {
		var live *surface
		wait := func(want string) error {
			deadline := time.Now().Add(5 * time.Second)
			last := ""
			for time.Now().Before(deadline) {
				var got string
				var seen []string
				apple.OnMain(func() {
					for s := range surfaces {
						if s.window != 0 {
							seen = append(seen, apple.GoString(ffi.GetID(s.window, sel("title"))))
						}
						if s.window != 0 && strings.HasPrefix(apple.GoString(ffi.GetID(s.window, sel("title"))), title) {
							live = s
							break
						}
					}
					if live != nil {
						got = apple.GoString(ffi.GetID(live.window, sel("title")))
					}
				})
				// Synchronize with the main queue before reading got.
				barrier := make(chan struct{})
				apple.OnMain(func() { close(barrier) })
				<-barrier
				last = fmt.Sprintf("current=%q, surfaces=%q", got, seen)
				if got == want {
					return nil
				}
				time.Sleep(10 * time.Millisecond)
			}
			return fmt.Errorf("window did not reach %q: %s", want, last)
		}
		key := func(name string) {
			apple.OnMain(func() {
				if live != nil {
					// The platform reports a key binding by its ID, as it does a matched press.
					for _, b := range live.keys {
						if b.Key == name {
							live.engine.Dispatch(driver.Event{Kind: driver.EventKey, Count: b.ID})
						}
					}
				} else {
					finish()
				}
			})
		}
		check := func() error {
			if err := wait(title + "|ready|0"); err != nil {
				return err
			}
			key("mod+f")
			if err := wait(title + "|field|0"); err != nil {
				return err
			}
			key("mod+b")
			if err := wait(title + "|button|0"); err != nil {
				return err
			}
			var nativeErr error
			barrier := make(chan struct{})
			apple.OnMain(func() {
				defer close(barrier)
				v := views[ffi.GetID(live.window, sel("firstResponder"))]
				if v == nil || v.viewProps().TestID != "button" {
					nativeErr = fmt.Errorf("Ref.Focus did not make the button AppKit's first responder")
					return
				}
				live.engine.InputModality(driver.ModalityKeyboard)
				for _, k := range []struct {
					code uint16
					text string
				}{{49, " "}, {36, "\r"}} {
					for _, repeat := range []uint64{0, 1} {
						event := apple.KeyEvent(evKeyDown, 0, 0, ffi.GetInt(live.window, sel("windowNumber")), k.text, k.text, repeat != 0, k.code)
						ffi.SendID(v.native, sel("keyDown:"), event)
					}
				}
			})
			<-barrier
			if nativeErr != nil {
				return nativeErr
			}
			if err := wait(title + "|button|2"); err != nil {
				return err
			}
			barrier = make(chan struct{})
			apple.OnMain(func() {
				defer close(barrier)
				v := views[ffi.GetID(live.window, sel("firstResponder"))]
				if v == nil || v.viewStyle().Background != driver.RGB(0x123456) {
					nativeErr = fmt.Errorf("the focused button did not receive its focus-visible style")
				}
			})
			<-barrier
			if nativeErr != nil {
				return nativeErr
			}
			key("mod+p")
			key("mod+n")
			key("mod+m")
			if err := wait(title + "|button-checked|2"); err != nil {
				return err
			}
			key("mod+v")
			return wait(title + "|explicit|2")
		}
		err := check()
		done <- err
		key("mod+q")
	}()
	onMain(func() {
		Run(core.AppRoot(func(cx *core.Scope) { cx.SetMainView(programmaticFocusApp(title)) }),
			Options{Title: title, Width: 200, Height: 200})
	})
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

// TestFocusWithinShortcutAfterRTLInputAndModalDismiss reproduces #4264 on a
// live macOS window: a single-line input whose WritingAuto direction flips to
// RTL on focus (as base/richeditor's hidden sink does for Arabic text) must
// keep its native field editor across ItemInput so opening and dismissing a
// modal blurs and restores focus cleanly and FocusWithin shortcuts still win
// over competing KeyAlways bindings.
func TestFocusWithinShortcutAfterRTLInputAndModalDismiss(t *testing.T) {
	if os.Getenv("NSGO_TEST_FOCUS_PROCESS") != t.Name() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^"+t.Name()+"$", "-test.v")
		cmd.Env = append(os.Environ(), "NSGO_TEST_FOCUS_PROCESS="+t.Name(), "HOME="+t.TempDir())
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		return
	}
	const title = "nsgo-rtl-focuswithin"
	done := make(chan error, 1)
	go func() {
		var live *surface
		wait := func(want string) error {
			deadline := time.Now().Add(5 * time.Second)
			last := ""
			for time.Now().Before(deadline) {
				var got string
				apple.OnMain(func() {
					for s := range surfaces {
						if s.window != 0 && strings.HasPrefix(apple.GoString(ffi.GetID(s.window, sel("title"))), title) {
							live = s
							break
						}
					}
					if live != nil {
						got = apple.GoString(ffi.GetID(live.window, sel("title")))
					}
				})
				barrier := make(chan struct{})
				apple.OnMain(func() { close(barrier) })
				<-barrier
				last = got
				if got == want {
					return nil
				}
				time.Sleep(10 * time.Millisecond)
			}
			return fmt.Errorf("window did not reach %q, got %q", want, last)
		}
		matchKey := func(name string) {
			apple.OnMain(func() {
				if live == nil {
					finish()
					return
				}
				if id, ok := live.keyMatcher.Match([]string{name}, live.focusKeyUse(), false, time.Now()); ok && id != 0 {
					live.engine.Dispatch(driver.Event{Kind: driver.EventKey, Count: id})
				}
			})
		}
		check := func() error {
			// Initial state: en, unfocused.
			if err := wait(title + "|en|0|0|none"); err != nil {
				return err
			}
			// Switch locale to Arabic (rebuilds Dynamic + rebinds area ref) and focus sink.
			matchKey("mod+1")
			if err := wait(title + "|ar|1|0|none"); err != nil {
				return err
			}
			// Open modal with AutoFocus input; sink must blur cleanly.
			matchKey("mod+2")
			if err := wait(title + "|ar|0|1|none"); err != nil {
				return err
			}
			// Dismiss modal; modalGone must restore native focus to the RTL sink.
			matchKey("mod+3")
			if err := wait(title + "|ar|1|0|none"); err != nil {
				return err
			}
			// Press mod+/ through the real macOS keymap; FocusWithin(&area) must win over the competing KeyAlways binding.
			matchKey("mod+/")
			return wait(title + "|ar|1|0|local")
		}
		err := check()
		done <- err
		matchKey("mod+q")
	}()
	onMain(func() {
		Run(core.AppRoot(func(cx *core.Scope) {
			cx.SetMainView(func(cx *core.Scope) core.Node {
				cx.SetLocale("en")
				var area, sinkRef core.Ref
				sinkText := core.NewSignal(cx, "")
				sinkFocused := core.NewSignal(cx, false)
				modalFocused := core.NewSignal(cx, false)
				modalOpen := core.NewSignal(cx, false)
				hit := core.NewSignal(cx, "none")

				cx.Effect(func() {
					loc := cx.Env().Locale()
					if loc == "" {
						loc = "en"
					}
					sf, mf := 0, 0
					if sinkFocused.Get() {
						sf = 1
					}
					if modalFocused.Get() {
						mf = 1
					}
					cx.SetTitle(fmt.Sprintf("%s|%s|%d|%d|%s", title, loc, sf, mf, hit.Get()))
				})

				cx.OnKeyWith("mod+1", core.KeyOptions{When: core.KeyAlways}, func() {
					cx.SetLocale("ar")
					cx.Post(sinkRef.Focus)
				})
				cx.OnKeyWith("mod+2", core.KeyOptions{When: core.KeyAlways}, func() {
					modalOpen.Set(true)
				})
				cx.OnKeyWith("mod+3", core.KeyOptions{When: core.KeyAlways, OverModals: true}, func() {
					modalOpen.Set(false)
				})
				cx.OnKeyWith("mod+/", core.KeyOptions{When: core.KeyAlways}, func() { hit.Set("global") })
				cx.OnKeyWith("mod+/", core.KeyOptions{When: core.KeyAlways, FocusWithin: &area}, func() { hit.Set("local") })
				cx.OnKeyWith("mod+q", core.KeyOptions{When: core.KeyAlways, OverModals: true}, cx.Quit)

				return core.Dynamic(func(cx *core.Scope) core.Node {
					_ = cx.Env().Locale()
					return core.View{Style: core.Style{Width: core.Pt(300), Height: core.Pt(200)}, Children: []core.Node{
						core.View{Ref: &area, Style: core.Style{Width: core.Pt(300), Height: core.Pt(100), WritingDirection: core.WritingAuto}, Children: []core.Node{
							core.Input{
								Ref: &sinkRef, TestID: "sink", Value: sinkText.Get,
								Style: core.Style{Width: core.Pt(200), Height: core.Pt(32), WritingDirection: core.WritingAuto},
								OnFocus: func() {
									sinkFocused.Set(true)
									// Populate Arabic text on focus so WritingAuto flips RTL false->true while focused.
									sinkText.Set("دليل Markdown")
								},
								OnBlur: func() {
									sinkFocused.Set(false)
									sinkText.Set("")
								},
							},
							core.Show{When: sinkFocused.Get, Then: func(cx *core.Scope) core.Node {
								cx.OnKeyWith("mod+/", core.KeyOptions{When: core.KeyAlways, Repeat: true}, func() { hit.Set("editor") })
								return nil
							}},
						}},
						core.Show{When: modalOpen.Get, Then: func(*core.Scope) core.Node {
							return core.Modal{Children: []core.Node{
								core.Input{
									TestID: "modal-input", AutoFocus: true,
									Style:   core.Style{Width: core.Pt(200), Height: core.Pt(32)},
									OnFocus: func() { modalFocused.Set(true) },
									OnBlur:  func() { modalFocused.Set(false) },
								},
							}}
						}},
					}}
				})
			})
		}), Options{Title: title, Width: 300, Height: 200})
	})
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}
