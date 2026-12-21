//go:build windows && (amd64 || arm64)

package ffi

import (
	"unsafe"
)

// The callbacks of audiomono.go.

//c0:callback target=monoTransformQueryInterface
type monoTransformQueryInterfaceCB func(t uintptr, iid uintptr, out uintptr) uintptr

// MonoTransformQueryInterface makes fn what its callback calls and returns the callback's address.
func MonoTransformQueryInterface(fn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr) uintptr {
	monoTransformQueryInterfaceFn = fn
	return monoTransformQueryInterfaceCBAddr()
}

//c0:callback target=monoTransformGetInputStreamAttributes
type monoTransformGetInputStreamAttributesCB func(this uintptr, dwInputStreamID uintptr, pAttributes uintptr) uintptr

// MonoTransformGetInputStreamAttributes makes fn what its callback calls and returns the callback's address.
func MonoTransformGetInputStreamAttributes(fn func(unsafe.Pointer, uintptr, uintptr) uintptr) uintptr {
	monoTransformGetInputStreamAttributesFn = fn
	return monoTransformGetInputStreamAttributesCBAddr()
}

//c0:callback target=monoTransformGetOutputStreamAttributes
type monoTransformGetOutputStreamAttributesCB func(this uintptr, dwOutputStreamID uintptr, pAttributes uintptr) uintptr

// MonoTransformGetOutputStreamAttributes makes fn what its callback calls and returns the callback's address.
func MonoTransformGetOutputStreamAttributes(fn func(unsafe.Pointer, uintptr, uintptr) uintptr) uintptr {
	monoTransformGetOutputStreamAttributesFn = fn
	return monoTransformGetOutputStreamAttributesCBAddr()
}

//c0:callback target=monoTransformDeleteInputStream
type monoTransformDeleteInputStreamCB func(this uintptr, dwStreamID uintptr) uintptr

// MonoTransformDeleteInputStream makes fn what its callback calls and returns the callback's address.
func MonoTransformDeleteInputStream(fn func(unsafe.Pointer, uintptr) uintptr) uintptr {
	monoTransformDeleteInputStreamFn = fn
	return monoTransformDeleteInputStreamCBAddr()
}

//c0:callback target=monoTransformAddInputStreams
type monoTransformAddInputStreamsCB func(this uintptr, cStreams uintptr, adwStreamIDs uintptr) uintptr

// MonoTransformAddInputStreams makes fn what its callback calls and returns the callback's address.
func MonoTransformAddInputStreams(fn func(unsafe.Pointer, uintptr, uintptr) uintptr) uintptr {
	monoTransformAddInputStreamsFn = fn
	return monoTransformAddInputStreamsCBAddr()
}

//c0:callback target=monoTransformGetInputAvailableType
type monoTransformGetInputAvailableTypeCB func(t uintptr, id uint32, index uint32, out uintptr) uintptr

// MonoTransformGetInputAvailableType makes fn what its callback calls and returns the callback's address.
func MonoTransformGetInputAvailableType(fn func(unsafe.Pointer, uint32, uint32, unsafe.Pointer) uintptr) uintptr {
	monoTransformGetInputAvailableTypeFn = fn
	return monoTransformGetInputAvailableTypeCBAddr()
}

//c0:callback target=monoTransformGetOutputAvailableType
type monoTransformGetOutputAvailableTypeCB func(t uintptr, id uint32, index uint32, out uintptr) uintptr

// MonoTransformGetOutputAvailableType makes fn what its callback calls and returns the callback's address.
func MonoTransformGetOutputAvailableType(fn func(unsafe.Pointer, uint32, uint32, unsafe.Pointer) uintptr) uintptr {
	monoTransformGetOutputAvailableTypeFn = fn
	return monoTransformGetOutputAvailableTypeCBAddr()
}

//c0:callback target=monoTransformSetInputType
type monoTransformSetInputTypeCB func(t uintptr, id uint32, mt uintptr, flags uint32) uintptr

// MonoTransformSetInputType makes fn what its callback calls and returns the callback's address.
func MonoTransformSetInputType(fn func(unsafe.Pointer, uint32, unsafe.Pointer, uint32) uintptr) uintptr {
	monoTransformSetInputTypeFn = fn
	return monoTransformSetInputTypeCBAddr()
}

//c0:callback target=monoTransformSetOutputType
type monoTransformSetOutputTypeCB func(t uintptr, id uint32, mt uintptr, flags uint32) uintptr

// MonoTransformSetOutputType makes fn what its callback calls and returns the callback's address.
func MonoTransformSetOutputType(fn func(unsafe.Pointer, uint32, unsafe.Pointer, uint32) uintptr) uintptr {
	monoTransformSetOutputTypeFn = fn
	return monoTransformSetOutputTypeCBAddr()
}

//c0:callback target=monoTransformGetInputCurrentType
type monoTransformGetInputCurrentTypeCB func(t uintptr, id uint32, out uintptr) uintptr

// MonoTransformGetInputCurrentType makes fn what its callback calls and returns the callback's address.
func MonoTransformGetInputCurrentType(fn func(unsafe.Pointer, uint32, unsafe.Pointer) uintptr) uintptr {
	monoTransformGetInputCurrentTypeFn = fn
	return monoTransformGetInputCurrentTypeCBAddr()
}

//c0:callback target=monoTransformGetOutputCurrentType
type monoTransformGetOutputCurrentTypeCB func(t uintptr, id uint32, out uintptr) uintptr

// MonoTransformGetOutputCurrentType makes fn what its callback calls and returns the callback's address.
func MonoTransformGetOutputCurrentType(fn func(unsafe.Pointer, uint32, unsafe.Pointer) uintptr) uintptr {
	monoTransformGetOutputCurrentTypeFn = fn
	return monoTransformGetOutputCurrentTypeCBAddr()
}

//c0:callback target=monoTransformAddRef
type monoTransformAddRefCB func(t uintptr) uintptr

// MonoTransformAddRef makes fn what its callback calls and returns the callback's address.
func MonoTransformAddRef(fn func(unsafe.Pointer) uintptr) uintptr {
	monoTransformAddRefFn = fn
	return monoTransformAddRefCBAddr()
}

//c0:callback target=monoTransformGetInputStatus
type monoTransformGetInputStatusCB func(t uintptr, id uint32, status uintptr) uintptr

// MonoTransformGetInputStatus makes fn what its callback calls and returns the callback's address.
func MonoTransformGetInputStatus(fn func(unsafe.Pointer, uint32, *uint32) uintptr) uintptr {
	monoTransformGetInputStatusFn = fn
	return monoTransformGetInputStatusCBAddr()
}

//c0:callback target=monoTransformGetOutputStatus
type monoTransformGetOutputStatusCB func(t uintptr, status uintptr) uintptr

// MonoTransformGetOutputStatus makes fn what its callback calls and returns the callback's address.
func MonoTransformGetOutputStatus(fn func(unsafe.Pointer, *uint32) uintptr) uintptr {
	monoTransformGetOutputStatusFn = fn
	return monoTransformGetOutputStatusCBAddr()
}

//c0:callback target=monoTransformProcessEvent
type monoTransformProcessEventCB func(this uintptr, dwInputStreamID uintptr, pEvent uintptr) uintptr

// MonoTransformProcessEvent makes fn what its callback calls and returns the callback's address.
func MonoTransformProcessEvent(fn func(unsafe.Pointer, uintptr, uintptr) uintptr) uintptr {
	monoTransformProcessEventFn = fn
	return monoTransformProcessEventCBAddr()
}

//c0:callback target=monoTransformProcessMessage
type monoTransformProcessMessageCB func(t uintptr, message uintptr, ulParam uintptr) uintptr

// MonoTransformProcessMessage makes fn what its callback calls and returns the callback's address.
func MonoTransformProcessMessage(fn func(unsafe.Pointer, uintptr, uintptr) uintptr) uintptr {
	monoTransformProcessMessageFn = fn
	return monoTransformProcessMessageCBAddr()
}

//c0:callback target=monoTransformProcessInput
type monoTransformProcessInputCB func(t uintptr, id uint32, sample uintptr, dwFlags uint32) uintptr

// MonoTransformProcessInput makes fn what its callback calls and returns the callback's address.
func MonoTransformProcessInput(fn func(unsafe.Pointer, uint32, unsafe.Pointer, uint32) uintptr) uintptr {
	monoTransformProcessInputFn = fn
	return monoTransformProcessInputCBAddr()
}

//c0:callback target=monoTransformProcessOutput
type monoTransformProcessOutputCB func(t uintptr, dwFlags uint32, count uint32, buffers uintptr, status uintptr) uintptr

// MonoTransformProcessOutput makes fn what its callback calls and returns the callback's address.
func MonoTransformProcessOutput(fn func(unsafe.Pointer, uint32, uint32, unsafe.Pointer, *uint32) uintptr) uintptr {
	monoTransformProcessOutputFn = fn
	return monoTransformProcessOutputCBAddr()
}

//c0:callback target=monoTransformRelease
type monoTransformReleaseCB func(t uintptr) uintptr

// MonoTransformRelease makes fn what its callback calls and returns the callback's address.
func MonoTransformRelease(fn func(unsafe.Pointer) uintptr) uintptr {
	monoTransformReleaseFn = fn
	return monoTransformReleaseCBAddr()
}

//c0:callback target=monoTransformGetStreamLimits
type monoTransformGetStreamLimitsCB func(this uintptr, inMin uintptr, inMax uintptr, outMin uintptr, outMax uintptr) uintptr

// MonoTransformGetStreamLimits makes fn what its callback calls and returns the callback's address.
func MonoTransformGetStreamLimits(fn func(unsafe.Pointer, *uint32, *uint32, *uint32, *uint32) uintptr) uintptr {
	monoTransformGetStreamLimitsFn = fn
	return monoTransformGetStreamLimitsCBAddr()
}

//c0:callback target=monoTransformGetStreamCount
type monoTransformGetStreamCountCB func(this uintptr, in uintptr, out uintptr) uintptr

// MonoTransformGetStreamCount makes fn what its callback calls and returns the callback's address.
func MonoTransformGetStreamCount(fn func(unsafe.Pointer, *uint32, *uint32) uintptr) uintptr {
	monoTransformGetStreamCountFn = fn
	return monoTransformGetStreamCountCBAddr()
}

//c0:callback target=monoTransformGetStreamIDs
type monoTransformGetStreamIDsCB func(this uintptr, dwInputIDArraySize uintptr, pdwInputIDs uintptr, dwOutputIDArraySize uintptr, pdwOutputIDs uintptr) uintptr

// MonoTransformGetStreamIDs makes fn what its callback calls and returns the callback's address.
func MonoTransformGetStreamIDs(fn func(unsafe.Pointer, uintptr, uintptr, uintptr, uintptr) uintptr) uintptr {
	monoTransformGetStreamIDsFn = fn
	return monoTransformGetStreamIDsCBAddr()
}

//c0:callback target=monoTransformGetInputStreamInfo
type monoTransformGetInputStreamInfoCB func(this uintptr, id uint32, info uintptr) uintptr

// MonoTransformGetInputStreamInfo makes fn what its callback calls and returns the callback's address.
func MonoTransformGetInputStreamInfo(fn func(unsafe.Pointer, uint32, unsafe.Pointer) uintptr) uintptr {
	monoTransformGetInputStreamInfoFn = fn
	return monoTransformGetInputStreamInfoCBAddr()
}

//c0:callback target=monoTransformGetOutputStreamInfo
type monoTransformGetOutputStreamInfoCB func(this uintptr, id uint32, info uintptr) uintptr

// MonoTransformGetOutputStreamInfo makes fn what its callback calls and returns the callback's address.
func MonoTransformGetOutputStreamInfo(fn func(unsafe.Pointer, uint32, unsafe.Pointer) uintptr) uintptr {
	monoTransformGetOutputStreamInfoFn = fn
	return monoTransformGetOutputStreamInfoCBAddr()
}

//c0:callback target=monoTransformGetAttributes
type monoTransformGetAttributesCB func(this uintptr, pAttributes uintptr) uintptr

// MonoTransformGetAttributes makes fn what its callback calls and returns the callback's address.
func MonoTransformGetAttributes(fn func(unsafe.Pointer, uintptr) uintptr) uintptr {
	monoTransformGetAttributesFn = fn
	return monoTransformGetAttributesCBAddr()
}

// The callbacks of audiomono_64.go.

// The callbacks of audiooutput.go.

//c0:callback target=wasapiNotifyAddRef
type wasapiNotifyAddRefCB func(n uintptr) uintptr

// WasapiNotifyAddRef makes fn what its callback calls and returns the callback's address.
func WasapiNotifyAddRef(fn func(unsafe.Pointer) uintptr) uintptr {
	wasapiNotifyAddRefFn = fn
	return wasapiNotifyAddRefCBAddr()
}

//c0:callback target=wasapiNotifyDefaultDeviceChanged
type wasapiNotifyDefaultDeviceChangedCB func(n uintptr, flow uintptr, role uintptr, deviceID uintptr) uintptr

// WasapiNotifyDefaultDeviceChanged makes fn what its callback calls and returns the callback's address.
func WasapiNotifyDefaultDeviceChanged(fn func(unsafe.Pointer, uintptr, uintptr, *uint16) uintptr) uintptr {
	wasapiNotifyDefaultDeviceChangedFn = fn
	return wasapiNotifyDefaultDeviceChangedCBAddr()
}

//c0:callback target=wasapiNotifyDeviceAdded
type wasapiNotifyDeviceAddedCB func(n uintptr, pwstrDeviceId uintptr) uintptr

// WasapiNotifyDeviceAdded makes fn what its callback calls and returns the callback's address.
func WasapiNotifyDeviceAdded(fn func(unsafe.Pointer, *uint16) uintptr) uintptr {
	wasapiNotifyDeviceAddedFn = fn
	return wasapiNotifyDeviceAddedCBAddr()
}

//c0:callback target=wasapiNotifyDeviceRemoved
type wasapiNotifyDeviceRemovedCB func(n uintptr, deviceID uintptr) uintptr

// WasapiNotifyDeviceRemoved makes fn what its callback calls and returns the callback's address.
func WasapiNotifyDeviceRemoved(fn func(unsafe.Pointer, *uint16) uintptr) uintptr {
	wasapiNotifyDeviceRemovedFn = fn
	return wasapiNotifyDeviceRemovedCBAddr()
}

//c0:callback target=wasapiNotifyDeviceStateChanged
type wasapiNotifyDeviceStateChangedCB func(n uintptr, deviceID uintptr, newState uintptr) uintptr

// WasapiNotifyDeviceStateChanged makes fn what its callback calls and returns the callback's address.
func WasapiNotifyDeviceStateChanged(fn func(unsafe.Pointer, *uint16, uintptr) uintptr) uintptr {
	wasapiNotifyDeviceStateChangedFn = fn
	return wasapiNotifyDeviceStateChangedCBAddr()
}

//c0:callback target=wasapiNotifyQueryInterface
type wasapiNotifyQueryInterfaceCB func(n uintptr, iid uintptr, out uintptr) uintptr

// WasapiNotifyQueryInterface makes fn what its callback calls and returns the callback's address.
func WasapiNotifyQueryInterface(fn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr) uintptr {
	wasapiNotifyQueryInterfaceFn = fn
	return wasapiNotifyQueryInterfaceCBAddr()
}

//c0:callback target=wasapiNotifyRelease
type wasapiNotifyReleaseCB func(n uintptr) uintptr

// WasapiNotifyRelease makes fn what its callback calls and returns the callback's address.
func WasapiNotifyRelease(fn func(unsafe.Pointer) uintptr) uintptr {
	wasapiNotifyReleaseFn = fn
	return wasapiNotifyReleaseCBAddr()
}

// The callbacks of audiooutput_notify_64.go.

// The callbacks of crashreport.go.

//c0:callback target=unhandledExceptionFilter
type unhandledExceptionFilterCB func(p uintptr) uintptr

// UnhandledExceptionFilter makes fn what its callback calls and returns the callback's address.
func UnhandledExceptionFilter(fn func(unsafe.Pointer) uintptr) uintptr {
	unhandledExceptionFilterFn = fn
	return unhandledExceptionFilterCBAddr()
}

// The callbacks of discovery.go.

//c0:callback target=dnsBrowseCompleted
type dnsBrowseCompletedCB func(status uint32, token uintptr, records uintptr) uintptr

// DnsBrowseCompleted makes fn what its callback calls and returns the callback's address.
func DnsBrowseCompleted(fn func(uint32, uintptr, unsafe.Pointer) uintptr) uintptr {
	dnsBrowseCompletedFn = fn
	return dnsBrowseCompletedCBAddr()
}

//c0:callback target=dnsRegisterCompleted
type dnsRegisterCompletedCB func(status uint32, token uintptr, instance uintptr) uintptr

// DnsRegisterCompleted makes fn what its callback calls and returns the callback's address.
func DnsRegisterCompleted(fn func(uint32, uintptr, unsafe.Pointer) uintptr) uintptr {
	dnsRegisterCompletedFn = fn
	return dnsRegisterCompletedCBAddr()
}

//c0:callback target=dnsResolveCompleted
type dnsResolveCompletedCB func(status uint32, token uintptr, instance uintptr) uintptr

// DnsResolveCompleted makes fn what its callback calls and returns the callback's address.
func DnsResolveCompleted(fn func(uint32, uintptr, unsafe.Pointer) uintptr) uintptr {
	dnsResolveCompletedFn = fn
	return dnsResolveCompletedCBAddr()
}

// The callbacks of drop_64.go.

//c0:callback target=dropAddRef
type dropAddRefCB func(t uintptr) uintptr

