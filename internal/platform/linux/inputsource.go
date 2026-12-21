//go:build linux && !android

package linux

import (
	"bufio"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/nsgo-dev/nsgo/internal/platform/linux/ffi"
)

// Input sources are the input method framework's: Fcitx 5's input methods
// on the session bus ("keyboard-us", "pinyin"), else IBus's engines on its
// own bus ("xkb:us::eng", "libpinyin"). Both are reached over GDBus, off
// the main thread, one request at a time and in order.

var (
	bindInputSources = sync.OnceFunc(func() {
		bindSym(&ffi.Sym.GBusGetSync, gioLib, "g_bus_get_sync")
		bindSym(&ffi.Sym.GDbusConnectionNewForAddressSync, gioLib, "g_dbus_connection_new_for_address_sync")
		bindSym(&ffi.Sym.GDbusConnectionCallSync, gioLib, "g_dbus_connection_call_sync")
		bindSym(&ffi.Sym.GVariantNewTuple, glibLib, "g_variant_new_tuple")
		bindSym(&ffi.Sym.GVariantGetChildValue, glibLib, "g_variant_get_child_value")
		bindSym(&ffi.Sym.GVariantNChildren, glibLib, "g_variant_n_children")
		bindSym(&ffi.Sym.GVariantGetString, glibLib, "g_variant_get_string")
		bindSym(&ffi.Sym.GVariantGetVariant, glibLib, "g_variant_get_variant")
		bindSym(&ffi.Sym.GVariantGetTypeString, glibLib, "g_variant_get_type_string")
	})
)

// inputSources takes the requests of setInputSource without blocking the main thread.
var inputSources = sync.OnceValue(func() *inputSourceWorker {
	return newInputSourceWorker(inputMethods)
})

// setInputSource selects the input source id, or with none goes back to
// the one selected before, unless the user chose another since.
func setInputSource(id string) { inputSources().request(id) }

// inputMethods finds the framework the session runs, nil for none.
func inputMethods() *inputMethod {
	bindInputSources()
	if bus := sessionBus(); bus != 0 {
		const name, path, iface = "org.fcitx.Fcitx5", "/controller", "org.fcitx.Fcitx.Controller1"
		current := func() string {
			reply := dbusCall(bus, name, path, iface, "CurrentInputMethod")
			defer gVariantUnrefNonZero(reply)
			return variantString(reply, 0)
		}
		if reply := dbusCall(bus, name, path, iface, "CurrentInputMethod"); reply != 0 {
			ffi.GVariantUnref(reply)
			return &inputMethod{current: current, choose: func(id string) bool {
				// Fcitx switches only to an input method of the current
				// group, which says whether it is enabled.
				gVariantUnrefNonZero(dbusCall(bus, name, path, iface, "SetCurrentIM", ffi.GVariantNewString(cstr(id))))
				return current() == id
			}}
		}
	}
	if bus := ibusBus(); bus != 0 {
		const name, path, iface = "org.freedesktop.IBus", "/org/freedesktop/IBus", "org.freedesktop.IBus"
		current := func() string {
			reply := dbusCall(bus, name, path, "org.freedesktop.DBus.Properties", "Get",
				ffi.GVariantNewString(cstr(iface)), ffi.GVariantNewString(cstr("GlobalEngine")))
			defer gVariantUnrefNonZero(reply)
			if reply == 0 {
				return ""
			}
			// (v) holding an IBusEngineDesc: (sa{sv}s...), its name third.
			desc := ffi.GVariantGetChildValue(reply, 0)
			defer ffi.GVariantUnref(desc)
			for strings.HasPrefix(goString(ffi.GVariantGetTypeString(desc)), "v") {
				inner := ffi.GVariantGetVariant(desc)
				ffi.GVariantUnref(desc)
				desc = inner
			}
			if ffi.GVariantNChildren(desc) < 3 {
				return ""
			}
			return variantString(desc, 2)
		}
		return &inputMethod{current: current, choose: func(id string) bool {
			reply := dbusCall(bus, name, path, iface, "SetGlobalEngine", ffi.GVariantNewString(cstr(id)))
			gVariantUnrefNonZero(reply)
			return reply != 0
		}}
	}
	return nil
}

