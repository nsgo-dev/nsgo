//go:build darwin && !ios

package macos

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ebitengine/purego/objc"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/engine"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

// Send real NSEvents through the monitor. F1's handler stalls and F2 queues
// behind it. Both must fall through to their bindings, but only F1 owes an up.
func TestAppKitKeyDownWait(t *testing.T) {
	onMain(func() {
		loadAppKit()
		pool := ffi.GetID(objc.ID(apple.Class("NSAutoreleasePool")), selNew)
		defer ffi.Send(pool, sel("drain"))
		win := ffi.GetIDOfRectUintUintBool(ffi.GetID(objc.ID(classWindow), selAlloc), sel("initWithContentRect:styleMask:backing:defer:"), apple.Rect(0, 0, 200, 100), uint(styleTitled), uint(2), false)
		ffi.SendBool(win, sel("setReleasedWhenClosed:"), false)
		s := newSurface(Options{Width: 200, Height: 100}, false)
		s.window = win
		ffi.SendID(win, sel("setContentView:"), s.native)
		defer s.destroy()

		hold := make(chan struct{})
		release := sync.OnceFunc(func() { close(hold) })
		defer release()
		var heard []string
		s.engine = engine.Start(s, func(cx *core.Scope) core.Node {
			for _, key := range []string{"f1", "f2", "f3"} {
				cx.OnKey(key, func() { heard = append(heard, "shortcut:"+key) })
			}
			return core.View{
				Focusable: func() bool { return true },
				OnKeyDown: func(k core.KeyEvent) bool {
					heard = append(heard, "down:"+k.Key)
					if k.Key == "f1" {
						<-hold
					}
					return true
				},
				OnKeyUp: func(k core.KeyEvent) { heard = append(heard, "up:"+k.Key) },
			}
		}, engine.Options{Size: driver.Size{Width: 200, Height: 100}})
		s.engine.Sync()
		s.applyQueued()
		for _, v := range s.views {
			if v != nil && v.events.Has(driver.EventKeyDown) {
				ffi.SendID(win, sel("makeFirstResponder:"), v.native)
			}
		}
		if s.keyFocus() == nil {
			t.Fatal("the listening view did not take focus")
		}

		number := ffi.GetInt(win, sel("windowNumber"))
		send := func(kind uint, code uint16) {
			s.filter(apple.KeyEvent(kind, 0, 0, number, "", "", false, code))
		}
		const f1, f2, f3 = 122, 120, 99
		for _, code := range []uint16{f1, f2} {
			// Unstick the engine even if the filter regresses to an unbounded wait.
			watchdog := time.AfterFunc(2500*time.Millisecond, release)
			send(evKeyDown, code)
			if !watchdog.Stop() {
				t.Fatalf("AppKit waited past the two-second budget for key code %d", code)
			}
		}
		send(evKeyUp, f2)
		send(evKeyUp, f1)
		release()
		s.engine.Sync()
		// An on-time true still suppresses the shortcut.
		send(evKeyDown, f3)
		send(evKeyUp, f3)
		s.engine.Sync()
		if got, want := strings.Join(heard, ","), "down:f1,shortcut:f1,shortcut:f2,up:f1,down:f3,up:f3"; got != want {
			t.Fatalf("AppKit events = %q, want %q", got, want)
		}
	})
}

