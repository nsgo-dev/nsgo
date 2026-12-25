//go:build darwin && !ios

package macos

import (
	"os"
	"testing"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

// A window's environment reports its windowNumber, which the window server lists as this process's window, and the NSWindow itself; a panel reports its own, and a view a host embeds and a tray icon's surface report none (#2827).
func TestNativeWindowHandle(t *testing.T) {
	onMain(func() {
		loadAppKit()
		pool := objc.ID(apple.Class("NSAutoreleasePool")).Send(selNew)
		defer pool.Send(sel("drain"))
		window := objc.ID(classWindow).Send(selAlloc).Send(sel("initWithContentRect:styleMask:backing:defer:"),
			apple.Rect(0, 0, 160, 100), uint(styleTitled|styleClosable), uint(2), false)
		window.Send(sel("setReleasedWhenClosed:"), false)
		s := newSurface(Options{Width: 160, Height: 100}, false)
		s.window, s.id = window, 1
		window.Send(sel("setContentView:"), s.native)
		defer apple.OnMain(func() {
			delete(surfaces, s)
			delete(views, s.native)
			s.native.Send(selRelease)
			window.Send(sel("close"))
			window.Send(selRelease)
		})

		number := objc.Send[int](window, sel("windowNumber"))
		want := driver.NativeHandle{Kind: driver.NativeHandleAppKit, Handle: uintptr(number), Object: uintptr(window)}
		if got := s.environment().NativeWindow; number <= 0 || got != want {
			t.Fatalf("a window with windowNumber %d reports %+v, want %+v", number, got, want)
		}
		// The window server lists the number as one of this process's windows, as ScreenCaptureKit and CGWindowListCopyWindowInfo name it.
		const listAll = 0
		if !loadWindowList() {
			t.Fatal("CoreGraphics' window list did not load")
		}
		info := cgWindowListCopyWindowInfo(listAll, 0)
		if info == 0 {
			t.Fatal("CGWindowListCopyWindowInfo lists no windows")
		}
		defer apple.Release(uintptr(info))
		numberKey, ownerKey := apple.NSString("kCGWindowNumber"), apple.NSString("kCGWindowOwnerPID")
		var listed []int
		found := false
		for i := range objc.Send[uint](info, sel("count")) {
			entry := info.Send(sel("objectAtIndex:"), i)
			if objc.Send[int](entry.Send(sel("objectForKey:"), ownerKey), sel("integerValue")) != os.Getpid() {
				continue
			}
			n := objc.Send[int](entry.Send(sel("objectForKey:"), numberKey), sel("integerValue"))
			listed = append(listed, n)
			if n == number {
				found = true
			}
		}
		switch {
		case len(listed) == 0:
			t.Log("the window server lists none of this process's windows, as for a process outside the login session's GUI: kCGWindowNumber not checked")
		case !found:
			t.Errorf("the window server lists this process's windows %v, not windowNumber %d", listed, number)
		}

		s.kind = driver.SurfacePanel
		if got := s.environment().NativeWindow; got != want {
			t.Errorf("a panel reports %+v, want %+v", got, want)
		}
		s.kind = driver.SurfaceTrayIcon
		if got := s.environment().NativeWindow; got != (driver.NativeHandle{}) {
			t.Errorf("a tray icon's surface reports %+v, want none", got)
		}
		s.kind = driver.SurfaceWindow
		s.embedded = true
		if got := s.environment().NativeWindow; got != (driver.NativeHandle{}) {
			t.Errorf("an embedded view reports %+v, want none", got)
		}
		s.embedded = false
	})
}
