//go:build darwin && !ios

package macos

import (
	"os"
	"testing"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

// A window's environment reports its windowNumber, which the window server lists as this process's window, and the NSWindow itself; a panel reports its own, and a view a host embeds and a tray icon's surface report none (#2827).
func TestNativeWindowHandle(t *testing.T) {
	onMain(func() {
		loadAppKit()
		pool := ffi.GetID(objc.ID(apple.Class("NSAutoreleasePool")), selNew)
		defer ffi.Send(pool, sel("drain"))
		window := ffi.GetIDOfRectUintUintBool(ffi.GetID(objc.ID(classWindow), selAlloc), sel("initWithContentRect:styleMask:backing:defer:"), apple.Rect(0, 0, 160, 100), uint(styleTitled|styleClosable), uint(2), false)
		ffi.SendBool(window, sel("setReleasedWhenClosed:"), false)
		s := newSurface(Options{Width: 160, Height: 100}, false)
		s.window, s.id = window, 1
		ffi.SendID(window, sel("setContentView:"), s.native)
		defer apple.OnMain(func() {
			delete(surfaces, s)
			delete(views, s.native)
			ffi.Send(s.native, selRelease)
			ffi.Send(window, sel("close"))
			ffi.Send(window, selRelease)
		})

		number := ffi.GetInt(window, sel("windowNumber"))
		want := driver.NativeHandle{Kind: driver.NativeHandleAppKit, Handle: uintptr(number), Object: uintptr(window)}
		if got := s.environment().NativeWindow; number <= 0 || got != want {
			t.Fatalf("a window with windowNumber %d reports %+v, want %+v", number, got, want)
		}
		// The window server lists the number as one of this process's windows, as ScreenCaptureKit and CGWindowListCopyWindowInfo name it.
		const listAll = 0
		if !loadWindowList() {
			t.Fatal("CoreGraphics' window list did not load")
		}
		info := ffi.CGWindowListCopyWindowInfo(listAll, 0)
		if info == 0 {
			t.Fatal("CGWindowListCopyWindowInfo lists no windows")
		}
		defer apple.Release(uintptr(info))
		numberKey, ownerKey := apple.NSString("kCGWindowNumber"), apple.NSString("kCGWindowOwnerPID")
		var listed []int
		found := false
		for i := range ffi.GetUint(info, sel("count")) {
			entry := ffi.GetIDOfUint(info, sel("objectAtIndex:"), i)
			if ffi.GetInt(ffi.GetIDOfID(entry, sel("objectForKey:"), ownerKey), sel("integerValue")) != os.Getpid() {
				continue
			}
			n := ffi.GetInt(ffi.GetIDOfID(entry, sel("objectForKey:"), numberKey), sel("integerValue"))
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
