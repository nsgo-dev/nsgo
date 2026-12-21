//go:build windows

package ffi

import (
	"unsafe"
)

func HidD_GetProductString(hidDeviceObject uintptr, buffer unsafe.Pointer, bufferLength uintptr) uintptr {
	r, _, _ := ProcHidDGetProductString.Call(hidDeviceObject, uintptr(buffer), bufferLength)
	return r
}

func HidD_GetFeature(hidDeviceObject uintptr, reportBuffer unsafe.Pointer, reportBufferLength uintptr) uintptr {
	r, _, _ := procHidDGetFeature.Call(hidDeviceObject, uintptr(reportBuffer), reportBufferLength)
	return r
}

func HidP_GetCaps(preparsedData unsafe.Pointer, capabilities unsafe.Pointer) uintptr {
	r, _, _ := ProcHidPGetCaps.Call(uintptr(preparsedData), uintptr(capabilities))
	return r
}

func HidP_GetButtonCaps(reportType uintptr, buttonCaps unsafe.Pointer, buttonCapsLength *uint16, preparsedData unsafe.Pointer) uintptr {
	r, _, _ := procHidPGetButtonCaps.Call(reportType, uintptr(buttonCaps), uintptr(unsafe.Pointer(buttonCapsLength)), uintptr(preparsedData))
	return r
}

func HidP_GetValueCaps(reportType uintptr, valueCaps unsafe.Pointer, valueCapsLength *uint16, preparsedData unsafe.Pointer) uintptr {
	r, _, _ := procHidPGetValueCaps.Call(reportType, uintptr(valueCaps), uintptr(unsafe.Pointer(valueCapsLength)), uintptr(preparsedData))
	return r
}

func HidP_GetUsages(reportType uintptr, usagePage uintptr, linkCollection uintptr, usageList *uint16, usageLength *uint32, preparsedData unsafe.Pointer, report unsafe.Pointer, reportLength uintptr) uintptr {
	r, _, _ := procHidPGetUsages.Call(reportType, usagePage, linkCollection, uintptr(unsafe.Pointer(usageList)), uintptr(unsafe.Pointer(usageLength)), uintptr(preparsedData), uintptr(report), reportLength)
	return r
}

func HidP_GetUsageValue(reportType uintptr, usagePage uintptr, linkCollection uintptr, usage uintptr, usageValue *uint32, preparsedData unsafe.Pointer, report unsafe.Pointer, reportLength uintptr) uintptr {
	r, _, _ := procHidPGetUsageValue.Call(reportType, usagePage, linkCollection, usage, uintptr(unsafe.Pointer(usageValue)), uintptr(preparsedData), uintptr(report), reportLength)
	return r
}

func HidP_GetScaledUsageValue(reportType uintptr, usagePage uintptr, linkCollection uintptr, usage uintptr, usageValue *int32, preparsedData unsafe.Pointer, report unsafe.Pointer, reportLength uintptr) uintptr {
	r, _, _ := ProcHidPGetScaledUsageValue.Call(reportType, usagePage, linkCollection, usage, uintptr(unsafe.Pointer(usageValue)), uintptr(preparsedData), uintptr(report), reportLength)
	return r
}
