//go:build linux && !android && !nsgo_steam && !nsgo_noupdates

package linux

import (
	"errors"
	"os"
	"strconv"
	"strings"
	"sync"

	"github.com/nsgo-dev/nsgo/internal/platform/linux/ffi"
)

// A Debian or Arch package installs through pkexec, which asks polkit for administrator rights, and polkit asks the user through the authentication agent of their session: GNOME Shell's, KDE's, or one a window manager starts. A container, WSL or a bare window manager may run none, and pkexec then fails only once the package downloaded, with "No authentication agent found". elevationReady finds that out before a check offers the package and before an install runs pkexec, so the app offers the release's page instead.

var (
	errNoPolkit      = errors.New("updater: polkit is not running, so the package cannot be installed with administrator rights")
	errNotPermitted  = errors.New("updater: polkit does not let this user install packages with administrator rights")
	errNoPolkitAgent = errors.New("updater: no polkit authentication agent runs in this session to ask for administrator rights")
)

// polkitAuthority is what elevationReady asks: authorize whether polkit lets this process run pkexec without asking (authorized) or after asking (challenge), failing with errNoPolkit where no polkit runs, session the logind session polkit finds this process in, and register whether an authentication agent may register for that session, unregistering at once, which polkit refuses with "already exists" while one runs.
type polkitAuthority struct {
	authorize func() (authorized, challenge bool, err error)
	session   func() (string, error)
	register  func(session string) error
}

// elevationReady reports why pkexec cannot get administrator rights for this process, nil when it can or when that cannot be told, as pkexec then reports it itself.
var elevationReady = func() error { return polkitReady(systemPolkit()) }

// polkitReady reports what keeps pkexec from asking a, nil when nothing does or it cannot tell.
func polkitReady(a polkitAuthority) error {
	authorized, challenge, err := a.authorize()
	switch {
	case errors.Is(err, errNoPolkit):
		return errNoPolkit
	case err != nil:
		return nil
	case authorized:
		return nil
	case !challenge:
		return errNotPermitted
	}
	session, err := a.session()
	if err != nil || session == "" {
		return nil
	}
	if err := a.register(session); err != nil {
		// "An authentication agent already exists for the given subject" is the answer while an agent runs; any other refusal leaves it to pkexec.
		return nil
	}
	return errNoPolkitAgent
}

var bindPolkit = sync.OnceFunc(func() {
	bindInputSources()
	bindGlobalHotKeys()
	bindSecrets()
})

// errNoGLib says the process loaded no GLib to reach D-Bus with, which leaves telling whether pkexec can get administrator rights to pkexec.
var errNoGLib = errors.New("updater: GLib is not loaded")

var (
	systemBusMu  sync.Mutex
	systemBusVal uintptr
)

// systemBus is the shared connection to the system bus: errNoGLib for a process that loaded no GLib, errNoPolkit where it reaches no system bus, and polkit with it.
func systemBus() (uintptr, error) {
	if gioLib == 0 || glibLib == 0 || ffi.Sym.GErrorFree == 0 {
		return 0, errNoGLib
	}
	systemBusMu.Lock()
	defer systemBusMu.Unlock()
	if systemBusVal == 0 {
		bindPolkit()
		const busSystem = 1
		var gerr uintptr
		bus := ffi.GBusGetSync(busSystem, 0, &gerr)
		if gerr != 0 {
			ffi.GErrorFree(gerr)
			return 0, errNoPolkit
		}
		systemBusVal = bus
	}
	return systemBusVal, nil
}

// systemPolkit asks polkit and logind on the system bus; a process that loaded no GLib, or reaches no system bus, finds no polkit.
func systemPolkit() polkitAuthority {
	const name, path, iface = "org.freedesktop.PolicyKit1", "/org/freedesktop/PolicyKit1/Authority", "org.freedesktop.PolicyKit1.Authority"
	const agentPath = "/dev/nsgo/UpdaterAgentProbe"
	// call calls method with args, the text form of a tuple of signature, and returns its reply.
	call := func(name, path, iface, method, signature, args string) (uintptr, error) {
		bus, err := systemBus()
		if err != nil {
			return 0, err
		}
		params := portalVariant(signature, args)
		if params == 0 {
			return 0, errors.New("updater: invalid D-Bus arguments " + args)
		}
		defer ffi.GVariantUnref(params)
		var gerr uintptr
		reply := ffi.GDbusConnectionCallSync(bus, cstr(name), cstr(path), cstr(iface), cstr(method), params, 0, 0, 5000, 0, &gerr)
		if gerr != 0 {
			defer ffi.GErrorFree(gerr)
			message := goString((*gError)(cPointer(gerr)).message)
			if strings.Contains(message, "org.freedesktop.DBus.Error.ServiceUnknown") || strings.Contains(message, "org.freedesktop.DBus.Error.NameHasNoOwner") {
				return 0, errNoPolkit
			}
			return 0, errors.New(message)
		}
		return reply, nil
	}
	child := func(v uintptr, i int) uintptr { return ffi.GVariantGetChildValue(v, uintptr(i)) }
	subject := "('unix-process', {'pid': <uint32 " + strconv.Itoa(os.Getpid()) + ">, 'start-time': <uint64 0>})"
	return polkitAuthority{
		authorize: func() (bool, bool, error) {
			reply, err := call(name, path, iface, "CheckAuthorization", "((sa{sv})sa{ss}us)", "("+subject+", 'org.freedesktop.policykit.exec', @a{ss} {}, uint32 0, '')")
			if err != nil {
				return false, false, err
			}
			defer ffi.GVariantUnref(reply)
			result := child(reply, 0)
			defer ffi.GVariantUnref(result)
			flag := func(i int) bool {
				v := child(result, i)
				defer ffi.GVariantUnref(v)
				return ffi.GVariantGetBoolean(v) != 0
			}
			return flag(0), flag(1), nil
		},
		session: func() (string, error) {
			// logind's "auto" session is the caller's, else its user's display session, the one polkit falls back to as well.
			reply, err := call("org.freedesktop.login1", "/org/freedesktop/login1/session/auto", "org.freedesktop.DBus.Properties", "Get", "(ss)", "('org.freedesktop.login1.Session', 'Id')")
			if err != nil {
				return "", err
			}
			defer ffi.GVariantUnref(reply)
			boxed := child(reply, 0)
			defer ffi.GVariantUnref(boxed)
			id := ffi.GVariantGetVariant(boxed)
			defer ffi.GVariantUnref(id)
			if goString(ffi.GVariantGetTypeString(id)) != "s" {
				return "", errors.New("updater: logind's session ID is not a string")
			}
			return goString(ffi.GVariantGetString(id, 0)), nil
		},
		register: func(session string) error {
			subject := "('unix-session', {'session-id': <" + portalQuote(session) + ">})"
			reply, err := call(name, path, iface, "RegisterAuthenticationAgent", "((sa{sv})ss)", "("+subject+", 'C', '"+agentPath+"')")
			if err != nil {
				return err
			}
			ffi.GVariantUnref(reply)
			if reply, err := call(name, path, iface, "UnregisterAuthenticationAgent", "((sa{sv})s)", "("+subject+", '"+agentPath+"')"); err == nil {
				ffi.GVariantUnref(reply)
			}
			return nil
		},
	}
}
