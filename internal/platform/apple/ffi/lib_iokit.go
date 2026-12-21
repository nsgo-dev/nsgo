//go:build darwin

package ffi

// IOKit's functions NSGo calls that may call back into Go, or that NSGo does not
// know cannot: they reenter.
//
//c0:c
type ioKitCalls interface {
	//c0:fn symIOPSCopyPowerSourcesInfo
	IOPSCopyPowerSourcesInfo() uintptr
	//c0:fn symIOPSCopyPowerSourcesList
	IOPSCopyPowerSourcesList(a0 uintptr) uintptr
	//c0:fn symIOPSGetPowerSourceDescription
	IOPSGetPowerSourceDescription(a0 uintptr, a1 uintptr) uintptr
	//c0:fn symIOPSNotificationCreateRunLoopSource
	IOPSNotificationCreateRunLoopSource(a0 uintptr, a1 uintptr) uintptr
}

var (
	symIOPSCopyPowerSourcesInfo            uintptr
	symIOPSCopyPowerSourcesList            uintptr
	symIOPSGetPowerSourceDescription       uintptr
	symIOPSNotificationCreateRunLoopSource uintptr
)

func init() {
	ioKitLib.bind(&symIOPSCopyPowerSourcesInfo, "IOPSCopyPowerSourcesInfo")
	ioKitLib.bind(&symIOPSCopyPowerSourcesList, "IOPSCopyPowerSourcesList")
	ioKitLib.bind(&symIOPSGetPowerSourceDescription, "IOPSGetPowerSourceDescription")
	ioKitLib.bind(&symIOPSNotificationCreateRunLoopSource, "IOPSNotificationCreateRunLoopSource")
}
