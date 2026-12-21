//go:build windows

package windows

import (
	"runtime"
	"testing"
	"time"
	"unsafe"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/windows/ffi"
)

func TestExplicitFullScreenRestoresWindowFrame(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	const title = "nsgo-explicit-full-screen"
	done := make(chan struct{})
	go func() {
		runtime.LockOSThread()
		defer close(done)
		Run(func(*core.Scope) core.Node { return core.View{} }, Options{Title: title, Width: 320, Height: 220})
	}()
	hwnd := waitForWindow(t, title, done)
	t.Cleanup(func() {
		ffi.PostMessageW(hwnd, wmClose, 0, 0)
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			t.Error("the app did not close")
		}
	})
	onMain(t, hwnd, func(w *window) {
		placements := monitorLayout()
		if len(placements) == 0 {
			t.Error("no monitor for the test window")
			return
		}
		frame := func() rect {
			var r rect
			ffi.GetWindowRect(hwnd, unsafe.Pointer(&r))
			return r
		}
		before := frame()
		target := placements[len(placements)-1]
		w.setFullScreen(true, target.display.ID)
		if got := frame(); got != target.info.Monitor || !w.chrome.fullScreen {
			t.Errorf("full screen = %v, want monitor %v", got, target.info.Monitor)
		}
		saved := w.chrome.savedPlace
		w.setFullScreen(true, target.display.ID)
		if w.chrome.savedPlace != saved || frame() != target.info.Monitor {
			t.Error("repeated entry changed the saved placement or the window")
		}
		w.setFullScreen(false, "")
		if got := frame(); got != before || w.chrome.fullScreen {
			t.Errorf("restored frame = %v, want %v", got, before)
		}
	})
}

// TestF11TogglesTheWindowItWentTo opens two windows and a panel on a hidden root, as nsgo.Run does: F11 takes the window it went to in and out of full screen without a menu, and leaves the other alone; in the panel, the hidden root and a minimized window it goes on to the app, and so does the menu's full screen item.
func TestF11TogglesTheWindowItWentTo(t *testing.T) {
	if testing.Short() {
		t.Skip("opens windows")
	}
	const title = "nsgo-f11-full-screen"
	panels := make(chan *core.Window, 1)
	scopes := make(chan *core.Scope, 1)
	app := core.AppRoot(func(cx *core.Scope) {
		scopes <- cx
		cx.OpenWindow(core.WindowOptions{Title: title + "-first", Width: 240, Height: 160}, func(*core.Scope) core.Node { return core.View{} })
		cx.OpenWindow(core.WindowOptions{Title: title + "-second", Width: 240, Height: 160}, func(*core.Scope) core.Node { return core.View{} })
		panels <- cx.OpenPanel(core.PanelOptions{Width: 120, Height: 80}, func(*core.Scope) core.Node { return core.View{} })
	})
	done := make(chan struct{})
	go func() {
		runtime.LockOSThread()
		defer close(done)
		Run(app, Options{Title: title, Width: 240, Height: 160, Hidden: true})
	}()
	root := waitForWindow(t, title, done)
	cx := <-scopes
	t.Cleanup(func() {
		// The panel keeps the app running past its root's close.
		cx.Post(cx.Quit)
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			t.Error("the app did not quit")
		}
	})
	first, second := waitForWindow(t, title+"-first", done), waitForWindow(t, title+"-second", done)
	select {
	case <-panels:
	case <-time.After(5 * time.Second):
		t.Fatal("the panel did not open")
	}
	var panel uintptr
	for deadline := time.Now().Add(5 * time.Second); panel == 0; time.Sleep(20 * time.Millisecond) {
		onMain(t, root, func(*window) {
			for hwnd, w := range windows {
				if w.kind == driver.SurfacePanel && !w.destroying {
					panel = hwnd
				}
			}
		})
		if time.Now().After(deadline) {
			t.Fatal("the panel has no window")
		}
	}
	fullScreen := func(hwnd uintptr) (on bool) {
		onMain(t, hwnd, func(w *window) { on = w.chrome.fullScreen })
		return on
	}
	until := func(what string, ok func() bool) {
		t.Helper()
		for deadline := time.Now().Add(3 * time.Second); !ok(); time.Sleep(20 * time.Millisecond) {
			if time.Now().After(deadline) {
				t.Fatalf("%s: first %v, second %v", what, fullScreen(first), fullScreen(second))
			}
		}
	}
	// Through the message loop, as a key press arrives.
	ffi.PostMessageW(second, wmKeyDown, vkF11, 1)
	until("F11 in the second window", func() bool { return fullScreen(second) && !fullScreen(first) })
	onMain(t, second, func(w *window) {
		if !w.fullScreenKey(vkF11, 1<<30|1) || !w.chrome.fullScreen {
			t.Error("a held F11 was not taken, or toggled the window again")
		}
	})
	ffi.PostMessageW(second, wmKeyDown, vkF11, 1)
	until("F11 again in the second window", func() bool { return !fullScreen(second) && !fullScreen(first) })
	ffi.PostMessageW(first, wmKeyDown, vkF11, 1)
	until("F11 in the first window", func() bool { return fullScreen(first) && !fullScreen(second) })
	onMain(t, first, func(w *window) { w.setFullScreen(false, "") })

	// Where F11 goes on to the app.
	f11Menu := map[string]menuRef{"f11": {role: driver.MenuToggleFullScreen}}
	declines := func(name string, hwnd uintptr) {
		t.Helper()
		onMain(t, hwnd, func(w *window) {
			keys := w.chrome.keys
			w.chrome.keys = f11Menu
			defer func() { w.chrome.keys = keys }()
			if w.fullScreenKey(vkF11, 1) {
				t.Errorf("%s: F11 was taken", name)
			}
			if w.menuShortcut("f11") {
				t.Errorf("%s: the menu's full screen item took F11", name)
			}
			w.chooseMenu(menuRef{role: driver.MenuToggleFullScreen})
			if w.chrome.fullScreen {
				t.Errorf("%s: the menu's full screen item put it in full screen", name)
			}
		})
	}
	declines("the panel", panel)
	declines("the hidden root", root)
	ffi.ShowWindow(second, swMinimize)
	until("minimizing the second window", func() bool {
		minimized := false
		onMain(t, second, func(w *window) { minimized = isIconicWindow(w.hwnd) })
		return minimized
	})
	declines("a minimized window", second)
	// A window that can go full screen takes the menu's key and item.
	onMain(t, first, func(w *window) {
		keys := w.chrome.keys
		w.chrome.keys = f11Menu
		defer func() { w.chrome.keys = keys }()
		if !w.menuShortcut("f11") || !w.chrome.fullScreen {
			t.Error("the menu's full screen item did not take the first window to full screen")
		}
		w.chooseMenu(menuRef{role: driver.MenuToggleFullScreen})
		if w.chrome.fullScreen {
			t.Error("the menu's full screen item did not bring the first window back")
		}
	})
	// An item of the app's own with F11, its OnSelect replacing the role's action or for another command, takes the key from the window.
	for name, ref := range map[string]menuRef{
		"a full screen item with OnSelect": {id: 7, role: driver.MenuToggleFullScreen},
		"another command's item":           {id: 8},
		"another role's item":              {role: driver.MenuZoom},
	} {
		onMain(t, first, func(w *window) {
			keys := w.chrome.keys
			w.chrome.keys = map[string]menuRef{"f11": ref}
			defer func() { w.chrome.keys = keys }()
			if w.fullScreenKey(vkF11, 1) || w.chrome.fullScreen {
				t.Errorf("%s: the window took F11", name)
			}
		})
	}
}
