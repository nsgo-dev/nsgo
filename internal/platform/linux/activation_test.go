//go:build linux && !android

package linux

import (
	"slices"
	"testing"
	"time"
	"unsafe"
)

type stubWindowOps struct {
	calls     []string
	mapped    map[uintptr]bool
	visible   map[uintptr]bool
	active    map[uintptr]bool
	surfaces  map[uintptr]uintptr
	topStates map[uintptr]uint32
}

func installStubWindowOps(t *testing.T) *stubWindowOps {
	t.Helper()
	ops := &stubWindowOps{
		mapped:    map[uintptr]bool{},
		visible:   map[uintptr]bool{},
		active:    map[uintptr]bool{},
		surfaces:  map[uintptr]uintptr{},
		topStates: map[uintptr]uint32{},
	}

	prevMapped := gtkWidgetGetMapped
	prevUnminimize := gtkWindowUnminimize
	prevSetVisible := gtkWidgetSetVisible
	prevGetVisible := gtkWidgetGetVisible
	prevPresent := gtkWindowPresent
	prevStartupID := gtkWindowSetStartupID
	prevIsActive := gtkWindowIsActive
	prevNativeSurface := gtkNativeGetSurface
	prevToplevelState := gdkToplevelGetState
	prevBindX11 := bindX11Panels
	prevX11Ready := x11PanelsReady
	prevActivation := activation

	gtkWidgetGetMapped = func(win uintptr) int32 {
		if ops.mapped[win] {
			return 1
		}
		return 0
	}
	gtkWindowUnminimize = func(win uintptr) {
		ops.calls = append(ops.calls, "unminimize")
	}
	gtkWidgetSetVisible = func(win uintptr, vis int32) {
		if vis != 0 {
			ops.calls = append(ops.calls, "show")
			ops.visible[win] = true
			ops.mapped[win] = true
		} else {
			ops.calls = append(ops.calls, "hide")
			ops.visible[win] = false
			ops.mapped[win] = false
		}
	}
	gtkWidgetGetVisible = func(win uintptr) int32 {
		if ops.visible[win] {
			return 1
		}
		return 0
	}
	gtkWindowPresent = func(win uintptr) {
		ops.calls = append(ops.calls, "present")
		ops.visible[win] = true
		ops.mapped[win] = true
	}
	gtkWindowSetStartupID = func(win uintptr, id *byte) {
		ops.calls = append(ops.calls, "startup:"+goString(uintptr(unsafe.Pointer(id))))
	}
	gtkWindowIsActive = func(win uintptr) int32 {
		if ops.active[win] {
			return 1
		}
		return 0
	}
	gtkNativeGetSurface = func(win uintptr) uintptr {
		return ops.surfaces[win]
	}
	gdkToplevelGetState = func(surface uintptr) uint32 {
		return ops.topStates[surface]
	}
	bindX11Panels = func() {}
	x11PanelsReady = false
	activation = struct {
		token string
		given time.Time
	}{}

	t.Cleanup(func() {
		gtkWidgetGetMapped = prevMapped
		gtkWindowUnminimize = prevUnminimize
		gtkWidgetSetVisible = prevSetVisible
		gtkWidgetGetVisible = prevGetVisible
		gtkWindowPresent = prevPresent
		gtkWindowSetStartupID = prevStartupID
		gtkWindowIsActive = prevIsActive
		gtkNativeGetSurface = prevNativeSurface
		gdkToplevelGetState = prevToplevelState
		bindX11Panels = prevBindX11
		x11PanelsReady = prevX11Ready
		activation = prevActivation
	})
	return ops
}

func TestPrepareShowPreservesPreFirstShowMinimize(t *testing.T) {
	t.Run("presentWindow", func(t *testing.T) {
		ops := installStubWindowOps(t)
		w := &window{win: 0x100}

		// First show must not call gtk_window_unminimize so an intentional
		// minimize requested before first show is preserved.
		w.presentWindow()
		if want := []string{"show", "present"}; !slices.Equal(ops.calls, want) {
			t.Fatalf("first presentWindow calls = %v, want %v", ops.calls, want)
		}
		if !w.shownOnce {
			t.Fatal("shownOnce was not set after first presentWindow")
		}
	})

	t.Run("showWindow", func(t *testing.T) {
		ops := installStubWindowOps(t)
		w := &window{win: 0x101}

		w.showWindow()
		if want := []string{"show"}; !slices.Equal(ops.calls, want) {
			t.Fatalf("first showWindow calls = %v, want %v", ops.calls, want)
		}
		if !w.shownOnce {
			t.Fatal("shownOnce was not set after first showWindow")
		}
	})
}

