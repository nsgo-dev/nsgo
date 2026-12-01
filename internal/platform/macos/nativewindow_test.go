//go:build darwin && !ios

package macos

import (
	"testing"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

// A window's environment reports its windowNumber, which AppKit maps back to the same NSWindow, and the NSWindow itself; a panel reports its own, and a view a host embeds and a tray icon's surface report none (#2827).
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
		app := objc.ID(apple.Class("NSApplication")).Send(sel("sharedApplication"))
		if found := app.Send(sel("windowWithWindowNumber:"), number); found != window {
			t.Errorf("AppKit maps windowNumber %d to %#x, not the window %#x", number, found, window)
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
