//go:build windows

package ffi

import (
	"unsafe"
)

func HidD_GetProductString(h uintptr, buf unsafe.Pointer, size uintptr) uintptr {
	r, _, _ := ProcHidDGetProductString.Call(h, uintptr(buf), size)
	return r
}

func HidD_GetFeature(h uintptr, report unsafe.Pointer, size uintptr) uintptr {
	r, _, _ := procHidDGetFeature.Call(h, uintptr(report), size)
	return r
}

func HidP_GetCaps(preparsed unsafe.Pointer, caps unsafe.Pointer) uintptr {
	r, _, _ := ProcHidPGetCaps.Call(uintptr(preparsed), uintptr(caps))
	return r
}

func HidP_GetButtonCaps(reportType uintptr, caps unsafe.Pointer, n *uint16, preparsed unsafe.Pointer) uintptr {
	r, _, _ := procHidPGetButtonCaps.Call(reportType, uintptr(caps), uintptr(unsafe.Pointer(n)), uintptr(preparsed))
	return r
}

func HidP_GetValueCaps(reportType uintptr, caps unsafe.Pointer, n *uint16, preparsed unsafe.Pointer) uintptr {
	r, _, _ := procHidPGetValueCaps.Call(reportType, uintptr(caps), uintptr(unsafe.Pointer(n)), uintptr(preparsed))
	return r
}

func HidP_GetUsages(reportType uintptr, usagePage uintptr, collection uintptr, usages *uint16, n *uint32, preparsed unsafe.Pointer, report unsafe.Pointer, size uintptr) uintptr {
	r, _, _ := procHidPGetUsages.Call(reportType, usagePage, collection, uintptr(unsafe.Pointer(usages)), uintptr(unsafe.Pointer(n)), uintptr(preparsed), uintptr(report), size)
	return r
}

func HidP_GetUsageValue(reportType uintptr, usagePage uintptr, collection uintptr, usage uintptr, value *uint32, preparsed unsafe.Pointer, report unsafe.Pointer, size uintptr) uintptr {
	r, _, _ := procHidPGetUsageValue.Call(reportType, usagePage, collection, usage, uintptr(unsafe.Pointer(value)), uintptr(preparsed), uintptr(report), size)
	return r
}

func HidP_GetScaledUsageValue(reportType uintptr, usagePage uintptr, collection uintptr, usage uintptr, value *int32, preparsed unsafe.Pointer, report unsafe.Pointer, size uintptr) uintptr {
	r, _, _ := ProcHidPGetScaledUsageValue.Call(reportType, usagePage, collection, usage, uintptr(unsafe.Pointer(value)), uintptr(preparsed), uintptr(report), size)
	return r
}
