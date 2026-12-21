//go:build linux && !android

package linux

import (
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/caption"
	"github.com/nsgo-dev/nsgo/internal/platform/linux/ffi"
)

const (
	captionIconSize            = 16 // GtkWindowControls uses 16-point GtkImages.
	captionRestore             = caption.Close + 1
	gtkIconLookupForceSymbolic = 2
)

var captionIconNames = [...]string{
	caption.Minimize: "window-minimize-symbolic",
	caption.Maximize: "window-maximize-symbolic",
	caption.Close:    "window-close-symbolic",
	captionRestore:   "window-restore-symbolic",
}

var (
	cbCaptionIconThemeChanged uintptr
)

func bindCaptionIcons() {
	bindSym(&ffi.Sym.GtkIconThemeGetForDisplay, gtkLib, "gtk_icon_theme_get_for_display")
	bindSym(&ffi.Sym.GtkIconPaintableGetIconName, gtkLib, "gtk_icon_paintable_get_icon_name")
	bindSym(&ffi.Sym.GtkIconThemeLookupIcon, gtkLib, "gtk_icon_theme_lookup_icon")
	// GtkIconPaintable implements GtkSymbolicPaintable since GTK 4.6.
	bindSym(&ffi.Sym.GtkSymbolicPaintableSnapshotSymbolic, gtkLib, "gtk_symbolic_paintable_snapshot_symbolic")
	cbCaptionIconThemeChanged = ffi.CaptionIconThemeChanged(captionIconThemeChanged)
}

// captionIcons caches owned paintables (including misses) for the surface's
// current display, scale and direction. A theme change invalidates them all.
type captionIcons struct {
	display, theme   uintptr
	handler          uint64
	scale, direction int32
	lookedUp         uint8
	icons            [len(captionIconNames)]uintptr

	// Scratch space for GTK's pointer arguments, reused on the GTK thread.
	origin graphenePoint
	colors [5]gdkRGBA
}

func (w *window) captionIcons() *captionIcons {
	icons := &w.caption.icons
	if display := ffi.GtkWidgetGetDisplay(w.surface); display != icons.display {
		icons.release()
		icons.display = display
		icons.theme = ffi.GtkIconThemeGetForDisplay(display)
		icons.handler = gSignalConnect(icons.theme, "changed", cbCaptionIconThemeChanged, w.handle)
	}
	scale, direction := ffi.GtkWidgetGetScaleFactor(w.surface), ffi.GtkWidgetGetDirection(w.surface)
	if scale != icons.scale || direction != icons.direction {
		icons.clear()
		icons.scale, icons.direction = scale, direction
	}
	return icons
}

func (c *captionIcons) paintable(b caption.Button, maximized bool) uintptr {
	if b == caption.Maximize && maximized {
		b = captionRestore
	}
	if bit := uint8(1) << b; c.lookedUp&bit == 0 {
		c.lookedUp |= bit
		icon := ffi.GtkIconThemeLookupIcon(c.theme, cstr(captionIconNames[b]), 0, captionIconSize, c.scale, c.direction, gtkIconLookupForceSymbolic)
		// Inspect the resolved name: lookup can select a directional variant
		// or return image-missing even when has_icon saw an unsupported file.
		if goString(ffi.GtkIconPaintableGetIconName(icon)) == "image-missing" {
			gObjectUnref(icon)
		} else {
			c.icons[b] = icon
		}
	}
	return c.icons[b]
}

func (c *captionIcons) snapshot(icon, snap uintptr, x, y float32, fg driver.Color) {
	c.origin = graphenePoint{x, y}
	col := rgba(fg)
	// Caption glyphs use one color for all symbolic roles, including GTK
	// 4.22's accent role. Older versions use the first four entries.
	c.colors = [5]gdkRGBA{col, col, col, col, col}
	ffi.GtkSnapshotSave(snap)
	gtkSnapshotTranslate(snap, &c.origin)
	gtkSymbolicPaintableSnapshotSymbolic(icon, snap, captionIconSize, captionIconSize, &c.colors, uintptr(len(c.colors)))
	ffi.GtkSnapshotRestore(snap)
}

func captionIconThemeChanged(_ uintptr, handle uintptr) {
	if w := windowOf(handle); w != nil {
		w.caption.icons.clear()
		if w.captionButtons() && w.caption.controls != driver.WindowControlsSystem {
			w.redrawCaption()
		}
	}
}

func (c *captionIcons) clear() {
	for i, icon := range c.icons {
		if icon != 0 {
			gObjectUnref(icon)
			c.icons[i] = 0
		}
	}
	c.lookedUp = 0
}

func (c *captionIcons) release() {
	if c.theme != 0 {
		gSignalHandlerDisconnect(c.theme, c.handler)
		c.clear()
		c.theme, c.display, c.handler = 0, 0, 0
	}
}

func gtkSymbolicPaintableSnapshotSymbolic(a0 uintptr, a1 uintptr, a2 float64, a3 float64, a4 *[5]gdkRGBA, a5 uintptr) {
	ffi.GtkSymbolicPaintableSnapshotSymbolic(a0, a1, a2, a3, unsafe.Pointer(a4), a5)
}
