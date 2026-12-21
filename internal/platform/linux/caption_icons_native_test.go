//go:build linux && !android

package linux

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"
	"unsafe"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/caption"
	"github.com/nsgo-dev/nsgo/internal/platform/linux/ffi"
)

// TestHiddenTitleBarSymbolicIcons switches the real GTK icon theme of an
// already mapped window and compares its caption pixels with GtkWindowControls.
func TestHiddenTitleBarSymbolicIcons(t *testing.T) {
	if testing.Short() {
		t.Skip("opens a window")
	}
	w := startTestWindow(t, func(*core.Scope) core.Node {
		return core.View{Style: core.Style{Background: driver.RGB(0xffffff)}}
	}, Options{Title: "nsgo-caption-icons", Width: 240, Height: 160, TitleBar: driver.TitleBarHidden})

	const fullTheme, partialTheme = "NsgoCaptionFull", "NsgoCaptionPartial"
	icons := []struct {
		name string
		ink  image.Rectangle
	}{
		{"window-minimize-symbolic", image.Rect(2, 3, 6, 6)},
		{"window-maximize-symbolic", image.Rect(9, 4, 14, 8)},
		{"window-close-symbolic", image.Rect(9, 9, 13, 14)},
		{"window-restore-symbolic", image.Rect(4, 8, 10, 12)},
	}
	rtlMinimize := image.Rect(2, 8, 7, 11)
	newClose := image.Rect(2, 8, 6, 13)
	root := t.TempDir()
	const index = "[Icon Theme]\nName=Caption fixture\nComment=Window-control pixel fixture\nDirectories=16x16/actions\n\n[16x16/actions]\nSize=16\nType=Fixed\nContext=Actions\n"
	for _, name := range []string{fullTheme, partialTheme} {
		if err := os.MkdirAll(filepath.Join(root, name, "16x16", "actions"), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, name, "index.theme"), []byte(index), 0644); err != nil {
			t.Fatal(err)
		}
	}
	writeIcon := func(dir, name string, r image.Rectangle) {
		t.Helper()
		glyph := image.NewNRGBA(image.Rect(0, 0, 16, 16))
		for y := r.Min.Y; y < r.Max.Y; y++ {
			for x := r.Min.X; x < r.Max.X; x++ {
				glyph.SetNRGBA(x, y, color.NRGBA{A: 255})
			}
		}
		suffix := ".symbolic.png"
		if name == "image-missing" {
			suffix = ".png"
		}
		f, err := os.Create(filepath.Join(dir, name+suffix))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if err := png.Encode(f, glyph); err != nil {
			t.Fatal(err)
		}
	}
	for _, icon := range icons {
		writeIcon(filepath.Join(root, fullTheme, "16x16", "actions"), icon.name, icon.ink)
	}
	writeIcon(filepath.Join(root, partialTheme, "16x16", "actions"), "window-close-symbolic", newClose)
	writeIcon(filepath.Join(root, partialTheme, "16x16", "actions"), "window-minimize-symbolic-rtl", rtlMinimize)
	// Newer GTK versions look up even their missing-image icon in the theme.
	writeIcon(root, "image-missing", image.Rect(1, 1, 15, 15))

	var (
		settings, theme  uintptr
		native, provider uintptr
		oldTheme, layout string
		search, resource unsafe.Pointer
	)
	bindSym(&ffi.Sym.GObjectSet, gobjectLib, "g_object_set")
	bindSym(&ffi.Sym.GtkIconThemeGetSearchPath, gtkLib, "gtk_icon_theme_get_search_path")
	bindSym(&ffi.Sym.GtkIconThemeSetSearchPath, gtkLib, "gtk_icon_theme_set_search_path")
	bindSym(&ffi.Sym.GtkIconThemeGetResourcePath, gtkLib, "gtk_icon_theme_get_resource_path")
	bindSym(&ffi.Sym.GtkIconThemeSetResourcePath, gtkLib, "gtk_icon_theme_set_resource_path")
	bindSym(&ffi.Sym.GtkWindowControlsNew, gtkLib, "gtk_window_controls_new")
	bindSym(&ffi.Sym.GtkButtonGetChild, gtkLib, "gtk_button_get_child")
	setTheme := func(name string) { ffi.GObjectSetString(settings, cstr("gtk-icon-theme-name"), cstr(name), 0) }
	w.onLoop(t, func() {
		display := ffi.GtkWidgetGetDisplay(w.surface)
		settings, theme = gtkSettingsGetDefault(), ffi.GtkIconThemeGetForDisplay(display)
		oldTheme, layout = settingString(settings, "gtk-icon-theme-name"), settingString(settings, "gtk-decoration-layout")
		search, resource = ffi.GtkIconThemeGetSearchPath(theme), ffi.GtkIconThemeGetResourcePath(theme)
		ffi.GtkIconThemeSetSearchPath(theme, unsafe.Pointer(&[2]*byte{cstr(root), nil}))
		ffi.GtkIconThemeSetResourcePath(theme, unsafe.Pointer(&[1]*byte{}))
		setTheme(fullTheme)
		ffi.GObjectSetString(settings, cstr("gtk-decoration-layout"), cstr(":minimize,maximize,close"), 0)
		provider = ffi.GtkCssProviderNew()
		ffi.GtkCssProviderLoadFromString(provider, cstr("@define-color headerbar_fg_color #000; @define-color theme_unfocused_fg_color #000;"))
		ffi.GtkStyleContextAddProviderForDisplay(display, provider, 800)
		native = ffi.GtkWindowControlsNew(1) // GTK_PACK_END
		ffi.GtkWidgetSetDirection(w.surface, gtkTextDirLTR)
		ffi.GtkBoxAppend(w.box, native)
	})
	t.Cleanup(func() {
		w.onLoop(t, func() {
			ffi.GtkBoxRemove(w.box, native)
			ffi.GtkStyleContextRemoveProviderForDisplay(ffi.GtkWidgetGetDisplay(w.surface), provider)
			gObjectUnref(provider)
			ffi.GtkIconThemeSetSearchPath(theme, search)
			ffi.GtkIconThemeSetResourcePath(theme, resource)
			ffi.GStrfreev(uintptr(search))
			ffi.GStrfreev(uintptr(resource))
			setTheme(oldTheme)
			ffi.GObjectSetString(settings, cstr("gtk-decoration-layout"), cstr(layout), 0)
		})
	})

	appMask := func(b caption.Button) captionPixelMask {
		width := driver.Points(gtkWidgetGetWidth(w.surface))
		var x, y float32
		g := w.captionGeometry(1)
		g.ForEach(width, func(button caption.Button, left driver.Points) {
			if button == b {
				x, y = float32(left+g.Width/2)-8, float32(g.Top+g.Height/2)-8
			}
		})
		return readCaptionWidgetMask(t, w.surface, x, y, false)
	}
	nativeMask := func(b caption.Button) captionPixelMask {
		button := ffi.GtkWidgetGetFirstChild(native)
		for i := caption.Minimize; i < b && button != 0; i++ {
			button = ffi.GtkWidgetGetNextSibling(button)
		}
		if button == 0 {
			return captionPixelMask{}
		}
		icon := ffi.GtkButtonGetChild(button)
		x, y := float32(gtkWidgetGetWidth(icon))/2-8, float32(gtkWidgetGetHeight(icon))/2-8
		return readCaptionWidgetMask(t, icon, x, y, true)
	}
	waitPixels := func(check func() bool) bool {
		for deadline := time.Now().Add(2 * time.Second); ; time.Sleep(10 * time.Millisecond) {
			var ok bool
			w.onLoop(t, func() { ok = check() })
			if ok {
				return true
			}
			if time.Now().After(deadline) {
				return false
			}
		}
	}
	waitParity := func(b caption.Button, i int) {
		t.Helper()
		want := captionRectangleMask(icons[i].ink)
		var app, gtk captionPixelMask
		if !waitPixels(func() bool {
			app, gtk = appMask(b), nativeMask(b)
			return app == want && gtk == want
		}) {
			t.Fatalf("%s ink bounds: app %v, GtkWindowControls %v, want %v", icons[i].name, app.bounds(), gtk.bounds(), icons[i].ink)
		}
	}
	for i, b := range []caption.Button{caption.Minimize, caption.Maximize, caption.Close} {
		waitParity(b, i)
	}

	w.onLoop(t, func() { setTheme(partialTheme) })
	if !waitPixels(func() bool {
		m := appMask(caption.Minimize)
		return appMask(caption.Close) == captionRectangleMask(newClose) && m[10][8] && !m[9][8] && !m[11][8] && !m[3][2]
	}) {
		t.Fatal("theme change did not paint the new close icon and the missing minimize icon's low, one-point bar")
	}
	w.onLoop(t, func() { ffi.GtkWidgetSetDirection(w.surface, gtkTextDirRTL) })
	if !waitPixels(func() bool { return appMask(caption.Minimize) == captionRectangleMask(rtlMinimize) }) {
		t.Fatal("RTL did not paint the direction-specific minimize icon")
	}
	w.onLoop(t, func() { ffi.GtkWidgetSetDirection(w.surface, gtkTextDirLTR) })
	if !waitPixels(func() bool { return appMask(caption.Minimize)[10][8] }) {
		t.Fatal("LTR did not restore the minimize fallback")
	}
	w.onLoop(t, func() { setTheme(fullTheme) })
	if !waitPixels(func() bool {
		return appMask(caption.Minimize) == captionRectangleMask(icons[0].ink)
	}) {
		t.Fatal("theme change did not paint the minimize icon again after a cached miss")
	}

	// Even with no window manager, the maximized variant must paint the
	// theme's restore icon, not the maximize icon or the geometry fallback.
	w.onLoop(t, func() {
		c := w.captionIcons()
		snap := ffi.GtkSnapshotNew()
		if icon := c.paintable(caption.Maximize, true); icon != 0 {
			c.snapshot(icon, snap, 0, 0, driver.RGB(0))
		}
		if readCaptionMask(t, snap, true) != captionRectangleMask(icons[3].ink) {
			t.Error("maximized paintable does not render window-restore-symbolic")
		}
		ffi.GtkWindowMaximize(w.win)
	})
	for deadline := time.Now().Add(1500 * time.Millisecond); ; time.Sleep(10 * time.Millisecond) {
		var maximized bool
		w.onLoop(t, func() { maximized = gtkWindowIsMaximized(w.win) != 0 })
		if maximized {
			waitParity(caption.Maximize, 3)
			return
		}
		if time.Now().After(deadline) {
			if os.Getenv("NSGO_REQUIRE_WINDOW_MANAGER") == "1" {
				t.Error("the window manager did not maximize the window")
			} else {
				t.Log("no window manager maximized the window for the restore parity comparison")
			}
			return
		}
	}
}