func TestReopenHiddenWindowUnminimizesBeforeMapping(t *testing.T) {
	t.Run("presentWindow with activation token", func(t *testing.T) {
		ops := installStubWindowOps(t)
		w := &window{win: 0x200}

		// Initial show -> hide -> tray Focus reopen.
		w.presentWindow()
		ops.calls = nil
		gtkWidgetSetVisible(w.win, 0)
		ops.calls = nil

		grantActivation("tray-token-1")
		w.presentWindow()
		want := []string{"unminimize", "startup:tray-token-1", "show", "present"}
		if !slices.Equal(ops.calls, want) {
			t.Fatalf("reopen presentWindow calls = %v, want %v", ops.calls, want)
		}
	})

	t.Run("showWindow with activation token", func(t *testing.T) {
		ops := installStubWindowOps(t)
		w := &window{win: 0x201}

		// Initial show -> hide -> tray Show reopen with activation token.
		w.presentWindow()
		gtkWidgetSetVisible(w.win, 0)
		ops.calls = nil

		grantActivation("tray-token-2")
		w.showWindow()
		want := []string{"unminimize", "startup:tray-token-2", "show", "present"}
		if !slices.Equal(ops.calls, want) {
			t.Fatalf("reopen showWindow (with token) calls = %v, want %v", ops.calls, want)
		}
	})

	t.Run("showWindow without activation token", func(t *testing.T) {
		ops := installStubWindowOps(t)
		w := &window{win: 0x202}

		// Initial show -> hide -> non-activating Show reopen.
		w.presentWindow()
		gtkWidgetSetVisible(w.win, 0)
		ops.calls = nil

		w.showWindow()
		want := []string{"unminimize", "show"}
		if !slices.Equal(ops.calls, want) {
			t.Fatalf("reopen showWindow (no token) calls = %v, want %v", ops.calls, want)
		}
	})

	t.Run("repeated hide and reopen cycles", func(t *testing.T) {
		ops := installStubWindowOps(t)
		w := &window{win: 0x203}

		w.presentWindow()
		for i := range 2 {
			gtkWidgetSetVisible(w.win, 0)
			ops.calls = nil
			if i == 0 {
				w.presentWindow()
				if want := []string{"unminimize", "show", "present"}; !slices.Equal(ops.calls, want) {
					t.Fatalf("cycle %d presentWindow calls = %v, want %v", i, ops.calls, want)
				}
			} else {
				w.showWindow()
				if want := []string{"unminimize", "show"}; !slices.Equal(ops.calls, want) {
					t.Fatalf("cycle %d showWindow calls = %v, want %v", i, ops.calls, want)
				}
			}
		}
	})
}

func TestMappedWindowDoesNotCallUnminimize(t *testing.T) {
	ops := installStubWindowOps(t)
	w := &window{win: 0x300}
	ops.surfaces[w.win] = 0x301

	// Show once; window stays mapped.
	w.presentWindow()
	ops.calls = nil

	// Presenting an already-mapped window (for example restoring a mapped
	// minimized window) must not call gtk_window_unminimize, which would
	// trigger an extra present before gtkWindowSetStartupID / gtkWindowPresent.
	ops.topStates[0x301] = toplevelMinimized
	grantActivation("tray-token-3")
	w.showWindow()
	if want := []string{"startup:tray-token-3", "show", "present"}; !slices.Equal(ops.calls, want) {
		t.Fatalf("mapped showWindow calls = %v, want %v", ops.calls, want)
	}

	// Non-activating showWindow on an already-mapped non-minimized window must
	// not call gtk_window_unminimize (which would steal focus on X11).
	ops.topStates[0x301] = 0
	ops.calls = nil
	w.showWindow()
	if want := []string{"show"}; !slices.Equal(ops.calls, want) {
		t.Fatalf("mapped non-activating showWindow calls = %v, want %v", ops.calls, want)
	}
}

func TestSyncOwnedVisibilityUnminimizesReopenedChild(t *testing.T) {
	ops := installStubWindowOps(t)
	parent := &window{win: 0x400, visible: true, shownOnce: true}
	child := &window{win: 0x401, parentWindow: parent, visible: true}
	ops.visible[parent.win] = true
	ops.mapped[parent.win] = true

	childHandle := registerWindow(child)
	t.Cleanup(func() { windowHandles.Delete(childHandle) })

	// First time showing child: must not unminimize.
	parent.syncOwnedVisibility()
	if want := []string{"show"}; !slices.Equal(ops.calls, want) {
		t.Fatalf("first syncOwnedVisibility calls = %v, want %v", ops.calls, want)
	}

	// Hide parent -> hides child.
	ops.visible[parent.win] = false
	ops.mapped[parent.win] = false
	ops.calls = nil
	parent.syncOwnedVisibility()
	if want := []string{"hide"}; !slices.Equal(ops.calls, want) {
		t.Fatalf("hide syncOwnedVisibility calls = %v, want %v", ops.calls, want)
	}

	// Show parent again -> child is unmapped and previously shown, so it
	// clears sticky minimize before mapping.
	ops.visible[parent.win] = true
	ops.mapped[parent.win] = true
	ops.calls = nil
	parent.syncOwnedVisibility()
	if want := []string{"unminimize", "show"}; !slices.Equal(ops.calls, want) {
		t.Fatalf("reopen syncOwnedVisibility calls = %v, want %v", ops.calls, want)
	}
}
