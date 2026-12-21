//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// The functions of hid.dll that talk to a device reenter: they wait on its
// driver, and no one has shown they cannot run Go.
//
//c0:c
type hidCalls interface {
	//c0:fn ProcHidDGetProductString.Addr()
	HidD_GetProductString(h uintptr, buf unsafe.Pointer, size uintptr) uintptr
	//c0:fn procHidDGetFeature.Addr()
	HidD_GetFeature(h uintptr, report unsafe.Pointer, size uintptr) uintptr
}

// Leaves: parsing a report or a device's capabilities reads the preparsed
// data and the report the caller passes, and calls no one back.
//
//c0:c noreenter
type hidParsing interface {
	//c0:fn ProcHidPGetCaps.Addr()
	HidP_GetCaps(preparsed unsafe.Pointer, caps unsafe.Pointer) uintptr
	//c0:fn procHidPGetButtonCaps.Addr()
	HidP_GetButtonCaps(reportType uintptr, caps unsafe.Pointer, n *uint16, preparsed unsafe.Pointer) uintptr
	//c0:fn procHidPGetValueCaps.Addr()
	HidP_GetValueCaps(reportType uintptr, caps unsafe.Pointer, n *uint16, preparsed unsafe.Pointer) uintptr
	//c0:fn procHidPGetUsages.Addr()
	HidP_GetUsages(reportType uintptr, usagePage uintptr, collection uintptr, usages *uint16, n *uint32, preparsed unsafe.Pointer, report unsafe.Pointer, size uintptr) uintptr
	//c0:fn procHidPGetUsageValue.Addr()
	HidP_GetUsageValue(reportType uintptr, usagePage uintptr, collection uintptr, usage uintptr, value *uint32, preparsed unsafe.Pointer, report unsafe.Pointer, size uintptr) uintptr
	//c0:fn ProcHidPGetScaledUsageValue.Addr()
	HidP_GetScaledUsageValue(reportType uintptr, usagePage uintptr, collection uintptr, usage uintptr, value *int32, preparsed unsafe.Pointer, report unsafe.Pointer, size uintptr) uintptr
}