type captionPixelMask [16][16]bool

func (m captionPixelMask) bounds() (r image.Rectangle) {
	for y := range m {
		for x, ink := range m[y] {
			if ink {
				r = r.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	return r
}

func captionRectangleMask(r image.Rectangle) (mask captionPixelMask) {
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			mask[y][x] = true
		}
	}
	return mask
}

func readCaptionWidgetMask(t *testing.T, widget uintptr, x, y float32, transparent bool) captionPixelMask {
	t.Helper()
	width, height := gtkWidgetGetWidth(widget), gtkWidgetGetHeight(widget)
	if width <= 0 || height <= 0 {
		return captionPixelMask{}
	}
	paintable := ffi.GtkWidgetPaintableNew(widget)
	defer gObjectUnref(paintable)
	snap := ffi.GtkSnapshotNew()
	gtkSnapshotTranslate(snap, &graphenePoint{-x, -y})
	ffi.GdkPaintableSnapshot(paintable, snap, float64(width), float64(height))
	return readCaptionMask(t, snap, transparent)
}

func readCaptionMask(t *testing.T, snap uintptr, transparent bool) (mask captionPixelMask) {
	t.Helper()
	node := ffi.GtkSnapshotFreeToNode(snap)
	if node == 0 {
		return mask
	}
	defer gskRenderNodeUnref(node)
	pixels, stride := renderNodePixels(t, node, 16, 16)
	for y := range mask {
		for x := range mask[y] {
			i := y*stride + x*4
			mask[y][x] = pixels[i+3] >= 128 && (transparent || pixels[i+2] < 128)
		}
	}
	return mask
}