// TestKeysComeUpAsTheWindowResignsKey holds a key on a focused view that hears it, for an app that reads the keys held: a down that goes down again without repeating reports its lost up first, the key held comes up as the window stops being key (NSWindowDidResignKeyNotification) and leaves core.KeysDown empty, and its up AppKit sends later is not heard again (#1046). Run owns AppKit's process lifetime, so the test gets a process of its own.
func TestKeysComeUpAsTheWindowResignsKey(t *testing.T) {
	if os.Getenv("NSGO_TEST_KEYS_PROCESS") != t.Name() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^"+t.Name()+"$", "-test.v")
		cmd.Env = append(os.Environ(), "NSGO_TEST_KEYS_PROCESS="+t.Name(), "HOME="+t.TempDir())
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		return
	}
	const title = "nsgo-keys-resign"
	app := func(cx *core.Scope) core.Node {
		var pad core.Ref
		log := core.NewSignal(cx, "")
		mark := func(s string) {
			log.Update(func(l string) string {
				if l != "" {
					l += ","
				}
				return l + s
			})
		}
		key := func(prefix string, e core.KeyEvent) {
			s := prefix + e.Key + "/" + e.Code
			if e.Repeat {
				s += "!"
			}
			mark(s)
		}
		cx.Effect(func() {
			cx.SetTitle(fmt.Sprintf("%s|%s|%s|%s|%s", title, log.Get(), strings.Join(core.KeysDown(cx), " "), strings.Join(core.KeyCodesDown(cx), " "), core.KeyCodeLabel(cx, "Enter")))
		})
		cx.OnKeyWith("mod+p", core.KeyOptions{When: core.KeyAlways}, pad.Focus)
		cx.OnKeyWith("mod+q", core.KeyOptions{When: core.KeyAlways}, cx.Quit)
		return core.View{Style: core.Style{Width: core.Pt(200), Height: core.Pt(200)}, Children: []core.Node{
			core.View{TestID: "pad", Ref: &pad, Focusable: func() bool { return true }, Style: core.Style{Width: core.Pt(100), Height: core.Pt(40)},
				OnFocus:   func() { mark("f") },
				OnKeyDown: func(e core.KeyEvent) bool { key("d:", e); return false },
				OnKeyUp:   func(e core.KeyEvent) { key("u:", e) }},
		}}
	}
	done := make(chan error, 1)
	go func() {
		var live *surface
		// main runs fn on the main queue and waits for it.
		main := func(fn func()) {
			barrier := make(chan struct{})
			apple.OnMain(func() {
				defer close(barrier)
				fn()
			})
			<-barrier
		}
		wait := func(want string) error {
			deadline := time.Now().Add(5 * time.Second)
			last := ""
			for time.Now().Before(deadline) {
				main(func() {
					for s := range surfaces {
						if s.window != 0 && strings.HasPrefix(apple.GoString(ffi.GetID(s.window, sel("title"))), title) {
							live = s
						}
					}
					if live != nil {
						last = apple.GoString(ffi.GetID(live.window, sel("title")))
					}
				})
				if last == want {
					return nil
				}
				time.Sleep(10 * time.Millisecond)
			}
			return fmt.Errorf("window did not reach %q, it shows %q", want, last)
		}
		binding := func(name string) {
			apple.OnMain(func() {
				if live == nil {
					finish()
					return
				}
				// The platform reports a key binding by its ID, as it does a matched press.
				for _, b := range live.keys {
					if b.Key == name {
						live.engine.Dispatch(driver.Event{Kind: driver.EventKey, Count: b.ID})
					}
				}
			})
		}
		// key sends the B key's event of kind through the window's filter, as AppKit hands the app its keys.
		key := func(kind uint, repeat bool) {
			main(func() {
				live.filter(apple.KeyEvent(kind, 0, 0, ffi.GetInt(live.window, sel("windowNumber")), "b", "b", repeat, 11))
			})
		}
		check := func() error {
			if err := wait(title + "||||↩"); err != nil {
				return err
			}
			binding("mod+p")
			if err := wait(title + "|f|||↩"); err != nil {
				return err
			}
			key(evKeyDown, false)
			key(evKeyDown, true)
			if err := wait(title + "|f,d:b/KeyB,d:b/KeyB!|b|KeyB|↩"); err != nil {
				return err
			}
			// Its up never came: the key going down again without repeating reports it first.
			key(evKeyDown, false)
			if err := wait(title + "|f,d:b/KeyB,d:b/KeyB!,u:b/KeyB,d:b/KeyB|b|KeyB|↩"); err != nil {
				return err
			}
			var held int
			main(func() {
				center := ffi.GetID(objc.ID(apple.Class("NSNotificationCenter")), sel("defaultCenter"))
				ffi.SendIDID(center, sel("postNotificationName:object:"), apple.Global(appKitPath, "NSWindowDidResignKeyNotification"), live.window)
			})
			if err := wait(title + "|f,d:b/KeyB,d:b/KeyB!,u:b/KeyB,d:b/KeyB,u:b/KeyB|||↩"); err != nil {
				return err
			}
			main(func() { held = len(live.keysHeld) })
			if held != 0 {
				return fmt.Errorf("%d keys still held after the window stopped being key", held)
			}
			// AppKit's up of the key released then is not heard again, and the key presses anew after.
			key(evKeyUp, false)
			key(evKeyDown, false)
			key(evKeyUp, false)
			return wait(title + "|f,d:b/KeyB,d:b/KeyB!,u:b/KeyB,d:b/KeyB,u:b/KeyB,d:b/KeyB,u:b/KeyB|||↩")
		}
		err := check()
		done <- err
		binding("mod+q")
	}()
	onMain(func() {
		Run(core.AppRoot(func(cx *core.Scope) { cx.SetMainView(app) }), Options{Title: title, Width: 200, Height: 200})
	})
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

