//go:build windows

package ffi

import (
	"unsafe"
)

// A callback's target is a named function of this package, as c0 calls it
// directly; it forwards to a function variable the backend sets once,
// through the exported function of the callback's name, before that
// function hands the callback's address to Windows. The backend keeps the
// implementation, a closure included.

// ptr converts a pointer a callback received as a uintptr. Callbacks take
// pointers as uintptrs, so that the wrappers c0 generates around
// syscall.NewCallback convert none, which vet reports; the memory they
// point to is C's or a Go object the backend keeps alive for Windows.
func ptr(p uintptr) unsafe.Pointer { return *(*unsafe.Pointer)(unsafe.Pointer(&p)) }

// The callbacks of audiomono.go.

var monoTransformQueryInterfaceFn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr

func monoTransformQueryInterface(t uintptr, iid uintptr, out uintptr) uintptr {
	return monoTransformQueryInterfaceFn(ptr(t), ptr(iid), (*unsafe.Pointer)(ptr(out)))
}

var monoTransformGetInputStreamAttributesFn func(unsafe.Pointer, uintptr, uintptr) uintptr

func monoTransformGetInputStreamAttributes(this uintptr, dwInputStreamID uintptr, pAttributes uintptr) uintptr {
	return monoTransformGetInputStreamAttributesFn(ptr(this), dwInputStreamID, pAttributes)
}

var monoTransformGetOutputStreamAttributesFn func(unsafe.Pointer, uintptr, uintptr) uintptr

func monoTransformGetOutputStreamAttributes(this uintptr, dwOutputStreamID uintptr, pAttributes uintptr) uintptr {
	return monoTransformGetOutputStreamAttributesFn(ptr(this), dwOutputStreamID, pAttributes)
}

var monoTransformDeleteInputStreamFn func(unsafe.Pointer, uintptr) uintptr

func monoTransformDeleteInputStream(this uintptr, dwStreamID uintptr) uintptr {
	return monoTransformDeleteInputStreamFn(ptr(this), dwStreamID)
}

var monoTransformAddInputStreamsFn func(unsafe.Pointer, uintptr, uintptr) uintptr

func monoTransformAddInputStreams(this uintptr, cStreams uintptr, adwStreamIDs uintptr) uintptr {
	return monoTransformAddInputStreamsFn(ptr(this), cStreams, adwStreamIDs)
}

var monoTransformGetInputAvailableTypeFn func(unsafe.Pointer, uint32, uint32, unsafe.Pointer) uintptr

func monoTransformGetInputAvailableType(t uintptr, id uint32, index uint32, out uintptr) uintptr {
	return monoTransformGetInputAvailableTypeFn(ptr(t), id, index, ptr(out))
}

var monoTransformGetOutputAvailableTypeFn func(unsafe.Pointer, uint32, uint32, unsafe.Pointer) uintptr

func monoTransformGetOutputAvailableType(t uintptr, id uint32, index uint32, out uintptr) uintptr {
	return monoTransformGetOutputAvailableTypeFn(ptr(t), id, index, ptr(out))
}

var monoTransformSetInputTypeFn func(unsafe.Pointer, uint32, unsafe.Pointer, uint32) uintptr

func monoTransformSetInputType(t uintptr, id uint32, mt uintptr, flags uint32) uintptr {
	return monoTransformSetInputTypeFn(ptr(t), id, ptr(mt), flags)
}

var monoTransformSetOutputTypeFn func(unsafe.Pointer, uint32, unsafe.Pointer, uint32) uintptr

func monoTransformSetOutputType(t uintptr, id uint32, mt uintptr, flags uint32) uintptr {
	return monoTransformSetOutputTypeFn(ptr(t), id, ptr(mt), flags)
}

var monoTransformGetInputCurrentTypeFn func(unsafe.Pointer, uint32, unsafe.Pointer) uintptr

func monoTransformGetInputCurrentType(t uintptr, id uint32, out uintptr) uintptr {
	return monoTransformGetInputCurrentTypeFn(ptr(t), id, ptr(out))
}

var monoTransformGetOutputCurrentTypeFn func(unsafe.Pointer, uint32, unsafe.Pointer) uintptr

func monoTransformGetOutputCurrentType(t uintptr, id uint32, out uintptr) uintptr {
	return monoTransformGetOutputCurrentTypeFn(ptr(t), id, ptr(out))
}

var monoTransformAddRefFn func(unsafe.Pointer) uintptr

func monoTransformAddRef(t uintptr) uintptr {
	return monoTransformAddRefFn(ptr(t))
}

var monoTransformGetInputStatusFn func(unsafe.Pointer, uint32, *uint32) uintptr

func monoTransformGetInputStatus(t uintptr, id uint32, status uintptr) uintptr {
	return monoTransformGetInputStatusFn(ptr(t), id, (*uint32)(ptr(status)))
}

var monoTransformGetOutputStatusFn func(unsafe.Pointer, *uint32) uintptr

func monoTransformGetOutputStatus(t uintptr, status uintptr) uintptr {
	return monoTransformGetOutputStatusFn(ptr(t), (*uint32)(ptr(status)))
}

var monoTransformProcessEventFn func(unsafe.Pointer, uintptr, uintptr) uintptr

func monoTransformProcessEvent(this uintptr, dwInputStreamID uintptr, pEvent uintptr) uintptr {
	return monoTransformProcessEventFn(ptr(this), dwInputStreamID, pEvent)
}

var monoTransformProcessMessageFn func(unsafe.Pointer, uintptr, uintptr) uintptr

func monoTransformProcessMessage(t uintptr, message uintptr, ulParam uintptr) uintptr {
	return monoTransformProcessMessageFn(ptr(t), message, ulParam)
}

var monoTransformProcessInputFn func(unsafe.Pointer, uint32, unsafe.Pointer, uint32) uintptr

func monoTransformProcessInput(t uintptr, id uint32, sample uintptr, dwFlags uint32) uintptr {
	return monoTransformProcessInputFn(ptr(t), id, ptr(sample), dwFlags)
}

var monoTransformProcessOutputFn func(unsafe.Pointer, uint32, uint32, unsafe.Pointer, *uint32) uintptr

func monoTransformProcessOutput(t uintptr, dwFlags uint32, count uint32, buffers uintptr, status uintptr) uintptr {
	return monoTransformProcessOutputFn(ptr(t), dwFlags, count, ptr(buffers), (*uint32)(ptr(status)))
}

var monoTransformReleaseFn func(unsafe.Pointer) uintptr

func monoTransformRelease(t uintptr) uintptr {
	return monoTransformReleaseFn(ptr(t))
}

var monoTransformGetStreamLimitsFn func(unsafe.Pointer, *uint32, *uint32, *uint32, *uint32) uintptr

func monoTransformGetStreamLimits(this uintptr, inMin uintptr, inMax uintptr, outMin uintptr, outMax uintptr) uintptr {
	return monoTransformGetStreamLimitsFn(ptr(this), (*uint32)(ptr(inMin)), (*uint32)(ptr(inMax)), (*uint32)(ptr(outMin)), (*uint32)(ptr(outMax)))
}

var monoTransformGetStreamCountFn func(unsafe.Pointer, *uint32, *uint32) uintptr

func monoTransformGetStreamCount(this uintptr, in uintptr, out uintptr) uintptr {
	return monoTransformGetStreamCountFn(ptr(this), (*uint32)(ptr(in)), (*uint32)(ptr(out)))
}

var monoTransformGetStreamIDsFn func(unsafe.Pointer, uintptr, uintptr, uintptr, uintptr) uintptr

func monoTransformGetStreamIDs(this uintptr, dwInputIDArraySize uintptr, pdwInputIDs uintptr, dwOutputIDArraySize uintptr, pdwOutputIDs uintptr) uintptr {
	return monoTransformGetStreamIDsFn(ptr(this), dwInputIDArraySize, pdwInputIDs, dwOutputIDArraySize, pdwOutputIDs)
}

var monoTransformGetInputStreamInfoFn func(unsafe.Pointer, uint32, unsafe.Pointer) uintptr

func monoTransformGetInputStreamInfo(this uintptr, id uint32, info uintptr) uintptr {
	return monoTransformGetInputStreamInfoFn(ptr(this), id, ptr(info))
}

var monoTransformGetOutputStreamInfoFn func(unsafe.Pointer, uint32, unsafe.Pointer) uintptr

func monoTransformGetOutputStreamInfo(this uintptr, id uint32, info uintptr) uintptr {
	return monoTransformGetOutputStreamInfoFn(ptr(this), id, ptr(info))
}

var monoTransformGetAttributesFn func(unsafe.Pointer, uintptr) uintptr

func monoTransformGetAttributes(this uintptr, pAttributes uintptr) uintptr {
	return monoTransformGetAttributesFn(ptr(this), pAttributes)
}

// The callbacks of audiomono_64.go.

// The callbacks of audiooutput.go.

var wasapiNotifyAddRefFn func(unsafe.Pointer) uintptr

func wasapiNotifyAddRef(n uintptr) uintptr {
	return wasapiNotifyAddRefFn(ptr(n))
}

var wasapiNotifyDefaultDeviceChangedFn func(unsafe.Pointer, uintptr, uintptr, *uint16) uintptr

func wasapiNotifyDefaultDeviceChanged(n uintptr, flow uintptr, role uintptr, deviceID uintptr) uintptr {
	return wasapiNotifyDefaultDeviceChangedFn(ptr(n), flow, role, (*uint16)(ptr(deviceID)))
}

var wasapiNotifyDeviceAddedFn func(unsafe.Pointer, *uint16) uintptr

func wasapiNotifyDeviceAdded(n uintptr, pwstrDeviceId uintptr) uintptr {
	return wasapiNotifyDeviceAddedFn(ptr(n), (*uint16)(ptr(pwstrDeviceId)))
}

var wasapiNotifyDeviceRemovedFn func(unsafe.Pointer, *uint16) uintptr

func wasapiNotifyDeviceRemoved(n uintptr, deviceID uintptr) uintptr {
	return wasapiNotifyDeviceRemovedFn(ptr(n), (*uint16)(ptr(deviceID)))
}

var wasapiNotifyDeviceStateChangedFn func(unsafe.Pointer, *uint16, uintptr) uintptr

func wasapiNotifyDeviceStateChanged(n uintptr, deviceID uintptr, newState uintptr) uintptr {
	return wasapiNotifyDeviceStateChangedFn(ptr(n), (*uint16)(ptr(deviceID)), newState)
}

var wasapiNotifyQueryInterfaceFn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr

func wasapiNotifyQueryInterface(n uintptr, iid uintptr, out uintptr) uintptr {
	return wasapiNotifyQueryInterfaceFn(ptr(n), ptr(iid), (*unsafe.Pointer)(ptr(out)))
}

var wasapiNotifyReleaseFn func(unsafe.Pointer) uintptr

func wasapiNotifyRelease(n uintptr) uintptr {
	return wasapiNotifyReleaseFn(ptr(n))
}

// The callbacks of audiooutput_notify_64.go.

// The callbacks of crashreport.go.

