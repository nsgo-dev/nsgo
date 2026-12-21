//go:build linux && !android

package linux

import (
	"fmt"
	"math"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/linux/ffi"
)

// setupDock assigns the Wayland role before GTK first realizes the panel.
func (w *window) setupDock() {
	if w.dock.Edge == driver.WindowPlaceDefault || drawsOnX11() {
		return
	}
	loaded := loadLayerShell()
	if !loaded.loaded {
		w.dockIssue = loaded.issue
		return
	}
	if ffi.GtkLayerIsSupported() == 0 {
		w.dockIssue = "the Wayland compositor does not support layer-shell panel docking"
		return
	}
	ffi.GtkLayerInitForWindow(w.win)
	if ffi.GtkLayerIsLayerWindow(w.win) == 0 {
		w.dockIssue = "GTK could not assign the panel's layer-shell role"
		return
	}
	w.dockLayer = true
	name := w.appID
	if name == "" {
		name = "nsgo"
	}
	ffi.GtkLayerSetNamespace(w.win, cstr(name+".panel"))
	ffi.GtkLayerSetLayer(w.win, 2) // GTK_LAYER_SHELL_LAYER_TOP
	edge := int32(2)
	switch w.dock.Edge {
	case driver.WindowPlaceBottom:
		edge = 3
	case driver.WindowPlaceLeft:
		edge = 0
	case driver.WindowPlaceRight:
		edge = 1
	}
	ffi.GtkLayerSetAnchor(w.win, edge, 1)
	ffi.GtkLayerSetExclusiveZone(w.win, 0) // A popup panel reserves no desktop space.
	mode := int32(1)                       // EXCLUSIVE: a focusable layer keeps the keyboard until hidden.
	if w.noActivate {
		mode = 0
	}
	ffi.GtkLayerSetKeyboardMode(w.win, mode)
	if ffi.Sym.GtkLayerSetRespectClose != 0 {
		ffi.GtkLayerSetRespectClose(w.win, 1)
	}
}

func dockMonitor(id string) uintptr {
	display := ffi.GdkDisplayGetDefault()
	if display == 0 {
		return 0
	}
	model := ffi.GdkDisplayGetMonitors(display)
	if model == 0 {
		return 0
	}
	for i := uint32(0); i < ffi.GListModelGetNItems(model); i++ {
		monitor := ffi.GListModelGetItem(model, i)
		if monitor == 0 {
			continue
		}
		name := ""
		if connector := ffi.GdkMonitorGetConnector(monitor); connector != 0 {
			name = goString(connector)
		}
		if name == "" {
			name = fmt.Sprintf("%x", monitor)
		}
		if id == name || id == "" && i == 0 {
			return monitor
		}
		gObjectUnref(monitor)
	}
	return 0
}

func (w *window) showDockedPanel() {
	if w.dockIssue != "" {
		w.dockFailed(w.dockIssue)
		return
	}
	w.applyFit()
	if !w.placeDockedPanel() {
		return
	}
	w.visible = true
	ffi.GtkWidgetSetVisible(w.win, 1)
	if !w.noActivate {
		ffi.GtkWindowPresent(w.win)
	}
	if !w.dockLayer && !w.unmanaged {
		w.placeDockedPanel()
	}
}

func (w *window) placeDockedPanel() bool {
	if w.dockLayer {
		monitor := dockMonitor(w.dock.Display)
		if monitor == 0 {
			w.dockFailed("the docked panel's display is unavailable")
			return false
		}
		defer gObjectUnref(monitor)
		ffi.GtkLayerSetMonitor(w.win, monitor)
		var geometry gdkMonitorRectangle
		gdkMonitorGetGeometry(monitor, &geometry)
		width, height := w.panelSize()
		edge, limit := int32(2), geometry.Height-height
		switch w.dock.Edge {
		case driver.WindowPlaceBottom:
			edge = 3
		case driver.WindowPlaceLeft:
			edge, limit = 0, geometry.Width-width
		case driver.WindowPlaceRight:
			edge, limit = 1, geometry.Width-width
		}
		margin := min(max(w.dock.Margin, 0), driver.Points(max(limit, 0)))
		ffi.GtkLayerSetMargin(w.win, edge, int32(math.Ceil(float64(margin))))
		return true
	}
	display, xid, ok := w.x11Window()
	if !ok {
		w.dockFailed("the display cannot place an edge-docked panel")
		return false
	}
	width, height := w.panelSize()
	frame, ok := driver.DockWindow(driver.Size{Width: driver.Points(width), Height: driver.Points(height)}, displays(), w.dock)
	if !ok {
		w.dockFailed("the docked panel's display is unavailable")
		return false
	}
	scale := max(ffi.GtkWidgetGetScaleFactor(w.win), 1)
	x := int32(math.Round(float64(frame.X) * float64(scale)))
	y := int32(math.Round(float64(frame.Y) * float64(scale)))
	if w.fitWidth > 0 && w.fitHeight > 0 {
		ffi.XMoveResizeWindow(display, xid, x, y, uint32(w.fitWidth*scale), uint32(w.fitHeight*scale))
	} else {
		ffi.XMoveWindow(display, xid, x, y)
	}
	ffi.XFlush(display)
	return true
}

func (w *window) dockFailed(message string) {
	w.visible = false
	ffi.GtkWidgetSetVisible(w.win, 0)
	if w.engine != nil {
		w.engine.Dispatch(driver.Event{Kind: driver.EventWindowPlacementFailed, Text: message})
	}
}
