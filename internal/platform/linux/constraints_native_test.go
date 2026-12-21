//go:build linux && !android

package linux

import (
	"math"
	"os"
	"testing"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/linux/ffi"
)

// nativeSizeHints is Xlib's XSizeHints, read independently of the backend.
type nativeSizeHints struct {
	Flags                                          int
	X, Y, Width, Height                            int32
	MinWidth, MinHeight, MaxWidth, MaxHeight       int32
	WidthInc, HeightInc                            int32
	MinAspectX, MinAspectY, MaxAspectX, MaxAspectY int32
	BaseWidth, BaseHeight, WinGravity              int32
}

func TestWindowConstraintsPublishMaximumAndAllowNativeResize(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	if err := openLibs(); err != nil {
		t.Skip(err)
	}
	w := startTestWindow(t, func(*core.Scope) core.Node { return core.View{} }, Options{Title: "nsgo-maximum-size", Width: 300, Height: 200})
	lib, err := purego.Dlopen("libX11.so.6", purego.RTLD_NOW|purego.RTLD_LOCAL)
	if err != nil {
		t.Skip(err)
	}
	bindSym(&ffi.Sym.XGetWMNormalHints, lib, "XGetWMNormalHints")
	bindSym(&ffi.Sym.XResizeWindow, lib, "XResizeWindow")
	var display, xid uintptr
	w.onLoop(t, func() { display, xid, _ = w.x11Window() })
	if xid == 0 {
		t.Skip("X11 native size hints")
	}
	set := func(c driver.WindowConstraints) { w.onLoop(t, func() { w.setConstraints(c) }) }
	requestSize := func(width, height int32) {
		w.onLoop(t, func() {
			display, xid, _ = w.x11Window()
			surface := gtkNativeGetSurface(w.win)
			scale := max(ffi.GtkWidgetGetScaleFactor(w.win), 1)
			extraWidth := ffi.GdkSurfaceGetWidth(surface) - gtkWidgetGetWidth(w.surface)
			extraHeight := ffi.GdkSurfaceGetHeight(surface) - gtkWidgetGetHeight(w.surface)
			ffi.XResizeWindow(display, xid, uint32((width+extraWidth)*scale), uint32((height+extraHeight)*scale))
			ffi.XFlush(display)
		})
	}
	awaitSize := func(width, height driver.Points) {
		t.Helper()
		var got driver.Size
		for end := time.Now().Add(3 * time.Second); ; time.Sleep(10 * time.Millisecond) {
			w.onLoop(t, func() {
				got = driver.Size{Width: driver.Points(gtkWidgetGetWidth(w.surface)), Height: driver.Points(gtkWidgetGetHeight(w.surface))}
			})
			if got.Width == width && got.Height == height {
				return
			}
			if time.Now().After(end) {
				t.Fatalf("content size=%v, want %vx%v", got, width, height)
			}
		}
	}
	const maximum = 1 << 5 // PMaxSize
	// awaitHints waits for the maximum a constraint change publishes once the window is laid out again, 0 for none on an axis or both, which setConstraints does not wait for. Installing the limits' header remaps the window, and the maximum written as it maps measures the frame against the content's allocation from before the header, so it leaves the frame out: a resize requested before the header is allocated is clamped to that smaller maximum, and the window manager keeps the smaller size after the hints grow.
	awaitHints := func(what string, maxWidth, maxHeight int32) {
		t.Helper()
		var hints nativeSizeHints
		var supplied int
		var laidOut bool
		var wantWidth, wantHeight int32 = math.MaxInt32, math.MaxInt32
		for end := time.Now().Add(3 * time.Second); ; time.Sleep(10 * time.Millisecond) {
			w.onLoop(t, func() {
				display, xid, _ = w.x11Window()
				xGetWMNormalHints(display, xid, &hints, &supplied)
				laidOut = w.limits.header != 0 && gtkWidgetGetHeight(w.limits.header) > 0
				surface := gtkNativeGetSurface(w.win)
				scale := max(ffi.GtkWidgetGetScaleFactor(w.win), 1)
				if maxWidth > 0 {
					wantWidth = (maxWidth + ffi.GdkSurfaceGetWidth(surface) - gtkWidgetGetWidth(w.surface)) * scale
				}
				if maxHeight > 0 {
					wantHeight = (maxHeight + ffi.GdkSurfaceGetHeight(surface) - gtkWidgetGetHeight(w.surface)) * scale
				}
			})
			published := hints.Flags&maximum == 0
			if maxWidth > 0 || maxHeight > 0 {
				published = hints.Flags&maximum != 0 && hints.MaxWidth == wantWidth && hints.MaxHeight == wantHeight
			}
			if laidOut && published {
				return
			}
			if time.Now().After(end) {
				t.Fatalf("WM_NORMAL_HINTS flags=%#x max=%dx%d, want %s %dx%d (header laid out: %v)", hints.Flags, hints.MaxWidth, hints.MaxHeight, what, wantWidth, wantHeight, laidOut)
			}
		}
	}
	set(driver.WindowConstraints{MinWidth: 180, MinHeight: 100, MaxWidth: 400, MaxHeight: 300, NoMinimize: true})
	awaitHints("maximum", 400, 300)
	if bindDesktopXlib() {
		var actual uintptr
		var format int32
		var n, after uint
		var data *byte
		w.onLoop(t, func() {
			check := ffi.XInternAtom(display, cstr("_NET_SUPPORTING_WM_CHECK"), 0)
			ffi.XGetWindowPropertyBytes(display, ffi.XDefaultRootWindow(display), check, 0, 1, 0, desktopXAWindow, &actual, &format, &n, &after, &data)
			if data != nil {
				ffi.XFreeBytes(data)
			}
		})
		if format != 32 || n == 0 {
			if os.Getenv("NSGO_REQUIRE_WINDOW_MANAGER") == "1" {
				t.Fatal("the native window-manager gate has no X11 window manager")
			}
			t.Skip("maximum hint published; native resizing needs an X11 window manager")
		}
	}
	requestSize(900, 800)
	awaitSize(400, 300)
	requestSize(260, 160)
	awaitSize(260, 160)
	requestSize(60, 40)
	awaitSize(180, 100)
	set(driver.WindowConstraints{MaxWidth: 240})
	awaitHints("maximum width alone", 240, 0)
	requestSize(800, 400)
	awaitSize(240, 400)
	set(driver.WindowConstraints{})
	awaitHints("no maximum", 0, 0)
	requestSize(600, 450)
	awaitSize(600, 450)
}

