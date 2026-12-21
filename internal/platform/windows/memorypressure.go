//go:build windows

package windows

import (
	"sync"
	"time"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/windows/ffi"
)

func currentMemoryPressureLevel() driver.MemoryPressure {
	var st memoryStatusEx
	st.Length = uint32(unsafe.Sizeof(st))
	if r := ffi.GlobalMemoryStatusEx(unsafe.Pointer(&st)); r != 0 {
		return windowsMemoryPressureLevel(st.MemoryLoad)
	}
	return driver.MemoryPressureWarning
}

func (w *window) watchMemoryPressure() {
	if w.surfaceID != 0 || w.memPressureStop != nil {
		return
	}
	const lowMemoryResourceNotification = 0
	lowMem := ffi.CreateMemoryResourceNotification(lowMemoryResourceNotification)
	if lowMem == 0 {
		return
	}
	// Manual-reset unsignaled event used to wake the watcher goroutine on shutdown.
	stopEvt, _ := ffi.CreateEventW(0, 1, 0, 0)
	if stopEvt == 0 {
		ffi.CloseHandle(lowMem)
		return
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		defer ffi.CloseHandle(lowMem)
		defer ffi.CloseHandle(stopEvt)

		const (
			waitObject0 = 0
			waitObject1 = 1
			waitTimeout = 0x00000102
			infinite    = 0xFFFFFFFF
			pollMs      = 5000
			cooldown    = 30 * time.Second
		)
		handles := [2]uintptr{stopEvt, lowMem}
		for {
			r := ffi.WaitForMultipleObjects(2, &handles[0], 0, infinite)
			if r != waitObject1 {
				return
			}
			if w.engine != nil {
				level := currentMemoryPressureLevel()
				w.engine.Dispatch(driver.Event{Kind: driver.EventMemoryPressure, Index: int(level)})
			}
			// LowMemoryResourceNotification stays signaled while memory remains low.
			// Wait for recovery or a cooldown before re-notifying so we never spin.
			firedAt := time.Now()
			for {
				wr := ffi.WaitForSingleObject(stopEvt, pollMs)
				if wr != waitTimeout {
					return
				}
				var low int32
				if q := ffi.QueryMemoryResourceNotification(lowMem, &low); q == 0 || low == 0 {
					break
				}
				if time.Since(firedAt) >= cooldown {
					break
				}
			}
		}
	}()
	w.memPressureStop = sync.OnceFunc(func() {
		ffi.SetEvent(stopEvt)
		<-done
	})
}

func (w *window) stopMemoryPressure() {
	if w.memPressureStop != nil {
		w.memPressureStop()
		w.memPressureStop = nil
	}
}
