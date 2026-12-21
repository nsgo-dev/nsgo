//go:build darwin

package apple

import (
	"sync"

	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

// PhysicalMemoryGB returns the device's physical RAM in gigabytes (GiB), or 0 when unavailable.
var PhysicalMemoryGB = sync.OnceValue(func() float32 {
	info := ffi.GetID(objc.ID(Class("NSProcessInfo")), sel("processInfo"))
	if info == 0 {
		return 0
	}
	bytes := uint64(ffi.GetUint(info, sel("physicalMemory")))
	if bytes == 0 {
		return 0
	}
	return float32(float64(bytes) / (1024 * 1024 * 1024))
})

// ProcessPower reads Foundation's current thermal state and Low Power Mode.
func ProcessPower() (driver.ThermalState, driver.LowPowerMode) {
	info := ffi.GetID(objc.ID(Class("NSProcessInfo")), sel("processInfo"))
	thermal, low := driver.ThermalUnknown, driver.LowPowerUnknown
	state := sel("thermalState")
	if ffi.GetBoolOfUintptr(info, sel("respondsToSelector:"), uintptr(state)) {
		if value := ffi.GetInt(info, state); value >= 0 && value <= 3 {
			thermal = driver.ThermalNominal + driver.ThermalState(value)
		}
	}
	mode := sel("isLowPowerModeEnabled")
	if ffi.GetBoolOfUintptr(info, sel("respondsToSelector:"), uintptr(mode)) {
		low = driver.LowPowerOff
		if ffi.GetBool(info, mode) {
			low = driver.LowPowerOn
		}
	}
	return thermal, low
}

// ObserveProcessPower calls changed on the main thread whenever Foundation reports a power constraint changed, until the returned function stops it.
func ObserveProcessPower(changed func()) func() {
	// Foundation starts reporting thermal changes after reading thermalState.
	ProcessPower()
	center := ffi.GetID(objc.ID(Class("NSNotificationCenter")), sel("defaultCenter"))
	refresh := func(objc.ID) { changed() }
	stopThermal := Observe(center, Global(foundationPath, "NSProcessInfoThermalStateDidChangeNotification"), refresh)
	stopPower := Observe(center, Global(foundationPath, "NSProcessInfoPowerStateDidChangeNotification"), refresh)
	return func() {
		stopThermal()
		stopPower()
	}
}
