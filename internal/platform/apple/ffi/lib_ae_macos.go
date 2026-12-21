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
	AECreateDesc(typeCode uint32, data *byte, size int, result unsafe.Pointer) int32
	//c0:fn symAEDeterminePermissionToAutomateTarget
	AEDeterminePermissionToAutomateTarget(target unsafe.Pointer, eventClass uint32, eventID uint32, askUserIfNeeded bool) int32
	//c0:fn symAEDisposeDesc
	AEDisposeDesc(desc unsafe.Pointer) int32
}

// HasAECreateDesc reports whether AECreateDesc exists, once LoadAE has run.
func HasAECreateDesc() bool { return symAECreateDesc != 0 }

// HasAEDeterminePermissionToAutomateTarget reports whether AEDeterminePermissionToAutomateTarget exists, once LoadAE has run.
func HasAEDeterminePermissionToAutomateTarget() bool {
	return symAEDeterminePermissionToAutomateTarget != 0
}

// HasAEDisposeDesc reports whether AEDisposeDesc exists, once LoadAE has run.
func HasAEDisposeDesc() bool { return symAEDisposeDesc != 0 }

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