var unhandledExceptionFilterFn func(unsafe.Pointer) uintptr

func unhandledExceptionFilter(p uintptr) uintptr {
	return unhandledExceptionFilterFn(ptr(p))
}

// The callbacks of discovery.go.

var dnsBrowseCompletedFn func(uint32, uintptr, unsafe.Pointer) uintptr

func dnsBrowseCompleted(status uint32, token uintptr, records uintptr) uintptr {
	return dnsBrowseCompletedFn(status, token, ptr(records))
}

var dnsRegisterCompletedFn func(uint32, uintptr, unsafe.Pointer) uintptr

func dnsRegisterCompleted(status uint32, token uintptr, instance uintptr) uintptr {
	return dnsRegisterCompletedFn(status, token, ptr(instance))
}

var dnsResolveCompletedFn func(uint32, uintptr, unsafe.Pointer) uintptr

func dnsResolveCompleted(status uint32, token uintptr, instance uintptr) uintptr {
	return dnsResolveCompletedFn(status, token, ptr(instance))
}

// The callbacks of drop_64.go.

var dropAddRefFn func(unsafe.Pointer) uintptr

func dropAddRef(t uintptr) uintptr {
	return dropAddRefFn(ptr(t))
}

var dropLeaveFn func(unsafe.Pointer) uintptr

func dropLeave(t uintptr) uintptr {
	return dropLeaveFn(ptr(t))
}

var dropQueryInterfaceFn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr

func dropQueryInterface(t uintptr, iid uintptr, out uintptr) uintptr {
	return dropQueryInterfaceFn(ptr(t), ptr(iid), (*unsafe.Pointer)(ptr(out)))
}

var dropReleaseFn func(unsafe.Pointer) uintptr

func dropRelease(t uintptr) uintptr {
	return dropReleaseFn(ptr(t))
}

// The callbacks of embedded_lifecycle_windows.go.

var rootSubclassProcFn func(uintptr, uintptr, uintptr, uintptr, uintptr, uintptr) uintptr

func rootSubclassProc(hwnd uintptr, message uintptr, wParam uintptr, lParam uintptr, uIdSubclass uintptr, dwRefData uintptr) uintptr {
	return rootSubclassProcFn(hwnd, message, wParam, lParam, uIdSubclass, dwRefData)
}

// The callbacks of env.go.

var monitorFoundFn func(uintptr, uintptr, uintptr, uintptr) uintptr

func monitorFound(monitor uintptr, hdcMonitor uintptr, lprcMonitor uintptr, dwData uintptr) uintptr {
	return monitorFoundFn(monitor, hdcMonitor, lprcMonitor, dwData)
}

// The callbacks of eyedropper.go.

var colorPickerWndProcFn func(uintptr, uint32, uintptr, uintptr) uintptr

func colorPickerWndProc(hwnd uintptr, message uint32, wParam uintptr, lParam uintptr) uintptr {
	return colorPickerWndProcFn(hwnd, message, wParam, lParam)
}

// The callbacks of frontmost.go.

var frontmostChangedFn func(uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr) uintptr

func frontmostChanged(hWinEventHook uintptr, event uintptr, hwnd uintptr, object uintptr, idChild uintptr, idEventThread uintptr, dwmsEventTime uintptr) uintptr {
	return frontmostChangedFn(hWinEventHook, event, hwnd, object, idChild, idEventThread, dwmsEventTime)
}

// The callbacks of frontmost_identity.go.

var frontmostFrameChildFn func(uintptr, unsafe.Pointer) uintptr

func frontmostFrameChild(hwnd uintptr, data uintptr) uintptr {
	return frontmostFrameChildFn(hwnd, ptr(data))
}

// The callbacks of network.go.

var networkInterfaceChangedFn func(uintptr, uintptr, uintptr) uintptr

func networkInterfaceChanged(id uintptr, row uintptr, notificationType uintptr) uintptr {
	return networkInterfaceChangedFn(id, row, notificationType)
}

// The callbacks of outline_x86.go.

var outlinerAddRefFn func(unsafe.Pointer) uintptr

func outlinerAddRef(this uintptr) uintptr {
	return outlinerAddRefFn(ptr(this))
}

var outlinerPixelsPerDipFn func(unsafe.Pointer, uintptr, *float32) uintptr

func outlinerPixelsPerDip(this uintptr, clientDrawingContext uintptr, ppd uintptr) uintptr {
	return outlinerPixelsPerDipFn(ptr(this), clientDrawingContext, (*float32)(ptr(ppd)))
}

var outlinerQueryInterfaceFn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr

func outlinerQueryInterface(o uintptr, iid uintptr, out uintptr) uintptr {
	return outlinerQueryInterfaceFn(ptr(o), ptr(iid), (*unsafe.Pointer)(ptr(out)))
}

var outlinerReleaseFn func(unsafe.Pointer) uintptr

func outlinerRelease(this uintptr) uintptr {
	return outlinerReleaseFn(ptr(this))
}

var outlinerSnappingFn func(unsafe.Pointer, uintptr, *int32) uintptr

func outlinerSnapping(this uintptr, clientDrawingContext uintptr, disabled uintptr) uintptr {
	return outlinerSnappingFn(ptr(this), clientDrawingContext, (*int32)(ptr(disabled)))
}

var outlinerTransformFn func(unsafe.Pointer, uintptr, unsafe.Pointer) uintptr

func outlinerTransform(this uintptr, clientDrawingContext uintptr, m uintptr) uintptr {
	return outlinerTransformFn(ptr(this), clientDrawingContext, ptr(m))
}

// The callbacks of overlaypopup.go.

var popupProcFn func(uintptr, uint32, uintptr, uintptr) uintptr

func popupProc(hwnd uintptr, message uint32, wParam uintptr, lParam uintptr) uintptr {
	return popupProcFn(hwnd, message, wParam, lParam)
}

// The callbacks of pointerwatch.go.

var winPointerHookProcFn func(int32, uintptr, uintptr) uintptr

func winPointerHookProc(nCode int32, wParam uintptr, lParam uintptr) uintptr {
	return winPointerHookProcFn(nCode, wParam, lParam)
}

// The callbacks of quicklook.go.

var previewWindowProcFn func(uintptr, uint32, uintptr, uintptr) uintptr

func previewWindowProc(hwnd uintptr, message uint32, wParam uintptr, lParam uintptr) uintptr {
	return previewWindowProcFn(hwnd, message, wParam, lParam)
}

// The callbacks of quicklook_frame.go.

var previewFrameAddRefFn func(unsafe.Pointer) uintptr

func previewFrameAddRef(f uintptr) uintptr {
	return previewFrameAddRefFn(ptr(f))
}

var previewFrameContextFn func(unsafe.Pointer, unsafe.Pointer) uintptr

func previewFrameContext(f uintptr, info uintptr) uintptr {
	return previewFrameContextFn(ptr(f), ptr(info))
}

var previewFrameQueryFn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr

func previewFrameQuery(f uintptr, iid uintptr, out uintptr) uintptr {
	return previewFrameQueryFn(ptr(f), ptr(iid), (*unsafe.Pointer)(ptr(out)))
}

var previewFrameReleaseFn func(unsafe.Pointer) uintptr

func previewFrameRelease(f uintptr) uintptr {
	return previewFrameReleaseFn(ptr(f))
}

var previewFrameTranslateFn func(unsafe.Pointer, unsafe.Pointer) uintptr

func previewFrameTranslate(f uintptr, m uintptr) uintptr {
	return previewFrameTranslateFn(ptr(f), ptr(m))
}

// The callbacks of richedit.go.

var reHostAddRefFn func(unsafe.Pointer) uintptr

func reHostAddRef(h uintptr) uintptr {
	return reHostAddRefFn(ptr(h))
}

var reHostOnTxCharFormatChangeFn func(unsafe.Pointer, unsafe.Pointer) uintptr

func reHostOnTxCharFormatChange(h uintptr, pCF uintptr) uintptr {
	return reHostOnTxCharFormatChangeFn(ptr(h), ptr(pCF))
}

var reHostOnTxParaFormatChangeFn func(unsafe.Pointer, unsafe.Pointer) uintptr

func reHostOnTxParaFormatChange(h uintptr, pPF uintptr) uintptr {
	return reHostOnTxParaFormatChangeFn(ptr(h), ptr(pPF))
}

var reHostQueryInterfaceFn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr

func reHostQueryInterface(h uintptr, iid uintptr, out uintptr) uintptr {
	return reHostQueryInterfaceFn(ptr(h), ptr(iid), (*unsafe.Pointer)(ptr(out)))
}

var reHostReleaseFn func(unsafe.Pointer) uintptr

func reHostRelease(h uintptr) uintptr {
	return reHostReleaseFn(ptr(h))
}

var reHostTxActivateFn func(unsafe.Pointer, *int32) uintptr

func reHostTxActivate(h uintptr, plOldState uintptr) uintptr {
	return reHostTxActivateFn(ptr(h), (*int32)(ptr(plOldState)))
}

var reHostTxClientToScreenFn func(unsafe.Pointer, unsafe.Pointer) uintptr

func reHostTxClientToScreen(h uintptr, lppt uintptr) uintptr {
	return reHostTxClientToScreenFn(ptr(h), ptr(lppt))
}

var reHostTxCreateCaretFn func(unsafe.Pointer, uintptr, uintptr, uintptr) uintptr

func reHostTxCreateCaret(h uintptr, hbmp uintptr, xWidth uintptr, yHeight uintptr) uintptr {
	return reHostTxCreateCaretFn(ptr(h), hbmp, xWidth, yHeight)
}

var reHostTxDeactivateFn func(unsafe.Pointer, uintptr) uintptr

func reHostTxDeactivate(h uintptr, lNewState uintptr) uintptr {
	return reHostTxDeactivateFn(ptr(h), lNewState)
}

var reHostTxDestroyCaretFn func(unsafe.Pointer) uintptr

func reHostTxDestroyCaret(h uintptr) uintptr {
	return reHostTxDestroyCaretFn(ptr(h))
}

var reHostTxEnableScrollBarFn func(unsafe.Pointer, uintptr, uintptr) uintptr

func reHostTxEnableScrollBar(h uintptr, fuSBFlags uintptr, fuArrowFlags uintptr) uintptr {
	return reHostTxEnableScrollBarFn(ptr(h), fuSBFlags, fuArrowFlags)
}

var reHostTxFreeTextServicesNotificationFn func(unsafe.Pointer) uintptr

func reHostTxFreeTextServicesNotification(h uintptr) uintptr {
	return reHostTxFreeTextServicesNotificationFn(ptr(h))
}

var reHostTxGetAcceleratorPosFn func(unsafe.Pointer, *int32) uintptr

func reHostTxGetAcceleratorPos(h uintptr, pcp uintptr) uintptr {
	return reHostTxGetAcceleratorPosFn(ptr(h), (*int32)(ptr(pcp)))
}

var reHostTxGetBackStyleFn func(unsafe.Pointer, *uint32) uintptr

