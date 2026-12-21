//go:build linux && !android

package linux

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/linux/ffi"
)

// TestTransparentWindowLook opens a window transparent and off the task list: it is undecorated without the theme's background, and its environment says transparency shows where the display composites with alpha and the task list hint exists where GDK draws on X11. It reports WindowTransparent where the display composites. Made framed again it has both back and reports it is not transparent.
func TestTransparentWindowLook(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	if err := openLibs(); err != nil {
		t.Skip(err)
	}
	bindSym(&ffi.Sym.GtkWidgetHasCssClass, gtkLib, "gtk_widget_has_css_class")
	bindSym(&ffi.Sym.GtkWindowGetDecorated, gtkLib, "gtk_window_get_decorated")
	app := func(cx *core.Scope) core.Node { return core.View{} }
	w := startTestWindow(t, app, Options{Title: "nsgo-transparent", Width: 160, Height: 100, Transparent: true, SkipTaskbar: true})
	w.onLoop(t, func() {
		if ffi.GtkWidgetHasCssClass(w.win, cstr("nsgo-transparent")) == 0 || ffi.GtkWidgetHasCssClass(w.win, cstr("background")) != 0 || ffi.GtkWindowGetDecorated(w.win) != 0 {
			t.Error("a transparent window keeps its decorations or its theme's background")
		}
		env := w.environment()
		if env.CanMakeWindowsTransparent != displayComposites() || env.CanSkipTaskbar != skipTaskbarHint() {
			t.Errorf("the environment reports transparency %v and the task list %v; the display composites %v and has the hint %v",
				env.CanMakeWindowsTransparent, env.CanSkipTaskbar, displayComposites(), skipTaskbarHint())
		}
		if env.WindowTransparent != displayComposites() {
			t.Errorf("a transparent window reports WindowTransparent %v where the display composites %v", env.WindowTransparent, displayComposites())
		}
		w.setTransparent(false)
		if w.environment().WindowTransparent {
			t.Error("a window made framed again reports WindowTransparent")
		}
		if ffi.GtkWidgetHasCssClass(w.win, cstr("nsgo-transparent")) != 0 || ffi.GtkWidgetHasCssClass(w.win, cstr("background")) == 0 || ffi.GtkWindowGetDecorated(w.win) == 0 {
			t.Error("a window made framed again lacks its decorations or its theme's background")
		}
	})
}

// TestTransparentWindowNativePixels renders the complete GtkWindow, theme and decorations included, and checks that it keeps the clear area around an antialiased view instead of painting a rectangular box.
func TestTransparentWindowNativePixels(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	w := startTestWindow(t, func(*core.Scope) core.Node {
		return core.View{Style: core.Style{Width: core.Pt(160), Height: core.Pt(100)}, Children: []core.Node{
			core.View{Style: core.Style{Position: core.Absolute, Left: core.Pt(20), Top: core.Pt(20),
				Width: core.Pt(60), Height: core.Pt(60), CornerRadius: 30, Background: core.RGB(0xff0000)}},
		}}
	}, Options{Title: "nsgo-transparent-pixels", Width: 160, Height: 100, Transparent: true})
	var composited bool
	w.onLoop(t, func() { composited = displayComposites() })
	if !composited {
		t.Skip("the display has no composited alpha channel")
	}
	var clear, edge, red int
	for deadline := time.Now().Add(5 * time.Second); red == 0; time.Sleep(10 * time.Millisecond) {
		w.onLoop(t, func() {
			width, height := gtkWidgetGetWidth(w.win), gtkWidgetGetHeight(w.win)
			if width <= 0 || height <= 0 {
				return
			}
			paintable := ffi.GtkWidgetPaintableNew(w.win)
			defer gObjectUnref(paintable)
			snapshot := ffi.GtkSnapshotNew()
			ffi.GdkPaintableSnapshot(paintable, snapshot, float64(width), float64(height))
			node := ffi.GtkSnapshotFreeToNode(snapshot)
			if node == 0 {
				return
			}
			defer gskRenderNodeUnref(node)
			surface := ffi.CairoImageSurfaceCreate(0, width, height)
			defer ffi.CairoSurfaceDestroy(surface)
			cr := ffi.CairoCreate(surface)
			defer ffi.CairoDestroy(cr)
			ffi.GskRenderNodeDraw(node, cr)
			ffi.CairoSurfaceFlush(surface)
			data, stride := ffi.CairoImageSurfaceGetData(surface), int(ffi.CairoImageSurfaceGetStride(surface))
			clear, edge, red = 0, 0, 0
			for y := range int(height) {
				for x := range int(width) {
					p := pixelAt(data, stride, x, y)
					switch {
					case p[3] == 0:
						clear++
					case p[3] < 255 && p[2] > 0 && p[1] == 0 && p[0] == 0:
						edge++
					case p[2] == 255 && p[1] == 0 && p[0] == 0:
						red++
					}
				}
			}
		})
		if time.Now().After(deadline) {
			t.Fatal("the native window did not paint the view")
		}
	}
	if clear < 500 || edge == 0 || red < 500 {
		t.Errorf("native window pixels: %d clear, %d antialiased, %d red", clear, edge, red)
	}
}

