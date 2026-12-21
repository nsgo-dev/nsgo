//go:build windows

package ffi

import (
	"sync"
	"syscall"
)

// XInput ships as one of several DLLs, depending on the Windows version,
// which LoadXInput picks.
var (
	xinputOnce                sync.Once
	procXInputGetState        *syscall.LazyProc
	procXInputGetCapabilities *syscall.LazyProc
	procXInputSetState        *syscall.LazyProc
)

// LoadXInput finds the newest XInput DLL the system has and reports whether
// it has XInputGetState; HasXInputRumble reports whether it can also read
// capabilities and set vibration.
func LoadXInput() bool {
	xinputOnce.Do(func() {
		for _, name := range []string{"xinput1_4.dll", "xinput1_3.dll", "xinput9_1_0.dll"} {
			dll := syscall.NewLazyDLL(name)
			getState := dll.NewProc("XInputGetState")
			if getState.Find() != nil {
				continue
			}
			procXInputGetState = getState
			if p := dll.NewProc("XInputGetCapabilities"); p.Find() == nil {
				procXInputGetCapabilities = p
			}
			if p := dll.NewProc("XInputSetState"); p.Find() == nil {
				procXInputSetState = p
			}
			return
		}
	})
	return procXInputGetState != nil
}

// HasXInputRumble reports whether the XInput LoadXInput found has
// XInputGetCapabilities and XInputSetState.
func HasXInputRumble() bool {
	return procXInputGetCapabilities != nil && procXInputSetState != nil
}
