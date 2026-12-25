package linux

import (
	"fmt"
	"math"
	"strings"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// gnomeNamedAccent maps org.gnome.desktop.interface's accent-color enum names
// (GNOME 47+) to libadwaita's accent background colors
// (adw_accent_color_to_rgba), plus Ubuntu/Yaru's "brown". Unknown or empty
// names return 0.
func gnomeNamedAccent(name string) driver.Color {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "blue":
		return driver.RGB(0x3584e4)
	case "teal":
		return driver.RGB(0x2190a4)
	case "green":
		return driver.RGB(0x3a944a)
	case "yellow":
		return driver.RGB(0xc88800)
	case "orange":
		return driver.RGB(0xed5b00)
	case "red":
		return driver.RGB(0xe62d42)
	case "pink":
		return driver.RGB(0xd56199)
	case "purple":
		return driver.RGB(0x9141ac)
	case "slate":
		return driver.RGB(0x6f8396)
	case "brown":
		return driver.RGB(0xb39169)
	default:
		return 0
	}
}

// portalAccentFromRGB converts an XDG Desktop Portal
// org.freedesktop.appearance accent-color (ddd) sRGB tuple in [0, 1] into an
// opaque driver.Color. Per the portal specification, NaN, Inf or out-of-range
// components (< 0 or > 1) indicate an unset accent color and return (0, false).
func portalAccentFromRGB(r, g, b float64) (driver.Color, bool) {
	valid := func(v float64) bool {
		return !math.IsNaN(v) && !math.IsInf(v, 0) && v >= 0 && v <= 1
	}
	if !valid(r) || !valid(g) || !valid(b) {
		return 0, false
	}
	part := func(v float64) uint32 {
		// Rounded before the add, so arm64 cannot fuse the two and the channel matches amd64's (#6079).
		return uint32(float64(v*255) + 0.5)
	}
	return driver.Color(part(r)<<24 | part(g)<<16 | part(b)<<8 | 0xff), true
}

// resolveLinuxAccent picks the active system accent color for Linux: the XDG
// Desktop Portal reading takes precedence when available (covering KDE, COSMIC,
// elementary and GNOME/Yaru), falling back to GNOME's GSettings accent-color
// enum when the portal reports none.
func resolveLinuxAccent(portal, gnome driver.Color) driver.Color {
	if portal != 0 {
		return portal
	}
	return gnome
}

// textSelectionColor returns the highlight a text view draws its selection
// in: its SelectionColor's highlight, else the system accent's (30%, as
// GTK/Adwaita labels draw it) when known, else DefaultTheme's blue selection
// tint for the current appearance.
func textSelectionColor(selection, accent driver.Color, dark bool) driver.Color {
	if selection != 0 {
		return selection.SelectionHighlight(driver.HighlightTint)
	}
	if accent != 0 {
		return accent.SelectionHighlight(driver.HighlightTint)
	}
	if dark {
		return driver.RGBA(0x0a84ff, 0.24)
	}
	return driver.RGBA(0x007aff, 0.22)
}

// schemeSelectionHex formats accent as CSS #rrggbb for embedded forced-
// appearance input selection fallback, or "#007aff" when unset.
func schemeSelectionHex(accent driver.Color) string {
	if accent == 0 {
		return "#007aff"
	}
	return fmt.Sprintf("#%02x%02x%02x", accent>>24&0xff, accent>>16&0xff, accent>>8&0xff)
}