func reHostTxGetBackStyle(h uintptr, pstyle uintptr) uintptr {
	return reHostTxGetBackStyleFn(ptr(h), (*uint32)(ptr(pstyle)))
}

var reHostTxGetCharFormatFn func(unsafe.Pointer, unsafe.Pointer) uintptr

func reHostTxGetCharFormat(h uintptr, ppCF uintptr) uintptr {
	return reHostTxGetCharFormatFn(ptr(h), ptr(ppCF))
}

var reHostTxGetClientRectFn func(unsafe.Pointer, unsafe.Pointer) uintptr

func reHostTxGetClientRect(h uintptr, prc uintptr) uintptr {
	return reHostTxGetClientRectFn(ptr(h), ptr(prc))
}

var reHostTxGetDCFn func(unsafe.Pointer) uintptr

func reHostTxGetDC(h uintptr) uintptr {
	return reHostTxGetDCFn(ptr(h))
}

var reHostTxGetEastAsianFlagsFn func(unsafe.Pointer, *int32) uintptr

func reHostTxGetEastAsianFlags(h uintptr, pFlags uintptr) uintptr {
	return reHostTxGetEastAsianFlagsFn(ptr(h), (*int32)(ptr(pFlags)))
}

var reHostTxGetEditStyleFn func(unsafe.Pointer, uintptr, *uint32) uintptr

func reHostTxGetEditStyle(h uintptr, dwItem uintptr, pdwData uintptr) uintptr {
	return reHostTxGetEditStyleFn(ptr(h), dwItem, (*uint32)(ptr(pdwData)))
}

var reHostTxGetExtentFn func(unsafe.Pointer, unsafe.Pointer) uintptr

func reHostTxGetExtent(h uintptr, lpExtent uintptr) uintptr {
	return reHostTxGetExtentFn(ptr(h), ptr(lpExtent))
}

var reHostTxGetHorzExtentFn func(unsafe.Pointer, *int32) uintptr

func reHostTxGetHorzExtent(h uintptr, plHorzExtent uintptr) uintptr {
	return reHostTxGetHorzExtentFn(ptr(h), (*int32)(ptr(plHorzExtent)))
}

var reHostTxGetMaxLengthFn func(unsafe.Pointer, *uint32) uintptr

func reHostTxGetMaxLength(h uintptr, plength uintptr) uintptr {
	return reHostTxGetMaxLengthFn(ptr(h), (*uint32)(ptr(plength)))
}

var reHostTxGetPaletteFn func(unsafe.Pointer) uintptr

func reHostTxGetPalette(h uintptr) uintptr {
	return reHostTxGetPaletteFn(ptr(h))
}

var reHostTxGetParaFormatFn func(unsafe.Pointer, unsafe.Pointer) uintptr

func reHostTxGetParaFormat(h uintptr, ppPF uintptr) uintptr {
	return reHostTxGetParaFormatFn(ptr(h), ptr(ppPF))
}

var reHostTxGetPasswordCharFn func(unsafe.Pointer, *uint16) uintptr

func reHostTxGetPasswordChar(h uintptr, pch uintptr) uintptr {
	return reHostTxGetPasswordCharFn(ptr(h), (*uint16)(ptr(pch)))
}

var reHostTxGetPropertyBitsFn func(unsafe.Pointer, uintptr, *uint32) uintptr

func reHostTxGetPropertyBits(h uintptr, dwMask uintptr, pdwBits uintptr) uintptr {
	return reHostTxGetPropertyBitsFn(ptr(h), dwMask, (*uint32)(ptr(pdwBits)))
}

var reHostTxGetScrollBarsFn func(unsafe.Pointer, *uint32) uintptr

func reHostTxGetScrollBars(h uintptr, pdwScrollBar uintptr) uintptr {
	return reHostTxGetScrollBarsFn(ptr(h), (*uint32)(ptr(pdwScrollBar)))
}

var reHostTxGetSelectionBarWidthFn func(unsafe.Pointer, *int32) uintptr

func reHostTxGetSelectionBarWidth(h uintptr, lSelBarWidth uintptr) uintptr {
	return reHostTxGetSelectionBarWidthFn(ptr(h), (*int32)(ptr(lSelBarWidth)))
}

var reHostTxGetSysColorFn func(unsafe.Pointer, uintptr) uintptr

func reHostTxGetSysColor(h uintptr, nIndex uintptr) uintptr {
	return reHostTxGetSysColorFn(ptr(h), nIndex)
}

var reHostTxGetViewInsetFn func(unsafe.Pointer, unsafe.Pointer) uintptr

func reHostTxGetViewInset(h uintptr, prc uintptr) uintptr {
	return reHostTxGetViewInsetFn(ptr(h), ptr(prc))
}

var reHostTxGetWindowFn func(unsafe.Pointer, *uintptr) uintptr

func reHostTxGetWindow(h uintptr, phwnd uintptr) uintptr {
	return reHostTxGetWindowFn(ptr(h), (*uintptr)(ptr(phwnd)))
}

var reHostTxGetWindowStylesFn func(unsafe.Pointer, *uint32, *uint32) uintptr

func reHostTxGetWindowStyles(h uintptr, pdwStyle uintptr, pdwExStyle uintptr) uintptr {
	return reHostTxGetWindowStylesFn(ptr(h), (*uint32)(ptr(pdwStyle)), (*uint32)(ptr(pdwExStyle)))
}

var reHostTxImmGetContextFn func(unsafe.Pointer) uintptr

func reHostTxImmGetContext(h uintptr) uintptr {
	return reHostTxImmGetContextFn(ptr(h))
}

var reHostTxImmReleaseContextFn func(unsafe.Pointer, uintptr) uintptr

func reHostTxImmReleaseContext(h uintptr, himc uintptr) uintptr {
	return reHostTxImmReleaseContextFn(ptr(h), himc)
}

var reHostTxInvalidateRectFn func(unsafe.Pointer, uintptr, uintptr) uintptr

func reHostTxInvalidateRect(h uintptr, prc uintptr, fMode uintptr) uintptr {
	return reHostTxInvalidateRectFn(ptr(h), prc, fMode)
}

var reHostTxIsDoubleClickPendingFn func(unsafe.Pointer) uintptr

func reHostTxIsDoubleClickPending(h uintptr) uintptr {
	return reHostTxIsDoubleClickPendingFn(ptr(h))
}

var reHostTxKillTimerFn func(unsafe.Pointer, uintptr) uintptr

func reHostTxKillTimer(h uintptr, idTimer uintptr) uintptr {
	return reHostTxKillTimerFn(ptr(h), idTimer)
}

var reHostTxNotifyFn func(unsafe.Pointer, uintptr, unsafe.Pointer) uintptr

func reHostTxNotify(h uintptr, iNotify uintptr, pv uintptr) uintptr {
	return reHostTxNotifyFn(ptr(h), iNotify, ptr(pv))
}

var reHostTxReleaseDCFn func(unsafe.Pointer, uintptr) uintptr

func reHostTxReleaseDC(h uintptr, hdc uintptr) uintptr {
	return reHostTxReleaseDCFn(ptr(h), hdc)
}

var reHostTxScreenToClientFn func(unsafe.Pointer, unsafe.Pointer) uintptr

func reHostTxScreenToClient(h uintptr, lppt uintptr) uintptr {
	return reHostTxScreenToClientFn(ptr(h), ptr(lppt))
}

var reHostTxScrollWindowExFn func(unsafe.Pointer, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr) uintptr

func reHostTxScrollWindowEx(h uintptr, dx uintptr, dy uintptr, lprcScroll uintptr, lprcClip uintptr, hrgnUpdate uintptr, lprcUpdate uintptr, fuScroll uintptr) uintptr {
	return reHostTxScrollWindowExFn(ptr(h), dx, dy, lprcScroll, lprcClip, hrgnUpdate, lprcUpdate, fuScroll)
}

var reHostTxSetCaptureFn func(unsafe.Pointer, uintptr) uintptr

func reHostTxSetCapture(h uintptr, fCapture uintptr) uintptr {
	return reHostTxSetCaptureFn(ptr(h), fCapture)
}

var reHostTxSetCaretPosFn func(unsafe.Pointer, uintptr, uintptr) uintptr

func reHostTxSetCaretPos(h uintptr, x uintptr, y uintptr) uintptr {
	return reHostTxSetCaretPosFn(ptr(h), x, y)
}

var reHostTxSetCursorFn func(unsafe.Pointer, uintptr, uintptr) uintptr

func reHostTxSetCursor(h uintptr, hcur uintptr, fText uintptr) uintptr {
	return reHostTxSetCursorFn(ptr(h), hcur, fText)
}

var reHostTxSetCursor2Fn func(unsafe.Pointer, uintptr, uintptr) uintptr

func reHostTxSetCursor2(h uintptr, hcur uintptr, bText uintptr) uintptr {
	return reHostTxSetCursor2Fn(ptr(h), hcur, bText)
}

var reHostTxSetFocusFn func(unsafe.Pointer) uintptr

func reHostTxSetFocus(h uintptr) uintptr {
	return reHostTxSetFocusFn(ptr(h))
}

var reHostTxSetForegroundWindowFn func(unsafe.Pointer) uintptr

func reHostTxSetForegroundWindow(h uintptr) uintptr {
	return reHostTxSetForegroundWindowFn(ptr(h))
}

var reHostTxSetScrollPosFn func(unsafe.Pointer, uintptr, uintptr, uintptr) uintptr

func reHostTxSetScrollPos(h uintptr, fnBar uintptr, nPos uintptr, fRedraw uintptr) uintptr {
	return reHostTxSetScrollPosFn(ptr(h), fnBar, nPos, fRedraw)
}

var reHostTxSetScrollRangeFn func(unsafe.Pointer, uintptr, uintptr, uintptr, uintptr) uintptr

func reHostTxSetScrollRange(h uintptr, fnBar uintptr, nMinPos uintptr, nMaxPos uintptr, fRedraw uintptr) uintptr {
	return reHostTxSetScrollRangeFn(ptr(h), fnBar, nMinPos, nMaxPos, fRedraw)
}

var reHostTxSetTimerFn func(unsafe.Pointer, uintptr, uintptr) uintptr

func reHostTxSetTimer(h uintptr, idTimer uintptr, uTimeout uintptr) uintptr {
	return reHostTxSetTimerFn(ptr(h), idTimer, uTimeout)
}

var reHostTxShowCaretFn func(unsafe.Pointer, uintptr) uintptr

func reHostTxShowCaret(h uintptr, fShow uintptr) uintptr {
	return reHostTxShowCaretFn(ptr(h), fShow)
}

var reHostTxShowDropCaretFn func(unsafe.Pointer, uintptr, uintptr, uintptr) uintptr

func reHostTxShowDropCaret(h uintptr, fShow uintptr, hdc uintptr, prc uintptr) uintptr {
	return reHostTxShowDropCaretFn(ptr(h), fShow, hdc, prc)
}

var reHostTxShowScrollBarFn func(unsafe.Pointer, uintptr, uintptr) uintptr

func reHostTxShowScrollBar(h uintptr, fnBar uintptr, fShow uintptr) uintptr {
	return reHostTxShowScrollBarFn(ptr(h), fnBar, fShow)
}

