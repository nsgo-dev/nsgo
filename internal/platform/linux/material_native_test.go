//go:build linux && !android

package linux

import (
	"testing"

	"github.com/ebitengine/purego"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestWindowMaterialStaysOpaqueOnLinux verifies that Linux keeps windows opaque
// and reports WindowMaterialNone when an app asks for a WindowMaterial, rather
// than applying an unblurred translucent CSS background that makes sidebars
// transparent on composited displays.
func TestWindowMaterialStaysOpaqueOnLinux(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	if err := openLibs(); err != nil {
		t.Skip(err)
	}
	var (
		hasCSSClass  func(widget uintptr, class *byte) int32
		getDecorated func(window uintptr) int32
	)
	purego.RegisterLibFunc(&hasCSSClass, gtkLib, "gtk_widget_has_css_class")
	purego.RegisterLibFunc(&getDecorated, gtkLib, "gtk_window_get_decorated")

	w := startTestWindow(t, func(*core.Scope) core.Node {
		return core.View{Style: core.Style{Width: core.Pt(240), Height: core.Pt(160)}}
	}, Options{
		Title:    "nsgo-material-opaque",
		Width:    240,
		Height:   160,
		TitleBar: driver.TitleBarHidden,
		Material: driver.WindowMaterialSidebar,
	})

	w.onLoop(t, func() {
		if w.transparent || hasCSSClass(w.win, cstr("nsgo-transparent")) != 0 {
			t.Error("WindowMaterial unexpectedly toggled transparent mode")
		}
		if hasCSSClass(w.win, cstr("nsgo-material")) != 0 {
			t.Error("WindowMaterial unexpectedly installed nsgo-material CSS class")
		}
		if getDecorated(w.win) == 0 {
			t.Error("WindowMaterial undecorated the window")
		}
		if !w.captionButtons() {
			t.Error("WindowMaterial hid hidden-titlebar caption buttons")
		}
		if got := w.environment().WindowMaterial; got != driver.WindowMaterialNone {
			t.Errorf("initial WindowMaterial = %v, want None", got)
		}

		// Runtime WindowSetMaterial requests also stay opaque and report None.
		w.windowCommand(&driver.WindowCommand{Action: driver.WindowSetMaterial, Material: driver.WindowMaterialAcrylic})
		if got := w.environment().WindowMaterial; got != driver.WindowMaterialNone {
			t.Errorf("after WindowSetMaterial(Acrylic), WindowMaterial = %v, want None", got)
		}
		if hasCSSClass(w.win, cstr("nsgo-material")) != 0 {
			t.Error("WindowSetMaterial(Acrylic) installed nsgo-material CSS class")
		}

		w.windowCommand(&driver.WindowCommand{Action: driver.WindowSetMaterial, Material: driver.WindowMaterialNone})
		if got := w.environment().WindowMaterial; got != driver.WindowMaterialNone {
			t.Errorf("after WindowSetMaterial(None), WindowMaterial = %v, want None", got)
		}
	})
}
