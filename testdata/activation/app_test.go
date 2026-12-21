//go:build darwin && !ios

package main

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

const activationHelperEnv = "NSGO_ACTIVATION_HELPER"

func TestMain(m *testing.M) {
	if os.Getenv(activationHelperEnv) == "1" {
		runActivationHelper()
		os.Exit(0)
	}
	nsgotest.Main(m)
}

// runActivationHelper runs a tiny regular macOS app that activates itself once
// so the parent test app deactivates cleanly even on a CI runner with no other
// app in front, then stays idle until stdin closes.
func runActivationHelper() {
	runtime.LockOSThread()
	if _, err := purego.Dlopen("/System/Library/Frameworks/AppKit.framework/AppKit", purego.RTLD_NOW); err != nil {
		fmt.Fprintf(os.Stderr, "activation helper: load AppKit: %v\n", err)
		os.Exit(2)
	}
	pool := ffi.GetID(objc.ID(apple.Class("NSAutoreleasePool")), ffi.RegisterName("new"))
	defer ffi.Send(pool, ffi.RegisterName("drain"))
	app := ffi.GetID(objc.ID(apple.Class("NSApplication")), ffi.RegisterName("sharedApplication"))
	ffi.SendInt(app, ffi.RegisterName("setActivationPolicy:"), int(0)) // regular
	const styleTitled = 1
	window := ffi.GetIDOfRectUintUintBool(ffi.GetID(objc.ID(apple.Class("NSWindow")), ffi.RegisterName("alloc")), ffi.RegisterName("initWithContentRect:styleMask:backing:defer:"), apple.Rect(200, 200, 120, 80), uint(styleTitled), uint(2), false)
	ffi.SendBool(window, ffi.RegisterName("setReleasedWhenClosed:"), false)
	ffi.Send(window, ffi.RegisterName("orderFrontRegardless"))
	activate := func() {
		if ffi.GetBoolOfSel(app, ffi.RegisterName("respondsToSelector:"), ffi.RegisterName("activateIgnoringOtherApps:")) {
			ffi.SendBool(app, ffi.RegisterName("activateIgnoringOtherApps:"), true)
		} else {
			ffi.Send(app, ffi.RegisterName("activate"))
		}
		ffi.SendID(window, ffi.RegisterName("makeKeyAndOrderFront:"), objc.ID(0))
	}
	// Exit promptly once the parent test finishes or dies.
	go func() {
		_, _ = io.Copy(io.Discard, os.Stdin)
		os.Exit(0)
	}()
	// Wait until NSApp's event loop is running and this helper holds the front,
	// then stop activating so the test app can take focus back under -activate.
	go func() {
		deadline := time.Now().Add(5 * time.Second)
		var active, key bool
		for {
			apple.OnMainSync(func() {
				active = ffi.GetBool(app, ffi.RegisterName("isActive"))
				key = ffi.GetBool(window, ffi.RegisterName("isKeyWindow"))
				if !active || !key {
					activate()
				}
			})
			if active && key {
				fmt.Fprintln(os.Stdout, "ready")
				return
			}
			if time.Now().After(deadline) {
				fmt.Fprintf(os.Stderr, "activation helper: could not activate within 5s (active=%v, key=%v)\n", active, key)
				os.Exit(1)
			}
			time.Sleep(25 * time.Millisecond)
		}
	}()
	ffi.Send(app, ffi.RegisterName("run"))
}

// startActivationHelper launches a fresh helper process of this test binary and
// waits until it is frontmost, keeping it alive until the test ends so the test
// app can deactivate without depending on any other app on the machine.
func startActivationHelper(t *testing.T) {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatalf("resolve test executable: %v", err)
	}
	cmd := exec.Command(exe)
	cmd.Env = append(os.Environ(), activationHelperEnv+"=1")
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatalf("activation helper stdin: %v", err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatalf("activation helper stdout: %v", err)
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		t.Fatalf("start activation helper: %v", err)
	}
	var stopOnce sync.Once
	stop := func() {
		stopOnce.Do(func() {
			_ = stdin.Close()
			done := make(chan error, 1)
			go func() { done <- cmd.Wait() }()
			select {
			case <-done:
			case <-time.After(2 * time.Second):
				_ = cmd.Process.Kill()
				<-done
			}
		})
	}
	t.Cleanup(stop)
	ready := make(chan error, 1)
	go func() {
		line, err := bufio.NewReader(stdout).ReadString('\n')
		if err != nil {
			ready <- err
			return
		}
		if strings.TrimSpace(line) != "ready" {
			ready <- fmt.Errorf("unexpected output %q", line)
			return
		}
		ready <- nil
	}()
	select {
	case err := <-ready:
		if err != nil {
			stop()
			t.Fatalf("activation helper did not become ready: %v (stderr: %s)", err, strings.TrimSpace(stderr.String()))
		}
	case <-time.After(5 * time.Second):
		stop()
		t.Fatalf("activation helper did not become frontmost within 5s (stderr: %s)", strings.TrimSpace(stderr.String()))
	}
}

// inactive starts the app and puts it in the background with no key window.
// Without -activate (the e2e test sets NSGO_TEST_ACTIVATE=0), it prohibits
// activation so the test touches only its own process. Under -activate
// (NSGO_TEST_ACTIVATE=1), it launches a tiny helper app of its own to take the
// front instead of calling NSApplication.deactivate with no other app to take
// over, which on a CI runner leaves the app active with a window it can no
// longer make key.
func inactive(t *testing.T) *nsgotest.App {
	t.Helper()
	if nsgotest.Target() != "macos" {
		t.Skip("requires the macOS native test host")
	}
	a := nsgotest.Start(t, Root)
	deactivate(t)
	return a
}