// DropAddRef makes fn what its callback calls and returns the callback's address.
func DropAddRef(fn func(unsafe.Pointer) uintptr) uintptr {
	dropAddRefFn = fn
	return dropAddRefCBAddr()
}

//c0:callback target=dropLeave
type dropLeaveCB func(t uintptr) uintptr

// DropLeave makes fn what its callback calls and returns the callback's address.
func DropLeave(fn func(unsafe.Pointer) uintptr) uintptr {
	dropLeaveFn = fn
	return dropLeaveCBAddr()
}

//c0:callback target=dropQueryInterface
type dropQueryInterfaceCB func(t uintptr, iid uintptr, out uintptr) uintptr

// DropQueryInterface makes fn what its callback calls and returns the callback's address.
func DropQueryInterface(fn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr) uintptr {
	dropQueryInterfaceFn = fn
	return dropQueryInterfaceCBAddr()
}

//c0:callback target=dropRelease
type dropReleaseCB func(t uintptr) uintptr

// DropRelease makes fn what its callback calls and returns the callback's address.
func DropRelease(fn func(unsafe.Pointer) uintptr) uintptr {
	dropReleaseFn = fn
	return dropReleaseCBAddr()
}

// The callbacks of embedded_lifecycle_windows.go.

//c0:callback target=rootSubclassProc
type rootSubclassProcCB func(hwnd uintptr, message uintptr, wParam uintptr, lParam uintptr, uIdSubclass uintptr, dwRefData uintptr) uintptr

// RootSubclassProc makes fn what its callback calls and returns the callback's address.
func RootSubclassProc(fn func(uintptr, uintptr, uintptr, uintptr, uintptr, uintptr) uintptr) uintptr {
	rootSubclassProcFn = fn
	return rootSubclassProcCBAddr()
}

// The callbacks of env.go.

//c0:callback target=monitorFound
type monitorFoundCB func(monitor uintptr, hdcMonitor uintptr, lprcMonitor uintptr, dwData uintptr) uintptr

// MonitorFound makes fn what its callback calls and returns the callback's address.
func MonitorFound(fn func(uintptr, uintptr, uintptr, uintptr) uintptr) uintptr {
	monitorFoundFn = fn
	return monitorFoundCBAddr()
}

// The callbacks of eyedropper.go.

//c0:callback target=colorPickerWndProc
type colorPickerWndProcCB func(hwnd uintptr, message uint32, wParam uintptr, lParam uintptr) uintptr

// ColorPickerWndProc makes fn what its callback calls and returns the callback's address.
func ColorPickerWndProc(fn func(uintptr, uint32, uintptr, uintptr) uintptr) uintptr {
	colorPickerWndProcFn = fn
	return colorPickerWndProcCBAddr()
}

// The callbacks of frontmost.go.

//c0:callback target=frontmostChanged
type frontmostChangedCB func(hWinEventHook uintptr, event uintptr, hwnd uintptr, object uintptr, idChild uintptr, idEventThread uintptr, dwmsEventTime uintptr) uintptr

// FrontmostChanged makes fn what its callback calls and returns the callback's address.
func FrontmostChanged(fn func(uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr) uintptr) uintptr {
	frontmostChangedFn = fn
	return frontmostChangedCBAddr()
}

// The callbacks of frontmost_identity.go.

//c0:callback target=frontmostFrameChild
type frontmostFrameChildCB func(hwnd uintptr, data uintptr) uintptr

// FrontmostFrameChild makes fn what its callback calls and returns the callback's address.
func FrontmostFrameChild(fn func(uintptr, unsafe.Pointer) uintptr) uintptr {
	frontmostFrameChildFn = fn
	return frontmostFrameChildCBAddr()
}

// The callbacks of network.go.

//c0:callback target=networkInterfaceChanged
type networkInterfaceChangedCB func(id uintptr, row uintptr, notificationType uintptr) uintptr

// NetworkInterfaceChanged makes fn what its callback calls and returns the callback's address.
func NetworkInterfaceChanged(fn func(uintptr, uintptr, uintptr) uintptr) uintptr {
	networkInterfaceChangedFn = fn
	return networkInterfaceChangedCBAddr()
}

// The callbacks of outline_x86.go.

//c0:callback target=outlinerAddRef
type outlinerAddRefCB func(this uintptr) uintptr

// OutlinerAddRef makes fn what its callback calls and returns the callback's address.
func OutlinerAddRef(fn func(unsafe.Pointer) uintptr) uintptr {
	outlinerAddRefFn = fn
	return outlinerAddRefCBAddr()
}

//c0:callback target=outlinerPixelsPerDip
type outlinerPixelsPerDipCB func(this uintptr, clientDrawingContext uintptr, ppd uintptr) uintptr

// OutlinerPixelsPerDip makes fn what its callback calls and returns the callback's address.
func OutlinerPixelsPerDip(fn func(unsafe.Pointer, uintptr, *float32) uintptr) uintptr {
	outlinerPixelsPerDipFn = fn
	return outlinerPixelsPerDipCBAddr()
}

//c0:callback target=outlinerQueryInterface
type outlinerQueryInterfaceCB func(o uintptr, iid uintptr, out uintptr) uintptr

// OutlinerQueryInterface makes fn what its callback calls and returns the callback's address.
func OutlinerQueryInterface(fn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr) uintptr {
	outlinerQueryInterfaceFn = fn
	return outlinerQueryInterfaceCBAddr()
}

//c0:callback target=outlinerRelease
type outlinerReleaseCB func(this uintptr) uintptr

// OutlinerRelease makes fn what its callback calls and returns the callback's address.
func OutlinerRelease(fn func(unsafe.Pointer) uintptr) uintptr {
	outlinerReleaseFn = fn
	return outlinerReleaseCBAddr()
}

//c0:callback target=outlinerSnapping
type outlinerSnappingCB func(this uintptr, clientDrawingContext uintptr, disabled uintptr) uintptr

// OutlinerSnapping makes fn what its callback calls and returns the callback's address.
func OutlinerSnapping(fn func(unsafe.Pointer, uintptr, *int32) uintptr) uintptr {
	outlinerSnappingFn = fn
	return outlinerSnappingCBAddr()
}

//c0:callback target=outlinerTransform
type outlinerTransformCB func(this uintptr, clientDrawingContext uintptr, m uintptr) uintptr

// OutlinerTransform makes fn what its callback calls and returns the callback's address.
func OutlinerTransform(fn func(unsafe.Pointer, uintptr, unsafe.Pointer) uintptr) uintptr {
	outlinerTransformFn = fn
	return outlinerTransformCBAddr()
}

// The callbacks of overlaypopup.go.

//c0:callback target=popupProc
type popupProcCB func(hwnd uintptr, message uint32, wParam uintptr, lParam uintptr) uintptr

// PopupProc makes fn what its callback calls and returns the callback's address.
func PopupProc(fn func(uintptr, uint32, uintptr, uintptr) uintptr) uintptr {
	popupProcFn = fn
	return popupProcCBAddr()
}

// The callbacks of pointerwatch.go.

//c0:callback target=winPointerHookProc
type winPointerHookProcCB func(nCode int32, wParam uintptr, lParam uintptr) uintptr

// WinPointerHookProc makes fn what its callback calls and returns the callback's address.
func WinPointerHookProc(fn func(int32, uintptr, uintptr) uintptr) uintptr {
	winPointerHookProcFn = fn
	return winPointerHookProcCBAddr()
}

// The callbacks of quicklook.go.

//c0:callback target=previewWindowProc
type previewWindowProcCB func(hwnd uintptr, message uint32, wParam uintptr, lParam uintptr) uintptr

// PreviewWindowProc makes fn what its callback calls and returns the callback's address.
func PreviewWindowProc(fn func(uintptr, uint32, uintptr, uintptr) uintptr) uintptr {
	previewWindowProcFn = fn
	return previewWindowProcCBAddr()
}

// The callbacks of quicklook_frame.go.

//c0:callback target=previewFrameAddRef
type previewFrameAddRefCB func(f uintptr) uintptr

// PreviewFrameAddRef makes fn what its callback calls and returns the callback's address.
func PreviewFrameAddRef(fn func(unsafe.Pointer) uintptr) uintptr {
	previewFrameAddRefFn = fn
	return previewFrameAddRefCBAddr()
}

//c0:callback target=previewFrameContext
type previewFrameContextCB func(f uintptr, info uintptr) uintptr

// PreviewFrameContext makes fn what its callback calls and returns the callback's address.
func PreviewFrameContext(fn func(unsafe.Pointer, unsafe.Pointer) uintptr) uintptr {
	previewFrameContextFn = fn
	return previewFrameContextCBAddr()
}

//c0:callback target=previewFrameQuery
type previewFrameQueryCB func(f uintptr, iid uintptr, out uintptr) uintptr

// PreviewFrameQuery makes fn what its callback calls and returns the callback's address.
func PreviewFrameQuery(fn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr) uintptr {
	previewFrameQueryFn = fn
	return previewFrameQueryCBAddr()
}

//c0:callback target=previewFrameRelease
type previewFrameReleaseCB func(f uintptr) uintptr

// PreviewFrameRelease makes fn what its callback calls and returns the callback's address.
func PreviewFrameRelease(fn func(unsafe.Pointer) uintptr) uintptr {
	previewFrameReleaseFn = fn
	return previewFrameReleaseCBAddr()
}

//c0:callback target=previewFrameTranslate
type previewFrameTranslateCB func(f uintptr, m uintptr) uintptr

// PreviewFrameTranslate makes fn what its callback calls and returns the callback's address.
func PreviewFrameTranslate(fn func(unsafe.Pointer, unsafe.Pointer) uintptr) uintptr {
	previewFrameTranslateFn = fn
	return previewFrameTranslateCBAddr()
}

// The callbacks of richedit.go.

//c0:callback target=reHostAddRef
type reHostAddRefCB func(h uintptr) uintptr

// ReHostAddRef makes fn what its callback calls and returns the callback's address.
func ReHostAddRef(fn func(unsafe.Pointer) uintptr) uintptr {
	reHostAddRefFn = fn
	return reHostAddRefCBAddr()
}

//c0:callback target=reHostOnTxCharFormatChange
type reHostOnTxCharFormatChangeCB func(h uintptr, pCF uintptr) uintptr

// ReHostOnTxCharFormatChange makes fn what its callback calls and returns the callback's address.
func ReHostOnTxCharFormatChange(fn func(unsafe.Pointer, unsafe.Pointer) uintptr) uintptr {
	reHostOnTxCharFormatChangeFn = fn
	return reHostOnTxCharFormatChangeCBAddr()
}

//c0:callback target=reHostOnTxParaFormatChange
type reHostOnTxParaFormatChangeCB func(h uintptr, pPF uintptr) uintptr

// ReHostOnTxParaFormatChange makes fn what its callback calls and returns the callback's address.
func ReHostOnTxParaFormatChange(fn func(unsafe.Pointer, unsafe.Pointer) uintptr) uintptr {
	reHostOnTxParaFormatChangeFn = fn
	return reHostOnTxParaFormatChangeCBAddr()
}

//c0:callback target=reHostQueryInterface
type reHostQueryInterfaceCB func(h uintptr, iid uintptr, out uintptr) uintptr

// ReHostQueryInterface makes fn what its callback calls and returns the callback's address.
func ReHostQueryInterface(fn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr) uintptr {
	reHostQueryInterfaceFn = fn
	return reHostQueryInterfaceCBAddr()
}

//c0:callback target=reHostRelease
type reHostReleaseCB func(h uintptr) uintptr

// ReHostRelease makes fn what its callback calls and returns the callback's address.
func ReHostRelease(fn func(unsafe.Pointer) uintptr) uintptr {
	reHostReleaseFn = fn
	return reHostReleaseCBAddr()
}

//c0:callback target=reHostTxActivate
type reHostTxActivateCB func(h uintptr, plOldState uintptr) uintptr

// ReHostTxActivate makes fn what its callback calls and returns the callback's address.
func ReHostTxActivate(fn func(unsafe.Pointer, *int32) uintptr) uintptr {
	reHostTxActivateFn = fn
	return reHostTxActivateCBAddr()
}

//c0:callback target=reHostTxClientToScreen
type reHostTxClientToScreenCB func(h uintptr, lppt uintptr) uintptr

// ReHostTxClientToScreen makes fn what its callback calls and returns the callback's address.
func ReHostTxClientToScreen(fn func(unsafe.Pointer, unsafe.Pointer) uintptr) uintptr {
	reHostTxClientToScreenFn = fn
	return reHostTxClientToScreenCBAddr()
}

//c0:callback target=reHostTxCreateCaret
type reHostTxCreateCaretCB func(h uintptr, hbmp uintptr, xWidth uintptr, yHeight uintptr) uintptr

// ReHostTxCreateCaret makes fn what its callback calls and returns the callback's address.
func ReHostTxCreateCaret(fn func(unsafe.Pointer, uintptr, uintptr, uintptr) uintptr) uintptr {
	reHostTxCreateCaretFn = fn
	return reHostTxCreateCaretCBAddr()
}

//c0:callback target=reHostTxDeactivate
type reHostTxDeactivateCB func(h uintptr, lNewState uintptr) uintptr

// ReHostTxDeactivate makes fn what its callback calls and returns the callback's address.
func ReHostTxDeactivate(fn func(unsafe.Pointer, uintptr) uintptr) uintptr {
	reHostTxDeactivateFn = fn
	return reHostTxDeactivateCBAddr()
}

//c0:callback target=reHostTxDestroyCaret
type reHostTxDestroyCaretCB func(h uintptr) uintptr

// ReHostTxDestroyCaret makes fn what its callback calls and returns the callback's address.
func ReHostTxDestroyCaret(fn func(unsafe.Pointer) uintptr) uintptr {
	reHostTxDestroyCaretFn = fn
	return reHostTxDestroyCaretCBAddr()
}

//c0:callback target=reHostTxEnableScrollBar
type reHostTxEnableScrollBarCB func(h uintptr, fuSBFlags uintptr, fuArrowFlags uintptr) uintptr

// ReHostTxEnableScrollBar makes fn what its callback calls and returns the callback's address.
func ReHostTxEnableScrollBar(fn func(unsafe.Pointer, uintptr, uintptr) uintptr) uintptr {
	reHostTxEnableScrollBarFn = fn
	return reHostTxEnableScrollBarCBAddr()
}

//c0:callback target=reHostTxFreeTextServicesNotification
type reHostTxFreeTextServicesNotificationCB func(h uintptr) uintptr

// ReHostTxFreeTextServicesNotification makes fn what its callback calls and returns the callback's address.
func ReHostTxFreeTextServicesNotification(fn func(unsafe.Pointer) uintptr) uintptr {
	reHostTxFreeTextServicesNotificationFn = fn
	return reHostTxFreeTextServicesNotificationCBAddr()
}

//c0:callback target=reHostTxGetAcceleratorPos
type reHostTxGetAcceleratorPosCB func(h uintptr, pcp uintptr) uintptr

// ReHostTxGetAcceleratorPos makes fn what its callback calls and returns the callback's address.
func ReHostTxGetAcceleratorPos(fn func(unsafe.Pointer, *int32) uintptr) uintptr {
	reHostTxGetAcceleratorPosFn = fn
	return reHostTxGetAcceleratorPosCBAddr()
}

//c0:callback target=reHostTxGetBackStyle
type reHostTxGetBackStyleCB func(h uintptr, pstyle uintptr) uintptr

// ReHostTxGetBackStyle makes fn what its callback calls and returns the callback's address.
func ReHostTxGetBackStyle(fn func(unsafe.Pointer, *uint32) uintptr) uintptr {
	reHostTxGetBackStyleFn = fn
	return reHostTxGetBackStyleCBAddr()
}

//c0:callback target=reHostTxGetCharFormat
type reHostTxGetCharFormatCB func(h uintptr, ppCF uintptr) uintptr

// ReHostTxGetCharFormat makes fn what its callback calls and returns the callback's address.
func ReHostTxGetCharFormat(fn func(unsafe.Pointer, unsafe.Pointer) uintptr) uintptr {
	reHostTxGetCharFormatFn = fn
	return reHostTxGetCharFormatCBAddr()
}

//c0:callback target=reHostTxGetClientRect
type reHostTxGetClientRectCB func(h uintptr, prc uintptr) uintptr

// ReHostTxGetClientRect makes fn what its callback calls and returns the callback's address.
func ReHostTxGetClientRect(fn func(unsafe.Pointer, unsafe.Pointer) uintptr) uintptr {
	reHostTxGetClientRectFn = fn
	return reHostTxGetClientRectCBAddr()
}

//c0:callback target=reHostTxGetDC
type reHostTxGetDCCB func(h uintptr) uintptr

// ReHostTxGetDC makes fn what its callback calls and returns the callback's address.
func ReHostTxGetDC(fn func(unsafe.Pointer) uintptr) uintptr {
	reHostTxGetDCFn = fn
	return reHostTxGetDCCBAddr()
}

//c0:callback target=reHostTxGetEastAsianFlags
type reHostTxGetEastAsianFlagsCB func(h uintptr, pFlags uintptr) uintptr

// ReHostTxGetEastAsianFlags makes fn what its callback calls and returns the callback's address.
func ReHostTxGetEastAsianFlags(fn func(unsafe.Pointer, *int32) uintptr) uintptr {
	reHostTxGetEastAsianFlagsFn = fn
	return reHostTxGetEastAsianFlagsCBAddr()
}

//c0:callback target=reHostTxGetEditStyle
type reHostTxGetEditStyleCB func(h uintptr, dwItem uintptr, pdwData uintptr) uintptr

// ReHostTxGetEditStyle makes fn what its callback calls and returns the callback's address.
func ReHostTxGetEditStyle(fn func(unsafe.Pointer, uintptr, *uint32) uintptr) uintptr {
	reHostTxGetEditStyleFn = fn
	return reHostTxGetEditStyleCBAddr()
}

