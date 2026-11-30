//go:build darwin && !ios

package macos

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/objcblock"
)

// windowServerMarker starts the line TestWindowServerProbe reports through.
const windowServerMarker = "window server: "

var (
	probeOnce   sync.Once
	probeReason string
)

// requireWindowServer skips the test, naming the capability this machine lacks,
// when its window server cannot put a window on screen, make the app active with
// that window key, or minimise it. The tests here drive a live window, so a
// machine without those cannot run them whatever the code does.
//
// Depot's macOS VMs, which have run the apple job since 2026-11-29, answer none
// of the three and failed these tests on every run (#2771). The capability
// belongs to the machine, not to NSGo, so the tests say what is missing instead
// of reporting a backend regression on every pull request.
func requireWindowServer(t *testing.T) {
	t.Helper()
	probeOnce.Do(probeWindowServer)
	if probeReason != "" {
		t.Skip(probeReason)
	}
}

// probeWindowServer asks TestWindowServerProbe, in a process of its own because
// it starts an app's loop, what this machine's window server can do. The probe
// answers before it stops the loop: stopping it blocks on a machine without a
// session, so the process is killed once its line arrives.
func probeWindowServer() {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestWindowServerProbe$", "-test.v")
	cmd.Env = append(os.Environ(), "NSGO_TEST_WINDOW_SERVER=1")
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		probeReason = fmt.Sprintf("the window server probe did not run: %v", err)
		return
	}
	var stderr strings.Builder
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		probeReason = fmt.Sprintf("the window server probe did not run: %v", err)
		return
	}
	defer func() {
		cancel()
		cmd.Wait()
	}()
	scanner := bufio.NewScanner(stdout)
	for scanner.Scan() {
		reason, ok := strings.CutPrefix(strings.TrimSpace(scanner.Text()), windowServerMarker)
		if !ok {
			continue
		}
		if reason != "ok" {
			probeReason = reason
		}
		return
	}
	probeReason = fmt.Sprintf("the window server probe answered nothing (%v):\n%s", ctx.Err(), stderr.String())
}

// TestWindowServerProbe reports, as windowServerMarker and then either ok or
// what this machine cannot do, whether a plain window can be the session's.
func TestWindowServerProbe(t *testing.T) {
	if os.Getenv("NSGO_TEST_WINDOW_SERVER") != "1" {
		t.Skip("requireWindowServer runs this probe in a process of its own")
	}
	onMain(func() {
		loadAppKit()
		pool := objc.ID(apple.Class("NSAutoreleasePool")).Send(selNew)
		defer pool.Send(sel("drain"))
		app := nsApp()
		app.Send(sel("setActivationPolicy:"), policyRegular)
		window := objc.ID(apple.Class("NSWindow")).Send(selAlloc).Send(sel("initWithContentRect:styleMask:backing:defer:"),
			apple.Rect(200, 200, 240, 160), uint(styleTitled|styleMiniaturizable), uint(2), false)
		window.Send(sel("setReleasedWhenClosed:"), false)
		defer func() {
			window.Send(sel("close"))
			window.Send(selRelease)
		}()
		window.Send(sel("orderFrontRegardless"))
		app.Send(sel("activateIgnoringOtherApps:"), true)
		window.Send(sel("makeKeyAndOrderFront:"), objc.ID(0))
		// Activation completes only once the app runs its loop, so each check waits
		// until the launch settles; a window that never becomes key is a machine
		// without a session rather than a slow one, so the wait is short.
		reason, checked, settle := "", false, time.Now().Add(4*time.Second)
		var timer objc.ID
		check := objcblock.New(func(_ objc.Block, _ objc.ID) {
			switch {
			case !objc.Send[bool](app, sel("isActive")) || !objc.Send[bool](window, sel("isKeyWindow")):
				if time.Now().Before(settle) {
					return
				}
				reason = "the app cannot become active and make a window key, so no window here takes part in the session"
			case !windowIsOnScreen(window):
				reason = "the window server draws no window this app orders front"
			default:
				window.Send(sel("miniaturize:"), objc.ID(0))
				if !panelTestPump(func() bool { return objc.Send[bool](window, sel("isMiniaturized")) }, 2*time.Second) {
					reason = "AppKit does not minimise a window here"
				}
			}
			checked = true
			verdict := reason
			if verdict == "" {
				verdict = "ok"
			}
			reportWindowServer(verdict)
			timer.Send(sel("invalidate"))
			app.Send(sel("stop:"), app)
		})
		timer = objc.ID(apple.Class("NSTimer")).Send(sel("scheduledTimerWithTimeInterval:repeats:block:"), 0.1, true, check)
		app.Send(sel("run"))
		if !checked {
			reportWindowServer("the app's loop returned before the probe could check the session")
		}
	})
}

// reportWindowServer prints the probe's verdict and ends the process, since a
// step of the apple job reads its exit code to know whether this machine can run
// the window tests at all. A caller inside the parent's own test process only
// ever reads the line, and kills the probe once it arrives.
func reportWindowServer(verdict string) {
	fmt.Println(windowServerMarker + verdict)
	if verdict != "ok" {
		os.Exit(1)
	}
}

// windowIsOnScreen reports whether the window server lists window among the
// windows it shows, the same list whose picture CGWindowListCreateImage reads.
func windowIsOnScreen(window objc.ID) bool {
	cg, err := purego.Dlopen("/System/Library/Frameworks/CoreGraphics.framework/CoreGraphics", purego.RTLD_NOW)
	if err != nil {
		return false
	}
	if _, err := purego.Dlsym(cg, "CGWindowListCopyWindowInfo"); err != nil {
		return false
	}
	var windowList func(option, relativeToWindow uint32) uintptr
	purego.RegisterLibFunc(&windowList, cg, "CGWindowListCopyWindowInfo")
	const onScreenOnly = 1 << 0
	info := windowList(onScreenOnly, 0)
	if info == 0 {
		return false
	}
	// CFArray is toll free bridged, so the window dictionaries answer to NSArray's and NSDictionary's selectors.
	windows := objc.ID(info)
	defer windows.Send(selRelease)
	key := apple.NSString("kCGWindowNumber")
	number := objc.Send[int](window, sel("windowNumber"))
	for i, count := 0, int(objc.Send[uint](windows, sel("count"))); i < count; i++ {
		entry := windows.Send(sel("objectAtIndex:"), uint(i))
		if objc.Send[int](entry.Send(sel("objectForKey:"), key), sel("intValue")) == number {
			return true
		}
	}
	return false
}
