//go:build windows && (amd64 || arm64)

package ffi

// The functions of icu.dll reenter: they may run Go on the calling goroutine, or no one has shown they cannot.
//
//c0:c
type icuCalls interface {
	//c0:fn ProcUcalGetTimeZoneIDForWindowsID.Addr()
	UcalGetTimeZoneIDForWindowsID(in *uint16, a1 uintptr, regionPtr uintptr, out *uint16, a4 uintptr, status *int32) uintptr
}