//c0:callback target=reHostTxGetExtent
type reHostTxGetExtentCB func(h uintptr, lpExtent uintptr) uintptr

// ReHostTxGetExtent makes fn what its callback calls and returns the callback's address.
func ReHostTxGetExtent(fn func(unsafe.Pointer, unsafe.Pointer) uintptr) uintptr {
	reHostTxGetExtentFn = fn
	return reHostTxGetExtentCBAddr()
}

//c0:callback target=reHostTxGetHorzExtent
type reHostTxGetHorzExtentCB func(h uintptr, plHorzExtent uintptr) uintptr

// ReHostTxGetHorzExtent makes fn what its callback calls and returns the callback's address.
func ReHostTxGetHorzExtent(fn func(unsafe.Pointer, *int32) uintptr) uintptr {
	reHostTxGetHorzExtentFn = fn
	return reHostTxGetHorzExtentCBAddr()
}

//c0:callback target=reHostTxGetMaxLength
type reHostTxGetMaxLengthCB func(h uintptr, plength uintptr) uintptr

// ReHostTxGetMaxLength makes fn what its callback calls and returns the callback's address.
func ReHostTxGetMaxLength(fn func(unsafe.Pointer, *uint32) uintptr) uintptr {
	reHostTxGetMaxLengthFn = fn
	return reHostTxGetMaxLengthCBAddr()
}

//c0:callback target=reHostTxGetPalette
type reHostTxGetPaletteCB func(h uintptr) uintptr

// ReHostTxGetPalette makes fn what its callback calls and returns the callback's address.
func ReHostTxGetPalette(fn func(unsafe.Pointer) uintptr) uintptr {
	reHostTxGetPaletteFn = fn
	return reHostTxGetPaletteCBAddr()
}

//c0:callback target=reHostTxGetParaFormat
type reHostTxGetParaFormatCB func(h uintptr, ppPF uintptr) uintptr

// ReHostTxGetParaFormat makes fn what its callback calls and returns the callback's address.
func ReHostTxGetParaFormat(fn func(unsafe.Pointer, unsafe.Pointer) uintptr) uintptr {
	reHostTxGetParaFormatFn = fn
	return reHostTxGetParaFormatCBAddr()
}

//c0:callback target=reHostTxGetPasswordChar
type reHostTxGetPasswordCharCB func(h uintptr, pch uintptr) uintptr

// ReHostTxGetPasswordChar makes fn what its callback calls and returns the callback's address.
func ReHostTxGetPasswordChar(fn func(unsafe.Pointer, *uint16) uintptr) uintptr {
	reHostTxGetPasswordCharFn = fn
	return reHostTxGetPasswordCharCBAddr()
}

//c0:callback target=reHostTxGetPropertyBits
type reHostTxGetPropertyBitsCB func(h uintptr, dwMask uintptr, pdwBits uintptr) uintptr

// ReHostTxGetPropertyBits makes fn what its callback calls and returns the callback's address.
func ReHostTxGetPropertyBits(fn func(unsafe.Pointer, uintptr, *uint32) uintptr) uintptr {
	reHostTxGetPropertyBitsFn = fn
	return reHostTxGetPropertyBitsCBAddr()
}

//c0:callback target=reHostTxGetScrollBars
type reHostTxGetScrollBarsCB func(h uintptr, pdwScrollBar uintptr) uintptr

// ReHostTxGetScrollBars makes fn what its callback calls and returns the callback's address.
func ReHostTxGetScrollBars(fn func(unsafe.Pointer, *uint32) uintptr) uintptr {
	reHostTxGetScrollBarsFn = fn
	return reHostTxGetScrollBarsCBAddr()
}

//c0:callback target=reHostTxGetSelectionBarWidth
type reHostTxGetSelectionBarWidthCB func(h uintptr, lSelBarWidth uintptr) uintptr

// ReHostTxGetSelectionBarWidth makes fn what its callback calls and returns the callback's address.
func ReHostTxGetSelectionBarWidth(fn func(unsafe.Pointer, *int32) uintptr) uintptr {
	reHostTxGetSelectionBarWidthFn = fn
	return reHostTxGetSelectionBarWidthCBAddr()
}

//c0:callback target=reHostTxGetSysColor
type reHostTxGetSysColorCB func(h uintptr, nIndex uintptr) uintptr

// ReHostTxGetSysColor makes fn what its callback calls and returns the callback's address.
func ReHostTxGetSysColor(fn func(unsafe.Pointer, uintptr) uintptr) uintptr {
	reHostTxGetSysColorFn = fn
	return reHostTxGetSysColorCBAddr()
}

//c0:callback target=reHostTxGetViewInset
type reHostTxGetViewInsetCB func(h uintptr, prc uintptr) uintptr

// ReHostTxGetViewInset makes fn what its callback calls and returns the callback's address.
func ReHostTxGetViewInset(fn func(unsafe.Pointer, unsafe.Pointer) uintptr) uintptr {
	reHostTxGetViewInsetFn = fn
	return reHostTxGetViewInsetCBAddr()
}

//c0:callback target=reHostTxGetWindow
type reHostTxGetWindowCB func(h uintptr, phwnd uintptr) uintptr

// ReHostTxGetWindow makes fn what its callback calls and returns the callback's address.
func ReHostTxGetWindow(fn func(unsafe.Pointer, *uintptr) uintptr) uintptr {
	reHostTxGetWindowFn = fn
	return reHostTxGetWindowCBAddr()
}

//c0:callback target=reHostTxGetWindowStyles
type reHostTxGetWindowStylesCB func(h uintptr, pdwStyle uintptr, pdwExStyle uintptr) uintptr

// ReHostTxGetWindowStyles makes fn what its callback calls and returns the callback's address.
func ReHostTxGetWindowStyles(fn func(unsafe.Pointer, *uint32, *uint32) uintptr) uintptr {
	reHostTxGetWindowStylesFn = fn
	return reHostTxGetWindowStylesCBAddr()
}

//c0:callback target=reHostTxImmGetContext
type reHostTxImmGetContextCB func(h uintptr) uintptr

// ReHostTxImmGetContext makes fn what its callback calls and returns the callback's address.
func ReHostTxImmGetContext(fn func(unsafe.Pointer) uintptr) uintptr {
	reHostTxImmGetContextFn = fn
	return reHostTxImmGetContextCBAddr()
}

//c0:callback target=reHostTxImmReleaseContext
type reHostTxImmReleaseContextCB func(h uintptr, himc uintptr) uintptr

// ReHostTxImmReleaseContext makes fn what its callback calls and returns the callback's address.
func ReHostTxImmReleaseContext(fn func(unsafe.Pointer, uintptr) uintptr) uintptr {
	reHostTxImmReleaseContextFn = fn
	return reHostTxImmReleaseContextCBAddr()
}

//c0:callback target=reHostTxInvalidateRect
type reHostTxInvalidateRectCB func(h uintptr, prc uintptr, fMode uintptr) uintptr

// ReHostTxInvalidateRect makes fn what its callback calls and returns the callback's address.
func ReHostTxInvalidateRect(fn func(unsafe.Pointer, uintptr, uintptr) uintptr) uintptr {
	reHostTxInvalidateRectFn = fn
	return reHostTxInvalidateRectCBAddr()
}

//c0:callback target=reHostTxIsDoubleClickPending
type reHostTxIsDoubleClickPendingCB func(h uintptr) uintptr

// ReHostTxIsDoubleClickPending makes fn what its callback calls and returns the callback's address.
func ReHostTxIsDoubleClickPending(fn func(unsafe.Pointer) uintptr) uintptr {
	reHostTxIsDoubleClickPendingFn = fn
	return reHostTxIsDoubleClickPendingCBAddr()
}

//c0:callback target=reHostTxKillTimer
type reHostTxKillTimerCB func(h uintptr, idTimer uintptr) uintptr

// ReHostTxKillTimer makes fn what its callback calls and returns the callback's address.
func ReHostTxKillTimer(fn func(unsafe.Pointer, uintptr) uintptr) uintptr {
	reHostTxKillTimerFn = fn
	return reHostTxKillTimerCBAddr()
}

//c0:callback target=reHostTxNotify
type reHostTxNotifyCB func(h uintptr, iNotify uintptr, pv uintptr) uintptr

// ReHostTxNotify makes fn what its callback calls and returns the callback's address.
func ReHostTxNotify(fn func(unsafe.Pointer, uintptr, unsafe.Pointer) uintptr) uintptr {
	reHostTxNotifyFn = fn
	return reHostTxNotifyCBAddr()
}

//c0:callback target=reHostTxReleaseDC
type reHostTxReleaseDCCB func(h uintptr, hdc uintptr) uintptr

// ReHostTxReleaseDC makes fn what its callback calls and returns the callback's address.
func ReHostTxReleaseDC(fn func(unsafe.Pointer, uintptr) uintptr) uintptr {
	reHostTxReleaseDCFn = fn
	return reHostTxReleaseDCCBAddr()
}

//c0:callback target=reHostTxScreenToClient
type reHostTxScreenToClientCB func(h uintptr, lppt uintptr) uintptr

// ReHostTxScreenToClient makes fn what its callback calls and returns the callback's address.
func ReHostTxScreenToClient(fn func(unsafe.Pointer, unsafe.Pointer) uintptr) uintptr {
	reHostTxScreenToClientFn = fn
	return reHostTxScreenToClientCBAddr()
}

//c0:callback target=reHostTxScrollWindowEx
type reHostTxScrollWindowExCB func(h uintptr, dx uintptr, dy uintptr, lprcScroll uintptr, lprcClip uintptr, hrgnUpdate uintptr, lprcUpdate uintptr, fuScroll uintptr) uintptr

// ReHostTxScrollWindowEx makes fn what its callback calls and returns the callback's address.
func ReHostTxScrollWindowEx(fn func(unsafe.Pointer, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr) uintptr) uintptr {
	reHostTxScrollWindowExFn = fn
	return reHostTxScrollWindowExCBAddr()
}

//c0:callback target=reHostTxSetCapture
type reHostTxSetCaptureCB func(h uintptr, fCapture uintptr) uintptr

// ReHostTxSetCapture makes fn what its callback calls and returns the callback's address.
func ReHostTxSetCapture(fn func(unsafe.Pointer, uintptr) uintptr) uintptr {
	reHostTxSetCaptureFn = fn
	return reHostTxSetCaptureCBAddr()
}

//c0:callback target=reHostTxSetCaretPos
type reHostTxSetCaretPosCB func(h uintptr, x uintptr, y uintptr) uintptr

// ReHostTxSetCaretPos makes fn what its callback calls and returns the callback's address.
func ReHostTxSetCaretPos(fn func(unsafe.Pointer, uintptr, uintptr) uintptr) uintptr {
	reHostTxSetCaretPosFn = fn
	return reHostTxSetCaretPosCBAddr()
}

//c0:callback target=reHostTxSetCursor
type reHostTxSetCursorCB func(h uintptr, hcur uintptr, fText uintptr) uintptr

// ReHostTxSetCursor makes fn what its callback calls and returns the callback's address.
func ReHostTxSetCursor(fn func(unsafe.Pointer, uintptr, uintptr) uintptr) uintptr {
	reHostTxSetCursorFn = fn
	return reHostTxSetCursorCBAddr()
}

//c0:callback target=reHostTxSetCursor2
type reHostTxSetCursor2CB func(h uintptr, hcur uintptr, bText uintptr) uintptr

// ReHostTxSetCursor2 makes fn what its callback calls and returns the callback's address.
func ReHostTxSetCursor2(fn func(unsafe.Pointer, uintptr, uintptr) uintptr) uintptr {
	reHostTxSetCursor2Fn = fn
	return reHostTxSetCursor2CBAddr()
}

//c0:callback target=reHostTxSetFocus
type reHostTxSetFocusCB func(h uintptr) uintptr

// ReHostTxSetFocus makes fn what its callback calls and returns the callback's address.
func ReHostTxSetFocus(fn func(unsafe.Pointer) uintptr) uintptr {
	reHostTxSetFocusFn = fn
	return reHostTxSetFocusCBAddr()
}

//c0:callback target=reHostTxSetForegroundWindow
type reHostTxSetForegroundWindowCB func(h uintptr) uintptr

// ReHostTxSetForegroundWindow makes fn what its callback calls and returns the callback's address.
func ReHostTxSetForegroundWindow(fn func(unsafe.Pointer) uintptr) uintptr {
	reHostTxSetForegroundWindowFn = fn
	return reHostTxSetForegroundWindowCBAddr()
}

//c0:callback target=reHostTxSetScrollPos
type reHostTxSetScrollPosCB func(h uintptr, fnBar uintptr, nPos uintptr, fRedraw uintptr) uintptr

// ReHostTxSetScrollPos makes fn what its callback calls and returns the callback's address.
func ReHostTxSetScrollPos(fn func(unsafe.Pointer, uintptr, uintptr, uintptr) uintptr) uintptr {
	reHostTxSetScrollPosFn = fn
	return reHostTxSetScrollPosCBAddr()
}

//c0:callback target=reHostTxSetScrollRange
type reHostTxSetScrollRangeCB func(h uintptr, fnBar uintptr, nMinPos uintptr, nMaxPos uintptr, fRedraw uintptr) uintptr

// ReHostTxSetScrollRange makes fn what its callback calls and returns the callback's address.
func ReHostTxSetScrollRange(fn func(unsafe.Pointer, uintptr, uintptr, uintptr, uintptr) uintptr) uintptr {
	reHostTxSetScrollRangeFn = fn
	return reHostTxSetScrollRangeCBAddr()
}

//c0:callback target=reHostTxSetTimer
type reHostTxSetTimerCB func(h uintptr, idTimer uintptr, uTimeout uintptr) uintptr

// ReHostTxSetTimer makes fn what its callback calls and returns the callback's address.
func ReHostTxSetTimer(fn func(unsafe.Pointer, uintptr, uintptr) uintptr) uintptr {
	reHostTxSetTimerFn = fn
	return reHostTxSetTimerCBAddr()
}

//c0:callback target=reHostTxShowCaret
type reHostTxShowCaretCB func(h uintptr, fShow uintptr) uintptr

// ReHostTxShowCaret makes fn what its callback calls and returns the callback's address.
func ReHostTxShowCaret(fn func(unsafe.Pointer, uintptr) uintptr) uintptr {
	reHostTxShowCaretFn = fn
	return reHostTxShowCaretCBAddr()
}

//c0:callback target=reHostTxShowDropCaret
type reHostTxShowDropCaretCB func(h uintptr, fShow uintptr, hdc uintptr, prc uintptr) uintptr

// ReHostTxShowDropCaret makes fn what its callback calls and returns the callback's address.
func ReHostTxShowDropCaret(fn func(unsafe.Pointer, uintptr, uintptr, uintptr) uintptr) uintptr {
	reHostTxShowDropCaretFn = fn
	return reHostTxShowDropCaretCBAddr()
}

//c0:callback target=reHostTxShowScrollBar
type reHostTxShowScrollBarCB func(h uintptr, fnBar uintptr, fShow uintptr) uintptr

// ReHostTxShowScrollBar makes fn what its callback calls and returns the callback's address.
func ReHostTxShowScrollBar(fn func(unsafe.Pointer, uintptr, uintptr) uintptr) uintptr {
	reHostTxShowScrollBarFn = fn
	return reHostTxShowScrollBarCBAddr()
}

//c0:callback target=reHostTxViewChange
type reHostTxViewChangeCB func(h uintptr, fUpdate uintptr) uintptr

// ReHostTxViewChange makes fn what its callback calls and returns the callback's address.
func ReHostTxViewChange(fn func(unsafe.Pointer, uintptr) uintptr) uintptr {
	reHostTxViewChangeFn = fn
	return reHostTxViewChangeCBAddr()
}

// The callbacks of share.go.

//c0:callback target=inspectableGetIids
type inspectableGetIidsCB func(this uintptr, count uintptr, iids uintptr) uintptr

// InspectableGetIids makes fn what its callback calls and returns the callback's address.
func InspectableGetIids(fn func(uintptr, *uint32, *unsafe.Pointer) uintptr) uintptr {
	inspectableGetIidsFn = fn
	return inspectableGetIidsCBAddr()
}

//c0:callback target=inspectableGetRuntimeClassName
type inspectableGetRuntimeClassNameCB func(this uintptr, name uintptr) uintptr

// InspectableGetRuntimeClassName makes fn what its callback calls and returns the callback's address.
func InspectableGetRuntimeClassName(fn func(uintptr, *uintptr) uintptr) uintptr {
	inspectableGetRuntimeClassNameFn = fn
	return inspectableGetRuntimeClassNameCBAddr()
}

//c0:callback target=inspectableGetTrustLevel
type inspectableGetTrustLevelCB func(this uintptr, level uintptr) uintptr

// InspectableGetTrustLevel makes fn what its callback calls and returns the callback's address.
func InspectableGetTrustLevel(fn func(uintptr, *int32) uintptr) uintptr {
	inspectableGetTrustLevelFn = fn
	return inspectableGetTrustLevelCBAddr()
}

//c0:callback target=storageIterableAddRef
type storageIterableAddRefCB func(s uintptr) uintptr

// StorageIterableAddRef makes fn what its callback calls and returns the callback's address.
func StorageIterableAddRef(fn func(unsafe.Pointer) uintptr) uintptr {
	storageIterableAddRefFn = fn
	return storageIterableAddRefCBAddr()
}

//c0:callback target=storageIterableFirst
type storageIterableFirstCB func(s uintptr, out uintptr) uintptr

// StorageIterableFirst makes fn what its callback calls and returns the callback's address.
func StorageIterableFirst(fn func(unsafe.Pointer, *unsafe.Pointer) uintptr) uintptr {
	storageIterableFirstFn = fn
	return storageIterableFirstCBAddr()
}

