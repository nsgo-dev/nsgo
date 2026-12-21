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
	HidD_GetProductString(hidDeviceObject uintptr, buffer unsafe.Pointer, bufferLength uintptr) uintptr
	//c0:fn procHidDGetFeature.Addr()
	HidD_GetFeature(hidDeviceObject uintptr, reportBuffer unsafe.Pointer, reportBufferLength uintptr) uintptr
}

// Leaves: parsing a report or a device's capabilities reads the preparsed
// data and the report the caller passes, and calls no one back.
//
//c0:c noreenter
type hidParsing interface {
	//c0:fn ProcHidPGetCaps.Addr()
	HidP_GetCaps(preparsedData unsafe.Pointer, capabilities unsafe.Pointer) uintptr
	//c0:fn procHidPGetButtonCaps.Addr()
	HidP_GetButtonCaps(reportType uintptr, buttonCaps unsafe.Pointer, buttonCapsLength *uint16, preparsedData unsafe.Pointer) uintptr
	//c0:fn procHidPGetValueCaps.Addr()
	HidP_GetValueCaps(reportType uintptr, valueCaps unsafe.Pointer, valueCapsLength *uint16, preparsedData unsafe.Pointer) uintptr
	//c0:fn procHidPGetUsages.Addr()
	HidP_GetUsages(reportType uintptr, usagePage uintptr, linkCollection uintptr, usageList *uint16, usageLength *uint32, preparsedData unsafe.Pointer, report unsafe.Pointer, reportLength uintptr) uintptr
	//c0:fn procHidPGetUsageValue.Addr()
	HidP_GetUsageValue(reportType uintptr, usagePage uintptr, linkCollection uintptr, usage uintptr, usageValue *uint32, preparsedData unsafe.Pointer, report unsafe.Pointer, reportLength uintptr) uintptr
	//c0:fn ProcHidPGetScaledUsageValue.Addr()
	HidP_GetScaledUsageValue(reportType uintptr, usagePage uintptr, linkCollection uintptr, usage uintptr, usageValue *int32, preparsedData unsafe.Pointer, report unsafe.Pointer, reportLength uintptr) uintptr
}