var reHostTxViewChangeFn func(unsafe.Pointer, uintptr) uintptr

func reHostTxViewChange(h uintptr, fUpdate uintptr) uintptr {
	return reHostTxViewChangeFn(ptr(h), fUpdate)
}

// The callbacks of share.go.

var inspectableGetIidsFn func(uintptr, *uint32, *unsafe.Pointer) uintptr

func inspectableGetIids(this uintptr, count uintptr, iids uintptr) uintptr {
	return inspectableGetIidsFn(this, (*uint32)(ptr(count)), (*unsafe.Pointer)(ptr(iids)))
}

var inspectableGetRuntimeClassNameFn func(uintptr, *uintptr) uintptr

func inspectableGetRuntimeClassName(this uintptr, name uintptr) uintptr {
	return inspectableGetRuntimeClassNameFn(this, (*uintptr)(ptr(name)))
}

var inspectableGetTrustLevelFn func(uintptr, *int32) uintptr

func inspectableGetTrustLevel(this uintptr, level uintptr) uintptr {
	return inspectableGetTrustLevelFn(this, (*int32)(ptr(level)))
}

var storageIterableAddRefFn func(unsafe.Pointer) uintptr

func storageIterableAddRef(s uintptr) uintptr {
	return storageIterableAddRefFn(ptr(s))
}

var storageIterableFirstFn func(unsafe.Pointer, *unsafe.Pointer) uintptr

func storageIterableFirst(s uintptr, out uintptr) uintptr {
	return storageIterableFirstFn(ptr(s), (*unsafe.Pointer)(ptr(out)))
}

var storageIterableQueryInterfaceFn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr

func storageIterableQueryInterface(s uintptr, iid uintptr, out uintptr) uintptr {
	return storageIterableQueryInterfaceFn(ptr(s), ptr(iid), (*unsafe.Pointer)(ptr(out)))
}

var storageIterableReleaseFn func(unsafe.Pointer) uintptr

func storageIterableRelease(s uintptr) uintptr {
	return storageIterableReleaseFn(ptr(s))
}

var storageIteratorAddRefFn func(unsafe.Pointer) uintptr

func storageIteratorAddRef(it uintptr) uintptr {
	return storageIteratorAddRefFn(ptr(it))
}

var storageIteratorCurrentFn func(unsafe.Pointer, *unsafe.Pointer) uintptr

func storageIteratorCurrent(it uintptr, out uintptr) uintptr {
	return storageIteratorCurrentFn(ptr(it), (*unsafe.Pointer)(ptr(out)))
}

var storageIteratorGetManyFn func(unsafe.Pointer, uint32, unsafe.Pointer, *uint32) uintptr

func storageIteratorGetMany(it uintptr, capacity uint32, dst uintptr, actual uintptr) uintptr {
	return storageIteratorGetManyFn(ptr(it), capacity, ptr(dst), (*uint32)(ptr(actual)))
}

var storageIteratorHasCurrentFn func(unsafe.Pointer, *byte) uintptr

func storageIteratorHasCurrent(it uintptr, out uintptr) uintptr {
	return storageIteratorHasCurrentFn(ptr(it), (*byte)(ptr(out)))
}

var storageIteratorMoveNextFn func(unsafe.Pointer, *byte) uintptr

func storageIteratorMoveNext(it uintptr, out uintptr) uintptr {
	return storageIteratorMoveNextFn(ptr(it), (*byte)(ptr(out)))
}

var storageIteratorQueryInterfaceFn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr

func storageIteratorQueryInterface(it uintptr, iid uintptr, out uintptr) uintptr {
	return storageIteratorQueryInterfaceFn(ptr(it), ptr(iid), (*unsafe.Pointer)(ptr(out)))
}

var storageIteratorReleaseFn func(unsafe.Pointer) uintptr

func storageIteratorRelease(it uintptr) uintptr {
	return storageIteratorReleaseFn(ptr(it))
}

// The callbacks of system.go.

var fileDialogEventsAddRefFn func(unsafe.Pointer) uintptr

func fileDialogEventsAddRef(e uintptr) uintptr {
	return fileDialogEventsAddRefFn(ptr(e))
}

var fileDialogEventsDefaultResponseFn func(unsafe.Pointer, uintptr, uintptr, *uint32) uintptr

func fileDialogEventsDefaultResponse(this uintptr, pfd uintptr, psi uintptr, response uintptr) uintptr {
	return fileDialogEventsDefaultResponseFn(ptr(this), pfd, psi, (*uint32)(ptr(response)))
}

var fileDialogEventsFileOKFn func(unsafe.Pointer, unsafe.Pointer) uintptr

func fileDialogEventsFileOK(e uintptr, dialog uintptr) uintptr {
	return fileDialogEventsFileOKFn(ptr(e), ptr(dialog))
}

var fileDialogEventsFolderChangeFn func(unsafe.Pointer, uintptr) uintptr

func fileDialogEventsFolderChange(e uintptr, pfd uintptr) uintptr {
	return fileDialogEventsFolderChangeFn(ptr(e), pfd)
}

var fileDialogEventsOverwriteFn func(unsafe.Pointer, uintptr, unsafe.Pointer, *uint32) uintptr

func fileDialogEventsOverwrite(e uintptr, pfd uintptr, item uintptr, response uintptr) uintptr {
	return fileDialogEventsOverwriteFn(ptr(e), pfd, ptr(item), (*uint32)(ptr(response)))
}

var fileDialogEventsQueryInterfaceFn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr

func fileDialogEventsQueryInterface(e uintptr, iid uintptr, out uintptr) uintptr {
	return fileDialogEventsQueryInterfaceFn(ptr(e), ptr(iid), (*unsafe.Pointer)(ptr(out)))
}

var fileDialogEventsReleaseFn func(unsafe.Pointer) uintptr

func fileDialogEventsRelease(e uintptr) uintptr {
	return fileDialogEventsReleaseFn(ptr(e))
}

var fileDialogEventsFolderChangingFn func(unsafe.Pointer, uintptr, uintptr) uintptr

func fileDialogEventsFolderChanging(e uintptr, dialog uintptr, folder uintptr) uintptr {
	return fileDialogEventsFolderChangingFn(ptr(e), dialog, folder)
}

var fileDialogEventsSelectionChangeFn func(unsafe.Pointer, uintptr) uintptr

func fileDialogEventsSelectionChange(e uintptr, dialog uintptr) uintptr {
	return fileDialogEventsSelectionChangeFn(ptr(e), dialog)
}

var fileDialogEventsTypeChangeFn func(unsafe.Pointer, uintptr) uintptr

func fileDialogEventsTypeChange(e uintptr, dialog uintptr) uintptr {
	return fileDialogEventsTypeChangeFn(ptr(e), dialog)
}

var recycleSinkAddRefFn func(unsafe.Pointer) uintptr

func recycleSinkAddRef(s uintptr) uintptr {
	return recycleSinkAddRefFn(ptr(s))
}

var recycleSinkPostDeleteFn func(unsafe.Pointer, uintptr, unsafe.Pointer, uintptr, unsafe.Pointer) uintptr

func recycleSinkPostDelete(s uintptr, flags uintptr, item uintptr, hr uintptr, created uintptr) uintptr {
	return recycleSinkPostDeleteFn(ptr(s), flags, ptr(item), hr, ptr(created))
}

var recycleSinkPreDeleteFn func(unsafe.Pointer, uintptr, unsafe.Pointer) uintptr

func recycleSinkPreDelete(s uintptr, flags uintptr, item uintptr) uintptr {
	return recycleSinkPreDeleteFn(ptr(s), flags, ptr(item))
}

var recycleSinkQueryInterfaceFn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr

func recycleSinkQueryInterface(s uintptr, iid uintptr, out uintptr) uintptr {
	return recycleSinkQueryInterfaceFn(ptr(s), ptr(iid), (*unsafe.Pointer)(ptr(out)))
}

var recycleSinkReleaseFn func(unsafe.Pointer) uintptr

func recycleSinkRelease(s uintptr) uintptr {
	return recycleSinkReleaseFn(ptr(s))
}

var recycleSinkStartOperationsFn func(unsafe.Pointer) uintptr

func recycleSinkStartOperations(s uintptr) uintptr {
	return recycleSinkStartOperationsFn(ptr(s))
}

var recycleSinkPostNewItemFn func(unsafe.Pointer, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr) uintptr

func recycleSinkPostNewItem(s uintptr, flags uintptr, dest uintptr, name uintptr, template uintptr, attrs uintptr, hr uintptr, item uintptr) uintptr {
	return recycleSinkPostNewItemFn(ptr(s), flags, dest, name, template, attrs, hr, item)
}

var recycleSinkUpdateProgressFn func(unsafe.Pointer, uintptr, uintptr) uintptr

func recycleSinkUpdateProgress(s uintptr, total uintptr, done uintptr) uintptr {
	return recycleSinkUpdateProgressFn(ptr(s), total, done)
}

var recycleSinkResetTimerFn func(unsafe.Pointer) uintptr

func recycleSinkResetTimer(s uintptr) uintptr {
	return recycleSinkResetTimerFn(ptr(s))
}

var recycleSinkPauseTimerFn func(unsafe.Pointer) uintptr

func recycleSinkPauseTimer(s uintptr) uintptr {
	return recycleSinkPauseTimerFn(ptr(s))
}

var recycleSinkResumeTimerFn func(unsafe.Pointer) uintptr

func recycleSinkResumeTimer(s uintptr) uintptr {
	return recycleSinkResumeTimerFn(ptr(s))
}

var recycleSinkFinishOperationsFn func(unsafe.Pointer, uintptr) uintptr

func recycleSinkFinishOperations(s uintptr, hr uintptr) uintptr {
	return recycleSinkFinishOperationsFn(ptr(s), hr)
}

var recycleSinkPreRenameItemFn func(unsafe.Pointer, uintptr, uintptr, uintptr) uintptr

func recycleSinkPreRenameItem(s uintptr, flags uintptr, item uintptr, name uintptr) uintptr {
	return recycleSinkPreRenameItemFn(ptr(s), flags, item, name)
}

var recycleSinkPostRenameItemFn func(unsafe.Pointer, uintptr, uintptr, uintptr, uintptr, uintptr) uintptr

func recycleSinkPostRenameItem(s uintptr, flags uintptr, item uintptr, name uintptr, hr uintptr, created uintptr) uintptr {
	return recycleSinkPostRenameItemFn(ptr(s), flags, item, name, hr, created)
}

var recycleSinkPreMoveItemFn func(unsafe.Pointer, uintptr, uintptr, uintptr, uintptr) uintptr

func recycleSinkPreMoveItem(s uintptr, flags uintptr, item uintptr, dest uintptr, name uintptr) uintptr {
	return recycleSinkPreMoveItemFn(ptr(s), flags, item, dest, name)
}

var recycleSinkPostMoveItemFn func(unsafe.Pointer, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr) uintptr

