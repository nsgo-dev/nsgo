//go:build darwin && !ios

package ffi

import (
	"unsafe"
)

// AE's functions NSGo calls that may call back into Go, or that NSGo does not
// know cannot: they reenter.
//
//c0:c
type aeCallsMacos interface {
	//c0:fn symAECreateDesc
	AECreateDesc(typeCode uint32, dataPtr *byte, dataSize int, result unsafe.Pointer) int32
	//c0:fn symAEDeterminePermissionToAutomateTarget
	AEDeterminePermissionToAutomateTarget(target unsafe.Pointer, theAEEventClass uint32, theAEEventID uint32, askUserIfNeeded bool) int32
	//c0:fn symAEDisposeDesc
	AEDisposeDesc(theAEDesc unsafe.Pointer) int32
}

var (
	symAECreateDesc                          uintptr
	symAEDeterminePermissionToAutomateTarget uintptr
	symAEDisposeDesc                         uintptr
)

func init() {
	aeLib.bind(&symAECreateDesc, "AECreateDesc")
	aeLib.bind(&symAEDeterminePermissionToAutomateTarget, "AEDeterminePermissionToAutomateTarget")
	aeLib.bind(&symAEDisposeDesc, "AEDisposeDesc")
}
