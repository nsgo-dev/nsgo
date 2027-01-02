//go:build linux && !android

package linux

import (
	"os"
	"runtime"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/imagedecode"
)

// Runtime app icons on Linux work on two paths:
//   - X11 / XWayland: write _NET_WM_ICON (format-32 CARDINAL [w, h, argb...])
//     to each realized app window via XChangeProperty, and delete it with
//     XDeleteProperty on reset so the window manager restores the desktop
//     entry's packaged icon.
//   - Wayland: GTK 4 does not expose GdkWaylandToplevel's private xdg_toplevel
//     handle, so NSGo never reaches into GTK's private ABI; starting in
//     GTK 4.20, gdk_toplevel_set_icon_list forwards GdkTexture lists through
//     xdg_toplevel_icon_manager_v1 (xdg-toplevel-icon-v1) when the compositor
//     advertises it and GDK_WAYLAND_DISABLE leaves it enabled.

var (
	x11AppIcon struct {
		internAtom     func(display uintptr, name *byte, onlyIfExists int32) uintptr
		deleteProperty func(display, window, property uintptr) int32
		errorTrapPush  func(display uintptr)
		errorTrapPop   func(display uintptr) int32
	}
	bindX11AppIcon = sync.OnceValue(func() bool {
		if bindX11Panels(); !x11PanelsReady {
			return false
		}
		for _, sym := range []string{"gdk_x11_display_error_trap_push", "gdk_x11_display_error_trap_pop"} {
			if _, err := purego.Dlsym(gtkLib, sym); err != nil {
				return false
			}
		}
		lib, err := purego.Dlopen("libX11.so.6", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			if lib, err = purego.Dlopen("libX11.so", purego.RTLD_NOW|purego.RTLD_GLOBAL); err != nil {
				return false
			}
		}
		for _, sym := range []string{"XInternAtom", "XDeleteProperty"} {
			if _, err := purego.Dlsym(lib, sym); err != nil {
				return false
			}
		}
		purego.RegisterLibFunc(&x11AppIcon.errorTrapPush, gtkLib, "gdk_x11_display_error_trap_push")
		purego.RegisterLibFunc(&x11AppIcon.errorTrapPop, gtkLib, "gdk_x11_display_error_trap_pop")
		purego.RegisterLibFunc(&x11AppIcon.internAtom, lib, "XInternAtom")
		purego.RegisterLibFunc(&x11AppIcon.deleteProperty, lib, "XDeleteProperty")
		return true
	})

	waylandAppIcon struct {
		setIconList      func(toplevel, textures uintptr)
		memoryTextureNew func(w, h, format int32, bytes, stride uintptr) uintptr
		bytesNew         func(data unsafe.Pointer, size uintptr) uintptr
		bytesUnref       func(bytes uintptr)
		listAppend       func(list, data uintptr) uintptr
		listFree         func(list uintptr)
	}
	bindWaylandAppIcon = sync.OnceValue(func() bool {
		if gtkLib == 0 || glibLib == 0 {
			return false
		}
		for _, sym := range []string{"gdk_toplevel_set_icon_list", "gdk_memory_texture_new"} {
			if _, err := purego.Dlsym(gtkLib, sym); err != nil {
				return false
			}
		}
		for _, sym := range []string{"g_bytes_new", "g_bytes_unref", "g_list_append", "g_list_free"} {
			if _, err := purego.Dlsym(glibLib, sym); err != nil {
				return false
			}
		}
		purego.RegisterLibFunc(&waylandAppIcon.setIconList, gtkLib, "gdk_toplevel_set_icon_list")
		purego.RegisterLibFunc(&waylandAppIcon.memoryTextureNew, gtkLib, "gdk_memory_texture_new")
		purego.RegisterLibFunc(&waylandAppIcon.bytesNew, glibLib, "g_bytes_new")
		purego.RegisterLibFunc(&waylandAppIcon.bytesUnref, glibLib, "g_bytes_unref")
		purego.RegisterLibFunc(&waylandAppIcon.listAppend, glibLib, "g_list_append")
		purego.RegisterLibFunc(&waylandAppIcon.listFree, glibLib, "g_list_free")
		return true
	})
)

// runningAppIcon holds the icon set by ItemAppIcon on the GTK main thread so
// newly created and remapped windows receive it until reset.
var runningAppIcon struct {
	active    bool
	bitmaps   []appIconBitmap
	cardinals []uintptr
}

// waylandAppIconSupported reports whether GDK's Wayland backend can forward
// gdk_toplevel_set_icon_list to xdg_toplevel_icon_manager_v1 on this session.
func waylandAppIconSupported() bool {
	if displayServer() != "wayland" {
		return false
	}
	disable := os.Getenv("GDK_WAYLAND_DISABLE")
	if waylandProtocolDisabled(disable, ProtoXdgToplevelIconManager) {
		return false
	}
	gtkMinor := uint32(0)
	if gtkGetMinorVersion != nil {
		gtkMinor = gtkGetMinorVersion()
	}
	if gtkMinor < minGTKMinorForToplevelIcon {
		return false
	}
	if !bindWaylandAppIcon() {
		return false
	}
	ver := waylandGlobalVersion(ProtoXdgToplevelIconManager)
	return supportsWaylandAppIcon(DisplayBackendWayland, gtkMinor, ver, disable)
}

