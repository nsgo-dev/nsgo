//go:build linux && !android

package linux

import (
	"sync"

	"github.com/ebitengine/purego"
	"github.com/nsgo-dev/nsgo/internal/platform/linux/ffi"
)

// gtk4-layer-shell interposes libwayland calls. Load it before GTK loads libwayland, as its linking.md requires; an embedding host that already loaded libwayland without the shim cannot enable this optional feature.
// layerShellLoad says whether gtk4-layer-shell is loaded, its functions
// bound in ffi.Sym, or why it is not.
type layerShellLoad struct {
	loaded bool
	issue  string
}

var (
	loadLayerShellOnce sync.Once
	loadLayerShellVal  layerShellLoad
)

func loadLayerShell() layerShellLoad {
	loadLayerShellOnce.Do(func() {
		loadLayerShellVal = func() layerShellLoad {
			// RTLD_NOLOAD is 4 in Linux's dynamic loader. Unlike a plain dlopen, this only observes whether the library is already loaded.
			const noLoad = 4
			var lib uintptr
			for _, name := range []string{"libgtk4-layer-shell.so.0", "libgtk4-layer-shell.so"} {
				if h, err := purego.Dlopen(name, purego.RTLD_NOW|purego.RTLD_GLOBAL|noLoad); err == nil {
					lib = h
					break
				}
			}
			if lib == 0 {
				if wayland, err := purego.Dlopen("libwayland-client.so.0", purego.RTLD_NOW|noLoad); err == nil {
					purego.Dlclose(wayland)
					return layerShellLoad{issue: "gtk4-layer-shell must be loaded before the embedding host loads Wayland"}
				}
				for _, name := range []string{"libgtk4-layer-shell.so.0", "libgtk4-layer-shell.so"} {
					if h, err := purego.Dlopen(name, purego.RTLD_NOW|purego.RTLD_GLOBAL); err == nil {
						lib = h
						break
					}
				}
			}
			if lib == 0 {
				return layerShellLoad{issue: "Wayland panel docking needs the optional gtk4-layer-shell library"}
			}
			shim, shimErr := purego.Dlsym(lib, "wl_proxy_marshal_flags")
			global, globalErr := purego.Dlsym(0, "wl_proxy_marshal_flags")
			if shimErr != nil || globalErr != nil || shim != global {
				return layerShellLoad{issue: "gtk4-layer-shell was loaded after Wayland; its required symbol interposition is unavailable"}
			}
			for _, f := range []struct {
				fn   *uintptr
				name string
			}{
				{&ffi.Sym.GtkLayerIsSupported, "gtk_layer_is_supported"}, {&ffi.Sym.GtkLayerInitForWindow, "gtk_layer_init_for_window"},
				{&ffi.Sym.GtkLayerIsLayerWindow, "gtk_layer_is_layer_window"}, {&ffi.Sym.GtkLayerSetNamespace, "gtk_layer_set_namespace"},
				{&ffi.Sym.GtkLayerSetLayer, "gtk_layer_set_layer"}, {&ffi.Sym.GtkLayerSetMonitor, "gtk_layer_set_monitor"},
				{&ffi.Sym.GtkLayerSetAnchor, "gtk_layer_set_anchor"}, {&ffi.Sym.GtkLayerSetMargin, "gtk_layer_set_margin"},
				{&ffi.Sym.GtkLayerSetExclusiveZone, "gtk_layer_set_exclusive_zone"}, {&ffi.Sym.GtkLayerSetKeyboardMode, "gtk_layer_set_keyboard_mode"},
			} {
				if _, err := purego.Dlsym(lib, f.name); err != nil {
					return layerShellLoad{issue: "gtk4-layer-shell is missing " + f.name}
				}
				bindSym(f.fn, lib, f.name)
			}
			tryBindSym(&ffi.Sym.GtkLayerSetRespectClose, lib, "gtk_layer_set_respect_close")
			return layerShellLoad{loaded: true}
		}()
	})
	return loadLayerShellVal
}

func (w *window) canDockPanels() bool {
	if w.embedded || ffi.GdkDisplayGetDefault() == 0 {
		return false
	}
	if drawsOnX11() {
		return true
	}
	loaded := loadLayerShell()
	return loaded.loaded && ffi.GtkLayerIsSupported() != 0
}