func recycleSinkPostMoveItem(s uintptr, flags uintptr, item uintptr, dest uintptr, name uintptr, hr uintptr, created uintptr) uintptr {
	return recycleSinkPostMoveItemFn(ptr(s), flags, item, dest, name, hr, created)
}

var recycleSinkPreCopyItemFn func(unsafe.Pointer, uintptr, uintptr, uintptr, uintptr) uintptr

func recycleSinkPreCopyItem(s uintptr, flags uintptr, item uintptr, dest uintptr, name uintptr) uintptr {
	return recycleSinkPreCopyItemFn(ptr(s), flags, item, dest, name)
}

var recycleSinkPostCopyItemFn func(unsafe.Pointer, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr) uintptr

func recycleSinkPostCopyItem(s uintptr, flags uintptr, item uintptr, dest uintptr, name uintptr, hr uintptr, created uintptr) uintptr {
	return recycleSinkPostCopyItemFn(ptr(s), flags, item, dest, name, hr, created)
}

var recycleSinkPreNewItemFn func(unsafe.Pointer, uintptr, uintptr, uintptr) uintptr

func recycleSinkPreNewItem(s uintptr, flags uintptr, dest uintptr, name uintptr) uintptr {
	return recycleSinkPreNewItemFn(ptr(s), flags, dest, name)
}

// The callbacks of text.go.

var inlineAddRefFn func(unsafe.Pointer) uintptr

func inlineAddRef(o uintptr) uintptr {
	return inlineAddRefFn(ptr(o))
}

var inlineDrawFn func(unsafe.Pointer, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr) uintptr

func inlineDraw(o uintptr, context uintptr, renderer uintptr, a uintptr, b uintptr, c uintptr, d uintptr, e uintptr) uintptr {
	return inlineDrawFn(ptr(o), context, renderer, a, b, c, d, e)
}

var inlineGetBreakConditionsFn func(unsafe.Pointer, *uint32, *uint32) uintptr

func inlineGetBreakConditions(o uintptr, before uintptr, after uintptr) uintptr {
	return inlineGetBreakConditionsFn(ptr(o), (*uint32)(ptr(before)), (*uint32)(ptr(after)))
}

var inlineGetMetricsFn func(unsafe.Pointer, unsafe.Pointer) uintptr

func inlineGetMetrics(o uintptr, out uintptr) uintptr {
	return inlineGetMetricsFn(ptr(o), ptr(out))
}

var inlineGetOverhangFn func(unsafe.Pointer, unsafe.Pointer) uintptr

func inlineGetOverhang(o uintptr, out uintptr) uintptr {
	return inlineGetOverhangFn(ptr(o), ptr(out))
}

var inlineQueryInterfaceFn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr

func inlineQueryInterface(o uintptr, iid uintptr, out uintptr) uintptr {
	return inlineQueryInterfaceFn(ptr(o), ptr(iid), (*unsafe.Pointer)(ptr(out)))
}

var inlineReleaseFn func(unsafe.Pointer) uintptr

func inlineRelease(o uintptr) uintptr {
	return inlineReleaseFn(ptr(o))
}

// The callbacks of textrenderer.go.

var hiddenEffectKeepFn func(unsafe.Pointer) uintptr

func hiddenEffectKeep(this uintptr) uintptr {
	return hiddenEffectKeepFn(ptr(this))
}

var hiddenEffectQueryInterfaceFn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr

func hiddenEffectQueryInterface(h uintptr, iid uintptr, out uintptr) uintptr {
	return hiddenEffectQueryInterfaceFn(ptr(h), ptr(iid), (*unsafe.Pointer)(ptr(out)))
}

var textRendererCurrentTransformFn func(unsafe.Pointer, uintptr, unsafe.Pointer) uintptr

func textRendererCurrentTransform(r uintptr, ctx uintptr, transform uintptr) uintptr {
	return textRendererCurrentTransformFn(ptr(r), ctx, ptr(transform))
}

var textRendererKeepFn func(unsafe.Pointer) uintptr

func textRendererKeep(this uintptr) uintptr {
	return textRendererKeepFn(ptr(this))
}

var textRendererPixelSnappingDisabledFn func(unsafe.Pointer, uintptr, *int32) uintptr

func textRendererPixelSnappingDisabled(r uintptr, ctx uintptr, disabled uintptr) uintptr {
	return textRendererPixelSnappingDisabledFn(ptr(r), ctx, (*int32)(ptr(disabled)))
}

var textRendererPixelsPerDipFn func(unsafe.Pointer, unsafe.Pointer, *float32) uintptr

func textRendererPixelsPerDip(r uintptr, ctx uintptr, pixelsPerDip uintptr) uintptr {
	return textRendererPixelsPerDipFn(ptr(r), ptr(ctx), (*float32)(ptr(pixelsPerDip)))
}

var textRendererQueryInterfaceFn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr

func textRendererQueryInterface(r uintptr, iid uintptr, out uintptr) uintptr {
	return textRendererQueryInterfaceFn(ptr(r), ptr(iid), (*unsafe.Pointer)(ptr(out)))
}

// The callbacks of textrenderer_thunk.go.

// The callbacks of toast_activation.go.

var toastActivationCallbackActivateFn func(unsafe.Pointer, *uint16, *uint16, unsafe.Pointer, uint32) uintptr

func toastActivationCallbackActivate(this uintptr, appUserModelId uintptr, args uintptr, data uintptr, count uint32) uintptr {
	return toastActivationCallbackActivateFn(ptr(this), (*uint16)(ptr(appUserModelId)), (*uint16)(ptr(args)), ptr(data), count)
}

var toastActivationCallbackAddRefFn func(unsafe.Pointer) uintptr

func toastActivationCallbackAddRef(c uintptr) uintptr {
	return toastActivationCallbackAddRefFn(ptr(c))
}

var toastActivationCallbackQueryInterfaceFn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr

func toastActivationCallbackQueryInterface(c uintptr, iid uintptr, out uintptr) uintptr {
	return toastActivationCallbackQueryInterfaceFn(ptr(c), ptr(iid), (*unsafe.Pointer)(ptr(out)))
}

var toastActivationCallbackReleaseFn func(unsafe.Pointer) uintptr

func toastActivationCallbackRelease(c uintptr) uintptr {
	return toastActivationCallbackReleaseFn(ptr(c))
}

var toastClassFactoryAddRefFn func(unsafe.Pointer) uintptr

func toastClassFactoryAddRef(f uintptr) uintptr {
	return toastClassFactoryAddRefFn(ptr(f))
}

var toastClassFactoryCreateFn func(unsafe.Pointer, uintptr, unsafe.Pointer, *unsafe.Pointer) uintptr

func toastClassFactoryCreate(f uintptr, outer uintptr, iid uintptr, out uintptr) uintptr {
	return toastClassFactoryCreateFn(ptr(f), outer, ptr(iid), (*unsafe.Pointer)(ptr(out)))
}

var toastClassFactoryLockFn func(unsafe.Pointer, uintptr) uintptr

func toastClassFactoryLock(this uintptr, lock uintptr) uintptr {
	return toastClassFactoryLockFn(ptr(this), lock)
}

var toastClassFactoryQueryInterfaceFn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr

func toastClassFactoryQueryInterface(f uintptr, iid uintptr, out uintptr) uintptr {
	return toastClassFactoryQueryInterfaceFn(ptr(f), ptr(iid), (*unsafe.Pointer)(ptr(out)))
}

var toastClassFactoryReleaseFn func(unsafe.Pointer) uintptr

func toastClassFactoryRelease(f uintptr) uintptr {
	return toastClassFactoryReleaseFn(ptr(f))
}

// The callbacks of tsf.go.

var tsfSinkAddRefFn func(unsafe.Pointer) uintptr

func tsfSinkAddRef(s uintptr) uintptr {
	return tsfSinkAddRefFn(ptr(s))
}

var tsfSinkOnEndEditFn func(unsafe.Pointer, unsafe.Pointer, uintptr, unsafe.Pointer) uintptr

func tsfSinkOnEndEdit(s uintptr, context uintptr, ec uintptr, record uintptr) uintptr {
	return tsfSinkOnEndEditFn(ptr(s), ptr(context), ec, ptr(record))
}

var tsfSinkQueryInterfaceFn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr

func tsfSinkQueryInterface(s uintptr, iid uintptr, out uintptr) uintptr {
	return tsfSinkQueryInterfaceFn(ptr(s), ptr(iid), (*unsafe.Pointer)(ptr(out)))
}

var tsfSinkReleaseFn func(unsafe.Pointer) uintptr

func tsfSinkRelease(s uintptr) uintptr {
	return tsfSinkReleaseFn(ptr(s))
}

// The callbacks of uia_text.go.

var uiaAddRefFn func(unsafe.Pointer) uintptr

func uiaAddRef(i uintptr) uintptr {
	return uiaAddRefFn(ptr(i))
}

var uiaQueryInterfaceFn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr

func uiaQueryInterface(i uintptr, iid uintptr, out uintptr) uintptr {
	return uiaQueryInterfaceFn(ptr(i), ptr(iid), (*unsafe.Pointer)(ptr(out)))
}

var uiaReleaseFn func(unsafe.Pointer) uintptr

func uiaRelease(i uintptr) uintptr {
	return uiaReleaseFn(ptr(i))
}

var uiaTextAddRefFn func(unsafe.Pointer) uintptr

func uiaTextAddRef(r uintptr) uintptr {
	return uiaTextAddRefFn(ptr(r))
}

var uiaTextAttributeFn func(unsafe.Pointer, uintptr, unsafe.Pointer) uintptr

func uiaTextAttribute(r uintptr, id uintptr, out uintptr) uintptr {
	return uiaTextAttributeFn(ptr(r), id, ptr(out))
}

var uiaTextBoundsFn func(unsafe.Pointer, *uintptr) uintptr

func uiaTextBounds(r uintptr, out uintptr) uintptr {
	return uiaTextBoundsFn(ptr(r), (*uintptr)(ptr(out)))
}

var uiaTextCloneFn func(unsafe.Pointer, unsafe.Pointer) uintptr

func uiaTextClone(r uintptr, out uintptr) uintptr {
	return uiaTextCloneFn(ptr(r), ptr(out))
}

var uiaTextCompareFn func(unsafe.Pointer, unsafe.Pointer, *int32) uintptr

func uiaTextCompare(r uintptr, other uintptr, out uintptr) uintptr {
	return uiaTextCompareFn(ptr(r), ptr(other), (*int32)(ptr(out)))
}

var uiaTextCompareEndpointsFn func(unsafe.Pointer, uintptr, unsafe.Pointer, uintptr, *int32) uintptr

func uiaTextCompareEndpoints(r uintptr, end uintptr, other uintptr, otherEnd uintptr, out uintptr) uintptr {
	return uiaTextCompareEndpointsFn(ptr(r), end, ptr(other), otherEnd, (*int32)(ptr(out)))
}

var uiaTextDocumentFn func(unsafe.Pointer, unsafe.Pointer) uintptr

func uiaTextDocument(i uintptr, out uintptr) uintptr {
	return uiaTextDocumentFn(ptr(i), ptr(out))
}

