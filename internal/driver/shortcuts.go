package driver

import (
	"errors"
	"sync"
	"sync/atomic"
)

// ErrShortcutsUnavailable is what the dynamic app shortcuts API reports where
// no host registers shortcuts: a platform without them (such as macOS, tvOS,
// watchOS, Windows, Linux, the web, HarmonyOS, mini programs or the terminal),
// an older Android runtime without FEAT_APP_SHORTCUTS, or a call before the
// backend started.
var ErrShortcutsUnavailable = errors.New("app shortcuts are unavailable")

// AppShortcut is one dynamic app shortcut registered with the system.
type AppShortcut struct {
	ID       string
	Title    string
	Subtitle string
	Icon     string
	Link     string
}

// AppShortcutsHost is how core's dynamic app shortcuts reach the platform
// outside any surface: UIApplication.shortcutItems on iOS, ShortcutManager on
// Android, or nsgotest's model.
type AppShortcutsHost struct {
	// Set replaces the app's dynamic shortcuts with shortcuts (empty clears all
	// dynamic shortcuts while leaving static shortcuts intact).
	Set func(shortcuts []AppShortcut) error
}

var appShortcuts struct {
	sync.Mutex
	host *AppShortcutsHost
}

// appShortcutsTest is nsgotest's host, which takes the platform's place while a
// test owns it.
var appShortcutsTest atomic.Pointer[AppShortcutsHost]

// ConnectAppShortcuts installs the platform's dynamic app shortcuts host, nil
// to disconnect it.
func ConnectAppShortcuts(h *AppShortcutsHost) {
	appShortcuts.Lock()
	appShortcuts.host = h
	appShortcuts.Unlock()
}

// ConnectAppShortcutsTest installs a test's dynamic app shortcuts host until
// the returned function disconnects it. The second result is false while
// another test owns it.
func ConnectAppShortcutsTest(h *AppShortcutsHost) (func(), bool) {
	if !appShortcutsTest.CompareAndSwap(nil, h) {
		return nil, false
	}
	return func() { appShortcutsTest.CompareAndSwap(h, nil) }, true
}

// CurrentAppShortcutsHost is the test's host while a test owns it, else the
// platform's, nil where no host registers dynamic shortcuts.
func CurrentAppShortcutsHost() *AppShortcutsHost {
	if h := appShortcutsTest.Load(); h != nil {
		return h
	}
	appShortcuts.Lock()
	defer appShortcuts.Unlock()
	return appShortcuts.host
}