// TestCommandReleaseUnsticksNonModifierKeys verifies that releasing the last Command key releases non-modifier keys whose keyUp AppKit suppresses while Command is held, while keeping other modifiers (such as Shift) held and ignoring any stray delayed keyUp (#3567).
func TestCommandReleaseUnsticksNonModifierKeys(t *testing.T) {
	if os.Getenv("NSGO_TEST_KEYS_PROCESS") != t.Name() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^"+t.Name()+"$", "-test.v")
		cmd.Env = append(os.Environ(), "NSGO_TEST_KEYS_PROCESS="+t.Name(), "HOME="+t.TempDir())
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		return
	}
	const (
		title          = "nsgo-keys-cmd"
		evFlagsChanged = 12
		leftShiftFlag  = 0x02
		leftCmdFlag    = 0x08
		rightCmdFlag   = 0x10
	)
	app := func(cx *core.Scope) core.Node {
		var pad core.Ref
		log := core.NewSignal(cx, "")
		mark := func(s string) {
			log.Update(func(l string) string {
				if l != "" {
					l += ","
				}
				return l + s
			})
		}
		key := func(prefix string, e core.KeyEvent) {
			mark(prefix + e.Key + "/" + e.Code)
		}
		cx.Effect(func() {
			cx.SetTitle(fmt.Sprintf("%s|%s|%s|%s", title, log.Get(), strings.Join(core.KeysDown(cx), " "), strings.Join(core.KeyCodesDown(cx), " ")))
		})
		cx.OnKeyWith("mod+p", core.KeyOptions{When: core.KeyAlways}, pad.Focus)
		cx.OnKeyWith("mod+q", core.KeyOptions{When: core.KeyAlways}, cx.Quit)
		return core.View{Style: core.Style{Width: core.Pt(200), Height: core.Pt(200)}, Children: []core.Node{
			core.View{TestID: "pad", Ref: &pad, Focusable: func() bool { return true }, Style: core.Style{Width: core.Pt(100), Height: core.Pt(40)},
				OnFocus:   func() { mark("f") },
				OnKeyDown: func(e core.KeyEvent) bool { key("d:", e); return false },
				OnKeyUp:   func(e core.KeyEvent) { key("u:", e) }},
		}}
	}
	done := make(chan error, 1)
	go func() {
		var live *surface
		main := func(fn func()) {
			barrier := make(chan struct{})
			apple.OnMain(func() {
				defer close(barrier)
				fn()
			})
			<-barrier
		}
		wait := func(want string) error {
			deadline := time.Now().Add(5 * time.Second)
			last := ""
			for time.Now().Before(deadline) {
				main(func() {
					for s := range surfaces {
						if s.window != 0 && strings.HasPrefix(apple.GoString(ffi.GetID(s.window, sel("title"))), title) {
							live = s
						}
					}
					if live != nil {
						last = apple.GoString(ffi.GetID(live.window, sel("title")))
					}
				})
				if last == want {
					return nil
				}
				time.Sleep(10 * time.Millisecond)
			}
			return fmt.Errorf("window did not reach %q, it shows %q", want, last)
		}
		binding := func(name string) {
			apple.OnMain(func() {
				if live == nil {
					finish()
					return
				}
				for _, b := range live.keys {
					if b.Key == name {
						live.engine.Dispatch(driver.Event{Kind: driver.EventKey, Count: b.ID})
					}
				}
			})
		}
		key := func(kind uint, flags uint) {
			main(func() {
				live.filter(apple.KeyEvent(kind, flags, 0, ffi.GetInt(live.window, sel("windowNumber")), "b", "b", false, 11))
			})
		}
		mod := func(code uint16, flags uint) {
			main(func() {
				live.filter(apple.KeyEvent(evFlagsChanged, flags, 0, ffi.GetInt(live.window, sel("windowNumber")), "", "", false, code))
			})
		}
		check := func() error {
			if err := wait(title + "|||"); err != nil {
				return err
			}
			binding("mod+p")
			if err := wait(title + "|f||"); err != nil {
				return err
			}
			// Hold Shift, B, Left Command, and Right Command.
			mod(56, flagShift|leftShiftFlag)
			key(evKeyDown, flagShift|leftShiftFlag)
			mod(55, flagShift|leftShiftFlag|flagCommand|leftCmdFlag)
			mod(54, flagShift|leftShiftFlag|flagCommand|leftCmdFlag|rightCmdFlag)
			if err := wait(title + "|f,d:shift/ShiftLeft,d:b/KeyB,d:meta/MetaLeft,d:meta/MetaRight|b meta shift|KeyB MetaLeft MetaRight ShiftLeft"); err != nil {
				return err
			}
			// Releasing Left Command while Right Command is still down must NOT prematurely release B.
			mod(55, flagShift|leftShiftFlag|flagCommand|rightCmdFlag)
			if err := wait(title + "|f,d:shift/ShiftLeft,d:b/KeyB,d:meta/MetaLeft,d:meta/MetaRight,u:meta/MetaLeft|b meta shift|KeyB MetaRight ShiftLeft"); err != nil {
				return err
			}
			// AppKit suppresses B's keyUp while Command is held; releasing Right Command must release B while keeping Shift held.
			mod(54, flagShift|leftShiftFlag)
			if err := wait(title + "|f,d:shift/ShiftLeft,d:b/KeyB,d:meta/MetaLeft,d:meta/MetaRight,u:meta/MetaLeft,u:meta/MetaRight,u:b/KeyB|shift|ShiftLeft"); err != nil {
				return err
			}
			// Releasing Shift empties keysHeld; a stray keyUp for B is ignored and pressing B again works cleanly.
			mod(56, 0)
			if err := wait(title + "|f,d:shift/ShiftLeft,d:b/KeyB,d:meta/MetaLeft,d:meta/MetaRight,u:meta/MetaLeft,u:meta/MetaRight,u:b/KeyB,u:shift/ShiftLeft||"); err != nil {
				return err
			}
			var held int
			main(func() { held = len(live.keysHeld) })
			if held != 0 {
				return fmt.Errorf("%d keys still held after Command and Shift release", held)
			}
			key(evKeyUp, 0)
			key(evKeyDown, 0)
			key(evKeyUp, 0)
			return wait(title + "|f,d:shift/ShiftLeft,d:b/KeyB,d:meta/MetaLeft,d:meta/MetaRight,u:meta/MetaLeft,u:meta/MetaRight,u:b/KeyB,u:shift/ShiftLeft,d:b/KeyB,u:b/KeyB||")
		}
		err := check()
		done <- err
		binding("mod+q")
	}()
	onMain(func() {
		Run(core.AppRoot(func(cx *core.Scope) { cx.SetMainView(app) }), Options{Title: title, Width: 200, Height: 200})
	})
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