//c0:callback target=storageIterableQueryInterface
type storageIterableQueryInterfaceCB func(s uintptr, iid uintptr, out uintptr) uintptr

// StorageIterableQueryInterface makes fn what its callback calls and returns the callback's address.
func StorageIterableQueryInterface(fn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr) uintptr {
	storageIterableQueryInterfaceFn = fn
	return storageIterableQueryInterfaceCBAddr()
}

//c0:callback target=storageIterableRelease
type storageIterableReleaseCB func(s uintptr) uintptr

// StorageIterableRelease makes fn what its callback calls and returns the callback's address.
func StorageIterableRelease(fn func(unsafe.Pointer) uintptr) uintptr {
	storageIterableReleaseFn = fn
	return storageIterableReleaseCBAddr()
}

//c0:callback target=storageIteratorAddRef
type storageIteratorAddRefCB func(it uintptr) uintptr

// StorageIteratorAddRef makes fn what its callback calls and returns the callback's address.
func StorageIteratorAddRef(fn func(unsafe.Pointer) uintptr) uintptr {
	storageIteratorAddRefFn = fn
	return storageIteratorAddRefCBAddr()
}

//c0:callback target=storageIteratorCurrent
type storageIteratorCurrentCB func(it uintptr, out uintptr) uintptr

// StorageIteratorCurrent makes fn what its callback calls and returns the callback's address.
func StorageIteratorCurrent(fn func(unsafe.Pointer, *unsafe.Pointer) uintptr) uintptr {
	storageIteratorCurrentFn = fn
	return storageIteratorCurrentCBAddr()
}

//c0:callback target=storageIteratorGetMany
type storageIteratorGetManyCB func(it uintptr, capacity uint32, dst uintptr, actual uintptr) uintptr

// StorageIteratorGetMany makes fn what its callback calls and returns the callback's address.
func StorageIteratorGetMany(fn func(unsafe.Pointer, uint32, unsafe.Pointer, *uint32) uintptr) uintptr {
	storageIteratorGetManyFn = fn
	return storageIteratorGetManyCBAddr()
}

//c0:callback target=storageIteratorHasCurrent
type storageIteratorHasCurrentCB func(it uintptr, out uintptr) uintptr

// StorageIteratorHasCurrent makes fn what its callback calls and returns the callback's address.
func StorageIteratorHasCurrent(fn func(unsafe.Pointer, *byte) uintptr) uintptr {
	storageIteratorHasCurrentFn = fn
	return storageIteratorHasCurrentCBAddr()
}

//c0:callback target=storageIteratorMoveNext
type storageIteratorMoveNextCB func(it uintptr, out uintptr) uintptr

// StorageIteratorMoveNext makes fn what its callback calls and returns the callback's address.
func StorageIteratorMoveNext(fn func(unsafe.Pointer, *byte) uintptr) uintptr {
	storageIteratorMoveNextFn = fn
	return storageIteratorMoveNextCBAddr()
}

//c0:callback target=storageIteratorQueryInterface
type storageIteratorQueryInterfaceCB func(it uintptr, iid uintptr, out uintptr) uintptr

// StorageIteratorQueryInterface makes fn what its callback calls and returns the callback's address.
func StorageIteratorQueryInterface(fn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr) uintptr {
	storageIteratorQueryInterfaceFn = fn
	return storageIteratorQueryInterfaceCBAddr()
}

//c0:callback target=storageIteratorRelease
type storageIteratorReleaseCB func(it uintptr) uintptr

// StorageIteratorRelease makes fn what its callback calls and returns the callback's address.
func StorageIteratorRelease(fn func(unsafe.Pointer) uintptr) uintptr {
	storageIteratorReleaseFn = fn
	return storageIteratorReleaseCBAddr()
}

// The callbacks of system.go.

//c0:callback target=fileDialogEventsAddRef
type fileDialogEventsAddRefCB func(e uintptr) uintptr

// FileDialogEventsAddRef makes fn what its callback calls and returns the callback's address.
func FileDialogEventsAddRef(fn func(unsafe.Pointer) uintptr) uintptr {
	fileDialogEventsAddRefFn = fn
	return fileDialogEventsAddRefCBAddr()
}

//c0:callback target=fileDialogEventsDefaultResponse
type fileDialogEventsDefaultResponseCB func(this uintptr, pfd uintptr, psi uintptr, response uintptr) uintptr

// FileDialogEventsDefaultResponse makes fn what its callback calls and returns the callback's address.
func FileDialogEventsDefaultResponse(fn func(unsafe.Pointer, uintptr, uintptr, *uint32) uintptr) uintptr {
	fileDialogEventsDefaultResponseFn = fn
	return fileDialogEventsDefaultResponseCBAddr()
}

//c0:callback target=fileDialogEventsFileOK
type fileDialogEventsFileOKCB func(e uintptr, dialog uintptr) uintptr

// FileDialogEventsFileOK makes fn what its callback calls and returns the callback's address.
func FileDialogEventsFileOK(fn func(unsafe.Pointer, unsafe.Pointer) uintptr) uintptr {
	fileDialogEventsFileOKFn = fn
	return fileDialogEventsFileOKCBAddr()
}

//c0:callback target=fileDialogEventsFolderChange
type fileDialogEventsFolderChangeCB func(e uintptr, pfd uintptr) uintptr

// FileDialogEventsFolderChange makes fn what its callback calls and returns the callback's address.
func FileDialogEventsFolderChange(fn func(unsafe.Pointer, uintptr) uintptr) uintptr {
	fileDialogEventsFolderChangeFn = fn
	return fileDialogEventsFolderChangeCBAddr()
}

//c0:callback target=fileDialogEventsOverwrite
type fileDialogEventsOverwriteCB func(e uintptr, pfd uintptr, item uintptr, response uintptr) uintptr

// FileDialogEventsOverwrite makes fn what its callback calls and returns the callback's address.
func FileDialogEventsOverwrite(fn func(unsafe.Pointer, uintptr, unsafe.Pointer, *uint32) uintptr) uintptr {
	fileDialogEventsOverwriteFn = fn
	return fileDialogEventsOverwriteCBAddr()
}

//c0:callback target=fileDialogEventsQueryInterface
type fileDialogEventsQueryInterfaceCB func(e uintptr, iid uintptr, out uintptr) uintptr

// FileDialogEventsQueryInterface makes fn what its callback calls and returns the callback's address.
func FileDialogEventsQueryInterface(fn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr) uintptr {
	fileDialogEventsQueryInterfaceFn = fn
	return fileDialogEventsQueryInterfaceCBAddr()
}

//c0:callback target=fileDialogEventsRelease
type fileDialogEventsReleaseCB func(e uintptr) uintptr

// FileDialogEventsRelease makes fn what its callback calls and returns the callback's address.
func FileDialogEventsRelease(fn func(unsafe.Pointer) uintptr) uintptr {
	fileDialogEventsReleaseFn = fn
	return fileDialogEventsReleaseCBAddr()
}

//c0:callback target=fileDialogEventsFolderChanging
type fileDialogEventsFolderChangingCB func(e uintptr, dialog uintptr, folder uintptr) uintptr

// FileDialogEventsFolderChanging makes fn what its callback calls and returns the callback's address.
func FileDialogEventsFolderChanging(fn func(unsafe.Pointer, uintptr, uintptr) uintptr) uintptr {
	fileDialogEventsFolderChangingFn = fn
	return fileDialogEventsFolderChangingCBAddr()
}

//c0:callback target=fileDialogEventsSelectionChange
type fileDialogEventsSelectionChangeCB func(e uintptr, dialog uintptr) uintptr

// FileDialogEventsSelectionChange makes fn what its callback calls and returns the callback's address.
func FileDialogEventsSelectionChange(fn func(unsafe.Pointer, uintptr) uintptr) uintptr {
	fileDialogEventsSelectionChangeFn = fn
	return fileDialogEventsSelectionChangeCBAddr()
}

//c0:callback target=fileDialogEventsTypeChange
type fileDialogEventsTypeChangeCB func(e uintptr, dialog uintptr) uintptr

// FileDialogEventsTypeChange makes fn what its callback calls and returns the callback's address.
func FileDialogEventsTypeChange(fn func(unsafe.Pointer, uintptr) uintptr) uintptr {
	fileDialogEventsTypeChangeFn = fn
	return fileDialogEventsTypeChangeCBAddr()
}

//c0:callback target=recycleSinkAddRef
type recycleSinkAddRefCB func(s uintptr) uintptr

// RecycleSinkAddRef makes fn what its callback calls and returns the callback's address.
func RecycleSinkAddRef(fn func(unsafe.Pointer) uintptr) uintptr {
	recycleSinkAddRefFn = fn
	return recycleSinkAddRefCBAddr()
}

//c0:callback target=recycleSinkPostDelete
type recycleSinkPostDeleteCB func(s uintptr, flags uintptr, item uintptr, hr uintptr, created uintptr) uintptr

// RecycleSinkPostDelete makes fn what its callback calls and returns the callback's address.
func RecycleSinkPostDelete(fn func(unsafe.Pointer, uintptr, unsafe.Pointer, uintptr, unsafe.Pointer) uintptr) uintptr {
	recycleSinkPostDeleteFn = fn
	return recycleSinkPostDeleteCBAddr()
}

//c0:callback target=recycleSinkPreDelete
type recycleSinkPreDeleteCB func(s uintptr, flags uintptr, item uintptr) uintptr

// RecycleSinkPreDelete makes fn what its callback calls and returns the callback's address.
func RecycleSinkPreDelete(fn func(unsafe.Pointer, uintptr, unsafe.Pointer) uintptr) uintptr {
	recycleSinkPreDeleteFn = fn
	return recycleSinkPreDeleteCBAddr()
}

//c0:callback target=recycleSinkQueryInterface
type recycleSinkQueryInterfaceCB func(s uintptr, iid uintptr, out uintptr) uintptr

// RecycleSinkQueryInterface makes fn what its callback calls and returns the callback's address.
func RecycleSinkQueryInterface(fn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr) uintptr {
	recycleSinkQueryInterfaceFn = fn
	return recycleSinkQueryInterfaceCBAddr()
}

//c0:callback target=recycleSinkRelease
type recycleSinkReleaseCB func(s uintptr) uintptr

// RecycleSinkRelease makes fn what its callback calls and returns the callback's address.
func RecycleSinkRelease(fn func(unsafe.Pointer) uintptr) uintptr {
	recycleSinkReleaseFn = fn
	return recycleSinkReleaseCBAddr()
}

//c0:callback target=recycleSinkStartOperations
type recycleSinkStartOperationsCB func(s uintptr) uintptr

// RecycleSinkStartOperations makes fn what its callback calls and returns the callback's address.
func RecycleSinkStartOperations(fn func(unsafe.Pointer) uintptr) uintptr {
	recycleSinkStartOperationsFn = fn
	return recycleSinkStartOperationsCBAddr()
}

//c0:callback target=recycleSinkPostNewItem
type recycleSinkPostNewItemCB func(s uintptr, flags uintptr, dest uintptr, name uintptr, template uintptr, attrs uintptr, hr uintptr, item uintptr) uintptr

// RecycleSinkPostNewItem makes fn what its callback calls and returns the callback's address.
func RecycleSinkPostNewItem(fn func(unsafe.Pointer, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr) uintptr) uintptr {
	recycleSinkPostNewItemFn = fn
	return recycleSinkPostNewItemCBAddr()
}

//c0:callback target=recycleSinkUpdateProgress
type recycleSinkUpdateProgressCB func(s uintptr, total uintptr, done uintptr) uintptr

// RecycleSinkUpdateProgress makes fn what its callback calls and returns the callback's address.
func RecycleSinkUpdateProgress(fn func(unsafe.Pointer, uintptr, uintptr) uintptr) uintptr {
	recycleSinkUpdateProgressFn = fn
	return recycleSinkUpdateProgressCBAddr()
}

//c0:callback target=recycleSinkResetTimer
type recycleSinkResetTimerCB func(s uintptr) uintptr

// RecycleSinkResetTimer makes fn what its callback calls and returns the callback's address.
func RecycleSinkResetTimer(fn func(unsafe.Pointer) uintptr) uintptr {
	recycleSinkResetTimerFn = fn
	return recycleSinkResetTimerCBAddr()
}

//c0:callback target=recycleSinkPauseTimer
type recycleSinkPauseTimerCB func(s uintptr) uintptr

// RecycleSinkPauseTimer makes fn what its callback calls and returns the callback's address.
func RecycleSinkPauseTimer(fn func(unsafe.Pointer) uintptr) uintptr {
	recycleSinkPauseTimerFn = fn
	return recycleSinkPauseTimerCBAddr()
}

//c0:callback target=recycleSinkResumeTimer
type recycleSinkResumeTimerCB func(s uintptr) uintptr

// RecycleSinkResumeTimer makes fn what its callback calls and returns the callback's address.
func RecycleSinkResumeTimer(fn func(unsafe.Pointer) uintptr) uintptr {
	recycleSinkResumeTimerFn = fn
	return recycleSinkResumeTimerCBAddr()
}

//c0:callback target=recycleSinkFinishOperations
type recycleSinkFinishOperationsCB func(s uintptr, hr uintptr) uintptr

// RecycleSinkFinishOperations makes fn what its callback calls and returns the callback's address.
func RecycleSinkFinishOperations(fn func(unsafe.Pointer, uintptr) uintptr) uintptr {
	recycleSinkFinishOperationsFn = fn
	return recycleSinkFinishOperationsCBAddr()
}

//c0:callback target=recycleSinkPreRenameItem
type recycleSinkPreRenameItemCB func(s uintptr, flags uintptr, item uintptr, name uintptr) uintptr

// RecycleSinkPreRenameItem makes fn what its callback calls and returns the callback's address.
func RecycleSinkPreRenameItem(fn func(unsafe.Pointer, uintptr, uintptr, uintptr) uintptr) uintptr {
	recycleSinkPreRenameItemFn = fn
	return recycleSinkPreRenameItemCBAddr()
}

//c0:callback target=recycleSinkPostRenameItem
type recycleSinkPostRenameItemCB func(s uintptr, flags uintptr, item uintptr, name uintptr, hr uintptr, created uintptr) uintptr

// RecycleSinkPostRenameItem makes fn what its callback calls and returns the callback's address.
func RecycleSinkPostRenameItem(fn func(unsafe.Pointer, uintptr, uintptr, uintptr, uintptr, uintptr) uintptr) uintptr {
	recycleSinkPostRenameItemFn = fn
	return recycleSinkPostRenameItemCBAddr()
}

//c0:callback target=recycleSinkPreMoveItem
type recycleSinkPreMoveItemCB func(s uintptr, flags uintptr, item uintptr, dest uintptr, name uintptr) uintptr

// RecycleSinkPreMoveItem makes fn what its callback calls and returns the callback's address.
func RecycleSinkPreMoveItem(fn func(unsafe.Pointer, uintptr, uintptr, uintptr, uintptr) uintptr) uintptr {
	recycleSinkPreMoveItemFn = fn
	return recycleSinkPreMoveItemCBAddr()
}

//c0:callback target=recycleSinkPostMoveItem
type recycleSinkPostMoveItemCB func(s uintptr, flags uintptr, item uintptr, dest uintptr, name uintptr, hr uintptr, created uintptr) uintptr

// RecycleSinkPostMoveItem makes fn what its callback calls and returns the callback's address.
func RecycleSinkPostMoveItem(fn func(unsafe.Pointer, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr) uintptr) uintptr {
	recycleSinkPostMoveItemFn = fn
	return recycleSinkPostMoveItemCBAddr()
}

//c0:callback target=recycleSinkPreCopyItem
type recycleSinkPreCopyItemCB func(s uintptr, flags uintptr, item uintptr, dest uintptr, name uintptr) uintptr

// RecycleSinkPreCopyItem makes fn what its callback calls and returns the callback's address.
func RecycleSinkPreCopyItem(fn func(unsafe.Pointer, uintptr, uintptr, uintptr, uintptr) uintptr) uintptr {
	recycleSinkPreCopyItemFn = fn
	return recycleSinkPreCopyItemCBAddr()
}

//c0:callback target=recycleSinkPostCopyItem
type recycleSinkPostCopyItemCB func(s uintptr, flags uintptr, item uintptr, dest uintptr, name uintptr, hr uintptr, created uintptr) uintptr

// RecycleSinkPostCopyItem makes fn what its callback calls and returns the callback's address.
func RecycleSinkPostCopyItem(fn func(unsafe.Pointer, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr) uintptr) uintptr {
	recycleSinkPostCopyItemFn = fn
	return recycleSinkPostCopyItemCBAddr()
}

//c0:callback target=recycleSinkPreNewItem
type recycleSinkPreNewItemCB func(s uintptr, flags uintptr, dest uintptr, name uintptr) uintptr

// RecycleSinkPreNewItem makes fn what its callback calls and returns the callback's address.
func RecycleSinkPreNewItem(fn func(unsafe.Pointer, uintptr, uintptr, uintptr) uintptr) uintptr {
	recycleSinkPreNewItemFn = fn
	return recycleSinkPreNewItemCBAddr()
}

// The callbacks of text.go.

//c0:callback target=inlineAddRef
type inlineAddRefCB func(o uintptr) uintptr

// InlineAddRef makes fn what its callback calls and returns the callback's address.
func InlineAddRef(fn func(unsafe.Pointer) uintptr) uintptr {
	inlineAddRefFn = fn
	return inlineAddRefCBAddr()
}

//c0:callback target=inlineDraw
type inlineDrawCB func(o uintptr, context uintptr, renderer uintptr, a uintptr, b uintptr, c uintptr, d uintptr, e uintptr) uintptr

