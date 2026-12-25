//go:build darwin && !ios

package macos

import (
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"

	"github.com/nsgo-dev/nsgo/internal/platform/apple"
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
	sessionLockOnce                sync.Once
	sessionLockReady               bool
	cgSessionCopyCurrentDictionary func() uintptr
	cfSessionDictionaryGetValue    func(dict, key uintptr) uintptr
	cfSessionGetTypeID             func(cf uintptr) uintptr
	cfSessionBooleanGetTypeID      func() uintptr
	cfSessionBooleanGetValue       func(b uintptr) bool
	cfSessionNumberGetTypeID       func() uintptr
	cfSessionNumberGetValue        func(n uintptr, kind int, out unsafe.Pointer) bool
	sessionKeyScreenIsLocked       uintptr
	sessionKeyOnConsole            uintptr
)

func loadSessionLock() bool {
	sessionLockOnce.Do(func() {
		cg, err := purego.Dlopen("/System/Library/Frameworks/CoreGraphics.framework/CoreGraphics", purego.RTLD_LAZY)
		if err != nil {
			return
		}
		cf, err := purego.Dlopen("/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation", purego.RTLD_LAZY)
		if err != nil {
			return
		}
		cgCopy, err := purego.Dlsym(cg, "CGSessionCopyCurrentDictionary")
		if err != nil || cgCopy == 0 {
			return
		}
		dictGet, err := purego.Dlsym(cf, "CFDictionaryGetValue")
		if err != nil || dictGet == 0 {
			return
		}
		getTypeID, err := purego.Dlsym(cf, "CFGetTypeID")
		if err != nil || getTypeID == 0 {
			return
		}
		boolTypeID, err := purego.Dlsym(cf, "CFBooleanGetTypeID")
		if err != nil || boolTypeID == 0 {
			return
		}
		boolVal, err := purego.Dlsym(cf, "CFBooleanGetValue")
		if err != nil || boolVal == 0 {
			return
		}
		numTypeID, err := purego.Dlsym(cf, "CFNumberGetTypeID")
		if err != nil || numTypeID == 0 {
			return
		}
		numVal, err := purego.Dlsym(cf, "CFNumberGetValue")
		if err != nil || numVal == 0 {
			return
		}
		purego.RegisterFunc(&cgSessionCopyCurrentDictionary, cgCopy)
		purego.RegisterFunc(&cfSessionDictionaryGetValue, dictGet)
		purego.RegisterFunc(&cfSessionGetTypeID, getTypeID)
		purego.RegisterFunc(&cfSessionBooleanGetTypeID, boolTypeID)
		purego.RegisterFunc(&cfSessionBooleanGetValue, boolVal)
		purego.RegisterFunc(&cfSessionNumberGetTypeID, numTypeID)
		purego.RegisterFunc(&cfSessionNumberGetValue, numVal)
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
	tid := cfSessionGetTypeID(v)
	if tid == cfSessionBooleanGetTypeID() {
		return cfSessionBooleanGetValue(v), true
	}
	if tid == cfSessionNumberGetTypeID() {
		const sint64Type = 4 // kCFNumberSInt64Type
		var n int64
		if cfSessionNumberGetValue(v, sint64Type, unsafe.Pointer(&n)) {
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
	if v := cfSessionDictionaryGetValue(dict, sessionKeyScreenIsLocked); v != 0 {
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
	if v := cfSessionDictionaryGetValue(dict, sessionKeyOnConsole); v != 0 {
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
	dict := cgSessionCopyCurrentDictionary()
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
