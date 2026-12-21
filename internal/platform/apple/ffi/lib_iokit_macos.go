//go:build darwin && !ios

package ffi

import (
	"github.com/ebitengine/purego/objc"
)

// IOKit's functions NSGo calls that may call back into Go, or that NSGo does not
// know cannot: they reenter.
//
//c0:c
type ioKitCallsMacos interface {
	//c0:fn symIOIteratorNext
	IOIteratorNext(iterator uint32) uint32
	//c0:fn symIOObjectRelease
	IOObjectRelease(object uint32) int32
	//c0:fn symIOPMAssertionCreateWithName
	IOPMAssertionCreateWithName(a0 objc.ID, a1 uint32, a2 objc.ID, a3 *uint32) int32
	//c0:fn symIOPMAssertionRelease
	IOPMAssertionRelease(a0 uint32) int32
	//c0:fn symIORegistryEntryCreateCFProperties
	IORegistryEntryCreateCFProperties(entry uint32, properties *uintptr, allocator uintptr, options uint32) int32
	//c0:fn symIORegistryEntryGetChildIterator
	IORegistryEntryGetChildIterator(entry uint32, plane *byte, iterator *uint32) int32
	//c0:fn symIOServiceGetMatchingServices
	IOServiceGetMatchingServices(port uint32, matching uintptr, existing *uint32) int32
	//c0:fn symIOServiceMatching
	IOServiceMatching(name *byte) uintptr
}

// HasIOPMAssertionCreateWithName reports whether IOPMAssertionCreateWithName exists, once LoadIOKit has run.
func HasIOPMAssertionCreateWithName() bool { return symIOPMAssertionCreateWithName != 0 }

// HasIOPMAssertionRelease reports whether IOPMAssertionRelease exists, once LoadIOKit has run.
func HasIOPMAssertionRelease() bool { return symIOPMAssertionRelease != 0 }

var (
	symIOIteratorNext                    uintptr
	symIOObjectRelease                   uintptr
	symIOPMAssertionCreateWithName       uintptr
	symIOPMAssertionRelease              uintptr
	symIORegistryEntryCreateCFProperties uintptr
	symIORegistryEntryGetChildIterator   uintptr
	symIOServiceGetMatchingServices      uintptr
	symIOServiceMatching                 uintptr
)

func init() {
	ioKitLib.bind(&symIOIteratorNext, "IOIteratorNext")
	ioKitLib.bind(&symIOObjectRelease, "IOObjectRelease")
	ioKitLib.bind(&symIOPMAssertionCreateWithName, "IOPMAssertionCreateWithName")
	ioKitLib.bind(&symIOPMAssertionRelease, "IOPMAssertionRelease")
	ioKitLib.bind(&symIORegistryEntryCreateCFProperties, "IORegistryEntryCreateCFProperties")
	ioKitLib.bind(&symIORegistryEntryGetChildIterator, "IORegistryEntryGetChildIterator")
	ioKitLib.bind(&symIOServiceGetMatchingServices, "IOServiceGetMatchingServices")
	ioKitLib.bind(&symIOServiceMatching, "IOServiceMatching")
}
