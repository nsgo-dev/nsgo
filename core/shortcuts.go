package core

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// Shortcut is a dynamic app shortcut registered with the system (SetShortcuts):
// a home-screen quick action on iOS (UIApplicationShortcutItem), a dynamic
// launcher shortcut on Android (ShortcutManager), a Dock menu shortcut on
// macOS, a Jump List task on Windows, or a Unity launcher quicklist item on
// Linux. On iOS and macOS, an app with shortcuts in nsgo.yaml has these in
// Siri, the Shortcuts app and Spotlight too. Opening a shortcut delivers Link through Scope.OnOpenLinks (and sets
// mobile.OpenedURL on mobile targets).
type Shortcut struct {
	// ID uniquely identifies the shortcut within the app.
	ID string
	// Title is the primary label shown by the home screen or launcher.
	Title string
	// Subtitle is optional secondary text shown beneath Title on iOS and macOS,
	// as the long label on Android, and as the Jump List tooltip on Windows.
	Subtitle string
	// Icon is an optional platform icon name: an SF Symbol name on iOS and
	// macOS (such as "plus.circle" or "magnifyingglass"), a drawable resource
	// name on Android (empty uses the app's launcher icon), or a freedesktop
	// icon theme name on Linux.
	Icon string
	// Link is the app URL delivered to Scope.OnOpenLinks when the user opens
	// the shortcut.
	Link string
}

// ErrShortcutsUnavailable is what SetShortcuts reports where
// Env.CanSetShortcuts is false.
var ErrShortcutsUnavailable = fmt.Errorf("nsgo: dynamic app shortcuts are unavailable on this target or before the app starts: %w", errors.ErrUnsupported)

// ErrShortcut is what SetShortcuts reports for a shortcut without a unique ID,
// a title or a valid link.
var ErrShortcut = errors.New("nsgo: a shortcut needs a unique ID, a title and a valid link")

// SetShortcuts replaces the app's dynamic shortcuts with shortcuts; calling it
// with no arguments clears dynamic shortcuts while leaving static shortcuts
// declared in nsgo.yaml intact. Opening a shortcut delivers its Link through
// Scope.OnOpenLinks. Where Env.CanSetShortcuts is false it returns
// ErrShortcutsUnavailable.
func SetShortcuts(shortcuts ...Shortcut) error {
	out := make([]driver.AppShortcut, len(shortcuts))
	for i, s := range shortcuts {
		if strings.TrimSpace(s.ID) == "" || strings.ContainsRune(s.ID, 0) ||
			strings.TrimSpace(s.Title) == "" || strings.ContainsRune(s.Title, 0) ||
			strings.ContainsRune(s.Subtitle, 0) || strings.ContainsRune(s.Icon, 0) ||
			driver.CheckURL(s.Link) != nil {
			return ErrShortcut
		}
		if slices.ContainsFunc(shortcuts[:i], func(o Shortcut) bool { return o.ID == s.ID }) {
			return ErrShortcut
		}
		out[i] = driver.AppShortcut{
			ID:       s.ID,
			Title:    s.Title,
			Subtitle: s.Subtitle,
			Icon:     s.Icon,
			Link:     s.Link,
		}
	}
	host := driver.CurrentAppShortcutsHost()
	if host == nil {
		return ErrShortcutsUnavailable
	}
	err := host.Set(out)
	if errors.Is(err, driver.ErrShortcutsUnavailable) {
		return ErrShortcutsUnavailable
	}
	return err
}

// CanSetShortcuts reports whether SetShortcuts updates dynamic app shortcuts
// here: on iOS (home-screen quick actions), Android (ShortcutManager), macOS
// (Dock menu), Windows (Jump Lists), Linux (Unity launcher quicklists when an
// app ID and session D-Bus are present), or in a test app with
// nsgotest.AppShortcuts. Elsewhere (tvOS, watchOS, the web, HarmonyOS, mini
// programs and the terminal) it is false.
func (e *Env) CanSetShortcuts() bool {
	return driver.CurrentAppShortcutsHost() != nil
}
