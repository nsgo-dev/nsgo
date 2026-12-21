//go:build linux && !android

package linux

import (
	"math"
	"strings"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/linux/ffi"
)

type windowLimits struct {
	header, native   uintptr
	watched, maximum bool
	rewatchState     bool
}

var (
	bindWindowLimits = sync.OnceFunc(func() {
		bindSym(&ffi.Sym.GtkHeaderBarNew, gtkLib, "gtk_header_bar_new")
		bindSym(&ffi.Sym.GtkHeaderBarSetDecorationLayout, gtkLib, "gtk_header_bar_set_decoration_layout")
		bindSym(&ffi.Sym.GtkWindowSetTitlebar, gtkLib, "gtk_window_set_titlebar")
		bindSym(&ffi.Sym.GtkWidgetGetRealized, gtkLib, "gtk_widget_get_realized")
		bindSym(&ffi.Sym.GtkWidgetUnrealize, gtkLib, "gtk_widget_unrealize")
		bindSym(&ffi.Sym.GtkWidgetMap, gtkLib, "gtk_widget_map")
		bindSym(&ffi.Sym.GtkWidgetActionSetEnabled, gtkLib, "gtk_widget_action_set_enabled")
		bindSym(&ffi.Sym.GtkWindowGetModal, gtkLib, "gtk_window_get_modal")
		bindSym(&ffi.Sym.GtkWindowGetResizable, gtkLib, "gtk_window_get_resizable")
		bindSym(&ffi.Sym.GtkWindowGetTransientFor, gtkLib, "gtk_window_get_transient_for")
		if symbol, err := purego.Dlsym(gtkLib, "gdk_toplevel_get_capabilities"); err == nil {
			ffi.Sym.GdkToplevelGetCapabilities = symbol
		}
		bindSym(&ffi.Sym.GdkSurfaceGetWidth, gtkLib, "gdk_surface_get_width")
		bindSym(&ffi.Sym.GdkSurfaceGetHeight, gtkLib, "gdk_surface_get_height")
	})
	cbLimitsMapped            uintptr
	cbDecorationLayoutChanged uintptr
	cbLimitsXEvent            uintptr
	// limitsXEvents is whether the X11 display's events are watched for the size hints GDK writes (watchSizeHints).
	limitsXEvents bool
)

func init() {
	cbLimitsMapped = ffi.LimitsMapped(limitsMapped)
	cbDecorationLayoutChanged = ffi.DecorationLayoutChanged(decorationLayoutChanged)
	cbLimitsXEvent = ffi.LimitsXEvent(limitsXEvent)
}

// decorationLayout keeps the session's button placement while removing controls the window does not allow.
func decorationLayout(layout string, c driver.WindowConstraints) string {
	sides := strings.Split(layout, ":")
	for i, side := range sides {
		var keep []string
		for button := range strings.SplitSeq(side, ",") {
			switch strings.TrimSpace(button) {
			case "minimize":
				if c.NoMinimize {
					continue
				}
			case "maximize":
				if c.NoMaximize || c.NoResize {
					continue
				}
			}
			keep = append(keep, button)
		}
		sides[i] = strings.Join(keep, ",")
	}
	return strings.Join(sides, ":")
}

func (w *window) updateWindowLimits() {
	bindWindowLimits()
	if !w.limits.watched {
		w.limits.watched = true
		watchSizeHints()
		gSignalConnect(w.win, "map", cbLimitsMapped, w.handle)
		if settings := gtkSettingsGetDefault(); settings != 0 {
			w.settingsHandlers = append(w.settingsHandlers, gSignalConnect(settings, "notify::gtk-decoration-layout", cbDecorationLayoutChanged, w.handle))
		}
	}
	c := w.chrome.constraints
	if w.limits.header == 0 && (c.NoMinimize || c.NoMaximize || c.NoResize) {
		// Keeping this header afterward avoids further remaps when flags change (setTitlebar).
		w.limits.header = ffi.GObjectRefSink(ffi.GtkHeaderBarNew())
		w.applyDecorations()
	}
	w.updateDecorationLayout()
	w.applyMaximumHints()
}