var uiaTextEnclosingFn func(unsafe.Pointer, *unsafe.Pointer) uintptr

func uiaTextEnclosing(r uintptr, out uintptr) uintptr {
	return uiaTextEnclosingFn(ptr(r), (*unsafe.Pointer)(ptr(out)))
}

var uiaTextExpandFn func(unsafe.Pointer, uintptr) uintptr

func uiaTextExpand(r uintptr, unit uintptr) uintptr {
	return uiaTextExpandFn(ptr(r), unit)
}

var uiaTextFindFn func(unsafe.Pointer, *uint16, int32, int32, unsafe.Pointer) uintptr

func uiaTextFind(r uintptr, query uintptr, back int32, fold int32, out uintptr) uintptr {
	return uiaTextFindFn(ptr(r), (*uint16)(ptr(query)), back, fold, ptr(out))
}

var uiaTextMoveFn func(unsafe.Pointer, uintptr, int32, *int32) uintptr

func uiaTextMove(r uintptr, unit uintptr, count int32, out uintptr) uintptr {
	return uiaTextMoveFn(ptr(r), unit, count, (*int32)(ptr(out)))
}

var uiaTextMoveEndpointFn func(unsafe.Pointer, uintptr, uintptr, int32, *int32) uintptr

func uiaTextMoveEndpoint(r uintptr, end uintptr, unit uintptr, count int32, out uintptr) uintptr {
	return uiaTextMoveEndpointFn(ptr(r), end, unit, count, (*int32)(ptr(out)))
}

var uiaTextQueryFn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr

func uiaTextQuery(r uintptr, iid uintptr, out uintptr) uintptr {
	return uiaTextQueryFn(ptr(r), ptr(iid), (*unsafe.Pointer)(ptr(out)))
}

var uiaTextRangeScrollIntoViewFn func(unsafe.Pointer, uintptr) uintptr

func uiaTextRangeScrollIntoView(r uintptr, align uintptr) uintptr {
	return uiaTextRangeScrollIntoViewFn(ptr(r), align)
}

var uiaTextRangeGetChildrenFn func(unsafe.Pointer, *uintptr) uintptr

func uiaTextRangeGetChildren(r uintptr, out uintptr) uintptr {
	return uiaTextRangeGetChildrenFn(ptr(r), (*uintptr)(ptr(out)))
}

var uiaTextReadFn func(unsafe.Pointer, int32, *uintptr) uintptr

func uiaTextRead(r uintptr, limit int32, out uintptr) uintptr {
	return uiaTextReadFn(ptr(r), limit, (*uintptr)(ptr(out)))
}

var uiaTextReleaseFn func(unsafe.Pointer) uintptr

func uiaTextRelease(r uintptr) uintptr {
	return uiaTextReleaseFn(ptr(r))
}

var uiaTextSelectFn func(unsafe.Pointer) uintptr

func uiaTextSelect(r uintptr) uintptr {
	return uiaTextSelectFn(ptr(r))
}

var uiaTextSelectionFn func(unsafe.Pointer, *uintptr) uintptr

func uiaTextSelection(i uintptr, out uintptr) uintptr {
	return uiaTextSelectionFn(ptr(i), (*uintptr)(ptr(out)))
}

var uiaTextSetEndpointFn func(unsafe.Pointer, uintptr, unsafe.Pointer, uintptr) uintptr

func uiaTextSetEndpoint(r uintptr, end uintptr, other uintptr, otherEnd uintptr) uintptr {
	return uiaTextSetEndpointFn(ptr(r), end, ptr(other), otherEnd)
}

var uiaTextVisibleFn func(unsafe.Pointer, *uintptr) uintptr

func uiaTextVisible(i uintptr, out uintptr) uintptr {
	return uiaTextVisibleFn(ptr(i), (*uintptr)(ptr(out)))
}

var uiaTextRangeFromChildFn func(unsafe.Pointer, uintptr, unsafe.Pointer) uintptr

func uiaTextRangeFromChild(i uintptr, child uintptr, out uintptr) uintptr {
	return uiaTextRangeFromChildFn(ptr(i), child, ptr(out))
}

var uiaTextSupportedTextSelectionFn func(unsafe.Pointer, *int32) uintptr

func uiaTextSupportedTextSelection(i uintptr, out uintptr) uintptr {
	return uiaTextSupportedTextSelectionFn(ptr(i), (*int32)(ptr(out)))
}

var unsupportedFn func(unsafe.Pointer) uintptr

func unsupported(r uintptr) uintptr {
	return unsupportedFn(ptr(r))
}

// The callbacks of uia_thunk.go.

// The callbacks of uia_vtbl.go.

var uiaBoundingRectangleFn func(unsafe.Pointer, unsafe.Pointer) uintptr

func uiaBoundingRectangle(i uintptr, out uintptr) uintptr {
	return uiaBoundingRectangleFn(ptr(i), ptr(out))
}

var uiaCanSelectMultipleFn func(unsafe.Pointer, *int32) uintptr

func uiaCanSelectMultiple(i uintptr, out uintptr) uintptr {
	return uiaCanSelectMultipleFn(ptr(i), (*int32)(ptr(out)))
}

var uiaCollapseFn func(unsafe.Pointer) uintptr

func uiaCollapse(i uintptr) uintptr {
	return uiaCollapseFn(ptr(i))
}

var uiaEmbeddedRootsFn func(unsafe.Pointer, *uintptr) uintptr

func uiaEmbeddedRoots(i uintptr, out uintptr) uintptr {
	return uiaEmbeddedRootsFn(ptr(i), (*uintptr)(ptr(out)))
}

var uiaExpandFn func(unsafe.Pointer) uintptr

func uiaExpand(i uintptr) uintptr {
	return uiaExpandFn(ptr(i))
}

var uiaExpandStateFn func(unsafe.Pointer, *int32) uintptr

func uiaExpandState(i uintptr, out uintptr) uintptr {
	return uiaExpandStateFn(ptr(i), (*int32)(ptr(out)))
}

var uiaFieldValueFn func(unsafe.Pointer, *uintptr) uintptr

func uiaFieldValue(i uintptr, out uintptr) uintptr {
	return uiaFieldValueFn(ptr(i), (*uintptr)(ptr(out)))
}

var uiaFragmentRootFn func(unsafe.Pointer, *unsafe.Pointer) uintptr

func uiaFragmentRoot(i uintptr, out uintptr) uintptr {
	return uiaFragmentRootFn(ptr(i), (*unsafe.Pointer)(ptr(out)))
}

var uiaGetFocusFn func(unsafe.Pointer, *unsafe.Pointer) uintptr

func uiaGetFocus(i uintptr, out uintptr) uintptr {
	return uiaGetFocusFn(ptr(i), (*unsafe.Pointer)(ptr(out)))
}

var uiaGetPatternProviderFn func(unsafe.Pointer, uintptr, *unsafe.Pointer) uintptr

func uiaGetPatternProvider(i uintptr, id uintptr, out uintptr) uintptr {
	return uiaGetPatternProviderFn(ptr(i), id, (*unsafe.Pointer)(ptr(out)))
}

var uiaGetPropertyValueFn func(unsafe.Pointer, uintptr, unsafe.Pointer) uintptr

func uiaGetPropertyValue(i uintptr, id uintptr, out uintptr) uintptr {
	return uiaGetPropertyValueFn(ptr(i), id, ptr(out))
}

var uiaGetSelectionFn func(unsafe.Pointer, *uintptr) uintptr

func uiaGetSelection(i uintptr, out uintptr) uintptr {
	return uiaGetSelectionFn(ptr(i), (*uintptr)(ptr(out)))
}

var uiaHostProviderFn func(unsafe.Pointer, *uintptr) uintptr

func uiaHostProvider(i uintptr, out uintptr) uintptr {
	return uiaHostProviderFn(ptr(i), (*uintptr)(ptr(out)))
}

var uiaInvokeFn func(unsafe.Pointer) uintptr

func uiaInvoke(i uintptr) uintptr {
	return uiaInvokeFn(ptr(i))
}

var uiaIsSelectedFn func(unsafe.Pointer, *int32) uintptr

func uiaIsSelected(i uintptr, out uintptr) uintptr {
	return uiaIsSelectedFn(ptr(i), (*int32)(ptr(out)))
}

var uiaNavigateFn func(unsafe.Pointer, uintptr, *unsafe.Pointer) uintptr

func uiaNavigate(i uintptr, dir uintptr, out uintptr) uintptr {
	return uiaNavigateFn(ptr(i), dir, (*unsafe.Pointer)(ptr(out)))
}

var uiaNotImplementedFn func(unsafe.Pointer) uintptr

func uiaNotImplemented(i uintptr) uintptr {
	return uiaNotImplementedFn(ptr(i))
}

var uiaProviderOptionsFn func(unsafe.Pointer, *int32) uintptr

func uiaProviderOptions(i uintptr, out uintptr) uintptr {
	return uiaProviderOptionsFn(ptr(i), (*int32)(ptr(out)))
}

var uiaRangeMaxFn func(unsafe.Pointer, *float64) uintptr

func uiaRangeMax(i uintptr, out uintptr) uintptr {
	return uiaRangeMaxFn(ptr(i), (*float64)(ptr(out)))
}

var uiaRangeMinFn func(unsafe.Pointer, *float64) uintptr

func uiaRangeMin(i uintptr, out uintptr) uintptr {
	return uiaRangeMinFn(ptr(i), (*float64)(ptr(out)))
}

var uiaRangeStepFn func(unsafe.Pointer, *float64) uintptr

func uiaRangeStep(i uintptr, out uintptr) uintptr {
	return uiaRangeStepFn(ptr(i), (*float64)(ptr(out)))
}

var uiaRangeValueFn func(unsafe.Pointer, *float64) uintptr

func uiaRangeValue(i uintptr, out uintptr) uintptr {
	return uiaRangeValueFn(ptr(i), (*float64)(ptr(out)))
}

var uiaReadOnlyFn func(unsafe.Pointer, *int32) uintptr

func uiaReadOnly(i uintptr, out uintptr) uintptr {
	return uiaReadOnlyFn(ptr(i), (*int32)(ptr(out)))
}

var uiaRuntimeIDFn func(unsafe.Pointer, *uintptr) uintptr

func uiaRuntimeID(i uintptr, out uintptr) uintptr {
	return uiaRuntimeIDFn(ptr(i), (*uintptr)(ptr(out)))
}

var uiaSelectFn func(unsafe.Pointer) uintptr

func uiaSelect(i uintptr) uintptr {
	return uiaSelectFn(ptr(i))
}

var uiaSelectionContainerFn func(unsafe.Pointer, *unsafe.Pointer) uintptr

func uiaSelectionContainer(i uintptr, out uintptr) uintptr {
	return uiaSelectionContainerFn(ptr(i), (*unsafe.Pointer)(ptr(out)))
}

var uiaSelectionRequiredFn func(unsafe.Pointer, *int32) uintptr

func uiaSelectionRequired(i uintptr, out uintptr) uintptr {
	return uiaSelectionRequiredFn(ptr(i), (*int32)(ptr(out)))
}