func newKeyTestSurface(t *testing.T, consume bool, heard *[]string) (*surface, objc.ID, int) {
	t.Helper()
	win := ffi.GetIDOfRectUintUintBool(ffi.GetID(objc.ID(classWindow), selAlloc), sel("initWithContentRect:styleMask:backing:defer:"), apple.Rect(0, 0, 200, 100), uint(styleTitled), uint(2), false)
	ffi.SendBool(win, sel("setReleasedWhenClosed:"), false)
	s := newSurface(Options{Width: 200, Height: 100}, false)
	s.window = win
	ffi.SendID(win, sel("setContentView:"), s.native)
	s.engine = engine.Start(s, func(cx *core.Scope) core.Node {
		return core.View{
			Focusable: func() bool { return true },
			OnKeyDown: func(k core.KeyEvent) bool {
				*heard = append(*heard, fmt.Sprintf("d:%s/%s", k.Key, k.Code))
				return consume
			},
			OnKeyUp: func(k core.KeyEvent) {
				*heard = append(*heard, fmt.Sprintf("u:%s/%s", k.Key, k.Code))
			},
		}
	}, engine.Options{Size: driver.Size{Width: 200, Height: 100}})
	s.engine.Sync()
	s.applyQueued()
	for _, v := range s.views {
		if v != nil && v.events.Has(driver.EventKeyDown) {
			ffi.SendID(win, sel("makeFirstResponder:"), v.native)
		}
	}
	if s.keyFocus() == nil {
		s.destroy()
		t.Fatal("the listening view did not take focus")
	}
	return s, win, ffi.GetInt(win, sel("windowNumber"))
}