func (w *window) updateDecorationLayout() {
	c := w.chrome.constraints
	sovereign := ffi.GtkWindowGetModal(w.win) == 0 && ffi.GtkWindowGetTransientFor(w.win) == 0
	canMinimize, canMaximize := true, true
	if native := gtkNativeGetSurface(w.win); native != 0 {
		if w.limits.rewatchState {
			// The GtkWindow survives the titlebar change, but its old GdkSurface and the state signal watched by mappedCallback do not.
			ffi.GSignalConnectObject(native, cstr("notify::state"), cbActivity, w.surface, 0)
			w.limits.rewatchState = false
		}
		if native != w.limits.native {
			w.limits.native = native
			gSignalConnect(native, "notify::state", cbDecorationLayoutChanged, w.handle)
			if ffi.Sym.GdkToplevelGetCapabilities != 0 {
				gSignalConnect(native, "notify::capabilities", cbDecorationLayoutChanged, w.handle)
			}
		}
		if ffi.Sym.GdkToplevelGetCapabilities != 0 {
			capabilities := ffi.GdkToplevelGetCapabilities(native)
			canMinimize, canMaximize = capabilities&(1<<6) != 0, capabilities&(1<<4) != 0
		}
	}
	ffi.GtkWidgetActionSetEnabled(w.win, cstr("window.minimize"), boolInt(sovereign && canMinimize && !c.NoMinimize))
	ffi.GtkWidgetActionSetEnabled(w.win, cstr("window.toggle-maximized"), boolInt(sovereign && canMaximize && ffi.GtkWindowGetResizable(w.win) != 0 && !c.NoMaximize && !c.NoResize))
	if w.limits.header == 0 {
		return
	}
	layout := sessionDecorationLayout()
	ffi.GtkHeaderBarSetDecorationLayout(w.limits.header, cstr(decorationLayout(layout, w.chrome.constraints)))
}

func limitsMapped(_, data uintptr) {
	if w := windowOf(data); w != nil && !w.closing.Load() {
		w.updateDecorationLayout()
		w.applyMaximumHints()
	}
}

// watchSizeHints watches the X11 display's events for the size hints GDK writes again from GTK's geometry, which has no maximum, as it lays a window out or presents it, whenever and however often it does: limitsXEvent puts the maximum back.
func watchSizeHints() {
	if limitsXEvents {
		return
	}
	if bindX11Panels(); !x11PanelsReady {
		return
	}
	gdk := ffi.GdkDisplayGetDefault()
	if gdk == 0 || ffi.GTypeCheckInstanceIsA(gdk, ffi.GdkX11DisplayGetType()) == 0 {
		return
	}
	limitsXEvents = true
	gSignalConnect(gdk, "xevent", cbLimitsXEvent, 0)
}

// x11WMNormalHints is XA_WM_NORMAL_HINTS.
const x11WMNormalHints = 40

// limitsXEvent is GdkX11Display's xevent: a change of a window's WM_NORMAL_HINTS has applyMaximumHints put its maximum back, which changes them only when GDK took it out. GDK goes on to handle the event.
func limitsXEvent(_, xevent, _ uintptr) int32 {
	if xevent == 0 {
		return 0
	}
	ev := cPointer(xevent)
	if *(*int32)(ev) != x11PropertyNotify || *(*uintptr)(unsafe.Add(ev, x11PropertyEventAtom)) != x11WMNormalHints {
		return 0
	}
	target := *(*uintptr)(unsafe.Add(ev, x11PropertyEventWindow))
	windowHandles.Range(func(_, value any) bool {
		w := value.(*window)
		c := w.chrome.constraints
		if w.closing.Load() || !w.limits.watched || c.MaxWidth <= 0 && c.MaxHeight <= 0 && !w.limits.maximum || ffi.GtkWidgetGetRealized(w.win) == 0 {
			return true
		}
		if _, xid, ok := w.x11Window(); ok && xid == target {
			w.applyMaximumHints()
			return false
		}
		return true
	})
	return 0
}