var uiaSetFieldValueFn func(unsafe.Pointer, *uint16) uintptr

func uiaSetFieldValue(i uintptr, text uintptr) uintptr {
	return uiaSetFieldValueFn(ptr(i), (*uint16)(ptr(text)))
}

var uiaSetFocusFn func(unsafe.Pointer) uintptr

func uiaSetFocus(i uintptr) uintptr {
	return uiaSetFocusFn(ptr(i))
}

var uiaToggleStateFn func(unsafe.Pointer, *int32) uintptr

func uiaToggleState(i uintptr, out uintptr) uintptr {
	return uiaToggleStateFn(ptr(i), (*int32)(ptr(out)))
}

// The callbacks of valuedrag.go.

var formatEnumAddRefFn func(unsafe.Pointer) uintptr

func formatEnumAddRef(e uintptr) uintptr {
	return formatEnumAddRefFn(ptr(e))
}

var formatEnumCloneFn func(unsafe.Pointer, *unsafe.Pointer) uintptr

func formatEnumClone(e uintptr, out uintptr) uintptr {
	return formatEnumCloneFn(ptr(e), (*unsafe.Pointer)(ptr(out)))
}

var formatEnumNextFn func(unsafe.Pointer, uintptr, unsafe.Pointer, *uint32) uintptr

func formatEnumNext(e uintptr, celtArg uintptr, rgelt uintptr, pceltFetched uintptr) uintptr {
	return formatEnumNextFn(ptr(e), celtArg, ptr(rgelt), (*uint32)(ptr(pceltFetched)))
}

var formatEnumQueryInterfaceFn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr

func formatEnumQueryInterface(e uintptr, iid uintptr, out uintptr) uintptr {
	return formatEnumQueryInterfaceFn(ptr(e), ptr(iid), (*unsafe.Pointer)(ptr(out)))
}

var formatEnumReleaseFn func(unsafe.Pointer) uintptr

func formatEnumRelease(e uintptr) uintptr {
	return formatEnumReleaseFn(ptr(e))
}

var formatEnumResetFn func(unsafe.Pointer) uintptr

func formatEnumReset(e uintptr) uintptr {
	return formatEnumResetFn(ptr(e))
}

var formatEnumSkipFn func(unsafe.Pointer, uintptr) uintptr

func formatEnumSkip(e uintptr, celtArg uintptr) uintptr {
	return formatEnumSkipFn(ptr(e), celtArg)
}

var valueDataAddRefFn func(unsafe.Pointer) uintptr

func valueDataAddRef(d uintptr) uintptr {
	return valueDataAddRefFn(ptr(d))
}

var valueDataDAdviseFn func(unsafe.Pointer, unsafe.Pointer, uintptr, uintptr, *uint32) uintptr

func valueDataDAdvise(this uintptr, pformatetc uintptr, advf uintptr, pAdvSink uintptr, pdwConnection uintptr) uintptr {
	return valueDataDAdviseFn(ptr(this), ptr(pformatetc), advf, pAdvSink, (*uint32)(ptr(pdwConnection)))
}

var valueDataDUnadviseFn func(unsafe.Pointer, uintptr) uintptr

func valueDataDUnadvise(this uintptr, dwConnection uintptr) uintptr {
	return valueDataDUnadviseFn(ptr(this), dwConnection)
}

var valueDataEnumDAdviseFn func(unsafe.Pointer, *unsafe.Pointer) uintptr

func valueDataEnumDAdvise(this uintptr, out uintptr) uintptr {
	return valueDataEnumDAdviseFn(ptr(this), (*unsafe.Pointer)(ptr(out)))
}

var valueDataEnumFormatEtcFn func(unsafe.Pointer, uintptr, *unsafe.Pointer) uintptr

func valueDataEnumFormatEtc(d uintptr, dir uintptr, out uintptr) uintptr {
	return valueDataEnumFormatEtcFn(ptr(d), dir, (*unsafe.Pointer)(ptr(out)))
}

var valueDataGetCanonicalFormatEtcFn func(unsafe.Pointer, unsafe.Pointer, unsafe.Pointer) uintptr

func valueDataGetCanonicalFormatEtc(this uintptr, in uintptr, out uintptr) uintptr {
	return valueDataGetCanonicalFormatEtcFn(ptr(this), ptr(in), ptr(out))
}

var valueDataGetDataFn func(unsafe.Pointer, unsafe.Pointer, unsafe.Pointer) uintptr

func valueDataGetData(d uintptr, f uintptr, m uintptr) uintptr {
	return valueDataGetDataFn(ptr(d), ptr(f), ptr(m))
}

var valueDataGetDataHereFn func(unsafe.Pointer, unsafe.Pointer, unsafe.Pointer) uintptr

func valueDataGetDataHere(this uintptr, pformatetc uintptr, pmedium uintptr) uintptr {
	return valueDataGetDataHereFn(ptr(this), ptr(pformatetc), ptr(pmedium))
}

var valueDataQueryGetDataFn func(unsafe.Pointer, unsafe.Pointer) uintptr

func valueDataQueryGetData(d uintptr, f uintptr) uintptr {
	return valueDataQueryGetDataFn(ptr(d), ptr(f))
}

var valueDataQueryInterfaceFn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr

func valueDataQueryInterface(d uintptr, iid uintptr, out uintptr) uintptr {
	return valueDataQueryInterfaceFn(ptr(d), ptr(iid), (*unsafe.Pointer)(ptr(out)))
}

var valueDataReleaseFn func(unsafe.Pointer) uintptr

func valueDataRelease(d uintptr) uintptr {
	return valueDataReleaseFn(ptr(d))
}

var valueDataSetDataFn func(unsafe.Pointer, unsafe.Pointer, unsafe.Pointer, uintptr) uintptr

func valueDataSetData(d uintptr, f uintptr, m uintptr, fRelease uintptr) uintptr {
	return valueDataSetDataFn(ptr(d), ptr(f), ptr(m), fRelease)
}

var valueDropSourceAddRefFn func(unsafe.Pointer) uintptr

func valueDropSourceAddRef(s uintptr) uintptr {
	return valueDropSourceAddRefFn(ptr(s))
}

var valueDropSourceGiveFeedbackFn func(unsafe.Pointer, uintptr) uintptr

func valueDropSourceGiveFeedback(this uintptr, dwEffect uintptr) uintptr {
	return valueDropSourceGiveFeedbackFn(ptr(this), dwEffect)
}

var valueDropSourceQueryContinueDragFn func(unsafe.Pointer, uintptr, uintptr) uintptr

func valueDropSourceQueryContinueDrag(s uintptr, fEscapePressed uintptr, grfKeyState uintptr) uintptr {
	return valueDropSourceQueryContinueDragFn(ptr(s), fEscapePressed, grfKeyState)
}

var valueDropSourceQueryInterfaceFn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr

func valueDropSourceQueryInterface(s uintptr, iid uintptr, out uintptr) uintptr {
	return valueDropSourceQueryInterfaceFn(ptr(s), ptr(iid), (*unsafe.Pointer)(ptr(out)))
}

var valueDropSourceReleaseFn func(unsafe.Pointer) uintptr

func valueDropSourceRelease(s uintptr) uintptr {
	return valueDropSourceReleaseFn(ptr(s))
}

// The callbacks of webview2.go.

var handlerAddRefFn func(unsafe.Pointer) uintptr

func handlerAddRef(h uintptr) uintptr {
	return handlerAddRefFn(ptr(h))
}

var handlerInvokeFn func(unsafe.Pointer, uintptr, unsafe.Pointer) uintptr

func handlerInvoke(h uintptr, a uintptr, b uintptr) uintptr {
	return handlerInvokeFn(ptr(h), a, ptr(b))
}

var handlerNotifyFn func(unsafe.Pointer, uintptr, uintptr, uintptr) uintptr

func handlerNotify(h uintptr, a uintptr, b uintptr, c uintptr) uintptr {
	return handlerNotifyFn(ptr(h), a, b, c)
}

var handlerQueryInterfaceFn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr

func handlerQueryInterface(h uintptr, iid uintptr, out uintptr) uintptr {
	return handlerQueryInterfaceFn(ptr(h), ptr(iid), (*unsafe.Pointer)(ptr(out)))
}

var handlerReleaseFn func(unsafe.Pointer) uintptr

func handlerRelease(h uintptr) uintptr {
	return handlerReleaseFn(ptr(h))
}

// The callbacks of webview2options.go.

var notImplFn func(uintptr, uintptr) uintptr

func notImpl(this uintptr, value uintptr) uintptr {
	return notImplFn(this, value)
}

var nullStringFn func(unsafe.Pointer, *uintptr) uintptr

func nullString(o uintptr, out uintptr) uintptr {
	return nullStringFn(ptr(o), (*uintptr)(ptr(out)))
}

var webEnvironmentOptions4QueryInterfaceFn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr

func webEnvironmentOptions4QueryInterface(this uintptr, iid uintptr, out uintptr) uintptr {
	return webEnvironmentOptions4QueryInterfaceFn(ptr(this), ptr(iid), (*unsafe.Pointer)(ptr(out)))
}

var webEnvironmentOptions4AddRefFn func(unsafe.Pointer) uintptr

func webEnvironmentOptions4AddRef(this uintptr) uintptr {
	return webEnvironmentOptions4AddRefFn(ptr(this))
}

var webEnvironmentOptions4ReleaseFn func(unsafe.Pointer) uintptr

func webEnvironmentOptions4Release(this uintptr) uintptr {
	return webEnvironmentOptions4ReleaseFn(ptr(this))
}

var webEnvironmentOptions4GetCustomSchemeRegistrationsFn func(unsafe.Pointer, *uint32, *uintptr) uintptr

func webEnvironmentOptions4GetCustomSchemeRegistrations(this uintptr, count uintptr, out uintptr) uintptr {
	return webEnvironmentOptions4GetCustomSchemeRegistrationsFn(ptr(this), (*uint32)(ptr(count)), (*uintptr)(ptr(out)))
}

var webEnvironmentOptions4SetCustomSchemeRegistrationsFn func(unsafe.Pointer, uintptr, uintptr) uintptr

func webEnvironmentOptions4SetCustomSchemeRegistrations(this uintptr, count uintptr, registrations uintptr) uintptr {
	return webEnvironmentOptions4SetCustomSchemeRegistrationsFn(ptr(this), count, registrations)
}

var webEnvironmentOptionsAdditionalBrowserArgumentsFn func(unsafe.Pointer, *uintptr) uintptr

func webEnvironmentOptionsAdditionalBrowserArguments(o uintptr, out uintptr) uintptr {
	return webEnvironmentOptionsAdditionalBrowserArgumentsFn(ptr(o), (*uintptr)(ptr(out)))
}

var webEnvironmentOptionsTargetCompatibleBrowserVersionFn func(unsafe.Pointer, *uintptr) uintptr

func webEnvironmentOptionsTargetCompatibleBrowserVersion(o uintptr, out uintptr) uintptr {
	return webEnvironmentOptionsTargetCompatibleBrowserVersionFn(ptr(o), (*uintptr)(ptr(out)))
}