// InlineDraw makes fn what its callback calls and returns the callback's address.
func InlineDraw(fn func(unsafe.Pointer, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr) uintptr) uintptr {
	inlineDrawFn = fn
	return inlineDrawCBAddr()
}

//c0:callback target=inlineGetBreakConditions
type inlineGetBreakConditionsCB func(o uintptr, before uintptr, after uintptr) uintptr

// InlineGetBreakConditions makes fn what its callback calls and returns the callback's address.
func InlineGetBreakConditions(fn func(unsafe.Pointer, *uint32, *uint32) uintptr) uintptr {
	inlineGetBreakConditionsFn = fn
	return inlineGetBreakConditionsCBAddr()
}

//c0:callback target=inlineGetMetrics
type inlineGetMetricsCB func(o uintptr, out uintptr) uintptr

// InlineGetMetrics makes fn what its callback calls and returns the callback's address.
func InlineGetMetrics(fn func(unsafe.Pointer, unsafe.Pointer) uintptr) uintptr {
	inlineGetMetricsFn = fn
	return inlineGetMetricsCBAddr()
}

//c0:callback target=inlineGetOverhang
type inlineGetOverhangCB func(o uintptr, out uintptr) uintptr

// InlineGetOverhang makes fn what its callback calls and returns the callback's address.
func InlineGetOverhang(fn func(unsafe.Pointer, unsafe.Pointer) uintptr) uintptr {
	inlineGetOverhangFn = fn
	return inlineGetOverhangCBAddr()
}

//c0:callback target=inlineQueryInterface
type inlineQueryInterfaceCB func(o uintptr, iid uintptr, out uintptr) uintptr

// InlineQueryInterface makes fn what its callback calls and returns the callback's address.
func InlineQueryInterface(fn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr) uintptr {
	inlineQueryInterfaceFn = fn
	return inlineQueryInterfaceCBAddr()
}

//c0:callback target=inlineRelease
type inlineReleaseCB func(o uintptr) uintptr

// InlineRelease makes fn what its callback calls and returns the callback's address.
func InlineRelease(fn func(unsafe.Pointer) uintptr) uintptr {
	inlineReleaseFn = fn
	return inlineReleaseCBAddr()
}

// The callbacks of textrenderer.go.

//c0:callback target=hiddenEffectKeep
type hiddenEffectKeepCB func(this uintptr) uintptr

// HiddenEffectKeep makes fn what its callback calls and returns the callback's address.
func HiddenEffectKeep(fn func(unsafe.Pointer) uintptr) uintptr {
	hiddenEffectKeepFn = fn
	return hiddenEffectKeepCBAddr()
}

//c0:callback target=hiddenEffectQueryInterface
type hiddenEffectQueryInterfaceCB func(h uintptr, iid uintptr, out uintptr) uintptr

// HiddenEffectQueryInterface makes fn what its callback calls and returns the callback's address.
func HiddenEffectQueryInterface(fn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr) uintptr {
	hiddenEffectQueryInterfaceFn = fn
	return hiddenEffectQueryInterfaceCBAddr()
}

//c0:callback target=textRendererCurrentTransform
type textRendererCurrentTransformCB func(r uintptr, ctx uintptr, transform uintptr) uintptr

// TextRendererCurrentTransform makes fn what its callback calls and returns the callback's address.
func TextRendererCurrentTransform(fn func(unsafe.Pointer, uintptr, unsafe.Pointer) uintptr) uintptr {
	textRendererCurrentTransformFn = fn
	return textRendererCurrentTransformCBAddr()
}

//c0:callback target=textRendererKeep
type textRendererKeepCB func(this uintptr) uintptr

// TextRendererKeep makes fn what its callback calls and returns the callback's address.
func TextRendererKeep(fn func(unsafe.Pointer) uintptr) uintptr {
	textRendererKeepFn = fn
	return textRendererKeepCBAddr()
}

//c0:callback target=textRendererPixelSnappingDisabled
type textRendererPixelSnappingDisabledCB func(r uintptr, ctx uintptr, disabled uintptr) uintptr

// TextRendererPixelSnappingDisabled makes fn what its callback calls and returns the callback's address.
func TextRendererPixelSnappingDisabled(fn func(unsafe.Pointer, uintptr, *int32) uintptr) uintptr {
	textRendererPixelSnappingDisabledFn = fn
	return textRendererPixelSnappingDisabledCBAddr()
}

//c0:callback target=textRendererPixelsPerDip
type textRendererPixelsPerDipCB func(r uintptr, ctx uintptr, pixelsPerDip uintptr) uintptr

// TextRendererPixelsPerDip makes fn what its callback calls and returns the callback's address.
func TextRendererPixelsPerDip(fn func(unsafe.Pointer, unsafe.Pointer, *float32) uintptr) uintptr {
	textRendererPixelsPerDipFn = fn
	return textRendererPixelsPerDipCBAddr()
}

//c0:callback target=textRendererQueryInterface
type textRendererQueryInterfaceCB func(r uintptr, iid uintptr, out uintptr) uintptr

// TextRendererQueryInterface makes fn what its callback calls and returns the callback's address.
func TextRendererQueryInterface(fn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr) uintptr {
	textRendererQueryInterfaceFn = fn
	return textRendererQueryInterfaceCBAddr()
}

// The callbacks of textrenderer_thunk.go.

// The callbacks of toast_activation.go.

//c0:callback target=toastActivationCallbackActivate
type toastActivationCallbackActivateCB func(this uintptr, appUserModelId uintptr, args uintptr, data uintptr, count uint32) uintptr

// ToastActivationCallbackActivate makes fn what its callback calls and returns the callback's address.
func ToastActivationCallbackActivate(fn func(unsafe.Pointer, *uint16, *uint16, unsafe.Pointer, uint32) uintptr) uintptr {
	toastActivationCallbackActivateFn = fn
	return toastActivationCallbackActivateCBAddr()
}

//c0:callback target=toastActivationCallbackAddRef
type toastActivationCallbackAddRefCB func(c uintptr) uintptr

// ToastActivationCallbackAddRef makes fn what its callback calls and returns the callback's address.
func ToastActivationCallbackAddRef(fn func(unsafe.Pointer) uintptr) uintptr {
	toastActivationCallbackAddRefFn = fn
	return toastActivationCallbackAddRefCBAddr()
}

//c0:callback target=toastActivationCallbackQueryInterface
type toastActivationCallbackQueryInterfaceCB func(c uintptr, iid uintptr, out uintptr) uintptr

// ToastActivationCallbackQueryInterface makes fn what its callback calls and returns the callback's address.
func ToastActivationCallbackQueryInterface(fn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr) uintptr {
	toastActivationCallbackQueryInterfaceFn = fn
	return toastActivationCallbackQueryInterfaceCBAddr()
}

//c0:callback target=toastActivationCallbackRelease
type toastActivationCallbackReleaseCB func(c uintptr) uintptr

// ToastActivationCallbackRelease makes fn what its callback calls and returns the callback's address.
func ToastActivationCallbackRelease(fn func(unsafe.Pointer) uintptr) uintptr {
	toastActivationCallbackReleaseFn = fn
	return toastActivationCallbackReleaseCBAddr()
}

//c0:callback target=toastClassFactoryAddRef
type toastClassFactoryAddRefCB func(f uintptr) uintptr

// ToastClassFactoryAddRef makes fn what its callback calls and returns the callback's address.
func ToastClassFactoryAddRef(fn func(unsafe.Pointer) uintptr) uintptr {
	toastClassFactoryAddRefFn = fn
	return toastClassFactoryAddRefCBAddr()
}

//c0:callback target=toastClassFactoryCreate
type toastClassFactoryCreateCB func(f uintptr, outer uintptr, iid uintptr, out uintptr) uintptr

// ToastClassFactoryCreate makes fn what its callback calls and returns the callback's address.
func ToastClassFactoryCreate(fn func(unsafe.Pointer, uintptr, unsafe.Pointer, *unsafe.Pointer) uintptr) uintptr {
	toastClassFactoryCreateFn = fn
	return toastClassFactoryCreateCBAddr()
}

//c0:callback target=toastClassFactoryLock
type toastClassFactoryLockCB func(this uintptr, lock uintptr) uintptr

// ToastClassFactoryLock makes fn what its callback calls and returns the callback's address.
func ToastClassFactoryLock(fn func(unsafe.Pointer, uintptr) uintptr) uintptr {
	toastClassFactoryLockFn = fn
	return toastClassFactoryLockCBAddr()
}

//c0:callback target=toastClassFactoryQueryInterface
type toastClassFactoryQueryInterfaceCB func(f uintptr, iid uintptr, out uintptr) uintptr

// ToastClassFactoryQueryInterface makes fn what its callback calls and returns the callback's address.
func ToastClassFactoryQueryInterface(fn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr) uintptr {
	toastClassFactoryQueryInterfaceFn = fn
	return toastClassFactoryQueryInterfaceCBAddr()
}

//c0:callback target=toastClassFactoryRelease
type toastClassFactoryReleaseCB func(f uintptr) uintptr

// ToastClassFactoryRelease makes fn what its callback calls and returns the callback's address.
func ToastClassFactoryRelease(fn func(unsafe.Pointer) uintptr) uintptr {
	toastClassFactoryReleaseFn = fn
	return toastClassFactoryReleaseCBAddr()
}

// The callbacks of tsf.go.

//c0:callback target=tsfSinkAddRef
type tsfSinkAddRefCB func(s uintptr) uintptr

// TSFSinkAddRef makes fn what its callback calls and returns the callback's address.
func TSFSinkAddRef(fn func(unsafe.Pointer) uintptr) uintptr {
	tsfSinkAddRefFn = fn
	return tsfSinkAddRefCBAddr()
}

//c0:callback target=tsfSinkOnEndEdit
type tsfSinkOnEndEditCB func(s uintptr, context uintptr, ec uintptr, record uintptr) uintptr

// TSFSinkOnEndEdit makes fn what its callback calls and returns the callback's address.
func TSFSinkOnEndEdit(fn func(unsafe.Pointer, unsafe.Pointer, uintptr, unsafe.Pointer) uintptr) uintptr {
	tsfSinkOnEndEditFn = fn
	return tsfSinkOnEndEditCBAddr()
}

//c0:callback target=tsfSinkQueryInterface
type tsfSinkQueryInterfaceCB func(s uintptr, iid uintptr, out uintptr) uintptr

// TSFSinkQueryInterface makes fn what its callback calls and returns the callback's address.
func TSFSinkQueryInterface(fn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr) uintptr {
	tsfSinkQueryInterfaceFn = fn
	return tsfSinkQueryInterfaceCBAddr()
}

//c0:callback target=tsfSinkRelease
type tsfSinkReleaseCB func(s uintptr) uintptr

// TSFSinkRelease makes fn what its callback calls and returns the callback's address.
func TSFSinkRelease(fn func(unsafe.Pointer) uintptr) uintptr {
	tsfSinkReleaseFn = fn
	return tsfSinkReleaseCBAddr()
}

// The callbacks of uia_text.go.

//c0:callback target=uiaAddRef
type uiaAddRefCB func(i uintptr) uintptr

// UIAAddRef makes fn what its callback calls and returns the callback's address.
func UIAAddRef(fn func(unsafe.Pointer) uintptr) uintptr {
	uiaAddRefFn = fn
	return uiaAddRefCBAddr()
}

//c0:callback target=uiaQueryInterface
type uiaQueryInterfaceCB func(i uintptr, iid uintptr, out uintptr) uintptr

// UIAQueryInterface makes fn what its callback calls and returns the callback's address.
func UIAQueryInterface(fn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr) uintptr {
	uiaQueryInterfaceFn = fn
	return uiaQueryInterfaceCBAddr()
}

//c0:callback target=uiaRelease
type uiaReleaseCB func(i uintptr) uintptr

// UIARelease makes fn what its callback calls and returns the callback's address.
func UIARelease(fn func(unsafe.Pointer) uintptr) uintptr {
	uiaReleaseFn = fn
	return uiaReleaseCBAddr()
}

//c0:callback target=uiaTextAddRef
type uiaTextAddRefCB func(r uintptr) uintptr

// UIATextAddRef makes fn what its callback calls and returns the callback's address.
func UIATextAddRef(fn func(unsafe.Pointer) uintptr) uintptr {
	uiaTextAddRefFn = fn
	return uiaTextAddRefCBAddr()
}

//c0:callback target=uiaTextAttribute
type uiaTextAttributeCB func(r uintptr, id uintptr, out uintptr) uintptr

// UIATextAttribute makes fn what its callback calls and returns the callback's address.
func UIATextAttribute(fn func(unsafe.Pointer, uintptr, unsafe.Pointer) uintptr) uintptr {
	uiaTextAttributeFn = fn
	return uiaTextAttributeCBAddr()
}

//c0:callback target=uiaTextBounds
type uiaTextBoundsCB func(r uintptr, out uintptr) uintptr

// UIATextBounds makes fn what its callback calls and returns the callback's address.
func UIATextBounds(fn func(unsafe.Pointer, *uintptr) uintptr) uintptr {
	uiaTextBoundsFn = fn
	return uiaTextBoundsCBAddr()
}

//c0:callback target=uiaTextClone
type uiaTextCloneCB func(r uintptr, out uintptr) uintptr

// UIATextClone makes fn what its callback calls and returns the callback's address.
func UIATextClone(fn func(unsafe.Pointer, unsafe.Pointer) uintptr) uintptr {
	uiaTextCloneFn = fn
	return uiaTextCloneCBAddr()
}

//c0:callback target=uiaTextCompare
type uiaTextCompareCB func(r uintptr, other uintptr, out uintptr) uintptr

// UIATextCompare makes fn what its callback calls and returns the callback's address.
func UIATextCompare(fn func(unsafe.Pointer, unsafe.Pointer, *int32) uintptr) uintptr {
	uiaTextCompareFn = fn
	return uiaTextCompareCBAddr()
}

//c0:callback target=uiaTextCompareEndpoints
type uiaTextCompareEndpointsCB func(r uintptr, end uintptr, other uintptr, otherEnd uintptr, out uintptr) uintptr

// UIATextCompareEndpoints makes fn what its callback calls and returns the callback's address.
func UIATextCompareEndpoints(fn func(unsafe.Pointer, uintptr, unsafe.Pointer, uintptr, *int32) uintptr) uintptr {
	uiaTextCompareEndpointsFn = fn
	return uiaTextCompareEndpointsCBAddr()
}

//c0:callback target=uiaTextDocument
type uiaTextDocumentCB func(i uintptr, out uintptr) uintptr

// UIATextDocument makes fn what its callback calls and returns the callback's address.
func UIATextDocument(fn func(unsafe.Pointer, unsafe.Pointer) uintptr) uintptr {
	uiaTextDocumentFn = fn
	return uiaTextDocumentCBAddr()
}

//c0:callback target=uiaTextEnclosing
type uiaTextEnclosingCB func(r uintptr, out uintptr) uintptr

// UIATextEnclosing makes fn what its callback calls and returns the callback's address.
func UIATextEnclosing(fn func(unsafe.Pointer, *unsafe.Pointer) uintptr) uintptr {
	uiaTextEnclosingFn = fn
	return uiaTextEnclosingCBAddr()
}

//c0:callback target=uiaTextExpand
type uiaTextExpandCB func(r uintptr, unit uintptr) uintptr

// UIATextExpand makes fn what its callback calls and returns the callback's address.
func UIATextExpand(fn func(unsafe.Pointer, uintptr) uintptr) uintptr {
	uiaTextExpandFn = fn
	return uiaTextExpandCBAddr()
}

//c0:callback target=uiaTextFind
type uiaTextFindCB func(r uintptr, query uintptr, back int32, fold int32, out uintptr) uintptr

// UIATextFind makes fn what its callback calls and returns the callback's address.
func UIATextFind(fn func(unsafe.Pointer, *uint16, int32, int32, unsafe.Pointer) uintptr) uintptr {
	uiaTextFindFn = fn
	return uiaTextFindCBAddr()
}

//c0:callback target=uiaTextMove
type uiaTextMoveCB func(r uintptr, unit uintptr, count int32, out uintptr) uintptr

// UIATextMove makes fn what its callback calls and returns the callback's address.
func UIATextMove(fn func(unsafe.Pointer, uintptr, int32, *int32) uintptr) uintptr {
	uiaTextMoveFn = fn
	return uiaTextMoveCBAddr()
}

//c0:callback target=uiaTextMoveEndpoint
type uiaTextMoveEndpointCB func(r uintptr, end uintptr, unit uintptr, count int32, out uintptr) uintptr

// UIATextMoveEndpoint makes fn what its callback calls and returns the callback's address.
func UIATextMoveEndpoint(fn func(unsafe.Pointer, uintptr, uintptr, int32, *int32) uintptr) uintptr {
	uiaTextMoveEndpointFn = fn
	return uiaTextMoveEndpointCBAddr()
}

//c0:callback target=uiaTextQuery
type uiaTextQueryCB func(r uintptr, iid uintptr, out uintptr) uintptr

// UIATextQuery makes fn what its callback calls and returns the callback's address.
func UIATextQuery(fn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr) uintptr {
	uiaTextQueryFn = fn
	return uiaTextQueryCBAddr()
}

//c0:callback target=uiaTextRangeScrollIntoView
type uiaTextRangeScrollIntoViewCB func(r uintptr, align uintptr) uintptr

// UIATextRangeScrollIntoView makes fn what its callback calls and returns the callback's address.
func UIATextRangeScrollIntoView(fn func(unsafe.Pointer, uintptr) uintptr) uintptr {
	uiaTextRangeScrollIntoViewFn = fn
	return uiaTextRangeScrollIntoViewCBAddr()
}

