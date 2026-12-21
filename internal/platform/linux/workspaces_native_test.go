//go:build linux && !android

package linux

import (
	"sync"
	"testing"
	"time"

	"github.com/ebitengine/purego"
	"github.com/nsgo-dev/nsgo/internal/platform/linux/ffi"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// desktopEvent is Xlib's XClientMessageEvent padded to the size of the XEvent union XNextEvent writes, with Go laying out its fields as C does.
type desktopEvent struct {
	typ         int32
	serial      uintptr
	sendEvent   int32
	display     uintptr
	window      uintptr
	messageType uintptr
	format      int32
	data        [5]int
	_           [12]int
}

// bindDesktopXlib binds the Xlib functions the workspace tests stand in
// for a window manager with and listen as one through, false without
// libX11.
var bindDesktopXlib = sync.OnceValue(func() bool {
	lib, err := purego.Dlopen("libX11.so.6", purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if err != nil {
		return false
	}
	bindSym(&ffi.Sym.XOpenDisplay, lib, "XOpenDisplay")
	bindSym(&ffi.Sym.XCloseDisplay, lib, "XCloseDisplay")
	bindSym(&ffi.Sym.XDefaultRootWindow, lib, "XDefaultRootWindow")
	bindSym(&ffi.Sym.XCreateSimpleWindow, lib, "XCreateSimpleWindow")
	bindSym(&ffi.Sym.XDestroyWindow, lib, "XDestroyWindow")
	bindSym(&ffi.Sym.XChangeProperty, lib, "XChangeProperty")
	bindSym(&ffi.Sym.XDeleteProperty, lib, "XDeleteProperty")
	bindSym(&ffi.Sym.XGetWindowProperty, lib, "XGetWindowProperty")
	bindSym(&ffi.Sym.XFree, lib, "XFree")
	bindSym(&ffi.Sym.XSelectInput, lib, "XSelectInput")
	bindSym(&ffi.Sym.XSync, lib, "XSync")
	bindSym(&ffi.Sym.XPending, lib, "XPending")
	bindSym(&ffi.Sym.XNextEvent, lib, "XNextEvent")
	bindSym(&ffi.Sym.XInternAtom, lib, "XInternAtom")
	return true
})

// The X11 constants the workspace tests use.
const (
	desktopXAAtom, desktopXACardinal, desktopXAWindow = 4, 6, 33
	desktopPropModeReplace                            = 0
	desktopSubstructureNotifyMask                     = 1 << 19
	desktopClientMessage                              = 33
)

// TestWindowWorkspacesAskTheWindowManager listens on the X11 root window, as a window manager hears it, for the _NET_WM_DESKTOP requests SetWindowWorkspaces sends: every desktop for WindowWorkspacesAll, again as the window maps after it hid, and the current desktop back on one. Where no window manager runs, as under Xvfb, the test stands in for one, first one that lists only _NET_CURRENT_DESKTOP in _NET_SUPPORTED, under which the environment says the workspaces cannot be set, then one that lists _NET_WM_DESKTOP too; GDK and the environment read the list. On Wayland, which GDK may choose with DISPLAY set too, the environment says the workspaces cannot be set.
func TestWindowWorkspacesAskTheWindowManager(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	if err := openLibs(); err != nil {
		t.Skip(err)
	}
	if !bindDesktopXlib() {
		t.Skip("no libX11")
	}
	// A connection of the test's own, which hears what is sent to the root window apart from GTK's.
	display := ffi.XOpenDisplay(nil)
	if display == 0 {
		t.Skip("cannot open the X11 display")
	}
	defer ffi.XCloseDisplay(display)
	root := ffi.XDefaultRootWindow(display)
	atom := func(name string) uintptr { return ffi.XInternAtom(display, cstr(name), 0) }
	check, supported, current := atom("_NET_SUPPORTING_WM_CHECK"), atom("_NET_SUPPORTED"), atom("_NET_CURRENT_DESKTOP")

	// Stand in for a window manager only where none runs: one that does keeps its own hints, and its desktops.
	var actualType uintptr
	var format int32
	var n, after uint
	var data *byte
	ffi.XGetWindowPropertyBytes(display, root, check, 0, 1, 0, desktopXAWindow, &actualType, &format, &n, &after, &data)
	if data != nil {
		ffi.XFreeBytes(data)
	}
	if n != 0 {
		workspacesUnder(t, display, true, -1)
		return
	}
	for _, desktops := range []bool{false, true} {
		t.Run(map[bool]string{false: "without _NET_WM_DESKTOP", true: "with _NET_WM_DESKTOP"}[desktops], func(t *testing.T) {
			const fakeCurrent = 2
			wm := ffi.XCreateSimpleWindow(display, root, 0, 0, 1, 1, 0, 0, 0)
			for _, w := range []uintptr{root, wm} {
				id := int(wm)
				ffi.XChangePropertyLongs(display, w, check, desktopXAWindow, 32, desktopPropModeReplace, &id, 1)
			}
			hints := []int{int(current)}
			if desktops {
				hints = append(hints, int(atom("_NET_WM_DESKTOP")))
			}
			ffi.XChangePropertyLongs(display, root, supported, desktopXAAtom, 32, desktopPropModeReplace, &hints[0], int32(len(hints)))
			desktop := fakeCurrent
			ffi.XChangePropertyLongs(display, root, current, desktopXACardinal, 32, desktopPropModeReplace, &desktop, 1)
			ffi.XSync(display, 0)
			defer func() {
				// GDK forgets the window manager as its check window goes.
				for _, p := range []uintptr{check, supported, current} {
					ffi.XDeleteProperty(display, root, p)
				}
				ffi.XDestroyWindow(display, wm)
				ffi.XSync(display, 0)
			}()
			workspacesUnder(t, display, desktops, fakeCurrent)
		})
	}
}

// workspacesUnder opens a window under the window manager the X11 display has, which supports _NET_WM_DESKTOP if desktops, and checks the requests SetWindowWorkspaces sends for it: back on one, for the desktop wantCurrent, or where it is -1, as for a real window manager, for any but every desktop.
func workspacesUnder(t *testing.T, display uintptr, desktops bool, wantCurrent int) {
	scopes := make(chan *core.Scope, 1)
	app := func(cx *core.Scope) core.Node {
		scopes <- cx
		return core.View{Style: core.Style{Background: driver.RGB(0xffffff)}}
	}
	w := startTestWindow(t, app, Options{Title: "nsgo-window-workspaces", Width: 200, Height: 100})
	cx := <-scopes
	var xid uintptr
	w.onLoop(t, func() { _, xid, _ = w.x11Window() })
	env := make(chan bool, 1)
	cx.Post(func() { env <- cx.Env().CanSetWindowWorkspaces() })
	can := <-env
	switch {
	case xid == 0:
		if can {
			t.Error("CanSetWindowWorkspaces is true off X11")
		}
		return
	case wantCurrent < 0 && !can:
		t.Skip("the window manager does not support _NET_WM_DESKTOP")
	case can != desktops:
		t.Fatalf("CanSetWindowWorkspaces is %v under a window manager that supports _NET_WM_DESKTOP: %v", can, desktops)
	case !can:
		return
	}

	wmDesktop := ffi.XInternAtom(display, cstr("_NET_WM_DESKTOP"), 0)
	ffi.XSelectInput(display, ffi.XDefaultRootWindow(display), desktopSubstructureNotifyMask)
	ffi.XSync(display, 0)
	// next returns the desktop and the source of the window's next _NET_WM_DESKTOP request: a CARDINAL of 32 bits, which Xlib sign-extends into the event's long.
	next := func(what string) (desktop uint32, source int) {
		t.Helper()
		deadline := time.Now().Add(5 * time.Second)
		for time.Now().Before(deadline) {
			if ffi.XPending(display) == 0 {
				time.Sleep(10 * time.Millisecond)
				continue
			}
			var ev desktopEvent
			xNextEvent(display, &ev)
			if ev.typ == desktopClientMessage && ev.window == xid && ev.messageType == wmDesktop {
				if ev.format != 32 {
					t.Errorf("%s: format %d", what, ev.format)
				}
				return uint32(ev.data[0]), ev.data[1]
			}
		}
		t.Fatalf("%s: no _NET_WM_DESKTOP request", what)
		return 0, 0
	}
	expect := func(what string, want uint32) {
		t.Helper()
		if desktop, source := next(what); desktop != want || source != 1 {
			t.Errorf("%s: desktop %#x from source %d, want %#x from an application (1)", what, desktop, source, want)
		}
	}

	cx.Post(func() { cx.SetWindowWorkspaces(core.WindowWorkspacesAll) })
	expect("every workspace", allDesktops)
	w.onLoop(t, func() {
		ffi.GtkWidgetSetVisible(w.win, 0)
		ffi.GtkWidgetSetVisible(w.win, 1)
	})
	expect("shown again", allDesktops)
	cx.Post(func() { cx.SetWindowWorkspaces(core.WindowWorkspacesCurrent) })
	if wantCurrent >= 0 {
		expect("back on one", uint32(wantCurrent))
	} else if desktop, _ := next("back on one"); desktop == allDesktops {
		t.Error("back on one: the request is still for every desktop")
	}
}