func TestModifierKeyDownFlags(t *testing.T) {
	const (
		leftShiftFlag  = 0x02
		rightShiftFlag = 0x04
		leftCtrlFlag   = 0x01
		rightCtrlFlag  = 0x2000
		leftOptFlag    = 0x20
		rightOptFlag   = 0x40
		leftCmdFlag    = 0x08
		rightCmdFlag   = 0x10
	)
	cases := []struct {
		name      string
		code      uint16
		flags     uint
		wantDown  bool
		wantKnown bool
	}{
		{"left shift device-independent only", 56, flagShift, true, true},
		{"right shift device-independent only", 60, flagShift, true, true},
		{"left shift released", 56, 0, false, true},
		{"left shift released while right shift held", 56, flagShift | rightShiftFlag, false, true},
		{"right shift held while left shift held", 60, flagShift | leftShiftFlag | rightShiftFlag, true, true},
		{"left shift with unrelated command side bit", 56, flagShift | flagCommand | leftCmdFlag, true, true},

		{"left ctrl device-independent only", 59, flagControl, true, true},
		{"right ctrl device-independent only", 62, flagControl, true, true},
		{"left ctrl released while right ctrl held", 59, flagControl | rightCtrlFlag, false, true},
		{"right ctrl released while left ctrl held", 62, flagControl | leftCtrlFlag, false, true},

		{"left option device-independent only", 58, flagOption, true, true},
		{"right option device-independent only", 61, flagOption, true, true},
		{"left option released while right option held", 58, flagOption | rightOptFlag, false, true},
		{"right option released while left option held", 61, flagOption | leftOptFlag, false, true},

		{"left command device-independent only", 55, flagCommand, true, true},
		{"right command device-independent only", 54, flagCommand, true, true},
		{"left command released while right command held", 55, flagCommand | rightCmdFlag, false, true},
		{"right command released while left command held", 54, flagCommand | leftCmdFlag, false, true},
		{"right command with unrelated shift side bit", 54, flagCommand | flagShift | leftShiftFlag, true, true},

		{"non-modifier key code", 11, flagShift, false, false},
	}
	for _, tc := range cases {
		down, ok := modifierKeyDown(tc.code, tc.flags)
		if down != tc.wantDown || ok != tc.wantKnown {
			t.Errorf("%s: modifierKeyDown(%d, %#x) = (%v, %v), want (%v, %v)", tc.name, tc.code, tc.flags, down, ok, tc.wantDown, tc.wantKnown)
		}
	}
}