var webEnvironmentOptionsAllowSingleSignOnFn func(unsafe.Pointer, *int32) uintptr

func webEnvironmentOptionsAllowSingleSignOn(o uintptr, out uintptr) uintptr {
	return webEnvironmentOptionsAllowSingleSignOnFn(ptr(o), (*int32)(ptr(out)))
}

var webOptionsAddRefFn func(unsafe.Pointer) uintptr

func webOptionsAddRef(o uintptr) uintptr {
	return webOptionsAddRefFn(ptr(o))
}

var webOptionsQueryInterfaceFn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr

func webOptionsQueryInterface(o uintptr, iid uintptr, out uintptr) uintptr {
	return webOptionsQueryInterfaceFn(ptr(o), ptr(iid), (*unsafe.Pointer)(ptr(out)))
}

var webOptionsReleaseFn func(unsafe.Pointer) uintptr

func webOptionsRelease(o uintptr) uintptr {
	return webOptionsReleaseFn(ptr(o))
}

var webSchemeRegistrationQueryInterfaceFn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr

func webSchemeRegistrationQueryInterface(r uintptr, iid uintptr, out uintptr) uintptr {
	return webSchemeRegistrationQueryInterfaceFn(ptr(r), ptr(iid), (*unsafe.Pointer)(ptr(out)))
}

var webSchemeRegistrationAddRefFn func(unsafe.Pointer) uintptr

func webSchemeRegistrationAddRef(r uintptr) uintptr {
	return webSchemeRegistrationAddRefFn(ptr(r))
}

var webSchemeRegistrationReleaseFn func(unsafe.Pointer, *uintptr) uintptr

func webSchemeRegistrationRelease(r uintptr, out uintptr) uintptr {
	return webSchemeRegistrationReleaseFn(ptr(r), (*uintptr)(ptr(out)))
}

var webSchemeRegistrationSchemeNameFn func(unsafe.Pointer, *int32) uintptr

func webSchemeRegistrationSchemeName(r uintptr, out uintptr) uintptr {
	return webSchemeRegistrationSchemeNameFn(ptr(r), (*int32)(ptr(out)))
}

var webSchemeRegistrationTreatAsSecureFn func(unsafe.Pointer, *uint32, *uintptr) uintptr

func webSchemeRegistrationTreatAsSecure(r uintptr, count uintptr, out uintptr) uintptr {
	return webSchemeRegistrationTreatAsSecureFn(ptr(r), (*uint32)(ptr(count)), (*uintptr)(ptr(out)))
}

var webSchemeRegistrationGetAllowedOriginsFn func(unsafe.Pointer, uintptr, uintptr) uintptr

func webSchemeRegistrationGetAllowedOrigins(r uintptr, count uintptr, origins uintptr) uintptr {
	return webSchemeRegistrationGetAllowedOriginsFn(ptr(r), count, origins)
}

var webSchemeRegistrationSetAllowedOriginsFn func(unsafe.Pointer, *int32) uintptr

func webSchemeRegistrationSetAllowedOrigins(r uintptr, out uintptr) uintptr {
	return webSchemeRegistrationSetAllowedOriginsFn(ptr(r), (*int32)(ptr(out)))
}

var webSchemeReleaseFn func(unsafe.Pointer) uintptr

func webSchemeRelease(r uintptr) uintptr {
	return webSchemeReleaseFn(ptr(r))
}

// The callbacks of windows.go.

var wndProcFn func(uintptr, uint32, uintptr, uintptr) uintptr

func wndProc(hwnd uintptr, message uint32, wParam uintptr, lParam uintptr) uintptr {
	return wndProcFn(hwnd, message, wParam, lParam)
}

var voiceNotifyQueryInterfaceFn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr

func voiceNotifyQueryInterface(n uintptr, iid uintptr, out uintptr) uintptr {
	return voiceNotifyQueryInterfaceFn(ptr(n), ptr(iid), (*unsafe.Pointer)(ptr(out)))
}

var voiceNotifyAddRefFn func(unsafe.Pointer) uintptr

func voiceNotifyAddRef(n uintptr) uintptr {
	return voiceNotifyAddRefFn(ptr(n))
}

var voiceNotifyReleaseFn func(unsafe.Pointer) uintptr

func voiceNotifyRelease(n uintptr) uintptr {
	return voiceNotifyReleaseFn(ptr(n))
}

var voiceNotifyDeviceStateChangedFn func(unsafe.Pointer, *uint16, uint32) uintptr

func voiceNotifyDeviceStateChanged(n uintptr, id uintptr, state uintptr) uintptr {
	return voiceNotifyDeviceStateChangedFn(ptr(n), (*uint16)(ptr(id)), uint32(state))
}

var voiceNotifyDeviceAddedFn func(unsafe.Pointer, *uint16) uintptr

func voiceNotifyDeviceAdded(n uintptr, id uintptr) uintptr {
	return voiceNotifyDeviceAddedFn(ptr(n), (*uint16)(ptr(id)))
}

var voiceNotifyDeviceRemovedFn func(unsafe.Pointer, *uint16) uintptr

func voiceNotifyDeviceRemoved(n uintptr, id uintptr) uintptr {
	return voiceNotifyDeviceRemovedFn(ptr(n), (*uint16)(ptr(id)))
}

var voiceNotifyDefaultDeviceChangedFn func(unsafe.Pointer, uint32, uint32, *uint16) uintptr

func voiceNotifyDefaultDeviceChanged(n uintptr, flow uintptr, role uintptr, id uintptr) uintptr {
	return voiceNotifyDefaultDeviceChangedFn(ptr(n), uint32(flow), uint32(role), (*uint16)(ptr(id)))
}

var microphoneNotifyQueryInterfaceFn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr

func microphoneNotifyQueryInterface(n uintptr, iid uintptr, out uintptr) uintptr {
	return microphoneNotifyQueryInterfaceFn(ptr(n), ptr(iid), (*unsafe.Pointer)(ptr(out)))
}

var microphoneNotifyAddRefFn func(unsafe.Pointer) uintptr

func microphoneNotifyAddRef(n uintptr) uintptr {
	return microphoneNotifyAddRefFn(ptr(n))
}

var microphoneNotifyReleaseFn func(unsafe.Pointer) uintptr

func microphoneNotifyRelease(n uintptr) uintptr {
	return microphoneNotifyReleaseFn(ptr(n))
}

var microphoneNotifyDeviceStateChangedFn func(unsafe.Pointer, *uint16, uint32) uintptr

func microphoneNotifyDeviceStateChanged(n uintptr, id uintptr, state uintptr) uintptr {
	return microphoneNotifyDeviceStateChangedFn(ptr(n), (*uint16)(ptr(id)), uint32(state))
}

var microphoneNotifyDeviceAddedFn func(unsafe.Pointer, *uint16) uintptr

func microphoneNotifyDeviceAdded(n uintptr, id uintptr) uintptr {
	return microphoneNotifyDeviceAddedFn(ptr(n), (*uint16)(ptr(id)))
}

var microphoneNotifyDeviceRemovedFn func(unsafe.Pointer, *uint16) uintptr

func microphoneNotifyDeviceRemoved(n uintptr, id uintptr) uintptr {
	return microphoneNotifyDeviceRemovedFn(ptr(n), (*uint16)(ptr(id)))
}

var microphoneNotifyDefaultDeviceChangedFn func(unsafe.Pointer, uint32, uint32, *uint16) uintptr

func microphoneNotifyDefaultDeviceChanged(n uintptr, flow uintptr, role uintptr, id uintptr) uintptr {
	return microphoneNotifyDefaultDeviceChangedFn(ptr(n), uint32(flow), uint32(role), (*uint16)(ptr(id)))
}

var screenCaptureEventQueryInterfaceFn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr

func screenCaptureEventQueryInterface(h uintptr, iid uintptr, out uintptr) uintptr {
	return screenCaptureEventQueryInterfaceFn(ptr(h), ptr(iid), (*unsafe.Pointer)(ptr(out)))
}

var screenCaptureEventAddRefFn func(unsafe.Pointer) uintptr

func screenCaptureEventAddRef(h uintptr) uintptr {
	return screenCaptureEventAddRefFn(ptr(h))
}

var screenCaptureEventReleaseFn func(unsafe.Pointer) uintptr

func screenCaptureEventRelease(h uintptr) uintptr {
	return screenCaptureEventReleaseFn(ptr(h))
}

var screenCaptureEventInvokeFn func(unsafe.Pointer, uintptr, uintptr) uintptr

func screenCaptureEventInvoke(h uintptr, sender uintptr, args uintptr) uintptr {
	return screenCaptureEventInvokeFn(ptr(h), sender, args)
}

var screenCaptureMonitorFoundFn func(uintptr, uintptr, uintptr, uintptr) uintptr

func screenCaptureMonitorFound(monitor uintptr, dc uintptr, rect uintptr, data uintptr) uintptr {
	return screenCaptureMonitorFoundFn(monitor, dc, rect, data)
}

var screenCaptureWindowFoundFn func(uintptr, uintptr) uintptr

func screenCaptureWindowFound(hwnd uintptr, data uintptr) uintptr {
	return screenCaptureWindowFoundFn(hwnd, data)
}

var gamepadWndProcFn func(uintptr, uint32, uintptr, uintptr) uintptr

func gamepadWndProc(hwnd uintptr, msg uintptr, wParam uintptr, lParam uintptr) uintptr {
	return gamepadWndProcFn(hwnd, uint32(msg), wParam, lParam)
}

var nativeExtLogFn func(uintptr, uintptr, uintptr, uintptr) uintptr

func nativeExtLog(host uintptr, level uintptr, msg uintptr, n uintptr) uintptr {
	return nativeExtLogFn(host, level, msg, n)
}

var nativeExtPostEngineFn func(uintptr, uintptr, uintptr, uintptr) uintptr

func nativeExtPostEngine(host uintptr, task uintptr, data uintptr, outID uintptr) uintptr {
	return nativeExtPostEngineFn(host, task, data, outID)
}

var nativeExtCancelTaskFn func(uintptr, uintptr) uintptr

func nativeExtCancelTask(host uintptr, id uintptr) uintptr {
	return nativeExtCancelTaskFn(host, id)
}

var nativeExtInvokeHostFn func(uintptr, uintptr) uintptr

func nativeExtInvokeHost(host uintptr, request uintptr) uintptr {
	return nativeExtInvokeHostFn(host, request)
}

var nativeExtCreateResourceFn func(uintptr, uintptr, uintptr, uintptr, uintptr) uintptr

func nativeExtCreateResource(host uintptr, kind uintptr, release uintptr, data uintptr, outHandle uintptr) uintptr {
	return nativeExtCreateResourceFn(host, kind, release, data, outHandle)
}

var nativeExtReleaseHandleFn func(uintptr, uintptr) uintptr

func nativeExtReleaseHandle(host uintptr, handle uintptr) uintptr {
	return nativeExtReleaseHandleFn(host, handle)
}