// activateSelf brings the test app to the front with a key window, reproducing
// a runner where the test app is already active before deactivation runs.
func activateSelf(t *testing.T) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for {
		type state struct {
			active bool
			key    bool
		}
		done := make(chan state, 1)
		apple.OnMain(func() {
			app := ffi.GetID(objc.ID(apple.Class("NSApplication")), ffi.RegisterName("sharedApplication"))
			if ffi.GetBoolOfSel(app, ffi.RegisterName("respondsToSelector:"), ffi.RegisterName("activateIgnoringOtherApps:")) {
				ffi.SendBool(app, ffi.RegisterName("activateIgnoringOtherApps:"), true)
			} else {
				ffi.Send(app, ffi.RegisterName("activate"))
			}
			windows := ffi.GetID(app, ffi.RegisterName("windows"))
			var win objc.ID
			for i := range ffi.GetInt(windows, ffi.RegisterName("count")) {
				candidate := ffi.GetIDOfInt(windows, ffi.RegisterName("objectAtIndex:"), i)
				if apple.GoString(ffi.GetID(candidate, ffi.RegisterName("title"))) == "NSGo test" {
					win = candidate
					break
				}
				if win == 0 {
					win = candidate
				}
			}
			if win != 0 {
				ffi.Send(win, ffi.RegisterName("makeKeyWindow"))
			}
			done <- state{
				active: ffi.GetBool(app, ffi.RegisterName("isActive")),
				key:    ffi.GetID(app, ffi.RegisterName("keyWindow")) != 0,
			}
		})
		st := <-done
		if st.active && st.key {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("could not activate the test app (active=%v, key=%v)", st.active, st.key)
		}
		time.Sleep(25 * time.Millisecond)
	}
}

func deactivate(t *testing.T) {
	t.Helper()
	activateMode := os.Getenv("NSGO_TEST_ACTIVATE") == "1"
	if activateMode {
		startActivationHelper(t)
	}
	deadline := time.Now().Add(2 * time.Second)
	for {
		type state struct {
			active bool
			key    bool
		}
		done := make(chan state, 1)
		apple.OnMain(func() {
			app := ffi.GetID(objc.ID(apple.Class("NSApplication")), ffi.RegisterName("sharedApplication"))
			// Without -activate (the e2e test sets 0), a prohibited app can never activate, so its field clicks meet an inactive app on every Mac, even one where AppKit would make an inactive window key.
			if os.Getenv("NSGO_TEST_ACTIVATE") == "0" {
				ffi.SendInt(app, ffi.RegisterName("setActivationPolicy:"), int(2)) // prohibited
			}
			if !activateMode {
				ffi.Send(app, ffi.RegisterName("deactivate"))
			}
			active := ffi.GetBool(app, ffi.RegisterName("isActive"))
			w := ffi.GetID(app, ffi.RegisterName("keyWindow"))
			if w != 0 && (!active || !activateMode) {
				ffi.Send(w, ffi.RegisterName("resignKeyWindow"))
			}
			done <- state{
				active: ffi.GetBool(app, ffi.RegisterName("isActive")),
				key:    ffi.GetID(app, ffi.RegisterName("keyWindow")) != 0,
			}
		})
		st := <-done
		if !st.active && !st.key {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("could not deactivate the test app (active=%v, key=%v)", st.active, st.key)
		}
		time.Sleep(25 * time.Millisecond)
	}
}

// requireKeyboard fails the test unless the app is active with a key window.
func requireKeyboard(t *testing.T) {
	t.Helper()
	done := make(chan bool, 1)
	apple.OnMain(func() {
		app := ffi.GetID(objc.ID(apple.Class("NSApplication")), ffi.RegisterName("sharedApplication"))
		done <- ffi.GetBool(app, ffi.RegisterName("isActive")) && ffi.GetID(app, ffi.RegisterName("keyWindow")) != 0
	})
	if !<-done {
		t.Fatal("the focus step left the native app without the keyboard")
	}
}

func TestFocusAndType(t *testing.T) {
	a := inactive(t)
	a.Focus("field")
	requireKeyboard(t)
	a.Type("field", "Native keyboard")
	if v := a.Find("field"); !v.Focused || v.Text != "Native keyboard" {
		t.Fatalf("field focused=%v text=%q", v.Focused, v.Text)
	}
	// Focusing the focused field again keeps the keyboard.
	a.Focus("field")
	requireKeyboard(t)
	a.Clear("field")
	a.Type("field", "Again")
	a.Find("text:Again")
}

func TestImplicitFocusAndType(t *testing.T) {
	if nsgotest.Target() != "macos" {
		t.Skip("requires the macOS native test host")
	}
	a := nsgotest.Start(t, Root)
	if os.Getenv("NSGO_TEST_ACTIVATE") == "1" {
		// Ensure deactivation works even when this process is already active,
		// as happens on a CI runner with no other app in front (#4768).
		activateSelf(t)
	}
	deactivate(t)
	a.Type("field", "Implicit focus")
	requireKeyboard(t)
	a.Find("text:Implicit focus")
}

func TestTabAndKey(t *testing.T) {
	a := inactive(t)
	a.Focus("button")
	if !a.Find("button").Focused {
		t.Fatal("Tab did not focus the button")
	}
	a.Key("Space")
	a.Find("text:Pressed")
}