//c0:callback target=uiaTextRangeGetChildren
type uiaTextRangeGetChildrenCB func(r uintptr, out uintptr) uintptr

// UIATextRangeGetChildren makes fn what its callback calls and returns the callback's address.
func UIATextRangeGetChildren(fn func(unsafe.Pointer, *uintptr) uintptr) uintptr {
	uiaTextRangeGetChildrenFn = fn
	return uiaTextRangeGetChildrenCBAddr()
}

//c0:callback target=uiaTextRead
type uiaTextReadCB func(r uintptr, limit int32, out uintptr) uintptr

// UIATextRead makes fn what its callback calls and returns the callback's address.
func UIATextRead(fn func(unsafe.Pointer, int32, *uintptr) uintptr) uintptr {
	uiaTextReadFn = fn
	return uiaTextReadCBAddr()
}

//c0:callback target=uiaTextRelease
type uiaTextReleaseCB func(r uintptr) uintptr

// UIATextRelease makes fn what its callback calls and returns the callback's address.
func UIATextRelease(fn func(unsafe.Pointer) uintptr) uintptr {
	uiaTextReleaseFn = fn
	return uiaTextReleaseCBAddr()
}

//c0:callback target=uiaTextSelect
type uiaTextSelectCB func(r uintptr) uintptr

// UIATextSelect makes fn what its callback calls and returns the callback's address.
func UIATextSelect(fn func(unsafe.Pointer) uintptr) uintptr {
	uiaTextSelectFn = fn
	return uiaTextSelectCBAddr()
}

//c0:callback target=uiaTextSelection
type uiaTextSelectionCB func(i uintptr, out uintptr) uintptr

// UIATextSelection makes fn what its callback calls and returns the callback's address.
func UIATextSelection(fn func(unsafe.Pointer, *uintptr) uintptr) uintptr {
	uiaTextSelectionFn = fn
	return uiaTextSelectionCBAddr()
}

//c0:callback target=uiaTextSetEndpoint
type uiaTextSetEndpointCB func(r uintptr, end uintptr, other uintptr, otherEnd uintptr) uintptr

// UIATextSetEndpoint makes fn what its callback calls and returns the callback's address.
func UIATextSetEndpoint(fn func(unsafe.Pointer, uintptr, unsafe.Pointer, uintptr) uintptr) uintptr {
	uiaTextSetEndpointFn = fn
	return uiaTextSetEndpointCBAddr()
}

//c0:callback target=uiaTextVisible
type uiaTextVisibleCB func(i uintptr, out uintptr) uintptr

// UIATextVisible makes fn what its callback calls and returns the callback's address.
func UIATextVisible(fn func(unsafe.Pointer, *uintptr) uintptr) uintptr {
	uiaTextVisibleFn = fn
	return uiaTextVisibleCBAddr()
}

//c0:callback target=uiaTextRangeFromChild
type uiaTextRangeFromChildCB func(i uintptr, child uintptr, out uintptr) uintptr

// UIATextRangeFromChild makes fn what its callback calls and returns the callback's address.
func UIATextRangeFromChild(fn func(unsafe.Pointer, uintptr, unsafe.Pointer) uintptr) uintptr {
	uiaTextRangeFromChildFn = fn
	return uiaTextRangeFromChildCBAddr()
}

//c0:callback target=uiaTextSupportedTextSelection
type uiaTextSupportedTextSelectionCB func(i uintptr, out uintptr) uintptr

// UIATextSupportedTextSelection makes fn what its callback calls and returns the callback's address.
func UIATextSupportedTextSelection(fn func(unsafe.Pointer, *int32) uintptr) uintptr {
	uiaTextSupportedTextSelectionFn = fn
	return uiaTextSupportedTextSelectionCBAddr()
}

//c0:callback target=unsupported
type unsupportedCB func(r uintptr) uintptr

// Unsupported makes fn what its callback calls and returns the callback's address.
func Unsupported(fn func(unsafe.Pointer) uintptr) uintptr {
	unsupportedFn = fn
	return unsupportedCBAddr()
}

// The callbacks of uia_thunk.go.

// The callbacks of uia_vtbl.go.

//c0:callback target=uiaBoundingRectangle
type uiaBoundingRectangleCB func(i uintptr, out uintptr) uintptr

// UIABoundingRectangle makes fn what its callback calls and returns the callback's address.
func UIABoundingRectangle(fn func(unsafe.Pointer, unsafe.Pointer) uintptr) uintptr {
	uiaBoundingRectangleFn = fn
	return uiaBoundingRectangleCBAddr()
}

//c0:callback target=uiaCanSelectMultiple
type uiaCanSelectMultipleCB func(i uintptr, out uintptr) uintptr

// UIACanSelectMultiple makes fn what its callback calls and returns the callback's address.
func UIACanSelectMultiple(fn func(unsafe.Pointer, *int32) uintptr) uintptr {
	uiaCanSelectMultipleFn = fn
	return uiaCanSelectMultipleCBAddr()
}

//c0:callback target=uiaCollapse
type uiaCollapseCB func(i uintptr) uintptr

// UIACollapse makes fn what its callback calls and returns the callback's address.
func UIACollapse(fn func(unsafe.Pointer) uintptr) uintptr {
	uiaCollapseFn = fn
	return uiaCollapseCBAddr()
}

//c0:callback target=uiaEmbeddedRoots
type uiaEmbeddedRootsCB func(i uintptr, out uintptr) uintptr

// UIAEmbeddedRoots makes fn what its callback calls and returns the callback's address.
func UIAEmbeddedRoots(fn func(unsafe.Pointer, *uintptr) uintptr) uintptr {
	uiaEmbeddedRootsFn = fn
	return uiaEmbeddedRootsCBAddr()
}

//c0:callback target=uiaExpand
type uiaExpandCB func(i uintptr) uintptr

// UIAExpand makes fn what its callback calls and returns the callback's address.
func UIAExpand(fn func(unsafe.Pointer) uintptr) uintptr {
	uiaExpandFn = fn
	return uiaExpandCBAddr()
}

//c0:callback target=uiaExpandState
type uiaExpandStateCB func(i uintptr, out uintptr) uintptr

// UIAExpandState makes fn what its callback calls and returns the callback's address.
func UIAExpandState(fn func(unsafe.Pointer, *int32) uintptr) uintptr {
	uiaExpandStateFn = fn
	return uiaExpandStateCBAddr()
}

//c0:callback target=uiaFieldValue
type uiaFieldValueCB func(i uintptr, out uintptr) uintptr

// UIAFieldValue makes fn what its callback calls and returns the callback's address.
func UIAFieldValue(fn func(unsafe.Pointer, *uintptr) uintptr) uintptr {
	uiaFieldValueFn = fn
	return uiaFieldValueCBAddr()
}

//c0:callback target=uiaFragmentRoot
type uiaFragmentRootCB func(i uintptr, out uintptr) uintptr

// UIAFragmentRoot makes fn what its callback calls and returns the callback's address.
func UIAFragmentRoot(fn func(unsafe.Pointer, *unsafe.Pointer) uintptr) uintptr {
	uiaFragmentRootFn = fn
	return uiaFragmentRootCBAddr()
}

//c0:callback target=uiaGetFocus
type uiaGetFocusCB func(i uintptr, out uintptr) uintptr

// UIAGetFocus makes fn what its callback calls and returns the callback's address.
func UIAGetFocus(fn func(unsafe.Pointer, *unsafe.Pointer) uintptr) uintptr {
	uiaGetFocusFn = fn
	return uiaGetFocusCBAddr()
}

//c0:callback target=uiaGetPatternProvider
type uiaGetPatternProviderCB func(i uintptr, id uintptr, out uintptr) uintptr

// UIAGetPatternProvider makes fn what its callback calls and returns the callback's address.
func UIAGetPatternProvider(fn func(unsafe.Pointer, uintptr, *unsafe.Pointer) uintptr) uintptr {
	uiaGetPatternProviderFn = fn
	return uiaGetPatternProviderCBAddr()
}

//c0:callback target=uiaGetPropertyValue
type uiaGetPropertyValueCB func(i uintptr, id uintptr, out uintptr) uintptr

// UIAGetPropertyValue makes fn what its callback calls and returns the callback's address.
func UIAGetPropertyValue(fn func(unsafe.Pointer, uintptr, unsafe.Pointer) uintptr) uintptr {
	uiaGetPropertyValueFn = fn
	return uiaGetPropertyValueCBAddr()
}

//c0:callback target=uiaGetSelection
type uiaGetSelectionCB func(i uintptr, out uintptr) uintptr

// UIAGetSelection makes fn what its callback calls and returns the callback's address.
func UIAGetSelection(fn func(unsafe.Pointer, *uintptr) uintptr) uintptr {
	uiaGetSelectionFn = fn
	return uiaGetSelectionCBAddr()
}

//c0:callback target=uiaHostProvider
type uiaHostProviderCB func(i uintptr, out uintptr) uintptr

// UIAHostProvider makes fn what its callback calls and returns the callback's address.
func UIAHostProvider(fn func(unsafe.Pointer, *uintptr) uintptr) uintptr {
	uiaHostProviderFn = fn
	return uiaHostProviderCBAddr()
}

//c0:callback target=uiaInvoke
type uiaInvokeCB func(i uintptr) uintptr

// UIAInvoke makes fn what its callback calls and returns the callback's address.
func UIAInvoke(fn func(unsafe.Pointer) uintptr) uintptr {
	uiaInvokeFn = fn
	return uiaInvokeCBAddr()
}

//c0:callback target=uiaIsSelected
type uiaIsSelectedCB func(i uintptr, out uintptr) uintptr

// UIAIsSelected makes fn what its callback calls and returns the callback's address.
func UIAIsSelected(fn func(unsafe.Pointer, *int32) uintptr) uintptr {
	uiaIsSelectedFn = fn
	return uiaIsSelectedCBAddr()
}

//c0:callback target=uiaNavigate
type uiaNavigateCB func(i uintptr, dir uintptr, out uintptr) uintptr

// UIANavigate makes fn what its callback calls and returns the callback's address.
func UIANavigate(fn func(unsafe.Pointer, uintptr, *unsafe.Pointer) uintptr) uintptr {
	uiaNavigateFn = fn
	return uiaNavigateCBAddr()
}

//c0:callback target=uiaNotImplemented
type uiaNotImplementedCB func(i uintptr) uintptr

// UIANotImplemented makes fn what its callback calls and returns the callback's address.
func UIANotImplemented(fn func(unsafe.Pointer) uintptr) uintptr {
	uiaNotImplementedFn = fn
	return uiaNotImplementedCBAddr()
}

//c0:callback target=uiaProviderOptions
type uiaProviderOptionsCB func(i uintptr, out uintptr) uintptr

// UIAProviderOptions makes fn what its callback calls and returns the callback's address.
func UIAProviderOptions(fn func(unsafe.Pointer, *int32) uintptr) uintptr {
	uiaProviderOptionsFn = fn
	return uiaProviderOptionsCBAddr()
}

//c0:callback target=uiaRangeMax
type uiaRangeMaxCB func(i uintptr, out uintptr) uintptr

// UIARangeMax makes fn what its callback calls and returns the callback's address.
func UIARangeMax(fn func(unsafe.Pointer, *float64) uintptr) uintptr {
	uiaRangeMaxFn = fn
	return uiaRangeMaxCBAddr()
}

//c0:callback target=uiaRangeMin
type uiaRangeMinCB func(i uintptr, out uintptr) uintptr

// UIARangeMin makes fn what its callback calls and returns the callback's address.
func UIARangeMin(fn func(unsafe.Pointer, *float64) uintptr) uintptr {
	uiaRangeMinFn = fn
	return uiaRangeMinCBAddr()
}

//c0:callback target=uiaRangeStep
type uiaRangeStepCB func(i uintptr, out uintptr) uintptr

// UIARangeStep makes fn what its callback calls and returns the callback's address.
func UIARangeStep(fn func(unsafe.Pointer, *float64) uintptr) uintptr {
	uiaRangeStepFn = fn
	return uiaRangeStepCBAddr()
}

//c0:callback target=uiaRangeValue
type uiaRangeValueCB func(i uintptr, out uintptr) uintptr

// UIARangeValue makes fn what its callback calls and returns the callback's address.
func UIARangeValue(fn func(unsafe.Pointer, *float64) uintptr) uintptr {
	uiaRangeValueFn = fn
	return uiaRangeValueCBAddr()
}

//c0:callback target=uiaReadOnly
type uiaReadOnlyCB func(i uintptr, out uintptr) uintptr

// UIAReadOnly makes fn what its callback calls and returns the callback's address.
func UIAReadOnly(fn func(unsafe.Pointer, *int32) uintptr) uintptr {
	uiaReadOnlyFn = fn
	return uiaReadOnlyCBAddr()
}

//c0:callback target=uiaRuntimeID
type uiaRuntimeIDCB func(i uintptr, out uintptr) uintptr

// UIARuntimeID makes fn what its callback calls and returns the callback's address.
func UIARuntimeID(fn func(unsafe.Pointer, *uintptr) uintptr) uintptr {
	uiaRuntimeIDFn = fn
	return uiaRuntimeIDCBAddr()
}

//c0:callback target=uiaSelect
type uiaSelectCB func(i uintptr) uintptr

// UIASelect makes fn what its callback calls and returns the callback's address.
func UIASelect(fn func(unsafe.Pointer) uintptr) uintptr {
	uiaSelectFn = fn
	return uiaSelectCBAddr()
}

//c0:callback target=uiaSelectionContainer
type uiaSelectionContainerCB func(i uintptr, out uintptr) uintptr

// UIASelectionContainer makes fn what its callback calls and returns the callback's address.
func UIASelectionContainer(fn func(unsafe.Pointer, *unsafe.Pointer) uintptr) uintptr {
	uiaSelectionContainerFn = fn
	return uiaSelectionContainerCBAddr()
}

//c0:callback target=uiaSelectionRequired
type uiaSelectionRequiredCB func(i uintptr, out uintptr) uintptr

// UIASelectionRequired makes fn what its callback calls and returns the callback's address.
func UIASelectionRequired(fn func(unsafe.Pointer, *int32) uintptr) uintptr {
	uiaSelectionRequiredFn = fn
	return uiaSelectionRequiredCBAddr()
}

//c0:callback target=uiaSetFieldValue
type uiaSetFieldValueCB func(i uintptr, text uintptr) uintptr

// UIASetFieldValue makes fn what its callback calls and returns the callback's address.
func UIASetFieldValue(fn func(unsafe.Pointer, *uint16) uintptr) uintptr {
	uiaSetFieldValueFn = fn
	return uiaSetFieldValueCBAddr()
}

//c0:callback target=uiaSetFocus
type uiaSetFocusCB func(i uintptr) uintptr

// UIASetFocus makes fn what its callback calls and returns the callback's address.
func UIASetFocus(fn func(unsafe.Pointer) uintptr) uintptr {
	uiaSetFocusFn = fn
	return uiaSetFocusCBAddr()
}

//c0:callback target=uiaToggleState
type uiaToggleStateCB func(i uintptr, out uintptr) uintptr

// UIAToggleState makes fn what its callback calls and returns the callback's address.
func UIAToggleState(fn func(unsafe.Pointer, *int32) uintptr) uintptr {
	uiaToggleStateFn = fn
	return uiaToggleStateCBAddr()
}

// The callbacks of valuedrag.go.

//c0:callback target=formatEnumAddRef
type formatEnumAddRefCB func(e uintptr) uintptr

// FormatEnumAddRef makes fn what its callback calls and returns the callback's address.
func FormatEnumAddRef(fn func(unsafe.Pointer) uintptr) uintptr {
	formatEnumAddRefFn = fn
	return formatEnumAddRefCBAddr()
}

//c0:callback target=formatEnumClone
type formatEnumCloneCB func(e uintptr, out uintptr) uintptr

// FormatEnumClone makes fn what its callback calls and returns the callback's address.
func FormatEnumClone(fn func(unsafe.Pointer, *unsafe.Pointer) uintptr) uintptr {
	formatEnumCloneFn = fn
	return formatEnumCloneCBAddr()
}

//c0:callback target=formatEnumNext
type formatEnumNextCB func(e uintptr, celtArg uintptr, rgelt uintptr, pceltFetched uintptr) uintptr

// FormatEnumNext makes fn what its callback calls and returns the callback's address.
func FormatEnumNext(fn func(unsafe.Pointer, uintptr, unsafe.Pointer, *uint32) uintptr) uintptr {
	formatEnumNextFn = fn
	return formatEnumNextCBAddr()
}

//c0:callback target=formatEnumQueryInterface
type formatEnumQueryInterfaceCB func(e uintptr, iid uintptr, out uintptr) uintptr

// FormatEnumQueryInterface makes fn what its callback calls and returns the callback's address.
func FormatEnumQueryInterface(fn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr) uintptr {
	formatEnumQueryInterfaceFn = fn
	return formatEnumQueryInterfaceCBAddr()
}

//c0:callback target=formatEnumRelease
type formatEnumReleaseCB func(e uintptr) uintptr

// FormatEnumRelease makes fn what its callback calls and returns the callback's address.
func FormatEnumRelease(fn func(unsafe.Pointer) uintptr) uintptr {
	formatEnumReleaseFn = fn
	return formatEnumReleaseCBAddr()
}

//c0:callback target=formatEnumReset
type formatEnumResetCB func(e uintptr) uintptr

// FormatEnumReset makes fn what its callback calls and returns the callback's address.
func FormatEnumReset(fn func(unsafe.Pointer) uintptr) uintptr {
	formatEnumResetFn = fn
	return formatEnumResetCBAddr()
}

//c0:callback target=formatEnumSkip
type formatEnumSkipCB func(e uintptr, celtArg uintptr) uintptr

