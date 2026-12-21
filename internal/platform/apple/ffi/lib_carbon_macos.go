//go:build darwin && !ios

package ffi

import (
	"unsafe"
)

// Carbon's functions NSGo calls that may call back into Go, or that NSGo does not
// know cannot: they reenter.
//
//c0:c
type carbonCallsMacos interface {
	//c0:fn symGetApplicationEventTarget
	GetApplicationEventTarget() uintptr
	//c0:fn symGetEventParameter
	GetEventParameter(event uintptr, name uint32, typ uint32, actual uintptr, size uintptr, actualSize uintptr, data unsafe.Pointer) int32
	//c0:fn symInstallEventHandler
	InstallEventHandler(target uintptr, handler uintptr, count uint32, types unsafe.Pointer, data uintptr, ref *uintptr) int32
	//c0:fn symLMGetKbdType
	LMGetKbdType() uint8
	//c0:fn symRegisterEventHotKey
	RegisterEventHotKey(code uint32, modifiers uint32, id uint64, target uintptr, options uint32, ref *uintptr) int32
	//c0:fn symTISCopyCurrentKeyboardInputSource
	TISCopyCurrentKeyboardInputSource() uintptr
	//c0:fn symTISCopyCurrentKeyboardLayoutInputSource
	TISCopyCurrentKeyboardLayoutInputSource() uintptr
	//c0:fn symTISCreateInputSourceList
	TISCreateInputSourceList(filter uintptr, all bool) uintptr
	//c0:fn symTISGetInputSourceProperty
	TISGetInputSourceProperty(source uintptr, key uintptr) uintptr
	//c0:fn symTISSelectInputSource
	TISSelectInputSource(source uintptr) int32
	//c0:fn symUCKeyTranslate
	UCKeyTranslate(a0 uintptr, a1 uint16, a2 uint16, a3 uint32, a4 uint32, a5 uint32, a6 *uint32, a7 int, a8 *int, a9 *uint16) int32
	//c0:fn symUnregisterEventHotKey
	UnregisterEventHotKey(ref uintptr) int32
}

// HasRegisterEventHotKey reports whether RegisterEventHotKey exists, once LoadCarbon has run.
func HasRegisterEventHotKey() bool { return symRegisterEventHotKey != 0 }

var (
	symGetApplicationEventTarget               uintptr
	symGetEventParameter                       uintptr
	symInstallEventHandler                     uintptr
	symLMGetKbdType                            uintptr
	symRegisterEventHotKey                     uintptr
	symTISCopyCurrentKeyboardInputSource       uintptr
	symTISCopyCurrentKeyboardLayoutInputSource uintptr
	symTISCreateInputSourceList                uintptr
	symTISGetInputSourceProperty               uintptr
	symTISSelectInputSource                    uintptr
	symUCKeyTranslate                          uintptr
	symUnregisterEventHotKey                   uintptr
)

func init() {
	carbonLib.bind(&symGetApplicationEventTarget, "GetApplicationEventTarget")
	carbonLib.bind(&symGetEventParameter, "GetEventParameter")
	carbonLib.bind(&symInstallEventHandler, "InstallEventHandler")
	carbonLib.bind(&symLMGetKbdType, "LMGetKbdType")
	carbonLib.bind(&symRegisterEventHotKey, "RegisterEventHotKey")
	carbonLib.bind(&symTISCopyCurrentKeyboardInputSource, "TISCopyCurrentKeyboardInputSource")
	carbonLib.bind(&symTISCopyCurrentKeyboardLayoutInputSource, "TISCopyCurrentKeyboardLayoutInputSource")
	carbonLib.bind(&symTISCreateInputSourceList, "TISCreateInputSourceList")
	carbonLib.bind(&symTISGetInputSourceProperty, "TISGetInputSourceProperty")
	carbonLib.bind(&symTISSelectInputSource, "TISSelectInputSource")
	carbonLib.bind(&symUCKeyTranslate, "UCKeyTranslate")
	carbonLib.bind(&symUnregisterEventHotKey, "UnregisterEventHotKey")
}
