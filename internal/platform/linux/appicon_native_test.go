//go:build linux && !android

package linux

import (
	"errors"
	"image/color"
	"slices"
	"testing"
	"time"
	"unsafe"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// readNetWMIcon reads the X11 _NET_WM_ICON CARDINAL format-32 property from
// xid using an independent Xlib connection. It returns (nil, false) when the
// property is absent.
func readNetWMIcon(t *testing.T, display, xid uintptr) ([]decodedNetWMIcon, bool) {
	t.Helper()
	x := &desktopXlib
	atom := x.internAtom(display, cstr("_NET_WM_ICON"), 0)
	if atom == 0 {
		t.Fatal("XInternAtom(_NET_WM_ICON) returned 0")
	}
	const maxCardinals = 1 << 20
	var actualType uintptr
	var format int32
	var n, after uint
	var data *byte
	status := x.getProperty(display, xid, atom, 0, maxCardinals, 0, desktopXACardinal, &actualType, &format, &n, &after, &data)
	if data != nil {
		defer x.free(data)
	}
	if status != 0 || actualType == 0 || n == 0 {
		return nil, false
	}
	if actualType != desktopXACardinal || format != 32 {
		t.Fatalf("_NET_WM_ICON type=%d format=%d, want CARDINAL(6) format 32", actualType, format)
	}
	if after != 0 {
		t.Fatalf("_NET_WM_ICON had %d unread trailing bytes", after)
	}
	// XGetWindowProperty returns C unsigned long elements for format 32
	// (uintptr per item on 32-bit and 64-bit Linux).
	raw := unsafe.Slice((*uintptr)(unsafe.Pointer(data)), n)
	cardinals := make([]uintptr, len(raw))
	copy(cardinals, raw)
	entries, ok := decodeNetWMIcon(cardinals)
	if !ok {
		t.Fatalf("decodeNetWMIcon failed on %d cardinals", len(cardinals))
	}
	return entries, true
}

// TestAppIconX11PropertyNative verifies desktop.SetAppIcon end-to-end against
// real X11 window properties: setting a PNG writes _NET_WM_ICON on mapped
// windows and newly opened windows, replacing updates every window, invalid
// bytes leave the icon unchanged, hiding/reshowing preserves it, and resetting
// with nil deletes _NET_WM_ICON on all open and subsequent windows.
func TestAppIconX11PropertyNative(t *testing.T) {
	if testing.Short() {
		t.Skip("opens windows")
	}
	if err := openLibs(); err != nil {
		t.Skip(err)
	}
	if !bindDesktopXlib() {
		t.Skip("no libX11")
	}

	type appState struct {
		cx   *core.Scope
		main *core.Window
	}
	ready := make(chan appState, 1)
	content := func(*core.Scope) core.Node {
		return core.View{Style: core.Style{Background: driver.RGB(0xffffff)}}
	}
	app := core.AppRoot(func(cx *core.Scope) {
		cx.SetShutdownMode(core.ShutdownOnExplicit)
		main := cx.OpenWindow(core.WindowOptions{Title: "nsgo-appicon-main", Width: 220, Height: 140}, content)
		ready <- appState{cx: cx, main: main}
	})
	own := startTestWindow(t, app, Options{Title: "nsgo-appicon-own", Width: 220, Height: 140, Hidden: true})
	t.Cleanup(func() {
		own.onLoop(t, func() {
			setAppIcon(nil)
			own.close()
		})
	})
	state := <-ready
	if state.main == nil {
		t.Fatal("failed to open main window")
	}

	wait := func(what string, condition func() bool) {
		t.Helper()
		for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
			ok := false
			own.onLoop(t, func() { ok = condition() })
			if ok {
				return
			}
		}
		t.Fatalf("timed out waiting for %s", what)
	}

	findWindow := func(title string) *window {
		var found *window
		windowHandles.Range(func(_, value any) bool {
			w := value.(*window)
			if w.opener == own && !w.closing.Load() && w.kind == driver.SurfaceWindow && w.opts.Title == title && gtkWidgetGetMapped(w.win) != 0 {
				found = w
				return false
			}
			return true
		})
		return found
	}

	var mainWin *window
	wait("main window mapped", func() bool {
		mainWin = findWindow("nsgo-appicon-main")
		return mainWin != nil
	})

	var mainXID uintptr
	var server string
	own.onLoop(t, func() {
		server = displayServer()
		if server == "x11" {
			_, mainXID, _ = mainWin.x11Window()
		}
	})

	canCh := make(chan bool, 1)
	state.cx.Post(func() { canCh <- desktop.CanSetAppIcon(state.cx) })
	canSet := <-canCh

	if server != "x11" {
		if !canSet {
			errCh := make(chan error, 1)
			state.cx.Post(func() {
				errCh <- desktop.SetAppIcon(state.cx, encodeTestAppIconPNG(t, solidTestImage(32, 32, color.NRGBA{R: 255, A: 255})))
			})
			if err := <-errCh; !errors.Is(err, desktop.ErrAppIconUnsupported) {
				t.Fatalf("SetAppIcon when CanSetAppIcon=false returned %v, want ErrAppIconUnsupported", err)
			}
		}
		t.Skipf("X11 _NET_WM_ICON verification requires an X11 display (active display server: %q)", server)
	}

	if !canSet {
		t.Fatal("desktop.CanSetAppIcon reported false on X11")
	}
	if mainXID == 0 {
		t.Fatal("main window has no XID on X11")
	}

	// Embedded views must never report CanSetAppIcon or accept the app icon.
	own.onLoop(t, func() {
		hosted := &window{embedded: true, win: mainWin.win}
		if hosted.canSetAppIcon() {
			t.Error("embedded window reported canSetAppIcon() == true")
		}
		if hosted.takesAppIcon() {
			t.Error("embedded window reported takesAppIcon() == true")
		}
	})

	x := &desktopXlib
	xdpy := x.openDisplay(nil)
	if xdpy == 0 {
		t.Skip("cannot open X11 display for property verification")
	}
	defer x.closeDisplay(xdpy)

	waitProp := func(what string, xid uintptr, check func([]decodedNetWMIcon, bool) bool) []decodedNetWMIcon {
		t.Helper()
		var last []decodedNetWMIcon
		for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
			x.sync(xdpy, 0)
			entries, ok := readNetWMIcon(t, xdpy, xid)
			if check(entries, ok) {
				return entries
			}
			last = entries
		}
		t.Fatalf("timed out waiting for %s (last entries=%d)", what, len(last))
		return nil
	}

	// Initially, _NET_WM_ICON is absent.
	if entries, ok := readNetWMIcon(t, xdpy, mainXID); ok {
		t.Fatalf("expected no initial _NET_WM_ICON, got %d entries", len(entries))
	}

	// 1. Set a 64x64 solid red PNG via desktop.SetAppIcon.
	redPNG := encodeTestAppIconPNG(t, solidTestImage(64, 64, color.NRGBA{R: 255, A: 255}))
	errCh := make(chan error, 1)
	state.cx.Post(func() { errCh <- desktop.SetAppIcon(state.cx, redPNG) })
	if err := <-errCh; err != nil {
		t.Fatalf("SetAppIcon(red): %v", err)
	}
	redEntries := waitProp("red _NET_WM_ICON on main window", mainXID, func(entries []decodedNetWMIcon, ok bool) bool {
		return ok && len(entries) == 4 && entries[0].argb[0] == 0xffff0000
	})
	var gotSizes []int
	for _, e := range redEntries {
		if e.width != e.height {
			t.Errorf("non-square _NET_WM_ICON entry: %dx%d", e.width, e.height)
		}
		gotSizes = append(gotSizes, e.width)
		if e.argb[0] != 0xffff0000 || e.argb[len(e.argb)-1] != 0xffff0000 {
			t.Errorf("%dx%d ARGB corners = (%#08x, %#08x), want 0xffff0000", e.width, e.height, e.argb[0], e.argb[len(e.argb)-1])
		}
	}
	if !slices.Equal(gotSizes, []int{16, 32, 48, 64}) {
		t.Errorf("red icon sizes = %v, want [16 32 48 64]", gotSizes)
	}

	// 2. Open a second window while the red icon is active; it must inherit _NET_WM_ICON upon map.
	state.cx.Post(func() {
		state.cx.OpenWindow(core.WindowOptions{Title: "nsgo-appicon-second", Width: 200, Height: 120}, content)
	})
	var secondWin *window
	wait("second window mapped", func() bool {
		secondWin = findWindow("nsgo-appicon-second")
		return secondWin != nil
	})
	var secondXID uintptr
	own.onLoop(t, func() { _, secondXID, _ = secondWin.x11Window() })
	waitProp("inherited red _NET_WM_ICON on second window", secondXID, func(entries []decodedNetWMIcon, ok bool) bool {
		return ok && len(entries) == 4 && entries[0].argb[0] == 0xffff0000
	})

	// 3. Replace with a non-square 256x128 blue PNG; both windows update and letterbox into squares.
	blueWidePNG := encodeTestAppIconPNG(t, solidTestImage(256, 128, color.NRGBA{B: 255, A: 255}))
	state.cx.Post(func() { errCh <- desktop.SetAppIcon(state.cx, blueWidePNG) })
	if err := <-errCh; err != nil {
		t.Fatalf("SetAppIcon(blue): %v", err)
	}
	for _, tc := range []struct {
		name string
		xid  uintptr
	}{{"main", mainXID}, {"second", secondXID}} {
		entries := waitProp("blue _NET_WM_ICON on "+tc.name, tc.xid, func(entries []decodedNetWMIcon, ok bool) bool {
			return ok && len(entries) == 4 && entries[0].width == 16 && entries[0].argb[8*16+8] == 0xff0000ff
		})
		if entries[0].argb[0] != 0 {
			t.Errorf("%s 16x16 top padding pixel = %#08x, want 0 (transparent letterbox)", tc.name, entries[0].argb[0])
		}
		if entries[3].width != 128 || entries[3].height != 128 {
			t.Errorf("%s largest icon = %dx%d, want 128x128", tc.name, entries[3].width, entries[3].height)
		}
	}

	// 4. Invalid image bytes fail and leave _NET_WM_ICON unchanged.
	state.cx.Post(func() { errCh <- desktop.SetAppIcon(state.cx, []byte("not a png")) })
	if err := <-errCh; err == nil {
		t.Fatal("SetAppIcon accepted invalid bytes")
	}
	own.onLoop(t, func() {
		if setAppIcon([]byte("not a png")) {
			t.Error("setAppIcon accepted invalid bytes")
		}
	})
	x.sync(xdpy, 0)
	if entries, ok := readNetWMIcon(t, xdpy, mainXID); !ok || entries[0].argb[8*16+8] != 0xff0000ff {
		t.Fatalf("invalid bytes altered _NET_WM_ICON on main window (ok=%v)", ok)
	}

	// 5. Hiding and reshowing the main window preserves the active _NET_WM_ICON.
	own.onLoop(t, func() {
		gtkWidgetSetVisible(mainWin.win, 0)
		gtkWidgetSetVisible(mainWin.win, 1)
	})
	wait("main window remapped", func() bool { return gtkWidgetGetMapped(mainWin.win) != 0 })
	waitProp("blue _NET_WM_ICON preserved after remap", mainXID, func(entries []decodedNetWMIcon, ok bool) bool {
		return ok && len(entries) == 4 && entries[0].argb[8*16+8] == 0xff0000ff
	})

	// 6. Resetting with nil deletes _NET_WM_ICON from all open windows.
	state.cx.Post(func() { errCh <- desktop.SetAppIcon(state.cx, nil) })
	if err := <-errCh; err != nil {
		t.Fatalf("SetAppIcon(nil): %v", err)
	}
	waitProp("deleted _NET_WM_ICON on main window", mainXID, func(_ []decodedNetWMIcon, ok bool) bool { return !ok })
	waitProp("deleted _NET_WM_ICON on second window", secondXID, func(_ []decodedNetWMIcon, ok bool) bool { return !ok })

	// 7. A third window opened after reset must not receive _NET_WM_ICON.
	state.cx.Post(func() {
		state.cx.OpenWindow(core.WindowOptions{Title: "nsgo-appicon-third", Width: 200, Height: 120}, content)
	})
	var thirdWin *window
	wait("third window mapped", func() bool {
		thirdWin = findWindow("nsgo-appicon-third")
		return thirdWin != nil
	})
	var thirdXID uintptr
	own.onLoop(t, func() { _, thirdXID, _ = thirdWin.x11Window() })
	x.sync(xdpy, 0)
	if entries, ok := readNetWMIcon(t, xdpy, thirdXID); ok {
		t.Fatalf("window opened after reset unexpectedly got _NET_WM_ICON (%d entries)", len(entries))
	}
}