// TestWindowShadowKeepsServerDecorations checks that NoShadow only clears the shadow GTK draws: a window the window manager decorates keeps its frame, getting no GTK title bar and staying shown with its editor's focus, opened shadowless or changed.
func TestWindowShadowKeepsServerDecorations(t *testing.T) {
	if testing.Short() {
		t.Skip("opens windows")
	}
	for _, initial := range []bool{false, true} {
		name := "changed"
		if initial {
			name = "opened"
		}
		t.Run(name, func(t *testing.T) {
			app := func(*core.Scope) core.Node {
				return core.Input{DefaultValue: "retained", AutoFocus: true,
					Style: core.Style{Width: core.Pt(140), Height: core.Pt(30)}}
			}
			w := startTestWindow(t, app, Options{Title: "nsgo-shadow-" + name, Width: 180, Height: 100, NoShadow: initial})
			var focus uintptr
			for deadline := time.Now().Add(5 * time.Second); focus == 0; time.Sleep(10 * time.Millisecond) {
				w.onLoop(t, func() { focus = gtkWindowGetFocus(w.win) })
				if time.Now().After(deadline) {
					t.Fatal("the editor did not get focus")
				}
			}
			w.onLoop(t, func() {
				bindSym(&ffi.Sym.GtkWidgetHasCssClass, gtkLib, "gtk_widget_has_css_class")
				bindSym(&ffi.Sym.GtkWindowGetTitlebar, gtkLib, "gtk_window_get_titlebar")
				csd := ffi.GtkWidgetHasCssClass(w.win, cstr("csd")) != 0 || ffi.GtkWidgetHasCssClass(w.win, cstr("solid-csd")) != 0
				header := ffi.GtkWindowGetTitlebar(w.win)
				if !initial {
					w.windowCommand(&driver.WindowCommand{Action: driver.WindowSetShadow, On: false})
				}
				if ffi.GtkWidgetHasCssClass(w.win, cstr("nsgo-no-shadow")) == 0 {
					t.Error("a shadowless window has no rule clearing GTK's shadow")
				}
				if ffi.GtkWindowGetTitlebar(w.win) != header || (ffi.GtkWidgetHasCssClass(w.win, cstr("csd")) != 0 || ffi.GtkWidgetHasCssClass(w.win, cstr("solid-csd")) != 0) != csd {
					t.Errorf("NoShadow changed the window's decorations (client-side before: %v)", csd)
				}
				if ffi.GtkWidgetGetVisible(w.win) == 0 || gtkWindowGetFocus(w.win) != focus {
					t.Error("changing the shadow hid the window or moved the editor focus")
				}
				w.windowCommand(&driver.WindowCommand{Action: driver.WindowSetShadow, On: true})
				if ffi.GtkWidgetHasCssClass(w.win, cstr("nsgo-no-shadow")) != 0 || ffi.GtkWindowGetTitlebar(w.win) != header {
					t.Error("restoring the shadow kept the shadow rule or changed the title bar")
				}
			})
		})
	}
}

