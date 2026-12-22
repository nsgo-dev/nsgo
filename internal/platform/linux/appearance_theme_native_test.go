//go:build linux && !android

package linux

import (
	"testing"

	"github.com/ebitengine/purego"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestAppearanceSwitchPreservesGTKThemeStyles verifies that switching
// appearances on Linux keeps GTK's active theme CSS (including window.csd
// borders, shadows and corners) intact, guarding against GTK 4.22's bug where
// changing gtk-interface-color-scheme unregisters gresource-backed themes such
// as Ubuntu's Yaru.
func TestAppearanceSwitchPreservesGTKThemeStyles(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	if err := openLibs(); err != nil {
		t.Skip(err)
	}
	var getDecorated func(window uintptr) int32
	purego.RegisterLibFunc(&getDecorated, gtkLib, "gtk_window_get_decorated")

	w := startTestWindow(t, func(*core.Scope) core.Node {
		return core.View{Style: core.Style{Width: core.Pt(240), Height: core.Pt(160)}}
	}, Options{
		Title:    "nsgo-appearance-theme",
		Width:    240,
		Height:   160,
		TitleBar: driver.TitleBarHidden,
	})

	t.Cleanup(func() {
		w.onLoop(t, func() { w.setAppearance(driver.AppearanceSystem) })
	})

	w.onLoop(t, func() {
		if !w.hasThemeStyles() {
			t.Skip("active GTK theme defines neither theme_bg_color nor window_bg_color")
		}
		for _, a := range []driver.Appearance{
			driver.AppearanceDark,
			driver.AppearanceLight,
			driver.AppearanceDark,
			driver.AppearanceSystem,
			driver.AppearanceLight,
			driver.AppearanceSystem,
		} {
			w.setAppearance(a)
			if !w.hasThemeStyles() {
				t.Fatalf("GTK theme styles lost after setAppearance(%v)", a)
			}
			if getDecorated(w.win) == 0 {
				t.Fatalf("window lost decorations after setAppearance(%v)", a)
			}
		}

		// External gtk-interface-color-scheme changes (e.g. toggling dark mode
		// in GNOME Settings) must also keep theme styles intact.
		if colorScheme() {
			settings := gtkSettingsGetDefault()
			if settings != 0 {
				gObjectSetBool(settings, cstr("gtk-interface-color-scheme"), schemeDark, 0)
				if !w.hasThemeStyles() {
					t.Fatal("GTK theme styles lost after external gtk-interface-color-scheme change")
				}
				gtkSettingsResetProperty(settings, cstr("gtk-interface-color-scheme"))
				if !w.hasThemeStyles() {
					t.Fatal("GTK theme styles lost after resetting external gtk-interface-color-scheme")
				}
			}
		}
	})
}
