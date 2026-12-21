//go:build windows

package windows

import (
	"time"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/platform/windows/ffi"
)

// idleTime is the time since the session's last input, from GetLastInputInfo. Both it and GetTickCount count milliseconds in 32 bits, so their difference holds across the count's wrap every 49.7 days.
func idleTime() (time.Duration, bool) {
	info := struct{ size, time uint32 }{size: 8}
	if ok := ffi.GetLastInputInfo(unsafe.Pointer(&info)); ok == 0 {
		return 0, false
	}
	now := ffi.GetTickCount()
	return time.Duration(uint32(now)-info.time) * time.Millisecond, true
}
