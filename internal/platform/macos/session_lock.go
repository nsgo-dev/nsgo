//go:build darwin && !ios

package macos

import (
	"sync"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/platform/apple"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

// guiSessionLockState reports whether the current macOS GUI console session's
// screen is locked.
type guiSessionLockState string

const (
	guiSessionLocked   guiSessionLockState = "locked"
	guiSessionUnlocked guiSessionLockState = "unlocked"
	guiSessionUnknown  guiSessionLockState = "unknown"
)

var (
	sessionLockOnce          sync.Once
	sessionLockReady         bool
	sessionKeyScreenIsLocked uintptr
	sessionKeyOnConsole      uintptr
)

func loadSessionLock() bool {
	sessionLockOnce.Do(func() {
		if !ffi.LoadCoreGraphics() || !ffi.LoadCoreFoundation() {
			return
		}
		sessionKeyScreenIsLocked = apple.CFString("CGSSessionScreenIsLocked")
		sessionKeyOnConsole = apple.CFString("kCGSSessionOnConsoleKey")
		sessionLockReady = sessionKeyScreenIsLocked != 0 && sessionKeyOnConsole != 0
	})
	return sessionLockReady
}

func cfSessionBoolValue(v uintptr) (val, ok bool) {
	if v == 0 {
		return false, false
	}
	tid := ffi.CFGetTypeID(v)
	if tid == ffi.CFBooleanGetTypeID() {
		return ffi.CFBooleanGetValue(v), true
	}
	if tid == ffi.CFNumberGetTypeID() {
		const sint64Type = 4 // kCFNumberSInt64Type
		var n int64
		if ffi.CFNumberGetValue(v, sint64Type, unsafe.Pointer(&n)) {
			return n != 0, true
		}
	}
	return false, false
}

// classifyGUISessionDict inspects a CoreGraphics session CFDictionary and
// returns whether the GUI screen is locked, unlocked, or unknown. It reads
// only the screen-lock and console-session flags, never user identifiers or
// other session fields.
func classifyGUISessionDict(dict uintptr) guiSessionLockState {
	if dict == 0 || !loadSessionLock() {
		return guiSessionUnknown
	}
	if v := ffi.CFDictionaryGetValue(dict, sessionKeyScreenIsLocked); v != 0 {
		locked, ok := cfSessionBoolValue(v)
		if !ok {
			return guiSessionUnknown
		}
		if locked {
			return guiSessionLocked
		}
		return guiSessionUnlocked
	}
	// macOS normally omits CGSSessionScreenIsLocked while the console GUI
	// session is unlocked and adds it once the screen locks.
	if v := ffi.CFDictionaryGetValue(dict, sessionKeyOnConsole); v != 0 {
		onConsole, ok := cfSessionBoolValue(v)
		if ok && onConsole {
			return guiSessionUnlocked
		}
	}
	return guiSessionUnknown
}

// queryGUISessionLockState queries the current macOS GUI console session's
// screen-lock state via CGSessionCopyCurrentDictionary. Safe to call from any
// goroutine without touching AppKit's main thread.
func queryGUISessionLockState() guiSessionLockState {
	if !loadSessionLock() {
		return guiSessionUnknown
	}
	dict := ffi.CGSessionCopyCurrentDictionary()
	if dict == 0 {
		return guiSessionUnknown
	}
	defer apple.Release(dict)
	return classifyGUISessionDict(dict)
}

// formatGUISessionDiagnostic formats a concise, privacy-safe failure
// diagnostic line describing state.
func formatGUISessionDiagnostic(state guiSessionLockState) string {
	switch state {
	case guiSessionLocked:
		return "macos GUI session: locked (WindowServer may not deliver native input while locked)"
	case guiSessionUnlocked:
		return "macos GUI session: unlocked"
	default:
		return "macos GUI session: unknown"
	}
}
