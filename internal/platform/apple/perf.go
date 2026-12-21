//go:build darwin && !ios

package apple

import (
	"fmt"
	"os"
	"strings"
	"sync"
	"time"
	"unsafe"

	"github.com/ebitengine/purego/objc"
	"github.com/nsgo-dev/nsgo/internal/platform/apple/ffi"
)

// The performance monitor's process readings, which macOS publishes without
// privileges: the physical footprint from libproc, and the GPU time the
// process' accelerator clients accumulate in the IO registry.

var perfOnce sync.Once

// loadPerf loads what process readings call, once.
func loadPerf() {
	perfOnce.Do(func() {
		ffi.LoadCoreFoundation()
		ffi.LoadIOKit()
	})
}

// GPUProbe reads the process' GPU use from the accumulatedGPUTime its
// accelerator clients report in the IO registry, the counter behind Activity
// Monitor's GPU column.
type GPUProbe struct {
	// How the registry tags the clients this process opened ("pid 4242,
	// name"; the name is truncated, so only the pid is matched).
	creator string
	last    uint64
	at      time.Time
	hasLast bool
}

// NewGPUProbe returns a probe, or nil when the machine has no accelerator.
func NewGPUProbe() *GPUProbe {
	loadPerf()
	accelerators := accelerators()
	if len(accelerators) == 0 {
		return nil
	}
	for _, accelerator := range accelerators {
		ffi.IOObjectRelease(accelerator)
	}
	return &GPUProbe{creator: fmt.Sprintf("pid %d,", os.Getpid())}
}

// Sample returns GPU time over wall time since the previous call, in percent:
// nil the first time, and while the process has no accelerator client.
func (p *GPUProbe) Sample() *float32 {
	used, ok := accumulated(p.creator)
	if !ok {
		return nil
	}
	now := time.Now()
	if !p.hasLast {
		p.last, p.at, p.hasLast = used, now, true
		return nil
	}
	elapsed := now.Sub(p.at)
	previous := p.last
	p.last, p.at = used, now
	if elapsed <= 0 {
		return nil
	}
	// A client that goes away takes its share of the total with it.
	busy := uint64(0)
	if used >= previous {
		busy = used - previous
	}
	share := float32(float64(busy) / float64(elapsed) * 100)
	return &share
}

// accumulated returns the nanoseconds every accelerator client of creator
// spent, and whether any client reported them.
func accumulated(creator string) (uint64, bool) {
	var plane [128]byte
	copy(plane[:], "IOService")
	var total uint64
	found := false
	for _, accelerator := range accelerators() {
		var clients uint32
		status := ffi.IORegistryEntryGetChildIterator(accelerator, &plane[0], &clients)
		ffi.IOObjectRelease(accelerator)
		if status != 0 || clients == 0 {
			continue
		}
		for {
			client := ffi.IOIteratorNext(clients)
			if client == 0 {
				break
			}
			if used, ok := clientNanos(client, creator); ok {
				total += used
				found = true
			}
			ffi.IOObjectRelease(client)
		}
		ffi.IOObjectRelease(clients)
	}
	return total, found
}

// clientNanos returns what one client accumulated, or false if it belongs to
// another process or reports no usage (Intel Macs publish no AppUsage).
func clientNanos(client uint32, creator string) (uint64, bool) {
	properties, ok := registryProperties(client)
	if !ok {
		return 0, false
	}
	defer Release(properties)
	owner := dictValue(properties, "IOUserClientCreator")
	if owner == 0 || ffi.CFGetTypeID(owner) != ffi.CFStringGetTypeID() || !strings.HasPrefix(GoString(objc.ID(owner)), creator) {
		return 0, false
	}
	usage := dictValue(properties, "AppUsage")
	if usage == 0 || ffi.CFGetTypeID(usage) != ffi.CFArrayGetTypeID() {
		return 0, false
	}
	var total uint64
	for i := range ffi.CFArrayGetCount(usage) {
		queue := ffi.CFArrayGetValueAtIndex(usage, i)
		if queue == 0 || ffi.CFGetTypeID(queue) != ffi.CFDictionaryGetTypeID() {
			continue
		}
		number := dictValue(queue, "accumulatedGPUTime")
		if number == 0 || ffi.CFGetTypeID(number) != ffi.CFNumberGetTypeID() {
			continue
		}
		var value int64
		const sint64Type = 4
		if ffi.CFNumberGetValue(number, sint64Type, unsafe.Pointer(&value)) && value > 0 {
			total += uint64(value)
		}
	}
	return total, true
}

// accelerators returns every registered accelerator; the caller releases
// them.
func accelerators() []uint32 {
	name := append([]byte("IOAccelerator"), 0)
	matching := ffi.IOServiceMatching(&name[0])
	if matching == 0 {
		return nil
	}
	var iterator uint32
	const mainPortDefault = 0
	if ffi.IOServiceGetMatchingServices(mainPortDefault, matching, &iterator) != 0 || iterator == 0 {
		return nil
	}
	var found []uint32
	for {
		accelerator := ffi.IOIteratorNext(iterator)
		if accelerator == 0 {
			break
		}
		found = append(found, accelerator)
	}
	ffi.IOObjectRelease(iterator)
	return found
}

// registryProperties returns a snapshot of one registry entry's properties;
// the caller releases it.
func registryProperties(entry uint32) (uintptr, bool) {
	var properties uintptr
	if ffi.IORegistryEntryCreateCFProperties(entry, &properties, 0, 0) != 0 || properties == 0 {
		return 0, false
	}
	return properties, true
}

// dictValue borrows the value of key in a CFDictionary.
func dictValue(dictionary uintptr, key string) uintptr {
	k := CFString(key)
	defer Release(k)
	return ffi.CFDictionaryGetValue(dictionary, k)
}
