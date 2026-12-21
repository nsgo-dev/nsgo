//go:build darwin

package ffi

import (
	"github.com/ebitengine/purego/objc"
)

// Metal's functions NSGo calls that may call back into Go, or that NSGo does not
// know cannot: they reenter.
//
//c0:c
type metalCalls interface {
	//c0:fn symMTLCopyAllDevicesWithObserver
	MTLCopyAllDevicesWithObserver(observer *objc.ID, handler objc.Block) objc.ID
	//c0:fn symMTLCreateSystemDefaultDevice
	MTLCreateSystemDefaultDevice() objc.ID
}

// HasMTLCreateSystemDefaultDevice reports whether MTLCreateSystemDefaultDevice exists, once LoadMetal has run.
func HasMTLCreateSystemDefaultDevice() bool { return symMTLCreateSystemDefaultDevice != 0 }

var (
	symMTLCopyAllDevicesWithObserver uintptr
	symMTLCreateSystemDefaultDevice  uintptr
)

func init() {
	metalLib.bind(&symMTLCopyAllDevicesWithObserver, "MTLCopyAllDevicesWithObserver")
	metalLib.bind(&symMTLCreateSystemDefaultDevice, "MTLCreateSystemDefaultDevice")
}
