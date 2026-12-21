//go:build darwin && !ios

package macos

import (
	"testing"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

func TestModalFocusIgnoresOverlayPanel(t *testing.T) {
	onMain(func() {
		loadAppKit()
		ffi.Send(objc.ID(apple.Class("NSApplication")), sel("sharedApplication"))
		registerOverlayPanels()
		window := func(class objc.Class) objc.ID {
			return ffi.GetIDOfRectUintUintBool(ffi.GetID(objc.ID(class), selAlloc), sel("initWithContentRect:styleMask:backing:defer:"), apple.Rect(0, 0, 320, 240), uint(0), uint(2), false)
		}
		owner, panel := window(apple.Class("NSWindow")), window(classOverlayPanel)
		defer ffi.Send(owner, selRelease)
		defer ffi.Send(panel, selRelease)
		s := &surface{window: owner}
		p := &overlayPanel{s: s, owner: owner, panel: panel, focused: true}
		prev := overlayPanels
		overlayPanels = append(overlayPanels, p)
		defer func() { overlayPanels = prev }()

		ffi.SendID(panel, selMakeFirstResponer, objc.ID(0))
		if got := s.firstResponder(); got != panel {
			t.Fatalf("first responder = %#x, want overlay panel %#x", got, panel)
		}
		modal := &view{surface: s, kind: driver.KindModal}
		s.modalCame(modal)
		if modal.focusBefore != 0 {
			t.Errorf("modal saved the panel as a view: %#x", modal.focusBefore)
		}
		s.modalGone(modal)
		if got := s.firstResponder(); got != panel {
			t.Errorf("dismissal moved focus from the panel to %#x", got)
		}
	})
}

func TestModalFocusRestoresViewThroughNestedDismissal(t *testing.T) {
	onMain(func() {
		loadAppKit()
		ffi.Send(objc.ID(apple.Class("NSApplication")), sel("sharedApplication"))
		w := ffi.GetIDOfRectUintUintBool(ffi.GetID(objc.ID(apple.Class("NSWindow")), selAlloc), sel("initWithContentRect:styleMask:backing:defer:"), apple.Rect(0, 0, 320, 240), uint(0), uint(2), false)
		defer ffi.Send(w, selRelease)
		s := &surface{window: w, native: ffi.GetID(w, sel("contentView"))}
		add := func(parent objc.ID, class string) objc.ID {
			n := ffi.GetID(objc.ID(apple.Class(class)), selNew)
			ffi.SendID(parent, selAddSubview, n)
			ffi.Send(n, selRelease)
			return n
		}
		before := add(s.native, "NSTextView")
		outer := &view{surface: s, kind: driver.KindModal, native: add(s.native, "NSView")}
		inside := add(outer.native, "NSTextView")
		inner := &view{surface: s, kind: driver.KindModal}
		if !s.makeFirstResponder(before) {
			t.Fatal("could not focus the original view")
		}
		s.modalCame(outer)
		if !s.makeFirstResponder(inside) {
			t.Fatal("could not focus the outer modal's view")
		}
		s.modalCame(inner)
		// Closing the older modal first must pass its focus target to the newer one.
		s.modalGone(outer)
		s.makeFirstResponder(0)
		s.modalGone(inner)
		if got := s.firstResponder(); got != before {
			t.Errorf("restored first responder = %#x, want original view %#x", got, before)
		}
	})
}

// WebKit can make its content view the first responder. Observe the host window, including one belonging to another app, rather than subclassing it.
func TestWebFocusFollowsTheHostWindow(t *testing.T) {
	onMain(func() {
		loadAppKit()
		ffi.Send(objc.ID(apple.Class("NSApplication")), sel("sharedApplication"))
		observeApp()
		window := func() objc.ID {
			return ffi.GetIDOfRectUintUintBool(ffi.GetID(objc.ID(apple.Class("NSWindow")), selAlloc), sel("initWithContentRect:styleMask:backing:defer:"), apple.Rect(0, 0, 320, 240), uint(0), uint(2), false)
		}
		first, second := window(), window()
		defer ffi.Send(first, selRelease)
		defer ffi.Send(second, selRelease)
		holder := ffi.GetID(objc.ID(apple.Class("NSView")), selNew)
		defer ffi.Send(holder, selRelease)
		ffi.SendID(first, sel("setContentView:"), holder)
		s := &surface{window: first, native: holder, embedded: true}
		views[holder] = &view{surface: s}
		defer delete(views, holder)
		web := apple.NewWeb(holder)
		defer web.Close()
		web.Dispatch = func(driver.Event) {}
		web.Configure(&driver.WebConfig{})
		v := &view{surface: s, kind: driver.KindWeb, native: holder}
		views[web.View()] = v
		defer delete(views, web.View())
		s.observeResponder()
		defer func() { s.stopResponder() }()
		focus := func(w, responder objc.ID, want *view) {
			t.Helper()
			if !ffi.GetBoolOfID(w, sel("makeFirstResponder:"), responder) {
				t.Fatal("the window refused the focus")
			}
			if s.webFocus != want {
				t.Errorf("focused page = %p, want %p", s.webFocus, want)
			}
		}
		focus(first, web.View(), v)
		focus(first, first, nil)
		focus(first, web.View(), v)
		// Reattaching an embedded surface must stop watching the old window.
		ffi.SendID(second, sel("setContentView:"), holder)
		s.window = second
		s.observeResponder()
		focus(second, web.View(), v)
		focus(first, first, v)
		focus(second, second, nil)
	})
}
