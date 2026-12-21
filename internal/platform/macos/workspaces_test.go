//go:build darwin && !ios

package macos

import (
	"testing"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

// TestWindowWorkspacesOutliveTheLevel keeps a window on every space and over full screen spaces whatever its level and constraints become, and gives a window on one space its level's and constraints' behavior back.
func TestWindowWorkspacesOutliveTheLevel(t *testing.T) {
	onMain(func() { windowWorkspacesOutliveTheLevel(t) })
}

func windowWorkspacesOutliveTheLevel(t *testing.T) {
	loadAppKit()
	win := ffi.GetIDOfRectUintUintBool(ffi.GetID(objc.ID(apple.Class("NSWindow")), sel("alloc")), sel("initWithContentRect:styleMask:backing:defer:"), apple.Rect(0, 0, 200, 100), uint(styleTitled|styleResizable), uint(2), false)
	ffi.SendBool(win, sel("setReleasedWhenClosed:"), false)
	defer ffi.Send(win, selRelease)
	s := &surface{window: win}
	const managed = joinAllSpaces | moveToActiveSpace | stationary | ignoresCycle | fullScreenAuxiliary | fullScreenNone
	behavior := func() uint { return ffi.GetUint(win, sel("collectionBehavior")) & managed }
	level := func() int { return ffi.GetInt(win, sel("level")) }

	everywhere := uint(joinAllSpaces | fullScreenAuxiliary | ignoresCycle)
	s.setWorkspaces(driver.WindowWorkspacesAll)
	if got := behavior(); got != everywhere {
		t.Fatalf("on every workspace the behavior is %#x; want %#x", got, everywhere)
	}
	s.setLevel(driver.WindowLevelFloating)
	if got := behavior(); got != everywhere || level() != levelFloating {
		t.Fatalf("floated, the behavior is %#x at level %d; want %#x at %d", got, level(), everywhere, levelFloating)
	}
	s.constraints = driver.WindowConstraints{NoMaximize: true}
	s.applySpaces()
	if got := behavior(); got != everywhere {
		t.Fatalf("with NoMaximize the behavior is %#x; want %#x, an auxiliary window never entering full screen", got, everywhere)
	}
	s.setLevel(driver.WindowLevelDesktop)
	if got, want := behavior(), uint(joinAllSpaces|stationary|ignoresCycle|fullScreenNone); got != want {
		t.Fatalf("at the desktop's level the behavior is %#x; want %#x", got, want)
	}
	s.setLevel(driver.WindowLevelNormal)
	if got := behavior(); got != everywhere {
		t.Fatalf("back at the normal level the behavior is %#x; want %#x", got, everywhere)
	}
	s.setWorkspaces(driver.WindowWorkspacesCurrent)
	if got := behavior(); got != fullScreenNone {
		t.Fatalf("on one workspace the behavior is %#x; want only NoMaximize's %#x", got, uint(fullScreenNone))
	}
}

// TestScreenSaverLevelAbovePopupMenus raises a window at the screen saver's level above other apps' open popup menus (NSPopUpMenuWindowLevel, 101), keeping the workspaces it was on, and back to the normal level.
func TestScreenSaverLevelAbovePopupMenus(t *testing.T) {
	onMain(func() {
		loadAppKit()
		win := ffi.GetIDOfRectUintUintBool(ffi.GetID(objc.ID(apple.Class("NSWindow")), sel("alloc")), sel("initWithContentRect:styleMask:backing:defer:"), apple.Rect(0, 0, 200, 100), uint(0), uint(2), false)
		ffi.SendBool(win, sel("setReleasedWhenClosed:"), false)
		defer ffi.Send(win, selRelease)
		s := &surface{window: win}
		level := func() int { return ffi.GetInt(win, sel("level")) }
		const popUpMenuLevel = 101 // NSPopUpMenuWindowLevel
		s.setWorkspaces(driver.WindowWorkspacesAll)
		s.setLevel(driver.WindowLevelScreenSaver)
		if got := level(); got <= popUpMenuLevel {
			t.Fatalf("at the screen saver's level the window is at %d; want above popup menus' %d", got, popUpMenuLevel)
		}
		if got := ffi.GetUint(win, sel("collectionBehavior")) & joinAllSpaces; got == 0 {
			t.Error("at the screen saver's level the window left every workspace")
		}
		s.setLevel(driver.WindowLevelNormal)
		if got := level(); got != levelNormal {
			t.Fatalf("back at the normal level the window is at %d; want %d", got, levelNormal)
		}
	})
}
