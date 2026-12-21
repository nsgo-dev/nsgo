//go:build linux && !android

package linux

import (
	"sync"
	"sync/atomic"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/linux/ffi"
)

// System accent color on Linux is read from two sources:
//  1. The XDG Desktop Portal org.freedesktop.portal.Settings interface
//     (namespace "org.freedesktop.appearance", key "accent-color", type (ddd)),
//     queried off the GTK main thread on portalQueue and followed live via
//     SettingChanged. This covers KDE Plasma, COSMIC, elementary and GNOME/Yaru.
//  2. GNOME 47+'s GSettings key org.gnome.desktop.interface accent-color,
//     schema- and key-guarded via g_settings_schema_has_key so older GNOME
//     releases never abort, mapped through libadwaita's named-accent palette
//     and followed via changed::accent-color.
//
// Portal values win when available; unreadable or out-of-range values fall back
// to GNOME GSettings, and when neither reports a color, 0 leaves DefaultTheme
// on its built-in blue.

const (
	settingsPortalIface     = "org.freedesktop.portal.Settings"
	portalAppearanceNS      = "org.freedesktop.appearance"
	portalAccentColorKey    = "accent-color"
	portalAccentProbeMillis = 2000
)

var (
	portalAccentColor      atomic.Uint32
	followPortalAccentOnce sync.Once
)

func systemAccentColor() driver.Color {
	return resolveLinuxAccent(driver.Color(portalAccentColor.Load()), gnomeAccentColor())
}

// followPortalAccent subscribes to org.freedesktop.portal.Settings::SettingChanged
// for org.freedesktop.appearance and reads the current accent-color asynchronously
// on portalQueue so startup never blocks waiting for D-Bus portal activation.
func followPortalAccent() {
	followPortalAccentOnce.Do(func() {
		bindScreenColor()
		portalQueue().enqueue(func() {
			bus := sessionBus()
			if bus == 0 {
				return
			}
			ffi.GDbusConnectionSignalSubscribe(bus, cstr(globalShortcutName), cstr(settingsPortalIface),
				cstr("SettingChanged"), cstr(globalShortcutPath), cstr(portalAppearanceNS), 0,
				cbPortalAccentChanged, 0, 0)
			updatePortalAccentFromBus(bus)
		})
	})
}

func refreshPortalAccentAsync() {
	portalQueue().enqueueCoalesced("portal-accent", func() {
		if bus := sessionBus(); bus != 0 {
			updatePortalAccentFromBus(bus)
		}
	})
}

func updatePortalAccentFromBus(bus uintptr) {
	c, _ := queryPortalAccent(bus)
	if prev := portalAccentColor.Swap(uint32(c)); prev != uint32(c) {
		refreshAccentWindows()
	}
}

func queryPortalAccent(bus uintptr) (driver.Color, bool) {
	// ReadOne (Settings v2) returns (v) directly; fall back to Read (v1), which
	// wraps the value in an extra variant layer. parsePortalAccentVariant unwraps
	// any number of variant wrappers.
	reply := portalCallTimeout(bus, globalShortcutPath, settingsPortalIface, "ReadOne", portalAccentProbeMillis,
		ffi.GVariantNewString(cstr(portalAppearanceNS)), ffi.GVariantNewString(cstr(portalAccentColorKey)))
	if reply == 0 {
		reply = portalCallTimeout(bus, globalShortcutPath, settingsPortalIface, "Read", portalAccentProbeMillis,
			ffi.GVariantNewString(cstr(portalAppearanceNS)), ffi.GVariantNewString(cstr(portalAccentColorKey)))
	}
	if reply == 0 {
		return 0, false
	}
	defer ffi.GVariantUnref(reply)
	if ffi.GVariantNChildren(reply) < 1 {
		return 0, false
	}
	val := ffi.GVariantGetChildValue(reply, 0)
	defer gVariantUnrefNonZero(val)
	return parsePortalAccentVariant(val)
}

func portalAccentChangedCallback(conn, sender, path, iface, signal, params, data uintptr) {
	if params == 0 || ffi.GVariantNChildren(params) < 3 {
		return
	}
	if portalTupleText(params, 0) != portalAppearanceNS || portalTupleText(params, 1) != portalAccentColorKey {
		return
	}
	val := ffi.GVariantGetChildValue(params, 2)
	defer gVariantUnrefNonZero(val)
	c, _ := parsePortalAccentVariant(val)
	if prev := portalAccentColor.Swap(uint32(c)); prev != uint32(c) {
		refreshAccentWindows()
	}
}

func parsePortalAccentVariant(v uintptr) (driver.Color, bool) {
	if v == 0 {
		return 0, false
	}
	cur, owned := v, false
	defer func() {
		if owned {
			gVariantUnrefNonZero(cur)
		}
	}()
	for cur != 0 && goString(ffi.GVariantGetTypeString(cur)) == "v" {
		inner := ffi.GVariantGetVariant(cur)
		if owned {
			ffi.GVariantUnref(cur)
		}
		cur, owned = inner, true
	}
	if cur == 0 || goString(ffi.GVariantGetTypeString(cur)) != "(ddd)" || ffi.GVariantNChildren(cur) != 3 {
		return 0, false
	}
	part := func(i uintptr) float64 {
		child := ffi.GVariantGetChildValue(cur, i)
		defer ffi.GVariantUnref(child)
		return ffi.GVariantGetDouble(child)
	}
	return portalAccentFromRGB(part(0), part(1), part(2))
}

func accentChangedCallback(settings, key, data uintptr) {
	if w := windowOf(data); w != nil && !w.closing.Load() {
		w.updateEnvironment()
	}
	refreshPortalAccentAsync()
}

func refreshAccentWindows() {
	windowHandles.Range(func(_, value any) bool {
		if w, ok := value.(*window); ok {
			w.post(func() {
				if !w.closing.Load() {
					w.updateEnvironment()
				}
			})
		}
		return true
	})
}