func decorationLayoutChanged(_, _, data uintptr) {
	if w := windowOf(data); w != nil && !w.closing.Load() {
		w.updateDecorationLayout()
	}
}

// x11SizeHints has Xlib's XSizeHints layout on Linux's 64-bit targets.
type x11SizeHints struct {
	flags                                          int
	x, y, width, height                            int32
	minWidth, minHeight, maxWidth, maxHeight       int32
	widthInc, heightInc                            int32
	minAspectX, minAspectY, maxAspectX, maxAspectY int32
	baseWidth, baseHeight, winGravity              int32
}

var (
	bindX11SizeHints = sync.OnceValue(func() bool {
		lib, err := purego.Dlopen("libX11.so.6", purego.RTLD_NOW|purego.RTLD_LOCAL)
		if err != nil {
			return false
		}
		bindSym(&ffi.Sym.XGetWMNormalHints, lib, "XGetWMNormalHints")
		bindSym(&ffi.Sym.XSetWMNormalHints, lib, "XSetWMNormalHints")
		return true
	})
)

// applyMaximumHints augments GTK's minimum and resize hints with the app's nonfixed maximum. X11 sizes include client decorations and use physical pixels; NSGo's constraints name the content in logical points.
func (w *window) applyMaximumHints() {
	if w.win == 0 || ffi.GtkWidgetGetMapped(w.win) == 0 || !bindX11SizeHints() {
		return
	}
	display, xid, ok := w.x11Window()
	if !ok {
		return
	}
	c := w.chrome.constraints
	if c.NoResize || c.MaxWidth > 0 && c.MaxWidth == c.MinWidth && c.MaxHeight > 0 && c.MaxHeight == c.MinHeight {
		return
	}
	var hints x11SizeHints
	var supplied int
	if x11GetWMNormalHints(display, xid, &hints, &supplied) == 0 {
		return
	}
	before := hints
	const maximum = 1 << 5 // PMaxSize
	if (c.MaxWidth > 0 || c.MaxHeight > 0) && gtkWindowIsFullscreen(w.win) == 0 {
		if gtkWidgetGetWidth(w.surface) <= 0 || gtkWidgetGetHeight(w.surface) <= 0 {
			// Mapped again by setTitlebar but not laid out yet: the new GdkSurface is 1x1 and the content has no allocation, so the frame cannot be measured, and a maximum from them would leave it out and clamp a resize the window manager handles meanwhile. allocateSurface applies the maximum once the window is laid out.
			return
		}
		surface := gtkNativeGetSurface(w.win)
		scale := max(ffi.GtkWidgetGetScaleFactor(w.win), 1)
		width := max(ffi.GdkSurfaceGetWidth(surface)-gtkWidgetGetWidth(w.surface), 0)
		height := max(ffi.GdkSurfaceGetHeight(surface)-gtkWidgetGetHeight(w.surface), 0)
		pixels := func(limit driver.Points, decoration int32) int32 {
			if limit <= 0 {
				return math.MaxInt32
			}
			return int32(min(math.Floor((float64(limit)+float64(decoration))*float64(scale)), math.MaxInt32))
		}
		hints.flags |= maximum
		hints.maxWidth, hints.maxHeight = pixels(c.MaxWidth, width), pixels(c.MaxHeight, height)
		w.limits.maximum = true
	} else if w.limits.maximum {
		hints.flags &^= maximum
		w.limits.maximum = false
	}
	if hints != before {
		x11SetWMNormalHints(display, xid, &hints)
		ffi.XFlush(display)
	}
}

func x11GetWMNormalHints(a0 uintptr, a1 uintptr, a2 *x11SizeHints, a3 *int) int32 {
	return ffi.XGetWMNormalHints(a0, a1, unsafe.Pointer(a2), a3)
}

func x11SetWMNormalHints(a0 uintptr, a1 uintptr, a2 *x11SizeHints) {
	ffi.XSetWMNormalHints(a0, a1, unsafe.Pointer(a2))
}
