//go:build windows

package windows

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// checkNativeHWND checks that w's environment reports its HWND, which Windows knows as a window and as its own root, the top-level window system APIs take.
func checkNativeHWND(t *testing.T, w *window, what string) {
	t.Helper()
	const gaRoot = 2
	want := driver.NativeHandle{Kind: driver.NativeHandleWin32, Handle: w.hwnd}
	if got := w.environment().NativeWindow; w.hwnd == 0 || got != want {
		t.Errorf("%s reports %+v, want %+v", what, got, want)
	}
	if ok, _, _ := isWindowProc.Call(w.hwnd); ok == 0 {
		t.Errorf("IsWindow is false for %s's HWND %#x", what, w.hwnd)
	}
	if root, _, _ := getAncestor.Call(w.hwnd, gaRoot); root != w.hwnd {
		t.Errorf("GetAncestor(GA_ROOT) of %s's HWND %#x is %#x, not itself", what, w.hwnd, root)
	}
}

var isWindowProc = user32.NewProc("IsWindow")

// An app that opens its windows itself has a hidden primary, which reports no handle, and each window and panel it opens reports its own top-level HWND (#2827).
func TestNativeWindowHandleOfOpenedWindows(t *testing.T) {
	if testing.Short() {
		t.Skip("opens windows")
	}
	const title = "nsgo-native-handle2827"
	app := core.AppRoot(func(cx *core.Scope) {
		cx.SetShutdownMode(core.ShutdownOnExplicit)
		cx.OpenWindow(core.WindowOptions{Title: title + "-window", Width: 200, Height: 120}, func(*core.Scope) core.Node { return core.View{} })
		cx.OpenPanel(core.PanelOptions{Width: 160, Height: 100}, func(*core.Scope) core.Node { return core.View{} })
	})
	root := startAppWith(t, app, Options{Title: title, Width: 200, Height: 120, Hidden: true})
	var opened, panel *window
	for deadline := time.Now().Add(5 * time.Second); opened == nil || panel == nil; time.Sleep(10 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("the window and the panel did not open")
		}
		onMain(t, root, func(own *window) {
			for _, w := range windows {
				if w.hostWindow != own {
					continue
				}
				switch w.kind {
				case driver.SurfaceWindow:
					opened = w
				case driver.SurfacePanel:
					panel = w
				}
			}
		})
	}
	onMain(t, root, func(own *window) {
		if got := own.environment().NativeWindow; got != (driver.NativeHandle{}) {
			t.Errorf("the hidden primary reports %+v, want none", got)
		}
		checkNativeHWND(t, opened, "a window")
		checkNativeHWND(t, panel, "a panel")
		if opened.hwnd == panel.hwnd {
			t.Error("the window and the panel report the same HWND")
		}
	})
}

// The primary that shows the root view (Options.PlatformMain) is the main window, and reports its HWND (#2827).
func TestNativeWindowHandleOfPlatformMain(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	root := startAppWith(t, func(*core.Scope) core.Node { return core.View{} }, Options{Title: "nsgo-native-handle2827-main", Width: 200, Height: 120, PlatformMain: true})
	onMain(t, root, func(own *window) {
		checkNativeHWND(t, own, "the main window")
	})
}
