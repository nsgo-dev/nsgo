//go:build darwin && !ios

package macos

import (
	"context"
	"os"
	"os/exec"
	"runtime"
	"testing"
	"time"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

// Each child creates and closes many windows in one process; fresh children also exercise the observers installed only when the first window opens.
func TestWindowObserversSurviveGC(t *testing.T) {
	if os.Getenv("NSGO_OBSERVER_STRESS_CHILD") != "1" {
		executable, err := os.Executable()
		if err != nil {
			t.Fatal(err)
		}
		for child := range 6 {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			cmd := exec.CommandContext(ctx, executable, "-test.run=^TestWindowObserversSurviveGC$", "-test.timeout=25s")
			cmd.Env = append(os.Environ(), "NSGO_OBSERVER_STRESS_CHILD=1", "GOGC=1", "GOTRACEBACK=all")
			output, err := cmd.CombinedOutput()
			cancel()
			if err != nil {
				t.Fatalf("observer stress child %d: %v\n%s", child, err, output)
			}
		}
		return
	}
	for iteration := range 48 {
		var callbacks int
		onMain(func() {
			loadAppKit()
			pool := ffi.GetID(objc.ID(apple.Class("NSAutoreleasePool")), selNew)
			defer ffi.Send(pool, sel("drain"))
			window := ffi.GetIDOfRectUintUintBool(ffi.GetID(objc.ID(classWindow), selAlloc), sel("initWithContentRect:styleMask:backing:defer:"), apple.Rect(0, 0, 160, 100), uint(0), uint(2), false)
			ffi.SendBool(window, sel("setReleasedWhenClosed:"), false)
			s := newSurface(Options{Width: 160, Height: 100}, false)
			s.window = window
			ffi.SendID(window, sel("setContentView:"), s.native)
			s.observe()
			center := ffi.GetID(objc.ID(apple.Class("NSNotificationCenter")), sel("defaultCenter"))
			name := apple.NSString("NSGoObserverStress")
			stop := apple.Observe(center, name, func(objc.ID) { callbacks++ })
			runtime.GC()
			ffi.SendIDID(center, sel("postNotificationName:object:"), name, window)
			stop()
			stop()
			ffi.SendIDID(center, sel("postNotificationName:object:"), name, window)
			s.close()
			delete(views, s.native)
			ffi.Send(s.native, selRelease)
			ffi.Send(window, sel("close"))
			ffi.Send(window, selRelease)
		})
		if callbacks != 1 {
			t.Fatalf("window %d: observer called %d times, want one before removal", iteration, callbacks)
		}
	}
}