// FormatEnumSkip makes fn what its callback calls and returns the callback's address.
func FormatEnumSkip(fn func(unsafe.Pointer, uintptr) uintptr) uintptr {
	formatEnumSkipFn = fn
	return formatEnumSkipCBAddr()
}

//c0:callback target=valueDataAddRef
type valueDataAddRefCB func(d uintptr) uintptr

// ValueDataAddRef makes fn what its callback calls and returns the callback's address.
func ValueDataAddRef(fn func(unsafe.Pointer) uintptr) uintptr {
	valueDataAddRefFn = fn
	return valueDataAddRefCBAddr()
}

//c0:callback target=valueDataDAdvise
type valueDataDAdviseCB func(this uintptr, pformatetc uintptr, advf uintptr, pAdvSink uintptr, pdwConnection uintptr) uintptr

// ValueDataDAdvise makes fn what its callback calls and returns the callback's address.
func ValueDataDAdvise(fn func(unsafe.Pointer, unsafe.Pointer, uintptr, uintptr, *uint32) uintptr) uintptr {
	valueDataDAdviseFn = fn
	return valueDataDAdviseCBAddr()
}

//c0:callback target=valueDataDUnadvise
type valueDataDUnadviseCB func(this uintptr, dwConnection uintptr) uintptr

// ValueDataDUnadvise makes fn what its callback calls and returns the callback's address.
func ValueDataDUnadvise(fn func(unsafe.Pointer, uintptr) uintptr) uintptr {
	valueDataDUnadviseFn = fn
	return valueDataDUnadviseCBAddr()
}

//c0:callback target=valueDataEnumDAdvise
type valueDataEnumDAdviseCB func(this uintptr, out uintptr) uintptr

// ValueDataEnumDAdvise makes fn what its callback calls and returns the callback's address.
func ValueDataEnumDAdvise(fn func(unsafe.Pointer, *unsafe.Pointer) uintptr) uintptr {
	valueDataEnumDAdviseFn = fn
	return valueDataEnumDAdviseCBAddr()
}

//c0:callback target=valueDataEnumFormatEtc
type valueDataEnumFormatEtcCB func(d uintptr, dir uintptr, out uintptr) uintptr

// ValueDataEnumFormatEtc makes fn what its callback calls and returns the callback's address.
func ValueDataEnumFormatEtc(fn func(unsafe.Pointer, uintptr, *unsafe.Pointer) uintptr) uintptr {
	valueDataEnumFormatEtcFn = fn
	return valueDataEnumFormatEtcCBAddr()
}

//c0:callback target=valueDataGetCanonicalFormatEtc
type valueDataGetCanonicalFormatEtcCB func(this uintptr, in uintptr, out uintptr) uintptr

// ValueDataGetCanonicalFormatEtc makes fn what its callback calls and returns the callback's address.
func ValueDataGetCanonicalFormatEtc(fn func(unsafe.Pointer, unsafe.Pointer, unsafe.Pointer) uintptr) uintptr {
	valueDataGetCanonicalFormatEtcFn = fn
	return valueDataGetCanonicalFormatEtcCBAddr()
}

//c0:callback target=valueDataGetData
type valueDataGetDataCB func(d uintptr, f uintptr, m uintptr) uintptr

// ValueDataGetData makes fn what its callback calls and returns the callback's address.
func ValueDataGetData(fn func(unsafe.Pointer, unsafe.Pointer, unsafe.Pointer) uintptr) uintptr {
	valueDataGetDataFn = fn
	return valueDataGetDataCBAddr()
}

//c0:callback target=valueDataGetDataHere
type valueDataGetDataHereCB func(this uintptr, pformatetc uintptr, pmedium uintptr) uintptr

// ValueDataGetDataHere makes fn what its callback calls and returns the callback's address.
func ValueDataGetDataHere(fn func(unsafe.Pointer, unsafe.Pointer, unsafe.Pointer) uintptr) uintptr {
	valueDataGetDataHereFn = fn
	return valueDataGetDataHereCBAddr()
}

//c0:callback target=valueDataQueryGetData
type valueDataQueryGetDataCB func(d uintptr, f uintptr) uintptr

// ValueDataQueryGetData makes fn what its callback calls and returns the callback's address.
func ValueDataQueryGetData(fn func(unsafe.Pointer, unsafe.Pointer) uintptr) uintptr {
	valueDataQueryGetDataFn = fn
	return valueDataQueryGetDataCBAddr()
}

//c0:callback target=valueDataQueryInterface
type valueDataQueryInterfaceCB func(d uintptr, iid uintptr, out uintptr) uintptr

// ValueDataQueryInterface makes fn what its callback calls and returns the callback's address.
func ValueDataQueryInterface(fn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr) uintptr {
	valueDataQueryInterfaceFn = fn
	return valueDataQueryInterfaceCBAddr()
}

//c0:callback target=valueDataRelease
type valueDataReleaseCB func(d uintptr) uintptr

// ValueDataRelease makes fn what its callback calls and returns the callback's address.
func ValueDataRelease(fn func(unsafe.Pointer) uintptr) uintptr {
	valueDataReleaseFn = fn
	return valueDataReleaseCBAddr()
}

//c0:callback target=valueDataSetData
type valueDataSetDataCB func(d uintptr, f uintptr, m uintptr, fRelease uintptr) uintptr

// ValueDataSetData makes fn what its callback calls and returns the callback's address.
func ValueDataSetData(fn func(unsafe.Pointer, unsafe.Pointer, unsafe.Pointer, uintptr) uintptr) uintptr {
	valueDataSetDataFn = fn
	return valueDataSetDataCBAddr()
}

//c0:callback target=valueDropSourceAddRef
type valueDropSourceAddRefCB func(s uintptr) uintptr

// ValueDropSourceAddRef makes fn what its callback calls and returns the callback's address.
func ValueDropSourceAddRef(fn func(unsafe.Pointer) uintptr) uintptr {
	valueDropSourceAddRefFn = fn
	return valueDropSourceAddRefCBAddr()
}

//c0:callback target=valueDropSourceGiveFeedback
type valueDropSourceGiveFeedbackCB func(this uintptr, dwEffect uintptr) uintptr

// ValueDropSourceGiveFeedback makes fn what its callback calls and returns the callback's address.
func ValueDropSourceGiveFeedback(fn func(unsafe.Pointer, uintptr) uintptr) uintptr {
	valueDropSourceGiveFeedbackFn = fn
	return valueDropSourceGiveFeedbackCBAddr()
}

//c0:callback target=valueDropSourceQueryContinueDrag
type valueDropSourceQueryContinueDragCB func(s uintptr, fEscapePressed uintptr, grfKeyState uintptr) uintptr

// ValueDropSourceQueryContinueDrag makes fn what its callback calls and returns the callback's address.
func ValueDropSourceQueryContinueDrag(fn func(unsafe.Pointer, uintptr, uintptr) uintptr) uintptr {
	valueDropSourceQueryContinueDragFn = fn
	return valueDropSourceQueryContinueDragCBAddr()
}

//c0:callback target=valueDropSourceQueryInterface
type valueDropSourceQueryInterfaceCB func(s uintptr, iid uintptr, out uintptr) uintptr

// ValueDropSourceQueryInterface makes fn what its callback calls and returns the callback's address.
func ValueDropSourceQueryInterface(fn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr) uintptr {
	valueDropSourceQueryInterfaceFn = fn
	return valueDropSourceQueryInterfaceCBAddr()
}

//c0:callback target=valueDropSourceRelease
type valueDropSourceReleaseCB func(s uintptr) uintptr

// ValueDropSourceRelease makes fn what its callback calls and returns the callback's address.
func ValueDropSourceRelease(fn func(unsafe.Pointer) uintptr) uintptr {
	valueDropSourceReleaseFn = fn
	return valueDropSourceReleaseCBAddr()
}

// The callbacks of webview2.go.

//c0:callback target=handlerAddRef
type handlerAddRefCB func(h uintptr) uintptr

// HandlerAddRef makes fn what its callback calls and returns the callback's address.
func HandlerAddRef(fn func(unsafe.Pointer) uintptr) uintptr {
	handlerAddRefFn = fn
	return handlerAddRefCBAddr()
}

//c0:callback target=handlerInvoke
type handlerInvokeCB func(h uintptr, a uintptr, b uintptr) uintptr

// HandlerInvoke makes fn what its callback calls and returns the callback's address.
func HandlerInvoke(fn func(unsafe.Pointer, uintptr, unsafe.Pointer) uintptr) uintptr {
	handlerInvokeFn = fn
	return handlerInvokeCBAddr()
}

//c0:callback target=handlerNotify
type handlerNotifyCB func(h uintptr, a uintptr, b uintptr, c uintptr) uintptr

// HandlerNotify makes fn what its callback calls and returns the callback's address.
func HandlerNotify(fn func(unsafe.Pointer, uintptr, uintptr, uintptr) uintptr) uintptr {
	handlerNotifyFn = fn
	return handlerNotifyCBAddr()
}

//c0:callback target=handlerQueryInterface
type handlerQueryInterfaceCB func(h uintptr, iid uintptr, out uintptr) uintptr

// HandlerQueryInterface makes fn what its callback calls and returns the callback's address.
func HandlerQueryInterface(fn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr) uintptr {
	handlerQueryInterfaceFn = fn
	return handlerQueryInterfaceCBAddr()
}

//c0:callback target=handlerRelease
type handlerReleaseCB func(h uintptr) uintptr

// HandlerRelease makes fn what its callback calls and returns the callback's address.
func HandlerRelease(fn func(unsafe.Pointer) uintptr) uintptr {
	handlerReleaseFn = fn
	return handlerReleaseCBAddr()
}

// The callbacks of webview2options.go.

//c0:callback target=notImpl
type notImplCB func(this uintptr, value uintptr) uintptr

// NotImpl makes fn what its callback calls and returns the callback's address.
func NotImpl(fn func(uintptr, uintptr) uintptr) uintptr {
	notImplFn = fn
	return notImplCBAddr()
}

//c0:callback target=nullString
type nullStringCB func(o uintptr, out uintptr) uintptr

// NullString makes fn what its callback calls and returns the callback's address.
func NullString(fn func(unsafe.Pointer, *uintptr) uintptr) uintptr {
	nullStringFn = fn
	return nullStringCBAddr()
}

//c0:callback target=webEnvironmentOptions4QueryInterface
type webEnvironmentOptions4QueryInterfaceCB func(this uintptr, iid uintptr, out uintptr) uintptr

// WebEnvironmentOptions4QueryInterface makes fn what its callback calls and returns the callback's address.
func WebEnvironmentOptions4QueryInterface(fn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr) uintptr {
	webEnvironmentOptions4QueryInterfaceFn = fn
	return webEnvironmentOptions4QueryInterfaceCBAddr()
}

//c0:callback target=webEnvironmentOptions4AddRef
type webEnvironmentOptions4AddRefCB func(this uintptr) uintptr

// WebEnvironmentOptions4AddRef makes fn what its callback calls and returns the callback's address.
func WebEnvironmentOptions4AddRef(fn func(unsafe.Pointer) uintptr) uintptr {
	webEnvironmentOptions4AddRefFn = fn
	return webEnvironmentOptions4AddRefCBAddr()
}

//c0:callback target=webEnvironmentOptions4Release
type webEnvironmentOptions4ReleaseCB func(this uintptr) uintptr

// WebEnvironmentOptions4Release makes fn what its callback calls and returns the callback's address.
func WebEnvironmentOptions4Release(fn func(unsafe.Pointer) uintptr) uintptr {
	webEnvironmentOptions4ReleaseFn = fn
	return webEnvironmentOptions4ReleaseCBAddr()
}

//c0:callback target=webEnvironmentOptions4GetCustomSchemeRegistrations
type webEnvironmentOptions4GetCustomSchemeRegistrationsCB func(this uintptr, count uintptr, out uintptr) uintptr

// WebEnvironmentOptions4GetCustomSchemeRegistrations makes fn what its callback calls and returns the callback's address.
func WebEnvironmentOptions4GetCustomSchemeRegistrations(fn func(unsafe.Pointer, *uint32, *uintptr) uintptr) uintptr {
	webEnvironmentOptions4GetCustomSchemeRegistrationsFn = fn
	return webEnvironmentOptions4GetCustomSchemeRegistrationsCBAddr()
}

//c0:callback target=webEnvironmentOptions4SetCustomSchemeRegistrations
type webEnvironmentOptions4SetCustomSchemeRegistrationsCB func(this uintptr, count uintptr, registrations uintptr) uintptr

// WebEnvironmentOptions4SetCustomSchemeRegistrations makes fn what its callback calls and returns the callback's address.
func WebEnvironmentOptions4SetCustomSchemeRegistrations(fn func(unsafe.Pointer, uintptr, uintptr) uintptr) uintptr {
	webEnvironmentOptions4SetCustomSchemeRegistrationsFn = fn
	return webEnvironmentOptions4SetCustomSchemeRegistrationsCBAddr()
}

//c0:callback target=webEnvironmentOptionsAdditionalBrowserArguments
type webEnvironmentOptionsAdditionalBrowserArgumentsCB func(o uintptr, out uintptr) uintptr

// WebEnvironmentOptionsAdditionalBrowserArguments makes fn what its callback calls and returns the callback's address.
func WebEnvironmentOptionsAdditionalBrowserArguments(fn func(unsafe.Pointer, *uintptr) uintptr) uintptr {
	webEnvironmentOptionsAdditionalBrowserArgumentsFn = fn
	return webEnvironmentOptionsAdditionalBrowserArgumentsCBAddr()
}

//c0:callback target=webEnvironmentOptionsTargetCompatibleBrowserVersion
type webEnvironmentOptionsTargetCompatibleBrowserVersionCB func(o uintptr, out uintptr) uintptr

// WebEnvironmentOptionsTargetCompatibleBrowserVersion makes fn what its callback calls and returns the callback's address.
func WebEnvironmentOptionsTargetCompatibleBrowserVersion(fn func(unsafe.Pointer, *uintptr) uintptr) uintptr {
	webEnvironmentOptionsTargetCompatibleBrowserVersionFn = fn
	return webEnvironmentOptionsTargetCompatibleBrowserVersionCBAddr()
}

//c0:callback target=webEnvironmentOptionsAllowSingleSignOn
type webEnvironmentOptionsAllowSingleSignOnCB func(o uintptr, out uintptr) uintptr

// WebEnvironmentOptionsAllowSingleSignOn makes fn what its callback calls and returns the callback's address.
func WebEnvironmentOptionsAllowSingleSignOn(fn func(unsafe.Pointer, *int32) uintptr) uintptr {
	webEnvironmentOptionsAllowSingleSignOnFn = fn
	return webEnvironmentOptionsAllowSingleSignOnCBAddr()
}

//c0:callback target=webOptionsAddRef
type webOptionsAddRefCB func(o uintptr) uintptr

// WebOptionsAddRef makes fn what its callback calls and returns the callback's address.
func WebOptionsAddRef(fn func(unsafe.Pointer) uintptr) uintptr {
	webOptionsAddRefFn = fn
	return webOptionsAddRefCBAddr()
}

//c0:callback target=webOptionsQueryInterface
type webOptionsQueryInterfaceCB func(o uintptr, iid uintptr, out uintptr) uintptr

// WebOptionsQueryInterface makes fn what its callback calls and returns the callback's address.
func WebOptionsQueryInterface(fn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr) uintptr {
	webOptionsQueryInterfaceFn = fn
	return webOptionsQueryInterfaceCBAddr()
}

//c0:callback target=webOptionsRelease
type webOptionsReleaseCB func(o uintptr) uintptr

// WebOptionsRelease makes fn what its callback calls and returns the callback's address.
func WebOptionsRelease(fn func(unsafe.Pointer) uintptr) uintptr {
	webOptionsReleaseFn = fn
	return webOptionsReleaseCBAddr()
}

//c0:callback target=webSchemeRegistrationQueryInterface
type webSchemeRegistrationQueryInterfaceCB func(r uintptr, iid uintptr, out uintptr) uintptr

// WebSchemeRegistrationQueryInterface makes fn what its callback calls and returns the callback's address.
func WebSchemeRegistrationQueryInterface(fn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr) uintptr {
	webSchemeRegistrationQueryInterfaceFn = fn
	return webSchemeRegistrationQueryInterfaceCBAddr()
}

//c0:callback target=webSchemeRegistrationAddRef
type webSchemeRegistrationAddRefCB func(r uintptr) uintptr

// WebSchemeRegistrationAddRef makes fn what its callback calls and returns the callback's address.
func WebSchemeRegistrationAddRef(fn func(unsafe.Pointer) uintptr) uintptr {
	webSchemeRegistrationAddRefFn = fn
	return webSchemeRegistrationAddRefCBAddr()
}

//c0:callback target=webSchemeRegistrationRelease
type webSchemeRegistrationReleaseCB func(r uintptr, out uintptr) uintptr

// WebSchemeRegistrationRelease makes fn what its callback calls and returns the callback's address.
func WebSchemeRegistrationRelease(fn func(unsafe.Pointer, *uintptr) uintptr) uintptr {
	webSchemeRegistrationReleaseFn = fn
	return webSchemeRegistrationReleaseCBAddr()
}

//c0:callback target=webSchemeRegistrationSchemeName
type webSchemeRegistrationSchemeNameCB func(r uintptr, out uintptr) uintptr

// WebSchemeRegistrationSchemeName makes fn what its callback calls and returns the callback's address.
func WebSchemeRegistrationSchemeName(fn func(unsafe.Pointer, *int32) uintptr) uintptr {
	webSchemeRegistrationSchemeNameFn = fn
	return webSchemeRegistrationSchemeNameCBAddr()
}