// sessionBus is the session's message bus, 0 without one.
var (
	sessionBusOnce sync.Once
	sessionBusVal  uintptr
)

func sessionBus() uintptr {
	sessionBusOnce.Do(func() {
		sessionBusVal = func() uintptr {
			const busSession = 2
			var err uintptr
			bus := ffi.GBusGetSync(busSession, 0, &err)
			if err != 0 {
				ffi.GErrorFree(err)
			}
			return bus
		}()
	})
	return sessionBusVal
}

// ibusBus is IBus's own bus, at the address its daemon wrote for this
// display, 0 when it runs none.
var (
	ibusBusOnce sync.Once
	ibusBusVal  uintptr
)

func ibusBus() uintptr {
	ibusBusOnce.Do(func() {
		ibusBusVal = func() uintptr {
			address := os.Getenv("IBUS_ADDRESS")
			if address == "" {
				address = ibusAddress()
			}
			if address == "" {
				return 0
			}
			const authClient, messageBus = 1 << 0, 1 << 3
			var err uintptr
			bus := ffi.GDbusConnectionNewForAddressSync(cstr(address), authClient|messageBus, 0, 0, &err)
			if err != 0 {
				ffi.GErrorFree(err)
				return 0
			}
			return bus
		}()
	})
	return ibusBusVal
}

// ibusAddress reads the address from the file IBus names after the
// machine and the display: <machine-id>-unix-<display>, the display's
// number on X11 and its name on Wayland.
func ibusAddress() string {
	id, err := os.ReadFile("/etc/machine-id")
	if err != nil {
		if id, err = os.ReadFile("/var/lib/dbus/machine-id"); err != nil {
			return ""
		}
	}
	display := os.Getenv("WAYLAND_DISPLAY")
	if display == "" {
		display = os.Getenv("DISPLAY")
		if _, after, ok := strings.Cut(display, ":"); ok {
			display, _, _ = strings.Cut(after, ".")
		}
	}
	if display == "" {
		return ""
	}
	config := os.Getenv("XDG_CONFIG_HOME")
	if config == "" {
		home, _ := os.UserHomeDir()
		config = filepath.Join(home, ".config")
	}
	f, err := os.Open(filepath.Join(config, "ibus", "bus", strings.TrimSpace(string(id))+"-unix-"+display))
	if err != nil {
		return ""
	}
	defer f.Close()
	for s := bufio.NewScanner(f); s.Scan(); {
		if address, ok := strings.CutPrefix(s.Text(), "IBUS_ADDRESS="); ok {
			return address
		}
	}
	return ""
}

// dbusCall calls a method with string arguments, which it takes, and
// returns its reply, 0 when it failed.
func dbusCall(bus uintptr, name, path, iface, method string, args ...uintptr) uintptr {
	reply, _ := dbusTry(bus, name, path, iface, method, args...)
	return reply
}

// dbusTry calls a method as dbusCall does and returns its reply, or what the bus or the service said failed.
func dbusTry(bus uintptr, name, path, iface, method string, args ...uintptr) (uintptr, error) {
	var params uintptr
	if len(args) > 0 {
		params = ffi.GVariantNewTuple(&args[0], uintptr(len(args)))
	} else {
		params = ffi.GVariantNewTuple(nil, 0)
	}
	var gerr uintptr
	reply := ffi.GDbusConnectionCallSync(bus, cstr(name), cstr(path), cstr(iface), cstr(method), params, 0, 0, 1000, 0, &gerr)
	if gerr != 0 {
		defer ffi.GErrorFree(gerr)
		return 0, errors.New(goString((*gError)(cPointer(gerr)).message))
	}
	return reply, nil
}

// variantString is the string child i of a tuple, "" without one.
func variantString(tuple uintptr, i int) string {
	if tuple == 0 {
		return ""
	}
	child := ffi.GVariantGetChildValue(tuple, uintptr(i))
	defer ffi.GVariantUnref(child)
	if t := goString(ffi.GVariantGetTypeString(child)); t != "s" {
		return ""
	}
	return goString(ffi.GVariantGetString(child, 0))
}

func gVariantUnrefNonZero(v uintptr) {
	if v != 0 {
		ffi.GVariantUnref(v)
	}
}