func TestWindowConstraintsFilterNativeHeaderButtons(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	if err := openLibs(); err != nil {
		t.Skip(err)
	}
	bindSym(&ffi.Sym.GtkWindowGetTitlebar, gtkLib, "gtk_window_get_titlebar")
	bindSym(&ffi.Sym.GtkHeaderBarGetDecorationLayout, gtkLib, "gtk_header_bar_get_decoration_layout")
	bindSym(&ffi.Sym.GtkWidgetHasCssClass, gtkLib, "gtk_widget_has_css_class")
	bindSym(&ffi.Sym.GObjectSet, gobjectLib, "g_object_set")
	w := startTestWindow(t, func(*core.Scope) core.Node { return core.View{} }, Options{Title: "nsgo-header-limits", Width: 320, Height: 180})
	var previous string
	w.onLoop(t, func() {
		var text uintptr
		gObjectGet(gtkSettingsGetDefault(), cstr("gtk-decoration-layout"), unsafe.Pointer(&text), 0)
		if text != 0 {
			previous = goString(text)
			gFree(text)
		}
	})
	t.Cleanup(func() {
		w.onLoop(t, func() {
			ffi.GObjectSetString(gtkSettingsGetDefault(), cstr("gtk-decoration-layout"), cstr(previous), 0)
		})
	})
	w.onLoop(t, func() {
		ffi.GObjectSetString(gtkSettingsGetDefault(), cstr("gtk-decoration-layout"), cstr("icon:minimize,maximize,close"), 0)
	})
	for _, tc := range []struct {
		c                  driver.WindowConstraints
		want               string
		minimize, maximize int
	}{
		{driver.WindowConstraints{NoMinimize: true}, "icon:maximize,close", 0, 1},
		{driver.WindowConstraints{NoMaximize: true}, "icon:minimize,close", 1, 0},
		{driver.WindowConstraints{NoResize: true}, "icon:minimize,close", 1, 0},
		{driver.WindowConstraints{NoMinimize: true, NoMaximize: true}, "icon:close", 0, 0},
		{driver.WindowConstraints{}, "icon:minimize,maximize,close", 1, 1},
	} {
		w.onLoop(t, func() {
			w.setConstraints(tc.c)
			if tc.c.NoMinimize {
				ffi.GtkWidgetActivateAction(w.win, cstr("window.minimize"), 0)
			}
			if tc.c.NoMaximize || tc.c.NoResize {
				ffi.GtkWidgetActivateAction(w.win, cstr("window.toggle-maximized"), 0)
			}
		})
		time.Sleep(50 * time.Millisecond)
		w.onLoop(t, func() {
			if tc.c.NoMinimize && ffi.GdkToplevelGetState(gtkNativeGetSurface(w.win))&toplevelMinimized != 0 {
				t.Error("disabled native minimize action ran")
			}
			if (tc.c.NoMaximize || tc.c.NoResize) && gtkWindowIsMaximized(w.win) != 0 {
				t.Error("disabled native maximize action ran")
			}
			bar := ffi.GtkWindowGetTitlebar(w.win)
			if bar == 0 {
				t.Error("constraints installed no native header")
				return
			}
			if got := goString(ffi.GtkHeaderBarGetDecorationLayout(bar)); got != tc.want {
				t.Errorf("header layout=%q, want %q", got, tc.want)
			}
			count := func(class string) int {
				var walk func(uintptr) int
				walk = func(widget uintptr) int {
					if ffi.GtkWidgetGetVisible(widget) == 0 {
						return 0
					}
					n := 0
					if ffi.GtkWidgetHasCssClass(widget, cstr(class)) != 0 {
						n++
					}
					for child := ffi.GtkWidgetGetFirstChild(widget); child != 0; child = ffi.GtkWidgetGetNextSibling(child) {
						n += walk(child)
					}
					return n
				}
				return walk(bar)
			}
			if min, max, close := count("minimize"), count("maximize"), count("close"); min > tc.minimize || max > tc.maximize || close != 1 || drawsOnX11() && (min != tc.minimize || max != tc.maximize) {
				t.Errorf("native buttons minimize=%d maximize=%d close=%d, want %d,%d,1", min, max, close, tc.minimize, tc.maximize)
			}
		})
	}
	w.onLoop(t, func() {
		w.setConstraints(driver.WindowConstraints{NoMaximize: true})
		ffi.GObjectSetString(gtkSettingsGetDefault(), cstr("gtk-decoration-layout"), cstr("close,maximize:minimize"), 0)
		if got := goString(ffi.GtkHeaderBarGetDecorationLayout(ffi.GtkWindowGetTitlebar(w.win))); got != "close:minimize" {
			t.Errorf("changed session layout=%q, want close:minimize", got)
		}
		w.windowCommand(&driver.WindowCommand{Action: driver.WindowSetTitleBar, TitleBar: driver.TitleBarHidden})
	})
	time.Sleep(50 * time.Millisecond)
	w.onLoop(t, func() {
		if ffi.GtkWidgetGetMapped(ffi.GtkWindowGetTitlebar(w.win)) != 0 {
			t.Error("hidden titlebar still maps its native header")
		}
		w.windowCommand(&driver.WindowCommand{Action: driver.WindowSetTitleBar, TitleBar: driver.TitleBarDefault})
	})
}

func xGetWMNormalHints(a0 uintptr, a1 uintptr, a2 *nativeSizeHints, a3 *int) int32 {
	return ffi.XGetWMNormalHints(a0, a1, unsafe.Pointer(a2), a3)
}