func TestWindowlessModifierAndKeyRouting(t *testing.T) {
	const evFlagsChanged = 12
	onMain(func() {
		loadAppKit()
		pool := ffi.GetID(objc.ID(apple.Class("NSAutoreleasePool")), selNew)
		defer ffi.Send(pool, sel("drain"))

		var keyHeard, bgHeard []string
		keySurf, keyWin, _ := newKeyTestSurface(t, false, &keyHeard)
		defer keySurf.destroy()
		bgSurf, _, _ := newKeyTestSurface(t, false, &bgHeard)
		defer bgSurf.destroy()

		keySurf.perf = engine.NewPerfMonitor()
		bgSurf.perf = engine.NewPerfMonitor()

		origKeyWindow := appKeyWindow
		defer func() { appKeyWindow = origKeyWindow }()
		appKeyWindow = func() objc.ID { return keyWin }

		// Windowless flagsChanged routes only to the active key window's surface.
		modDown := apple.KeyEvent(evFlagsChanged, flagCommand, 0, 0, "", "", false, 55)
		if w := ffi.GetID(modDown, selWindow); w != 0 {
			t.Fatalf("expected windowless flagsChanged event, got window %#x", w)
		}
		keySurf.filter(modDown)
		bgSurf.filter(modDown)

		// Windowless keyDown / keyUp also route only to the active key window's surface.
		keyDown := apple.KeyEvent(evKeyDown, flagCommand, 0, 0, "b", "b", false, 11)
		keySurf.filter(keyDown)
		bgSurf.filter(keyDown)
		keyUp := apple.KeyEvent(evKeyUp, flagCommand, 0, 0, "b", "b", false, 11)
		keySurf.filter(keyUp)
		bgSurf.filter(keyUp)

		modUp := apple.KeyEvent(evFlagsChanged, 0, 0, 0, "", "", false, 55)
		keySurf.filter(modUp)
		bgSurf.filter(modUp)

		// Windowless mouse events must NOT fall back to the key window.
		mouseDown := ffi.GetIDOfUintPointUintFloatIntIDIntIntFloat32(objc.ID(apple.Class("NSEvent")), sel("mouseEventWithType:location:modifierFlags:timestamp:windowNumber:context:eventNumber:clickCount:pressure:"), uint(evLeftDown), apple.CGPoint{}, uint(0), float64(0), 0, objc.ID(0), 0, 1, float32(1))
		if w := eventWindow(mouseDown, evLeftDown); w != 0 {
			t.Fatalf("eventWindow(windowless mouseDown) = %#x, want 0", w)
		}

		// With no key window, windowless flagsChanged reaches neither surface.
		appKeyWindow = func() objc.ID { return 0 }
		keySurf.filter(modDown)
		bgSurf.filter(modDown)

		keySurf.engine.Sync()
		bgSurf.engine.Sync()

		if got, want := strings.Join(keyHeard, ","), "d:meta/MetaLeft,d:b/KeyB,u:b/KeyB,u:meta/MetaLeft"; got != want {
			t.Fatalf("key surface events = %q, want %q", got, want)
		}
		if len(bgHeard) != 0 {
			t.Fatalf("background surface received unexpected events: %v", bgHeard)
		}
	})
}

