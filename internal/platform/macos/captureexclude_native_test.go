//go:build darwin && !ios

package macos

import (
	"context"
	"fmt"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

// TestWindowExcludedFromScreenCapture reads the screen under an opaque magenta window as another process does, with screencapture: the screen shows the window until it is excluded from capture, what is behind it while it is, and the window again once it is not, unless the window server keeps its sharing type at none, which the surface then reports as still excluded. A window excluded before it first shows never appears in the screen's picture. It needs a display and the Screen Recording permission for the process running it, and skips without them. AppKit's process lifetime is the test's, so it runs in a process of its own (#2826).
func TestWindowExcludedFromScreenCapture(t *testing.T) {
	if testing.Short() {
		t.Skip("shows a window and reads the screen")
	}
	if _, err := exec.LookPath("screencapture"); err != nil {
		t.Skip("no screencapture to read the screen with")
	}
	if os.Getenv("NSGO_TEST_CAPTURE_PROCESS") != t.Name() {
		ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
		defer cancel()
		cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^"+t.Name()+"$", "-test.v")
		cmd.Env = append(os.Environ(), "NSGO_TEST_CAPTURE_PROCESS="+t.Name(), "HOME="+t.TempDir())
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		t.Logf("%s", out)
		return
	}
	dir := t.TempDir()
	onMain(func() {
		loadAppKit()
		pool := ffi.GetID(objc.ID(apple.Class("NSAutoreleasePool")), selNew)
		defer ffi.Send(pool, sel("drain"))
		ffi.SendInt(nsApp(), sel("setActivationPolicy:"), policyRegular)
		ffi.Send(nsApp(), sel("finishLaunching"))
		visible := screenFrames("visibleFrame")[0]
		mainHeight := screenFrames("frame")[0].Size.Height
		magenta := ffi.GetIDOfFloatFloatFloatFloat(objc.ID(apple.Class("NSColor")), sel("colorWithSRGBRed:green:blue:alpha:"), 1.0, 0.0, 1.0, 1.0)
		open := func(deferred bool) objc.ID {
			const borderless = 0
			w := ffi.GetIDOfRectUintUintBool(ffi.GetID(objc.ID(classWindow), selAlloc), sel("initWithContentRect:styleMask:backing:defer:"), apple.Rect(visible.Origin.X+120, visible.Origin.Y+120, 200, 140), uint(borderless), uint(2), deferred)
			ffi.SendBool(w, sel("setReleasedWhenClosed:"), false)
			ffi.SendBool(w, sel("setOpaque:"), true)
			ffi.SendID(w, sel("setBackgroundColor:"), magenta)
			ffi.SendInt(w, sel("setLevel:"), levelStatus+1)
			return w
		}
		show := func(w objc.ID) {
			ffi.Send(w, sel("orderFrontRegardless"))
			ffi.Send(w, sel("display"))
			panelTestPump(func() bool { return windowIsOnScreen(w) }, 2*time.Second)
		}
		shots := 0
		// shown reports whether the middle of the window's frame is magenta in a screenshot screencapture takes of it, in the global top-left coordinates it takes.
		shown := func(w objc.ID) (bool, string, error) {
			f := ffi.GetRect(w, sel("frame"))
			x, y := int(f.Origin.X+f.Size.Width/2)-10, int(mainHeight-f.Origin.Y-f.Size.Height/2)-10
			shots++
			path := filepath.Join(dir, fmt.Sprintf("shot%d.png", shots))
			if out, err := exec.Command("screencapture", "-x", "-t", "png", fmt.Sprintf("-R%d,%d,20,20", x, y), path).CombinedOutput(); err != nil {
				return false, "", fmt.Errorf("screencapture: %v: %s", err, out)
			}
			file, err := os.Open(path)
			if err != nil {
				return false, "", err
			}
			defer file.Close()
			img, err := png.Decode(file)
			if err != nil {
				return false, "", err
			}
			b := img.Bounds()
			r, g, bl, _ := img.At((b.Min.X+b.Max.X)/2, (b.Min.Y+b.Max.Y)/2).RGBA()
			r, g, bl = r>>8, g>>8, bl>>8
			// The display's color space moves sRGB magenta's channels a little.
			return r > 180 && g < 100 && bl > 180, fmt.Sprintf("%02x%02x%02x", r, g, bl), nil
		}
		// gated is set once the screen is known to show the window, after which a screenshot that fails fails the test rather than count as one without the window.
		gated := false
		// wait takes screenshots until the window's magenta is shown or not, as want says, and reports whether it got there and what the last one showed.
		wait := func(w objc.ID, want bool, timeout time.Duration) (bool, string) {
			deadline := time.Now().Add(timeout)
			for {
				panelTestPump(func() bool { return false }, 50*time.Millisecond)
				got, seen, err := shown(w)
				if err != nil {
					if gated {
						t.Fatal(err)
					}
					return false, err.Error()
				}
				if got == want {
					return true, seen
				}
				if time.Now().After(deadline) {
					return false, seen
				}
			}
		}

		window := open(false)
		defer func() {
			ffi.Send(window, sel("close"))
			ffi.Send(window, selRelease)
		}()
		s := &surface{window: window}
		show(window)
		if ok, seen := wait(window, true, 3*time.Second); !ok {
			t.Skipf("the screen under the window reads %s, not its magenta: no display, or no Screen Recording permission for this process", seen)
		}
		gated = true

		s.setExcludedFromCapture(true)
		if ok, seen := wait(window, false, 3*time.Second); !ok {
			t.Errorf("the screen still shows a window excluded from capture (%s)", seen)
		}
		s.setExcludedFromCapture(false)
		if s.excludedFromCapture {
			t.Log("the window server kept the window's sharing type at none after it was set back to read-only")
			if appeared, seen := wait(window, true, time.Second); appeared {
				t.Errorf("the screen shows a window the surface says is still excluded (%s)", seen)
			}
		} else if ok, seen := wait(window, true, 3*time.Second); !ok {
			t.Errorf("the screen shows %s under a window no longer excluded; want its magenta", seen)
		}
		ffi.SendID(window, sel("orderOut:"), objc.ID(0))

		// A deferred window has no window-server window until it first shows, as one NSGo opens with ExcludeFromCapture has none when the option is applied.
		first := open(true)
		defer func() {
			ffi.Send(first, sel("close"))
			ffi.Send(first, selRelease)
		}()
		f := &surface{window: first}
		f.setExcludedFromCapture(true)
		show(first)
		if appeared, seen := wait(first, true, time.Second); appeared {
			t.Errorf("the screen shows a window excluded before it first showed (%s)", seen)
		}
		f.setExcludedFromCapture(false)
		if f.excludedFromCapture {
			t.Error("a deferred window keeps its sharing type at none once set back to read-only")
		} else if ok, seen := wait(first, true, 3*time.Second); !ok {
			t.Errorf("the screen shows %s under a window no longer excluded; want its magenta", seen)
		}
	})
}
