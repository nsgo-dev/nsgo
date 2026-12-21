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
	GetEventParameter(inEvent uintptr, inName uint32, inDesiredType uint32, outActualType uintptr, inBufferSize uintptr, outActualSize uintptr, outData unsafe.Pointer) int32
	//c0:fn symInstallEventHandler
	InstallEventHandler(inTarget uintptr, inHandler uintptr, inNumTypes uint32, inList unsafe.Pointer, inUserData uintptr, outRef *uintptr) int32
	//c0:fn symLMGetKbdType
	LMGetKbdType() uint8
	//c0:fn symRegisterEventHotKey
	RegisterEventHotKey(inHotKeyCode uint32, inHotKeyModifiers uint32, inHotKeyID uint64, inTarget uintptr, inOptions uint32, outRef *uintptr) int32
	//c0:fn symTISCopyCurrentKeyboardInputSource
	TISCopyCurrentKeyboardInputSource() uintptr
	//c0:fn symTISCopyCurrentKeyboardLayoutInputSource
	TISCopyCurrentKeyboardLayoutInputSource() uintptr
	//c0:fn symTISCreateInputSourceList
	TISCreateInputSourceList(properties uintptr, includeAllInstalled bool) uintptr
	//c0:fn symTISGetInputSourceProperty
	TISGetInputSourceProperty(inputSource uintptr, propertyKey uintptr) uintptr
	//c0:fn symTISSelectInputSource
	TISSelectInputSource(inputSource uintptr) int32
	//c0:fn symUCKeyTranslate
	UCKeyTranslate(keyLayoutPtr uintptr, virtualKeyCode uint16, keyAction uint16, modifierKeyState uint32, keyboardType uint32, keyTranslateOptions uint32, deadKeyState *uint32, maxStringLength int, actualStringLength *int, unicodeString *uint16) int32
	//c0:fn symUnregisterEventHotKey
	UnregisterEventHotKey(inHotKey uintptr) int32
}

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