//c0:callback target=webSchemeRegistrationTreatAsSecure
type webSchemeRegistrationTreatAsSecureCB func(r uintptr, count uintptr, out uintptr) uintptr

// WebSchemeRegistrationTreatAsSecure makes fn what its callback calls and returns the callback's address.
func WebSchemeRegistrationTreatAsSecure(fn func(unsafe.Pointer, *uint32, *uintptr) uintptr) uintptr {
	webSchemeRegistrationTreatAsSecureFn = fn
	return webSchemeRegistrationTreatAsSecureCBAddr()
}

//c0:callback target=webSchemeRegistrationGetAllowedOrigins
type webSchemeRegistrationGetAllowedOriginsCB func(r uintptr, count uintptr, origins uintptr) uintptr

// WebSchemeRegistrationGetAllowedOrigins makes fn what its callback calls and returns the callback's address.
func WebSchemeRegistrationGetAllowedOrigins(fn func(unsafe.Pointer, uintptr, uintptr) uintptr) uintptr {
	webSchemeRegistrationGetAllowedOriginsFn = fn
	return webSchemeRegistrationGetAllowedOriginsCBAddr()
}

//c0:callback target=webSchemeRegistrationSetAllowedOrigins
type webSchemeRegistrationSetAllowedOriginsCB func(r uintptr, out uintptr) uintptr

// WebSchemeRegistrationSetAllowedOrigins makes fn what its callback calls and returns the callback's address.
func WebSchemeRegistrationSetAllowedOrigins(fn func(unsafe.Pointer, *int32) uintptr) uintptr {
	webSchemeRegistrationSetAllowedOriginsFn = fn
	return webSchemeRegistrationSetAllowedOriginsCBAddr()
}

//c0:callback target=webSchemeRelease
type webSchemeReleaseCB func(r uintptr) uintptr

// WebSchemeRelease makes fn what its callback calls and returns the callback's address.
func WebSchemeRelease(fn func(unsafe.Pointer) uintptr) uintptr {
	webSchemeReleaseFn = fn
	return webSchemeReleaseCBAddr()
}

// The callbacks of windows.go.

//c0:callback target=wndProc
type wndProcCB func(hwnd uintptr, message uint32, wParam uintptr, lParam uintptr) uintptr

// WndProc makes fn what its callback calls and returns the callback's address.
func WndProc(fn func(uintptr, uint32, uintptr, uintptr) uintptr) uintptr {
	wndProcFn = fn
	return wndProcCBAddr()
}

// voiceNotifyQueryInterfaceCB is IMMNotificationClient::QueryInterface of package voice's device notifier.
//
//c0:callback target=voiceNotifyQueryInterface
type voiceNotifyQueryInterfaceCB func(n uintptr, iid uintptr, out uintptr) uintptr

// VoiceNotifyQueryInterface makes fn what its callback calls and returns the callback's address.
func VoiceNotifyQueryInterface(fn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr) uintptr {
	voiceNotifyQueryInterfaceFn = fn
	return voiceNotifyQueryInterfaceCBAddr()
}

// voiceNotifyAddRefCB is IMMNotificationClient::AddRef of package voice's device notifier.
//
//c0:callback target=voiceNotifyAddRef
type voiceNotifyAddRefCB func(n uintptr) uintptr

// VoiceNotifyAddRef makes fn what its callback calls and returns the callback's address.
func VoiceNotifyAddRef(fn func(unsafe.Pointer) uintptr) uintptr {
	voiceNotifyAddRefFn = fn
	return voiceNotifyAddRefCBAddr()
}

// voiceNotifyReleaseCB is IMMNotificationClient::Release of package voice's device notifier.
//
//c0:callback target=voiceNotifyRelease
type voiceNotifyReleaseCB func(n uintptr) uintptr

// VoiceNotifyRelease makes fn what its callback calls and returns the callback's address.
func VoiceNotifyRelease(fn func(unsafe.Pointer) uintptr) uintptr {
	voiceNotifyReleaseFn = fn
	return voiceNotifyReleaseCBAddr()
}

// voiceNotifyDeviceStateChangedCB is IMMNotificationClient::OnDeviceStateChanged of package voice's device notifier.
//
//c0:callback target=voiceNotifyDeviceStateChanged
type voiceNotifyDeviceStateChangedCB func(n uintptr, id uintptr, state uintptr) uintptr

// VoiceNotifyDeviceStateChanged makes fn what its callback calls and returns the callback's address.
func VoiceNotifyDeviceStateChanged(fn func(unsafe.Pointer, *uint16, uint32) uintptr) uintptr {
	voiceNotifyDeviceStateChangedFn = fn
	return voiceNotifyDeviceStateChangedCBAddr()
}

// voiceNotifyDeviceAddedCB is IMMNotificationClient::OnDeviceAdded of package voice's device notifier.
//
//c0:callback target=voiceNotifyDeviceAdded
type voiceNotifyDeviceAddedCB func(n uintptr, id uintptr) uintptr

// VoiceNotifyDeviceAdded makes fn what its callback calls and returns the callback's address.
func VoiceNotifyDeviceAdded(fn func(unsafe.Pointer, *uint16) uintptr) uintptr {
	voiceNotifyDeviceAddedFn = fn
	return voiceNotifyDeviceAddedCBAddr()
}

// voiceNotifyDeviceRemovedCB is IMMNotificationClient::OnDeviceRemoved of package voice's device notifier.
//
//c0:callback target=voiceNotifyDeviceRemoved
type voiceNotifyDeviceRemovedCB func(n uintptr, id uintptr) uintptr

// VoiceNotifyDeviceRemoved makes fn what its callback calls and returns the callback's address.
func VoiceNotifyDeviceRemoved(fn func(unsafe.Pointer, *uint16) uintptr) uintptr {
	voiceNotifyDeviceRemovedFn = fn
	return voiceNotifyDeviceRemovedCBAddr()
}

// voiceNotifyDefaultDeviceChangedCB is IMMNotificationClient::OnDefaultDeviceChanged of package voice's device notifier.
//
//c0:callback target=voiceNotifyDefaultDeviceChanged
type voiceNotifyDefaultDeviceChangedCB func(n uintptr, flow uintptr, role uintptr, id uintptr) uintptr

// VoiceNotifyDefaultDeviceChanged makes fn what its callback calls and returns the callback's address.
func VoiceNotifyDefaultDeviceChanged(fn func(unsafe.Pointer, uint32, uint32, *uint16) uintptr) uintptr {
	voiceNotifyDefaultDeviceChangedFn = fn
	return voiceNotifyDefaultDeviceChangedCBAddr()
}

// microphoneNotifyQueryInterfaceCB is IMMNotificationClient::QueryInterface of package microphone's device notifier.
//
//c0:callback target=microphoneNotifyQueryInterface
type microphoneNotifyQueryInterfaceCB func(n uintptr, iid uintptr, out uintptr) uintptr

// MicrophoneNotifyQueryInterface makes fn what its callback calls and returns the callback's address.
func MicrophoneNotifyQueryInterface(fn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr) uintptr {
	microphoneNotifyQueryInterfaceFn = fn
	return microphoneNotifyQueryInterfaceCBAddr()
}

// microphoneNotifyAddRefCB is IMMNotificationClient::AddRef of package microphone's device notifier.
//
//c0:callback target=microphoneNotifyAddRef
type microphoneNotifyAddRefCB func(n uintptr) uintptr

// MicrophoneNotifyAddRef makes fn what its callback calls and returns the callback's address.
func MicrophoneNotifyAddRef(fn func(unsafe.Pointer) uintptr) uintptr {
	microphoneNotifyAddRefFn = fn
	return microphoneNotifyAddRefCBAddr()
}

// microphoneNotifyReleaseCB is IMMNotificationClient::Release of package microphone's device notifier.
//
//c0:callback target=microphoneNotifyRelease
type microphoneNotifyReleaseCB func(n uintptr) uintptr

// MicrophoneNotifyRelease makes fn what its callback calls and returns the callback's address.
func MicrophoneNotifyRelease(fn func(unsafe.Pointer) uintptr) uintptr {
	microphoneNotifyReleaseFn = fn
	return microphoneNotifyReleaseCBAddr()
}

// microphoneNotifyDeviceStateChangedCB is IMMNotificationClient::OnDeviceStateChanged of package microphone's device notifier.
//
//c0:callback target=microphoneNotifyDeviceStateChanged
type microphoneNotifyDeviceStateChangedCB func(n uintptr, id uintptr, state uintptr) uintptr

// MicrophoneNotifyDeviceStateChanged makes fn what its callback calls and returns the callback's address.
func MicrophoneNotifyDeviceStateChanged(fn func(unsafe.Pointer, *uint16, uint32) uintptr) uintptr {
	microphoneNotifyDeviceStateChangedFn = fn
	return microphoneNotifyDeviceStateChangedCBAddr()
}

// microphoneNotifyDeviceAddedCB is IMMNotificationClient::OnDeviceAdded of package microphone's device notifier.
//
//c0:callback target=microphoneNotifyDeviceAdded
type microphoneNotifyDeviceAddedCB func(n uintptr, id uintptr) uintptr

// MicrophoneNotifyDeviceAdded makes fn what its callback calls and returns the callback's address.
func MicrophoneNotifyDeviceAdded(fn func(unsafe.Pointer, *uint16) uintptr) uintptr {
	microphoneNotifyDeviceAddedFn = fn
	return microphoneNotifyDeviceAddedCBAddr()
}

// microphoneNotifyDeviceRemovedCB is IMMNotificationClient::OnDeviceRemoved of package microphone's device notifier.
//
//c0:callback target=microphoneNotifyDeviceRemoved
type microphoneNotifyDeviceRemovedCB func(n uintptr, id uintptr) uintptr

// MicrophoneNotifyDeviceRemoved makes fn what its callback calls and returns the callback's address.
func MicrophoneNotifyDeviceRemoved(fn func(unsafe.Pointer, *uint16) uintptr) uintptr {
	microphoneNotifyDeviceRemovedFn = fn
	return microphoneNotifyDeviceRemovedCBAddr()
}

// microphoneNotifyDefaultDeviceChangedCB is IMMNotificationClient::OnDefaultDeviceChanged of package microphone's device notifier.
//
//c0:callback target=microphoneNotifyDefaultDeviceChanged
type microphoneNotifyDefaultDeviceChangedCB func(n uintptr, flow uintptr, role uintptr, id uintptr) uintptr

// MicrophoneNotifyDefaultDeviceChanged makes fn what its callback calls and returns the callback's address.
func MicrophoneNotifyDefaultDeviceChanged(fn func(unsafe.Pointer, uint32, uint32, *uint16) uintptr) uintptr {
	microphoneNotifyDefaultDeviceChangedFn = fn
	return microphoneNotifyDefaultDeviceChangedCBAddr()
}

// screenCaptureEventQueryInterfaceCB is IUnknown::QueryInterface of package screencapture's WinRT event handlers.
//
//c0:callback target=screenCaptureEventQueryInterface
type screenCaptureEventQueryInterfaceCB func(h uintptr, iid uintptr, out uintptr) uintptr

// ScreenCaptureEventQueryInterface makes fn what its callback calls and returns the callback's address.
func ScreenCaptureEventQueryInterface(fn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr) uintptr {
	screenCaptureEventQueryInterfaceFn = fn
	return screenCaptureEventQueryInterfaceCBAddr()
}

// screenCaptureEventAddRefCB is IUnknown::AddRef of package screencapture's WinRT event handlers.
//
//c0:callback target=screenCaptureEventAddRef
type screenCaptureEventAddRefCB func(h uintptr) uintptr

// ScreenCaptureEventAddRef makes fn what its callback calls and returns the callback's address.
func ScreenCaptureEventAddRef(fn func(unsafe.Pointer) uintptr) uintptr {
	screenCaptureEventAddRefFn = fn
	return screenCaptureEventAddRefCBAddr()
}

// screenCaptureEventReleaseCB is IUnknown::Release of package screencapture's WinRT event handlers.
//
//c0:callback target=screenCaptureEventRelease
type screenCaptureEventReleaseCB func(h uintptr) uintptr

// ScreenCaptureEventRelease makes fn what its callback calls and returns the callback's address.
func ScreenCaptureEventRelease(fn func(unsafe.Pointer) uintptr) uintptr {
	screenCaptureEventReleaseFn = fn
	return screenCaptureEventReleaseCBAddr()
}

// screenCaptureEventInvokeCB is the Invoke of package screencapture's WinRT event handlers.
//
//c0:callback target=screenCaptureEventInvoke
type screenCaptureEventInvokeCB func(h uintptr, sender uintptr, args uintptr) uintptr

// ScreenCaptureEventInvoke makes fn what its callback calls and returns the callback's address.
func ScreenCaptureEventInvoke(fn func(unsafe.Pointer, uintptr, uintptr) uintptr) uintptr {
	screenCaptureEventInvokeFn = fn
	return screenCaptureEventInvokeCBAddr()
}

// screenCaptureMonitorFoundCB is the MONITORENUMPROC with which package screencapture lists displays.
//
//c0:callback target=screenCaptureMonitorFound
type screenCaptureMonitorFoundCB func(monitor uintptr, dc uintptr, rect uintptr, data uintptr) uintptr

// ScreenCaptureMonitorFound makes fn what its callback calls and returns the callback's address.
func ScreenCaptureMonitorFound(fn func(uintptr, uintptr, uintptr, uintptr) uintptr) uintptr {
	screenCaptureMonitorFoundFn = fn
	return screenCaptureMonitorFoundCBAddr()
}

// screenCaptureWindowFoundCB is the WNDENUMPROC with which package screencapture lists windows.
//
//c0:callback target=screenCaptureWindowFound
type screenCaptureWindowFoundCB func(hwnd uintptr, data uintptr) uintptr

// ScreenCaptureWindowFound makes fn what its callback calls and returns the callback's address.
func ScreenCaptureWindowFound(fn func(uintptr, uintptr) uintptr) uintptr {
	screenCaptureWindowFoundFn = fn
	return screenCaptureWindowFoundCBAddr()
}

// gamepadWndProcCB is the window procedure of package gamepad's raw input window.
//
//c0:callback target=gamepadWndProc
type gamepadWndProcCB func(hwnd uintptr, msg uintptr, wParam uintptr, lParam uintptr) uintptr

// GamepadWndProc makes fn what its callback calls and returns the callback's address.
func GamepadWndProc(fn func(uintptr, uint32, uintptr, uintptr) uintptr) uintptr {
	gamepadWndProcFn = fn
	return gamepadWndProcCBAddr()
}

// nativeExtLogCB is the native extension host's Log entry, which package nativeext gives the extensions it loads.
//
//c0:callback target=nativeExtLog
type nativeExtLogCB func(host uintptr, level uintptr, msg uintptr, n uintptr) uintptr

// NativeExtLog makes fn what its callback calls and returns the callback's address.
func NativeExtLog(fn func(uintptr, uintptr, uintptr, uintptr) uintptr) uintptr {
	nativeExtLogFn = fn
	return nativeExtLogCBAddr()
}

// nativeExtPostEngineCB is the native extension host's PostEngine entry, which package nativeext gives the extensions it loads.
//
//c0:callback target=nativeExtPostEngine
type nativeExtPostEngineCB func(host uintptr, task uintptr, data uintptr, outID uintptr) uintptr

// NativeExtPostEngine makes fn what its callback calls and returns the callback's address.
func NativeExtPostEngine(fn func(uintptr, uintptr, uintptr, uintptr) uintptr) uintptr {
	nativeExtPostEngineFn = fn
	return nativeExtPostEngineCBAddr()
}

// nativeExtCancelTaskCB is the native extension host's CancelTask entry, which package nativeext gives the extensions it loads.
//
//c0:callback target=nativeExtCancelTask
type nativeExtCancelTaskCB func(host uintptr, id uintptr) uintptr

// NativeExtCancelTask makes fn what its callback calls and returns the callback's address.
func NativeExtCancelTask(fn func(uintptr, uintptr) uintptr) uintptr {
	nativeExtCancelTaskFn = fn
	return nativeExtCancelTaskCBAddr()
}

// nativeExtInvokeHostCB is the native extension host's InvokeHost entry, which package nativeext gives the extensions it loads.
//
//c0:callback target=nativeExtInvokeHost
type nativeExtInvokeHostCB func(host uintptr, request uintptr) uintptr

// NativeExtInvokeHost makes fn what its callback calls and returns the callback's address.
func NativeExtInvokeHost(fn func(uintptr, uintptr) uintptr) uintptr {
	nativeExtInvokeHostFn = fn
	return nativeExtInvokeHostCBAddr()
}

// nativeExtCreateResourceCB is the native extension host's CreateResource entry, which package nativeext gives the extensions it loads.
//
//c0:callback target=nativeExtCreateResource
type nativeExtCreateResourceCB func(host uintptr, kind uintptr, release uintptr, data uintptr, outHandle uintptr) uintptr

// NativeExtCreateResource makes fn what its callback calls and returns the callback's address.
func NativeExtCreateResource(fn func(uintptr, uintptr, uintptr, uintptr, uintptr) uintptr) uintptr {
	nativeExtCreateResourceFn = fn
	return nativeExtCreateResourceCBAddr()
}

// nativeExtReleaseHandleCB is the native extension host's ReleaseHandle entry, which package nativeext gives the extensions it loads.
//
//c0:callback target=nativeExtReleaseHandle
type nativeExtReleaseHandleCB func(host uintptr, handle uintptr) uintptr

// NativeExtReleaseHandle makes fn what its callback calls and returns the callback's address.
func NativeExtReleaseHandle(fn func(uintptr, uintptr) uintptr) uintptr {
	nativeExtReleaseHandleFn = fn
	return nativeExtReleaseHandleCBAddr()
}
