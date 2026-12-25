//go:build linux && !android

package linux

import (
	"github.com/ebitengine/purego"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/caption"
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
	gtkIconThemeGetForDisplay            func(uintptr) uintptr
	gtkIconThemeLookupIcon               func(uintptr, *byte, uintptr, int32, int32, int32, uint32) uintptr
	gtkIconPaintableGetIconName          func(uintptr) uintptr
	gtkSymbolicPaintableSnapshotSymbolic func(uintptr, uintptr, float64, float64, *[5]gdkRGBA, uintptr)
	cbCaptionIconThemeChanged            uintptr
)

func bindCaptionIcons() {
	bindSyscall(&gtkIconThemeGetForDisplay, gtkLib, "gtk_icon_theme_get_for_display")
	bindSyscall(&gtkIconPaintableGetIconName, gtkLib, "gtk_icon_paintable_get_icon_name")
	purego.RegisterLibFunc(&gtkIconThemeLookupIcon, gtkLib, "gtk_icon_theme_lookup_icon")
	// GtkIconPaintable implements GtkSymbolicPaintable since GTK 4.6.
	purego.RegisterLibFunc(&gtkSymbolicPaintableSnapshotSymbolic, gtkLib, "gtk_symbolic_paintable_snapshot_symbolic")
	cbCaptionIconThemeChanged = newCallback(captionIconThemeChanged)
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
	if display := gtkWidgetGetDisplay(w.surface); display != icons.display {
		icons.release()
		icons.display = display
		icons.theme = gtkIconThemeGetForDisplay(display)
		icons.handler = gSignalConnect(icons.theme, "changed", cbCaptionIconThemeChanged, w.handle)
	}
	scale, direction := gtkWidgetGetScaleFactor(w.surface), gtkWidgetGetDirection(w.surface)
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
		icon := gtkIconThemeLookupIcon(c.theme, cstr(captionIconNames[b]), 0, captionIconSize, c.scale, c.direction, gtkIconLookupForceSymbolic)
		// Inspect the resolved name: lookup can select a directional variant
		// or return image-missing even when has_icon saw an unsupported file.
		if goString(gtkIconPaintableGetIconName(icon)) == "image-missing" {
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
	gtkSnapshotSave(snap)
	gtkSnapshotTranslate(snap, &c.origin)
	gtkSymbolicPaintableSnapshotSymbolic(icon, snap, captionIconSize, captionIconSize, &c.colors, uintptr(len(c.colors)))
	gtkSnapshotRestore(snap)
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