// canSetAppIcon reports Environment.CanSetAppIcon for w.
func (w *window) canSetAppIcon() bool {
	if w.embedded || gdkDisplayGetDefault() == 0 {
		return false
	}
	switch displayServer() {
	case "x11":
		return bindX11AppIcon()
	case "wayland":
		return waylandAppIconSupported()
	default:
		return false
	}
}

// takesAppIcon reports whether w is a standalone window of this app that
// should carry the running app icon.
func (w *window) takesAppIcon() bool {
	return w != nil && !w.embedded && !w.closing.Load() && w.win != 0 &&
		!(w.primary && w.opts.Hidden) &&
		w.kind != driver.SurfaceTrayIcon &&
		!w.unmanaged && !w.dockLayer && !w.floatingLayer
}

// setAppIcon applies the PNG data to every open app window and records it for
// windows mapped later; empty data clears the runtime icon so windows revert
// to the packaged desktop entry icon. Unreadable bytes leave the current icon
// unchanged and return false.
func setAppIcon(data []byte) bool {
	// Ensure newly mapped windows inherit the active icon even when tests call
	// setAppIcon directly without going through core.Scope.SetAppIcon.
	linuxAppIconApply.Enable((*window).applyRunningAppIcon)

	if len(data) == 0 {
		runningAppIcon.active = false
		runningAppIcon.bitmaps = nil
		runningAppIcon.cardinals = nil
		applyAppIconToAll(nil, nil)
		return true
	}
	bitmaps, ok := decodeAppIconPNG(data, imagedecode.MaxBitmapPixels)
	if !ok {
		return false
	}
	cardinals := encodeNetWMIcon(bitmaps)
	runningAppIcon.active = true
	runningAppIcon.bitmaps = bitmaps
	runningAppIcon.cardinals = cardinals
	applyAppIconToAll(bitmaps, cardinals)
	return true
}

func applyAppIconToAll(bitmaps []appIconBitmap, cardinals []uintptr) {
	windowHandles.Range(func(_, value any) bool {
		if w := value.(*window); w.takesAppIcon() {
			w.applyAppIcon(bitmaps, cardinals)
		}
		return true
	})
}

// applyRunningAppIcon applies the currently active runtime app icon to w when
// w maps (called from windowMappedCallback).
func (w *window) applyRunningAppIcon() {
	if !runningAppIcon.active || !w.takesAppIcon() {
		return
	}
	w.applyAppIcon(runningAppIcon.bitmaps, runningAppIcon.cardinals)
}

func (w *window) applyAppIcon(bitmaps []appIconBitmap, cardinals []uintptr) {
	if w.win == 0 {
		return
	}
	surface := gtkNativeGetSurface(w.win)
	if surface == 0 {
		return
	}
	switch displayServer() {
	case "x11":
		applyX11AppIcon(surface, cardinals)
	case "wayland":
		applyWaylandAppIcon(surface, bitmaps)
	}
}

func applyX11AppIcon(surface uintptr, cardinals []uintptr) bool {
	gdk := gdkDisplayGetDefault()
	if gdk == 0 || surface == 0 || !bindX11AppIcon() || gTypeIsA(gdk, gdkX11DisplayGetType()) == 0 {
		return false
	}
	xdisplay := gdkX11PanelXDisplay(gdk)
	xid := gdkX11SurfaceGetXID(surface)
	if xdisplay == 0 || xid == 0 {
		return false
	}
	atom := x11AppIcon.internAtom(xdisplay, cstr("_NET_WM_ICON"), 0)
	if atom == 0 {
		return false
	}
	x11AppIcon.errorTrapPush(gdk)
	if len(cardinals) == 0 {
		x11AppIcon.deleteProperty(xdisplay, xid, atom)
	} else {
		x11ChangeProperty(xdisplay, xid, atom, x11AtomCardinal, 32, 0, &cardinals[0], int32(len(cardinals)))
		runtime.KeepAlive(cardinals)
	}
	x11Flush(xdisplay)
	_ = x11AppIcon.errorTrapPop(gdk)
	return true
}

func applyWaylandAppIcon(surface uintptr, bitmaps []appIconBitmap) bool {
	if surface == 0 || !waylandAppIconSupported() {
		return false
	}
	if len(bitmaps) == 0 {
		waylandAppIcon.setIconList(surface, 0)
		return true
	}
	var list uintptr
	textures := make([]uintptr, 0, len(bitmaps))
	for _, bm := range bitmaps {
		if bm.side <= 0 || len(bm.bgraPremul) < bm.side*bm.side*4 {
			continue
		}
		gb := waylandAppIcon.bytesNew(unsafe.Pointer(&bm.bgraPremul[0]), uintptr(len(bm.bgraPremul)))
		runtime.KeepAlive(bm.bgraPremul)
		if gb == 0 {
			continue
		}
		tex := waylandAppIcon.memoryTextureNew(int32(bm.side), int32(bm.side), gdkMemoryBGRA8Premultiplied, gb, uintptr(bm.side*4))
		waylandAppIcon.bytesUnref(gb)
		if tex == 0 {
			continue
		}
		textures = append(textures, tex)
		list = waylandAppIcon.listAppend(list, tex)
	}
	if list != 0 {
		waylandAppIcon.setIconList(surface, list)
		waylandAppIcon.listFree(list)
	}
	for _, tex := range textures {
		gObjectUnref(tex)
	}
	return len(textures) > 0
}