// TestWindowCapabilitiesMatchOpenedWindow checks that the app's hidden primary
// surface and a tray icon surface report session-level WindowCapabilities
// before any window opens, that those answers match the per-window queries on a
// transparent window opened afterwards (on X11 or Wayland), and that a
// host-embedded view reports zero capabilities (#2906).
func TestWindowCapabilitiesMatchOpenedWindow(t *testing.T) {
	if testing.Short() {
		t.Skip("opens windows")
	}
	if err := openLibs(); err != nil {
		t.Skip(err)
	}
	appCapsCh := make(chan core.WindowCapabilities, 1)
	trayCapsCh := make(chan core.WindowCapabilities, 1)
	app := core.AppRoot(func(cx *core.Scope) {
		cx.SetShutdownMode(core.ShutdownOnExplicit)
		appCapsCh <- cx.Env().WindowCapabilities()
		cx.NewTray(core.TrayOptions{View: func(tray *core.Scope) core.Node {
			trayCapsCh <- tray.Env().WindowCapabilities()
			return core.View{}
		}})
		cx.OpenWindow(core.WindowOptions{Title: "nsgo-window-caps-child", Width: 180, Height: 100, Transparent: true}, func(*core.Scope) core.Node {
			return core.View{}
		})
	})
	host := startTestWindow(t, app, Options{Title: "nsgo-window-caps-host", Width: 120, Height: 80, Hidden: true})
	defer host.onLoop(t, host.close)
	var appCaps, trayCaps core.WindowCapabilities
	select {
	case appCaps = <-appCapsCh:
	case <-time.After(5 * time.Second):
		t.Fatal("app scope did not report WindowCapabilities")
	}
	select {
	case trayCaps = <-trayCapsCh:
	case <-time.After(5 * time.Second):
		t.Fatal("tray scope did not report WindowCapabilities")
	}
	var child *window
	waitPanel(t, "the window to open", func() bool {
		var mapped bool
		host.onLoop(t, func() {
			windowHandles.Range(func(_, v any) bool {
				c := v.(*window)
				if c.opener == host && c.kind == driver.SurfaceWindow && !c.closing.Load() {
					child = c
				}
				return child == nil
			})
			mapped = child != nil && child.win != 0 && ffi.GtkWidgetGetMapped(child.win) != 0
		})
		return mapped
	})
	host.onLoop(t, func() {
		hostEnv := host.environment()
		if hostEnv.WindowCapabilities != appCaps {
			t.Errorf("app scope WindowCapabilities %+v != host env %+v", appCaps, hostEnv.WindowCapabilities)
		}
		if trayCaps != hostEnv.WindowCapabilities {
			t.Errorf("tray scope WindowCapabilities %+v != host env %+v", trayCaps, hostEnv.WindowCapabilities)
		}
		if hostEnv.CanPlaceWindows || hostEnv.CanSetWindowLevel || hostEnv.CanMakeWindowsTransparent || hostEnv.CanExcludeFromCapture || hostEnv.CanSkipTaskbar || hostEnv.CanSetWindowWorkspaces {
			t.Errorf("hidden app host reported per-window capabilities true: %+v", hostEnv)
		}
		winEnv := child.environment()
		gotFromWindow := driver.WindowCapabilities{
			Place:              winEnv.CanPlaceWindows,
			Level:              winEnv.CanSetWindowLevel,
			Transparent:        winEnv.CanMakeWindowsTransparent,
			ExcludeFromCapture: winEnv.CanExcludeFromCapture,
			SkipTaskbar:        winEnv.CanSkipTaskbar,
			Workspaces:         winEnv.CanSetWindowWorkspaces,
			DockPanels:         winEnv.CanDockPanels,
		}
		if appCaps != gotFromWindow {
			t.Errorf("app WindowCapabilities %+v != opened window per-window queries %+v", appCaps, gotFromWindow)
		}
		host.embedded = true
		if embEnv := host.environment(); embEnv.WindowCapabilities != (driver.WindowCapabilities{}) || embEnv.CanDockPanels {
			t.Errorf("embedded view reported WindowCapabilities %+v, CanDockPanels %v; want zero", embEnv.WindowCapabilities, embEnv.CanDockPanels)
		}
		host.embedded = false
	})
}