func TestModifierKeyDeviceIndependentAndSideDisambiguation(t *testing.T) {
	const (
		evFlagsChanged = 12
		leftShiftFlag  = 0x02
		rightShiftFlag = 0x04
	)
	onMain(func() {
		loadAppKit()
		pool := ffi.GetID(objc.ID(apple.Class("NSAutoreleasePool")), selNew)
		defer ffi.Send(pool, sel("drain"))

		var heard []string
		s, _, winNum := newKeyTestSurface(t, false, &heard)
		defer s.destroy()

		sendMod := func(code uint16, flags uint) {
			s.filter(apple.KeyEvent(evFlagsChanged, flags, 0, winNum, "", "", false, code))
		}
		sendKey := func(kind uint, code uint16, flags uint, ch string) {
			s.filter(apple.KeyEvent(kind, flags, 0, winNum, ch, ch, false, code))
		}

		// Device-independent flags without side bits press and release each modifier.
		sendMod(56, flagShift)
		sendMod(56, 0)
		sendMod(59, flagControl)
		sendMod(59, 0)
		sendMod(58, flagOption)
		sendMod(58, 0)

		// Device-independent Command press + key + release also releases held non-modifier keys.
		sendMod(55, flagCommand)
		sendKey(evKeyDown, 11, flagCommand, "b")
		sendMod(55, 0)

		// Side bits preserve left/right disambiguation when both sides are used.
		sendMod(56, flagShift|leftShiftFlag)
		sendMod(60, flagShift|leftShiftFlag|rightShiftFlag)
		sendMod(56, flagShift|rightShiftFlag)
		sendMod(60, 0)

		s.engine.Sync()

		want := strings.Join([]string{
			"d:shift/ShiftLeft", "u:shift/ShiftLeft",
			"d:ctrl/ControlLeft", "u:ctrl/ControlLeft",
			"d:alt/AltLeft", "u:alt/AltLeft",
			"d:meta/MetaLeft", "d:b/KeyB", "u:meta/MetaLeft", "u:b/KeyB",
			"d:shift/ShiftLeft", "d:shift/ShiftRight", "u:shift/ShiftLeft", "u:shift/ShiftRight",
		}, ",")
		if got := strings.Join(heard, ","); got != want {
			t.Fatalf("modifier events = %q, want %q", got, want)
		}
	})
}

func TestKeyDownEmptyNameWithAppKitKeyCode(t *testing.T) {
	onMain(func() {
		loadAppKit()
		pool := ffi.GetID(objc.ID(apple.Class("NSAutoreleasePool")), selNew)
		defer ffi.Send(pool, sel("drain"))

		var heard []string
		s, _, winNum := newKeyTestSurface(t, true, &heard)
		defer s.destroy()

		const muteCode uint16 = 0x4a
		if got := driver.AppKitKeyCode(muteCode); got != "AudioVolumeMute" {
			t.Fatalf("AppKitKeyCode(%#x) = %q, want AudioVolumeMute", muteCode, got)
		}
		down := apple.KeyEvent(evKeyDown, 0, 0, winNum, "", "", false, muteCode)
		if name := keyName(down); name != "" {
			t.Fatalf("expected empty keyName for AudioVolumeMute key event, got %q", name)
		}
		if out := s.filter(down); out != 0 {
			t.Fatalf("filter did not consume AudioVolumeMute keyDown: returned %#x", out)
		}
		up := apple.KeyEvent(evKeyUp, 0, 0, winNum, "", "", false, muteCode)
		s.filter(up)

		// An unmapped key code with an empty keyName is still ignored.
		const unknownCode uint16 = 0xff
		if got := driver.AppKitKeyCode(unknownCode); got != "" {
			t.Fatalf("AppKitKeyCode(%#x) = %q, want empty", unknownCode, got)
		}
		unknownDown := apple.KeyEvent(evKeyDown, 0, 0, winNum, "", "", false, unknownCode)
		if out := s.filter(unknownDown); out == 0 {
			t.Fatal("filter unexpectedly consumed keyDown with empty keyName and unknown AppKitKeyCode")
		}

		s.engine.Sync()

		if got, want := strings.Join(heard, ","), "d:/AudioVolumeMute,u:/AudioVolumeMute"; got != want {
			t.Fatalf("empty-name key events = %q, want %q", got, want)
		}
	})
}
