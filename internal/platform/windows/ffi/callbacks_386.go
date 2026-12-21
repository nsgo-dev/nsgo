//go:build windows

package ffi

import (
	"syscall"
	"unsafe"
)

func MonoTransformQueryInterface(fn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr) uintptr {
	monoTransformQueryInterfaceFn = fn
	return syscall.NewCallback(monoTransformQueryInterface)
}

func MonoTransformGetInputStreamAttributes(fn func(unsafe.Pointer, uintptr, uintptr) uintptr) uintptr {
	monoTransformGetInputStreamAttributesFn = fn
	return syscall.NewCallback(monoTransformGetInputStreamAttributes)
}

func MonoTransformGetOutputStreamAttributes(fn func(unsafe.Pointer, uintptr, uintptr) uintptr) uintptr {
	monoTransformGetOutputStreamAttributesFn = fn
	return syscall.NewCallback(monoTransformGetOutputStreamAttributes)
}

func MonoTransformDeleteInputStream(fn func(unsafe.Pointer, uintptr) uintptr) uintptr {
	monoTransformDeleteInputStreamFn = fn
	return syscall.NewCallback(monoTransformDeleteInputStream)
}

func MonoTransformAddInputStreams(fn func(unsafe.Pointer, uintptr, uintptr) uintptr) uintptr {
	monoTransformAddInputStreamsFn = fn
	return syscall.NewCallback(monoTransformAddInputStreams)
}

func MonoTransformGetInputAvailableType(fn func(unsafe.Pointer, uint32, uint32, unsafe.Pointer) uintptr) uintptr {
	monoTransformGetInputAvailableTypeFn = fn
	return syscall.NewCallback(monoTransformGetInputAvailableType)
}

func MonoTransformGetOutputAvailableType(fn func(unsafe.Pointer, uint32, uint32, unsafe.Pointer) uintptr) uintptr {
	monoTransformGetOutputAvailableTypeFn = fn
	return syscall.NewCallback(monoTransformGetOutputAvailableType)
}

func MonoTransformSetInputType(fn func(unsafe.Pointer, uint32, unsafe.Pointer, uint32) uintptr) uintptr {
	monoTransformSetInputTypeFn = fn
	return syscall.NewCallback(monoTransformSetInputType)
}

func MonoTransformSetOutputType(fn func(unsafe.Pointer, uint32, unsafe.Pointer, uint32) uintptr) uintptr {
	monoTransformSetOutputTypeFn = fn
	return syscall.NewCallback(monoTransformSetOutputType)
}

func MonoTransformGetInputCurrentType(fn func(unsafe.Pointer, uint32, unsafe.Pointer) uintptr) uintptr {
	monoTransformGetInputCurrentTypeFn = fn
	return syscall.NewCallback(monoTransformGetInputCurrentType)
}

func MonoTransformGetOutputCurrentType(fn func(unsafe.Pointer, uint32, unsafe.Pointer) uintptr) uintptr {
	monoTransformGetOutputCurrentTypeFn = fn
	return syscall.NewCallback(monoTransformGetOutputCurrentType)
}

func MonoTransformAddRef(fn func(unsafe.Pointer) uintptr) uintptr {
	monoTransformAddRefFn = fn
	return syscall.NewCallback(monoTransformAddRef)
}

func MonoTransformGetInputStatus(fn func(unsafe.Pointer, uint32, *uint32) uintptr) uintptr {
	monoTransformGetInputStatusFn = fn
	return syscall.NewCallback(monoTransformGetInputStatus)
}

func MonoTransformGetOutputStatus(fn func(unsafe.Pointer, *uint32) uintptr) uintptr {
	monoTransformGetOutputStatusFn = fn
	return syscall.NewCallback(monoTransformGetOutputStatus)
}

func MonoTransformProcessEvent(fn func(unsafe.Pointer, uintptr, uintptr) uintptr) uintptr {
	monoTransformProcessEventFn = fn
	return syscall.NewCallback(monoTransformProcessEvent)
}

func MonoTransformProcessMessage(fn func(unsafe.Pointer, uintptr, uintptr) uintptr) uintptr {
	monoTransformProcessMessageFn = fn
	return syscall.NewCallback(monoTransformProcessMessage)
}

func MonoTransformProcessInput(fn func(unsafe.Pointer, uint32, unsafe.Pointer, uint32) uintptr) uintptr {
	monoTransformProcessInputFn = fn
	return syscall.NewCallback(monoTransformProcessInput)
}

func MonoTransformProcessOutput(fn func(unsafe.Pointer, uint32, uint32, unsafe.Pointer, *uint32) uintptr) uintptr {
	monoTransformProcessOutputFn = fn
	return syscall.NewCallback(monoTransformProcessOutput)
}

func MonoTransformRelease(fn func(unsafe.Pointer) uintptr) uintptr {
	monoTransformReleaseFn = fn
	return syscall.NewCallback(monoTransformRelease)
}

func MonoTransformGetStreamLimits(fn func(unsafe.Pointer, *uint32, *uint32, *uint32, *uint32) uintptr) uintptr {
	monoTransformGetStreamLimitsFn = fn
	return syscall.NewCallback(monoTransformGetStreamLimits)
}

func MonoTransformGetStreamCount(fn func(unsafe.Pointer, *uint32, *uint32) uintptr) uintptr {
	monoTransformGetStreamCountFn = fn
	return syscall.NewCallback(monoTransformGetStreamCount)
}

func MonoTransformGetStreamIDs(fn func(unsafe.Pointer, uintptr, uintptr, uintptr, uintptr) uintptr) uintptr {
	monoTransformGetStreamIDsFn = fn
	return syscall.NewCallback(monoTransformGetStreamIDs)
}

func MonoTransformGetInputStreamInfo(fn func(unsafe.Pointer, uint32, unsafe.Pointer) uintptr) uintptr {
	monoTransformGetInputStreamInfoFn = fn
	return syscall.NewCallback(monoTransformGetInputStreamInfo)
}

func MonoTransformGetOutputStreamInfo(fn func(unsafe.Pointer, uint32, unsafe.Pointer) uintptr) uintptr {
	monoTransformGetOutputStreamInfoFn = fn
	return syscall.NewCallback(monoTransformGetOutputStreamInfo)
}

func MonoTransformGetAttributes(fn func(unsafe.Pointer, uintptr) uintptr) uintptr {
	monoTransformGetAttributesFn = fn
	return syscall.NewCallback(monoTransformGetAttributes)
}

func WasapiNotifyAddRef(fn func(unsafe.Pointer) uintptr) uintptr {
	wasapiNotifyAddRefFn = fn
	return syscall.NewCallback(wasapiNotifyAddRef)
}

func WasapiNotifyDefaultDeviceChanged(fn func(unsafe.Pointer, uintptr, uintptr, *uint16) uintptr) uintptr {
	wasapiNotifyDefaultDeviceChangedFn = fn
	return syscall.NewCallback(wasapiNotifyDefaultDeviceChanged)
}

func WasapiNotifyDeviceAdded(fn func(unsafe.Pointer, *uint16) uintptr) uintptr {
	wasapiNotifyDeviceAddedFn = fn
	return syscall.NewCallback(wasapiNotifyDeviceAdded)
}

func WasapiNotifyDeviceRemoved(fn func(unsafe.Pointer, *uint16) uintptr) uintptr {
	wasapiNotifyDeviceRemovedFn = fn
	return syscall.NewCallback(wasapiNotifyDeviceRemoved)
}

func WasapiNotifyDeviceStateChanged(fn func(unsafe.Pointer, *uint16, uintptr) uintptr) uintptr {
	wasapiNotifyDeviceStateChangedFn = fn
	return syscall.NewCallback(wasapiNotifyDeviceStateChanged)
}

func WasapiNotifyQueryInterface(fn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr) uintptr {
	wasapiNotifyQueryInterfaceFn = fn
	return syscall.NewCallback(wasapiNotifyQueryInterface)
}

func WasapiNotifyRelease(fn func(unsafe.Pointer) uintptr) uintptr {
	wasapiNotifyReleaseFn = fn
	return syscall.NewCallback(wasapiNotifyRelease)
}

func UnhandledExceptionFilter(fn func(unsafe.Pointer) uintptr) uintptr {
	unhandledExceptionFilterFn = fn
	return syscall.NewCallback(unhandledExceptionFilter)
}

func DnsBrowseCompleted(fn func(uint32, uintptr, unsafe.Pointer) uintptr) uintptr {
	dnsBrowseCompletedFn = fn
	return syscall.NewCallback(dnsBrowseCompleted)
}

func DnsRegisterCompleted(fn func(uint32, uintptr, unsafe.Pointer) uintptr) uintptr {
	dnsRegisterCompletedFn = fn
	return syscall.NewCallback(dnsRegisterCompleted)
}

func DnsResolveCompleted(fn func(uint32, uintptr, unsafe.Pointer) uintptr) uintptr {
	dnsResolveCompletedFn = fn
	return syscall.NewCallback(dnsResolveCompleted)
}

func DropAddRef(fn func(unsafe.Pointer) uintptr) uintptr {
	dropAddRefFn = fn
	return syscall.NewCallback(dropAddRef)
}

func DropLeave(fn func(unsafe.Pointer) uintptr) uintptr {
	dropLeaveFn = fn
	return syscall.NewCallback(dropLeave)
}

func DropQueryInterface(fn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr) uintptr {
	dropQueryInterfaceFn = fn
	return syscall.NewCallback(dropQueryInterface)
}

func DropRelease(fn func(unsafe.Pointer) uintptr) uintptr {
	dropReleaseFn = fn
	return syscall.NewCallback(dropRelease)
}

func RootSubclassProc(fn func(uintptr, uintptr, uintptr, uintptr, uintptr, uintptr) uintptr) uintptr {
	rootSubclassProcFn = fn
	return syscall.NewCallback(rootSubclassProc)
}

func MonitorFound(fn func(uintptr, uintptr, uintptr, uintptr) uintptr) uintptr {
	monitorFoundFn = fn
	return syscall.NewCallback(monitorFound)
}

func ColorPickerWndProc(fn func(uintptr, uint32, uintptr, uintptr) uintptr) uintptr {
	colorPickerWndProcFn = fn
	return syscall.NewCallback(colorPickerWndProc)
}

func FrontmostChanged(fn func(uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr) uintptr) uintptr {
	frontmostChangedFn = fn
	return syscall.NewCallback(frontmostChanged)
}

func FrontmostFrameChild(fn func(uintptr, unsafe.Pointer) uintptr) uintptr {
	frontmostFrameChildFn = fn
	return syscall.NewCallback(frontmostFrameChild)
}

func NetworkInterfaceChanged(fn func(uintptr, uintptr, uintptr) uintptr) uintptr {
	networkInterfaceChangedFn = fn
	return syscall.NewCallback(networkInterfaceChanged)
}

func OutlinerAddRef(fn func(unsafe.Pointer) uintptr) uintptr {
	outlinerAddRefFn = fn
	return syscall.NewCallback(outlinerAddRef)
}

func OutlinerPixelsPerDip(fn func(unsafe.Pointer, uintptr, *float32) uintptr) uintptr {
	outlinerPixelsPerDipFn = fn
	return syscall.NewCallback(outlinerPixelsPerDip)
}

func OutlinerQueryInterface(fn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr) uintptr {
	outlinerQueryInterfaceFn = fn
	return syscall.NewCallback(outlinerQueryInterface)
}

func OutlinerRelease(fn func(unsafe.Pointer) uintptr) uintptr {
	outlinerReleaseFn = fn
	return syscall.NewCallback(outlinerRelease)
}

func OutlinerSnapping(fn func(unsafe.Pointer, uintptr, *int32) uintptr) uintptr {
	outlinerSnappingFn = fn
	return syscall.NewCallback(outlinerSnapping)
}

func OutlinerTransform(fn func(unsafe.Pointer, uintptr, unsafe.Pointer) uintptr) uintptr {
	outlinerTransformFn = fn
	return syscall.NewCallback(outlinerTransform)
}

func PopupProc(fn func(uintptr, uint32, uintptr, uintptr) uintptr) uintptr {
	popupProcFn = fn
	return syscall.NewCallback(popupProc)
}

func WinPointerHookProc(fn func(int32, uintptr, uintptr) uintptr) uintptr {
	winPointerHookProcFn = fn
	return syscall.NewCallback(winPointerHookProc)
}

func PreviewWindowProc(fn func(uintptr, uint32, uintptr, uintptr) uintptr) uintptr {
	previewWindowProcFn = fn
	return syscall.NewCallback(previewWindowProc)
}

func PreviewFrameAddRef(fn func(unsafe.Pointer) uintptr) uintptr {
	previewFrameAddRefFn = fn
	return syscall.NewCallback(previewFrameAddRef)
}

func PreviewFrameContext(fn func(unsafe.Pointer, unsafe.Pointer) uintptr) uintptr {
	previewFrameContextFn = fn
	return syscall.NewCallback(previewFrameContext)
}

func PreviewFrameQuery(fn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr) uintptr {
	previewFrameQueryFn = fn
	return syscall.NewCallback(previewFrameQuery)
}

func PreviewFrameRelease(fn func(unsafe.Pointer) uintptr) uintptr {
	previewFrameReleaseFn = fn
	return syscall.NewCallback(previewFrameRelease)
}

func PreviewFrameTranslate(fn func(unsafe.Pointer, unsafe.Pointer) uintptr) uintptr {
	previewFrameTranslateFn = fn
	return syscall.NewCallback(previewFrameTranslate)
}

func ReHostAddRef(fn func(unsafe.Pointer) uintptr) uintptr {
	reHostAddRefFn = fn
	return syscall.NewCallback(reHostAddRef)
}

func ReHostOnTxCharFormatChange(fn func(unsafe.Pointer, unsafe.Pointer) uintptr) uintptr {
	reHostOnTxCharFormatChangeFn = fn
	return syscall.NewCallback(reHostOnTxCharFormatChange)
}

func ReHostOnTxParaFormatChange(fn func(unsafe.Pointer, unsafe.Pointer) uintptr) uintptr {
	reHostOnTxParaFormatChangeFn = fn
	return syscall.NewCallback(reHostOnTxParaFormatChange)
}

func ReHostQueryInterface(fn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr) uintptr {
	reHostQueryInterfaceFn = fn
	return syscall.NewCallback(reHostQueryInterface)
}

func ReHostRelease(fn func(unsafe.Pointer) uintptr) uintptr {
	reHostReleaseFn = fn
	return syscall.NewCallback(reHostRelease)
}

func ReHostTxActivate(fn func(unsafe.Pointer, *int32) uintptr) uintptr {
	reHostTxActivateFn = fn
	return syscall.NewCallback(reHostTxActivate)
}

func ReHostTxClientToScreen(fn func(unsafe.Pointer, unsafe.Pointer) uintptr) uintptr {
	reHostTxClientToScreenFn = fn
	return syscall.NewCallback(reHostTxClientToScreen)
}

func ReHostTxCreateCaret(fn func(unsafe.Pointer, uintptr, uintptr, uintptr) uintptr) uintptr {
	reHostTxCreateCaretFn = fn
	return syscall.NewCallback(reHostTxCreateCaret)
}

func ReHostTxDeactivate(fn func(unsafe.Pointer, uintptr) uintptr) uintptr {
	reHostTxDeactivateFn = fn
	return syscall.NewCallback(reHostTxDeactivate)
}

func ReHostTxDestroyCaret(fn func(unsafe.Pointer) uintptr) uintptr {
	reHostTxDestroyCaretFn = fn
	return syscall.NewCallback(reHostTxDestroyCaret)
}

func ReHostTxEnableScrollBar(fn func(unsafe.Pointer, uintptr, uintptr) uintptr) uintptr {
	reHostTxEnableScrollBarFn = fn
	return syscall.NewCallback(reHostTxEnableScrollBar)
}

func ReHostTxFreeTextServicesNotification(fn func(unsafe.Pointer) uintptr) uintptr {
	reHostTxFreeTextServicesNotificationFn = fn
	return syscall.NewCallback(reHostTxFreeTextServicesNotification)
}

func ReHostTxGetAcceleratorPos(fn func(unsafe.Pointer, *int32) uintptr) uintptr {
	reHostTxGetAcceleratorPosFn = fn
	return syscall.NewCallback(reHostTxGetAcceleratorPos)
}

func ReHostTxGetBackStyle(fn func(unsafe.Pointer, *uint32) uintptr) uintptr {
	reHostTxGetBackStyleFn = fn
	return syscall.NewCallback(reHostTxGetBackStyle)
}

func ReHostTxGetCharFormat(fn func(unsafe.Pointer, unsafe.Pointer) uintptr) uintptr {
	reHostTxGetCharFormatFn = fn
	return syscall.NewCallback(reHostTxGetCharFormat)
}

func ReHostTxGetClientRect(fn func(unsafe.Pointer, unsafe.Pointer) uintptr) uintptr {
	reHostTxGetClientRectFn = fn
	return syscall.NewCallback(reHostTxGetClientRect)
}

func ReHostTxGetDC(fn func(unsafe.Pointer) uintptr) uintptr {
	reHostTxGetDCFn = fn
	return syscall.NewCallback(reHostTxGetDC)
}

func ReHostTxGetEastAsianFlags(fn func(unsafe.Pointer, *int32) uintptr) uintptr {
	reHostTxGetEastAsianFlagsFn = fn
	return syscall.NewCallback(reHostTxGetEastAsianFlags)
}

func ReHostTxGetEditStyle(fn func(unsafe.Pointer, uintptr, *uint32) uintptr) uintptr {
	reHostTxGetEditStyleFn = fn
	return syscall.NewCallback(reHostTxGetEditStyle)
}

func ReHostTxGetExtent(fn func(unsafe.Pointer, unsafe.Pointer) uintptr) uintptr {
	reHostTxGetExtentFn = fn
	return syscall.NewCallback(reHostTxGetExtent)
}

func ReHostTxGetHorzExtent(fn func(unsafe.Pointer, *int32) uintptr) uintptr {
	reHostTxGetHorzExtentFn = fn
	return syscall.NewCallback(reHostTxGetHorzExtent)
}

func ReHostTxGetMaxLength(fn func(unsafe.Pointer, *uint32) uintptr) uintptr {
	reHostTxGetMaxLengthFn = fn
	return syscall.NewCallback(reHostTxGetMaxLength)
}

func ReHostTxGetPalette(fn func(unsafe.Pointer) uintptr) uintptr {
	reHostTxGetPaletteFn = fn
	return syscall.NewCallback(reHostTxGetPalette)
}

func ReHostTxGetParaFormat(fn func(unsafe.Pointer, unsafe.Pointer) uintptr) uintptr {
	reHostTxGetParaFormatFn = fn
	return syscall.NewCallback(reHostTxGetParaFormat)
}

func ReHostTxGetPasswordChar(fn func(unsafe.Pointer, *uint16) uintptr) uintptr {
	reHostTxGetPasswordCharFn = fn
	return syscall.NewCallback(reHostTxGetPasswordChar)
}

func ReHostTxGetPropertyBits(fn func(unsafe.Pointer, uintptr, *uint32) uintptr) uintptr {
	reHostTxGetPropertyBitsFn = fn
	return syscall.NewCallback(reHostTxGetPropertyBits)
}

func ReHostTxGetScrollBars(fn func(unsafe.Pointer, *uint32) uintptr) uintptr {
	reHostTxGetScrollBarsFn = fn
	return syscall.NewCallback(reHostTxGetScrollBars)
}

func ReHostTxGetSelectionBarWidth(fn func(unsafe.Pointer, *int32) uintptr) uintptr {
	reHostTxGetSelectionBarWidthFn = fn
	return syscall.NewCallback(reHostTxGetSelectionBarWidth)
}

func ReHostTxGetSysColor(fn func(unsafe.Pointer, uintptr) uintptr) uintptr {
	reHostTxGetSysColorFn = fn
	return syscall.NewCallback(reHostTxGetSysColor)
}

func ReHostTxGetViewInset(fn func(unsafe.Pointer, unsafe.Pointer) uintptr) uintptr {
	reHostTxGetViewInsetFn = fn
	return syscall.NewCallback(reHostTxGetViewInset)
}

func ReHostTxGetWindow(fn func(unsafe.Pointer, *uintptr) uintptr) uintptr {
	reHostTxGetWindowFn = fn
	return syscall.NewCallback(reHostTxGetWindow)
}

func ReHostTxGetWindowStyles(fn func(unsafe.Pointer, *uint32, *uint32) uintptr) uintptr {
	reHostTxGetWindowStylesFn = fn
	return syscall.NewCallback(reHostTxGetWindowStyles)
}

func ReHostTxImmGetContext(fn func(unsafe.Pointer) uintptr) uintptr {
	reHostTxImmGetContextFn = fn
	return syscall.NewCallback(reHostTxImmGetContext)
}

func ReHostTxImmReleaseContext(fn func(unsafe.Pointer, uintptr) uintptr) uintptr {
	reHostTxImmReleaseContextFn = fn
	return syscall.NewCallback(reHostTxImmReleaseContext)
}

func ReHostTxInvalidateRect(fn func(unsafe.Pointer, uintptr, uintptr) uintptr) uintptr {
	reHostTxInvalidateRectFn = fn
	return syscall.NewCallback(reHostTxInvalidateRect)
}

func ReHostTxIsDoubleClickPending(fn func(unsafe.Pointer) uintptr) uintptr {
	reHostTxIsDoubleClickPendingFn = fn
	return syscall.NewCallback(reHostTxIsDoubleClickPending)
}

func ReHostTxKillTimer(fn func(unsafe.Pointer, uintptr) uintptr) uintptr {
	reHostTxKillTimerFn = fn
	return syscall.NewCallback(reHostTxKillTimer)
}

func ReHostTxNotify(fn func(unsafe.Pointer, uintptr, unsafe.Pointer) uintptr) uintptr {
	reHostTxNotifyFn = fn
	return syscall.NewCallback(reHostTxNotify)
}

func ReHostTxReleaseDC(fn func(unsafe.Pointer, uintptr) uintptr) uintptr {
	reHostTxReleaseDCFn = fn
	return syscall.NewCallback(reHostTxReleaseDC)
}

func ReHostTxScreenToClient(fn func(unsafe.Pointer, unsafe.Pointer) uintptr) uintptr {
	reHostTxScreenToClientFn = fn
	return syscall.NewCallback(reHostTxScreenToClient)
}

func ReHostTxScrollWindowEx(fn func(unsafe.Pointer, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr) uintptr) uintptr {
	reHostTxScrollWindowExFn = fn
	return syscall.NewCallback(reHostTxScrollWindowEx)
}

func ReHostTxSetCapture(fn func(unsafe.Pointer, uintptr) uintptr) uintptr {
	reHostTxSetCaptureFn = fn
	return syscall.NewCallback(reHostTxSetCapture)
}

func ReHostTxSetCaretPos(fn func(unsafe.Pointer, uintptr, uintptr) uintptr) uintptr {
	reHostTxSetCaretPosFn = fn
	return syscall.NewCallback(reHostTxSetCaretPos)
}

func ReHostTxSetCursor(fn func(unsafe.Pointer, uintptr, uintptr) uintptr) uintptr {
	reHostTxSetCursorFn = fn
	return syscall.NewCallback(reHostTxSetCursor)
}

func ReHostTxSetCursor2(fn func(unsafe.Pointer, uintptr, uintptr) uintptr) uintptr {
	reHostTxSetCursor2Fn = fn
	return syscall.NewCallback(reHostTxSetCursor2)
}

func ReHostTxSetFocus(fn func(unsafe.Pointer) uintptr) uintptr {
	reHostTxSetFocusFn = fn
	return syscall.NewCallback(reHostTxSetFocus)
}

func ReHostTxSetForegroundWindow(fn func(unsafe.Pointer) uintptr) uintptr {
	reHostTxSetForegroundWindowFn = fn
	return syscall.NewCallback(reHostTxSetForegroundWindow)
}

func ReHostTxSetScrollPos(fn func(unsafe.Pointer, uintptr, uintptr, uintptr) uintptr) uintptr {
	reHostTxSetScrollPosFn = fn
	return syscall.NewCallback(reHostTxSetScrollPos)
}

func ReHostTxSetScrollRange(fn func(unsafe.Pointer, uintptr, uintptr, uintptr, uintptr) uintptr) uintptr {
	reHostTxSetScrollRangeFn = fn
	return syscall.NewCallback(reHostTxSetScrollRange)
}

func ReHostTxSetTimer(fn func(unsafe.Pointer, uintptr, uintptr) uintptr) uintptr {
	reHostTxSetTimerFn = fn
	return syscall.NewCallback(reHostTxSetTimer)
}

func ReHostTxShowCaret(fn func(unsafe.Pointer, uintptr) uintptr) uintptr {
	reHostTxShowCaretFn = fn
	return syscall.NewCallback(reHostTxShowCaret)
}

func ReHostTxShowDropCaret(fn func(unsafe.Pointer, uintptr, uintptr, uintptr) uintptr) uintptr {
	reHostTxShowDropCaretFn = fn
	return syscall.NewCallback(reHostTxShowDropCaret)
}

func ReHostTxShowScrollBar(fn func(unsafe.Pointer, uintptr, uintptr) uintptr) uintptr {
	reHostTxShowScrollBarFn = fn
	return syscall.NewCallback(reHostTxShowScrollBar)
}

func ReHostTxViewChange(fn func(unsafe.Pointer, uintptr) uintptr) uintptr {
	reHostTxViewChangeFn = fn
	return syscall.NewCallback(reHostTxViewChange)
}

func InspectableGetIids(fn func(uintptr, *uint32, *unsafe.Pointer) uintptr) uintptr {
	inspectableGetIidsFn = fn
	return syscall.NewCallback(inspectableGetIids)
}

func InspectableGetRuntimeClassName(fn func(uintptr, *uintptr) uintptr) uintptr {
	inspectableGetRuntimeClassNameFn = fn
	return syscall.NewCallback(inspectableGetRuntimeClassName)
}

func InspectableGetTrustLevel(fn func(uintptr, *int32) uintptr) uintptr {
	inspectableGetTrustLevelFn = fn
	return syscall.NewCallback(inspectableGetTrustLevel)
}

func StorageIterableAddRef(fn func(unsafe.Pointer) uintptr) uintptr {
	storageIterableAddRefFn = fn
	return syscall.NewCallback(storageIterableAddRef)
}

func StorageIterableFirst(fn func(unsafe.Pointer, *unsafe.Pointer) uintptr) uintptr {
	storageIterableFirstFn = fn
	return syscall.NewCallback(storageIterableFirst)
}

func StorageIterableQueryInterface(fn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr) uintptr {
	storageIterableQueryInterfaceFn = fn
	return syscall.NewCallback(storageIterableQueryInterface)
}

func StorageIterableRelease(fn func(unsafe.Pointer) uintptr) uintptr {
	storageIterableReleaseFn = fn
	return syscall.NewCallback(storageIterableRelease)
}

func StorageIteratorAddRef(fn func(unsafe.Pointer) uintptr) uintptr {
	storageIteratorAddRefFn = fn
	return syscall.NewCallback(storageIteratorAddRef)
}

func StorageIteratorCurrent(fn func(unsafe.Pointer, *unsafe.Pointer) uintptr) uintptr {
	storageIteratorCurrentFn = fn
	return syscall.NewCallback(storageIteratorCurrent)
}

func StorageIteratorGetMany(fn func(unsafe.Pointer, uint32, unsafe.Pointer, *uint32) uintptr) uintptr {
	storageIteratorGetManyFn = fn
	return syscall.NewCallback(storageIteratorGetMany)
}

func StorageIteratorHasCurrent(fn func(unsafe.Pointer, *byte) uintptr) uintptr {
	storageIteratorHasCurrentFn = fn
	return syscall.NewCallback(storageIteratorHasCurrent)
}

func StorageIteratorMoveNext(fn func(unsafe.Pointer, *byte) uintptr) uintptr {
	storageIteratorMoveNextFn = fn
	return syscall.NewCallback(storageIteratorMoveNext)
}

func StorageIteratorQueryInterface(fn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr) uintptr {
	storageIteratorQueryInterfaceFn = fn
	return syscall.NewCallback(storageIteratorQueryInterface)
}

func StorageIteratorRelease(fn func(unsafe.Pointer) uintptr) uintptr {
	storageIteratorReleaseFn = fn
	return syscall.NewCallback(storageIteratorRelease)
}

func FileDialogEventsAddRef(fn func(unsafe.Pointer) uintptr) uintptr {
	fileDialogEventsAddRefFn = fn
	return syscall.NewCallback(fileDialogEventsAddRef)
}

func FileDialogEventsDefaultResponse(fn func(unsafe.Pointer, uintptr, uintptr, *uint32) uintptr) uintptr {
	fileDialogEventsDefaultResponseFn = fn
	return syscall.NewCallback(fileDialogEventsDefaultResponse)
}

func FileDialogEventsFileOK(fn func(unsafe.Pointer, unsafe.Pointer) uintptr) uintptr {
	fileDialogEventsFileOKFn = fn
	return syscall.NewCallback(fileDialogEventsFileOK)
}

func FileDialogEventsFolderChange(fn func(unsafe.Pointer, uintptr) uintptr) uintptr {
	fileDialogEventsFolderChangeFn = fn
	return syscall.NewCallback(fileDialogEventsFolderChange)
}

func FileDialogEventsOverwrite(fn func(unsafe.Pointer, uintptr, unsafe.Pointer, *uint32) uintptr) uintptr {
	fileDialogEventsOverwriteFn = fn
	return syscall.NewCallback(fileDialogEventsOverwrite)
}

func FileDialogEventsQueryInterface(fn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr) uintptr {
	fileDialogEventsQueryInterfaceFn = fn
	return syscall.NewCallback(fileDialogEventsQueryInterface)
}

func FileDialogEventsRelease(fn func(unsafe.Pointer) uintptr) uintptr {
	fileDialogEventsReleaseFn = fn
	return syscall.NewCallback(fileDialogEventsRelease)
}

func FileDialogEventsFolderChanging(fn func(unsafe.Pointer, uintptr, uintptr) uintptr) uintptr {
	fileDialogEventsFolderChangingFn = fn
	return syscall.NewCallback(fileDialogEventsFolderChanging)
}

func FileDialogEventsSelectionChange(fn func(unsafe.Pointer, uintptr) uintptr) uintptr {
	fileDialogEventsSelectionChangeFn = fn
	return syscall.NewCallback(fileDialogEventsSelectionChange)
}

func FileDialogEventsTypeChange(fn func(unsafe.Pointer, uintptr) uintptr) uintptr {
	fileDialogEventsTypeChangeFn = fn
	return syscall.NewCallback(fileDialogEventsTypeChange)
}

func RecycleSinkAddRef(fn func(unsafe.Pointer) uintptr) uintptr {
	recycleSinkAddRefFn = fn
	return syscall.NewCallback(recycleSinkAddRef)
}

func RecycleSinkPostDelete(fn func(unsafe.Pointer, uintptr, unsafe.Pointer, uintptr, unsafe.Pointer) uintptr) uintptr {
	recycleSinkPostDeleteFn = fn
	return syscall.NewCallback(recycleSinkPostDelete)
}

func RecycleSinkPreDelete(fn func(unsafe.Pointer, uintptr, unsafe.Pointer) uintptr) uintptr {
	recycleSinkPreDeleteFn = fn
	return syscall.NewCallback(recycleSinkPreDelete)
}

func RecycleSinkQueryInterface(fn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr) uintptr {
	recycleSinkQueryInterfaceFn = fn
	return syscall.NewCallback(recycleSinkQueryInterface)
}

func RecycleSinkRelease(fn func(unsafe.Pointer) uintptr) uintptr {
	recycleSinkReleaseFn = fn
	return syscall.NewCallback(recycleSinkRelease)
}

func RecycleSinkStartOperations(fn func(unsafe.Pointer) uintptr) uintptr {
	recycleSinkStartOperationsFn = fn
	return syscall.NewCallback(recycleSinkStartOperations)
}

func RecycleSinkPostNewItem(fn func(unsafe.Pointer, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr) uintptr) uintptr {
	recycleSinkPostNewItemFn = fn
	return syscall.NewCallback(recycleSinkPostNewItem)
}

func RecycleSinkUpdateProgress(fn func(unsafe.Pointer, uintptr, uintptr) uintptr) uintptr {
	recycleSinkUpdateProgressFn = fn
	return syscall.NewCallback(recycleSinkUpdateProgress)
}

func RecycleSinkResetTimer(fn func(unsafe.Pointer) uintptr) uintptr {
	recycleSinkResetTimerFn = fn
	return syscall.NewCallback(recycleSinkResetTimer)
}

func RecycleSinkPauseTimer(fn func(unsafe.Pointer) uintptr) uintptr {
	recycleSinkPauseTimerFn = fn
	return syscall.NewCallback(recycleSinkPauseTimer)
}

func RecycleSinkResumeTimer(fn func(unsafe.Pointer) uintptr) uintptr {
	recycleSinkResumeTimerFn = fn
	return syscall.NewCallback(recycleSinkResumeTimer)
}

func RecycleSinkFinishOperations(fn func(unsafe.Pointer, uintptr) uintptr) uintptr {
	recycleSinkFinishOperationsFn = fn
	return syscall.NewCallback(recycleSinkFinishOperations)
}

func RecycleSinkPreRenameItem(fn func(unsafe.Pointer, uintptr, uintptr, uintptr) uintptr) uintptr {
	recycleSinkPreRenameItemFn = fn
	return syscall.NewCallback(recycleSinkPreRenameItem)
}

func RecycleSinkPostRenameItem(fn func(unsafe.Pointer, uintptr, uintptr, uintptr, uintptr, uintptr) uintptr) uintptr {
	recycleSinkPostRenameItemFn = fn
	return syscall.NewCallback(recycleSinkPostRenameItem)
}

func RecycleSinkPreMoveItem(fn func(unsafe.Pointer, uintptr, uintptr, uintptr, uintptr) uintptr) uintptr {
	recycleSinkPreMoveItemFn = fn
	return syscall.NewCallback(recycleSinkPreMoveItem)
}

func RecycleSinkPostMoveItem(fn func(unsafe.Pointer, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr) uintptr) uintptr {
	recycleSinkPostMoveItemFn = fn
	return syscall.NewCallback(recycleSinkPostMoveItem)
}

func RecycleSinkPreCopyItem(fn func(unsafe.Pointer, uintptr, uintptr, uintptr, uintptr) uintptr) uintptr {
	recycleSinkPreCopyItemFn = fn
	return syscall.NewCallback(recycleSinkPreCopyItem)
}

func RecycleSinkPostCopyItem(fn func(unsafe.Pointer, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr) uintptr) uintptr {
	recycleSinkPostCopyItemFn = fn
	return syscall.NewCallback(recycleSinkPostCopyItem)
}

func RecycleSinkPreNewItem(fn func(unsafe.Pointer, uintptr, uintptr, uintptr) uintptr) uintptr {
	recycleSinkPreNewItemFn = fn
	return syscall.NewCallback(recycleSinkPreNewItem)
}

func InlineAddRef(fn func(unsafe.Pointer) uintptr) uintptr {
	inlineAddRefFn = fn
	return syscall.NewCallback(inlineAddRef)
}

func InlineDraw(fn func(unsafe.Pointer, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr) uintptr) uintptr {
	inlineDrawFn = fn
	return syscall.NewCallback(inlineDraw)
}

func InlineGetBreakConditions(fn func(unsafe.Pointer, *uint32, *uint32) uintptr) uintptr {
	inlineGetBreakConditionsFn = fn
	return syscall.NewCallback(inlineGetBreakConditions)
}

func InlineGetMetrics(fn func(unsafe.Pointer, unsafe.Pointer) uintptr) uintptr {
	inlineGetMetricsFn = fn
	return syscall.NewCallback(inlineGetMetrics)
}

func InlineGetOverhang(fn func(unsafe.Pointer, unsafe.Pointer) uintptr) uintptr {
	inlineGetOverhangFn = fn
	return syscall.NewCallback(inlineGetOverhang)
}

func InlineQueryInterface(fn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr) uintptr {
	inlineQueryInterfaceFn = fn
	return syscall.NewCallback(inlineQueryInterface)
}

func InlineRelease(fn func(unsafe.Pointer) uintptr) uintptr {
	inlineReleaseFn = fn
	return syscall.NewCallback(inlineRelease)
}

func HiddenEffectKeep(fn func(unsafe.Pointer) uintptr) uintptr {
	hiddenEffectKeepFn = fn
	return syscall.NewCallback(hiddenEffectKeep)
}

func HiddenEffectQueryInterface(fn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr) uintptr {
	hiddenEffectQueryInterfaceFn = fn
	return syscall.NewCallback(hiddenEffectQueryInterface)
}

func TextRendererCurrentTransform(fn func(unsafe.Pointer, uintptr, unsafe.Pointer) uintptr) uintptr {
	textRendererCurrentTransformFn = fn
	return syscall.NewCallback(textRendererCurrentTransform)
}

func TextRendererKeep(fn func(unsafe.Pointer) uintptr) uintptr {
	textRendererKeepFn = fn
	return syscall.NewCallback(textRendererKeep)
}

func TextRendererPixelSnappingDisabled(fn func(unsafe.Pointer, uintptr, *int32) uintptr) uintptr {
	textRendererPixelSnappingDisabledFn = fn
	return syscall.NewCallback(textRendererPixelSnappingDisabled)
}

func TextRendererPixelsPerDip(fn func(unsafe.Pointer, unsafe.Pointer, *float32) uintptr) uintptr {
	textRendererPixelsPerDipFn = fn
	return syscall.NewCallback(textRendererPixelsPerDip)
}

func TextRendererQueryInterface(fn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr) uintptr {
	textRendererQueryInterfaceFn = fn
	return syscall.NewCallback(textRendererQueryInterface)
}

func ToastActivationCallbackActivate(fn func(unsafe.Pointer, *uint16, *uint16, unsafe.Pointer, uint32) uintptr) uintptr {
	toastActivationCallbackActivateFn = fn
	return syscall.NewCallback(toastActivationCallbackActivate)
}

func ToastActivationCallbackAddRef(fn func(unsafe.Pointer) uintptr) uintptr {
	toastActivationCallbackAddRefFn = fn
	return syscall.NewCallback(toastActivationCallbackAddRef)
}

func ToastActivationCallbackQueryInterface(fn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr) uintptr {
	toastActivationCallbackQueryInterfaceFn = fn
	return syscall.NewCallback(toastActivationCallbackQueryInterface)
}

func ToastActivationCallbackRelease(fn func(unsafe.Pointer) uintptr) uintptr {
	toastActivationCallbackReleaseFn = fn
	return syscall.NewCallback(toastActivationCallbackRelease)
}

func ToastClassFactoryAddRef(fn func(unsafe.Pointer) uintptr) uintptr {
	toastClassFactoryAddRefFn = fn
	return syscall.NewCallback(toastClassFactoryAddRef)
}

func ToastClassFactoryCreate(fn func(unsafe.Pointer, uintptr, unsafe.Pointer, *unsafe.Pointer) uintptr) uintptr {
	toastClassFactoryCreateFn = fn
	return syscall.NewCallback(toastClassFactoryCreate)
}

func ToastClassFactoryLock(fn func(unsafe.Pointer, uintptr) uintptr) uintptr {
	toastClassFactoryLockFn = fn
	return syscall.NewCallback(toastClassFactoryLock)
}

func ToastClassFactoryQueryInterface(fn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr) uintptr {
	toastClassFactoryQueryInterfaceFn = fn
	return syscall.NewCallback(toastClassFactoryQueryInterface)
}

func ToastClassFactoryRelease(fn func(unsafe.Pointer) uintptr) uintptr {
	toastClassFactoryReleaseFn = fn
	return syscall.NewCallback(toastClassFactoryRelease)
}

func TSFSinkAddRef(fn func(unsafe.Pointer) uintptr) uintptr {
	tsfSinkAddRefFn = fn
	return syscall.NewCallback(tsfSinkAddRef)
}

func TSFSinkOnEndEdit(fn func(unsafe.Pointer, unsafe.Pointer, uintptr, unsafe.Pointer) uintptr) uintptr {
	tsfSinkOnEndEditFn = fn
	return syscall.NewCallback(tsfSinkOnEndEdit)
}

func TSFSinkQueryInterface(fn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr) uintptr {
	tsfSinkQueryInterfaceFn = fn
	return syscall.NewCallback(tsfSinkQueryInterface)
}

func TSFSinkRelease(fn func(unsafe.Pointer) uintptr) uintptr {
	tsfSinkReleaseFn = fn
	return syscall.NewCallback(tsfSinkRelease)
}

func UIAAddRef(fn func(unsafe.Pointer) uintptr) uintptr {
	uiaAddRefFn = fn
	return syscall.NewCallback(uiaAddRef)
}

func UIAQueryInterface(fn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr) uintptr {
	uiaQueryInterfaceFn = fn
	return syscall.NewCallback(uiaQueryInterface)
}

func UIARelease(fn func(unsafe.Pointer) uintptr) uintptr {
	uiaReleaseFn = fn
	return syscall.NewCallback(uiaRelease)
}

func UIATextAddRef(fn func(unsafe.Pointer) uintptr) uintptr {
	uiaTextAddRefFn = fn
	return syscall.NewCallback(uiaTextAddRef)
}

func UIATextAttribute(fn func(unsafe.Pointer, uintptr, unsafe.Pointer) uintptr) uintptr {
	uiaTextAttributeFn = fn
	return syscall.NewCallback(uiaTextAttribute)
}

func UIATextBounds(fn func(unsafe.Pointer, *uintptr) uintptr) uintptr {
	uiaTextBoundsFn = fn
	return syscall.NewCallback(uiaTextBounds)
}

func UIATextClone(fn func(unsafe.Pointer, unsafe.Pointer) uintptr) uintptr {
	uiaTextCloneFn = fn
	return syscall.NewCallback(uiaTextClone)
}

func UIATextCompare(fn func(unsafe.Pointer, unsafe.Pointer, *int32) uintptr) uintptr {
	uiaTextCompareFn = fn
	return syscall.NewCallback(uiaTextCompare)
}

func UIATextCompareEndpoints(fn func(unsafe.Pointer, uintptr, unsafe.Pointer, uintptr, *int32) uintptr) uintptr {
	uiaTextCompareEndpointsFn = fn
	return syscall.NewCallback(uiaTextCompareEndpoints)
}

func UIATextDocument(fn func(unsafe.Pointer, unsafe.Pointer) uintptr) uintptr {
	uiaTextDocumentFn = fn
	return syscall.NewCallback(uiaTextDocument)
}

func UIATextEnclosing(fn func(unsafe.Pointer, *unsafe.Pointer) uintptr) uintptr {
	uiaTextEnclosingFn = fn
	return syscall.NewCallback(uiaTextEnclosing)
}

func UIATextExpand(fn func(unsafe.Pointer, uintptr) uintptr) uintptr {
	uiaTextExpandFn = fn
	return syscall.NewCallback(uiaTextExpand)
}

func UIATextFind(fn func(unsafe.Pointer, *uint16, int32, int32, unsafe.Pointer) uintptr) uintptr {
	uiaTextFindFn = fn
	return syscall.NewCallback(uiaTextFind)
}

func UIATextMove(fn func(unsafe.Pointer, uintptr, int32, *int32) uintptr) uintptr {
	uiaTextMoveFn = fn
	return syscall.NewCallback(uiaTextMove)
}

func UIATextMoveEndpoint(fn func(unsafe.Pointer, uintptr, uintptr, int32, *int32) uintptr) uintptr {
	uiaTextMoveEndpointFn = fn
	return syscall.NewCallback(uiaTextMoveEndpoint)
}

func UIATextQuery(fn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr) uintptr {
	uiaTextQueryFn = fn
	return syscall.NewCallback(uiaTextQuery)
}

func UIATextRangeScrollIntoView(fn func(unsafe.Pointer, uintptr) uintptr) uintptr {
	uiaTextRangeScrollIntoViewFn = fn
	return syscall.NewCallback(uiaTextRangeScrollIntoView)
}

func UIATextRangeGetChildren(fn func(unsafe.Pointer, *uintptr) uintptr) uintptr {
	uiaTextRangeGetChildrenFn = fn
	return syscall.NewCallback(uiaTextRangeGetChildren)
}

func UIATextRead(fn func(unsafe.Pointer, int32, *uintptr) uintptr) uintptr {
	uiaTextReadFn = fn
	return syscall.NewCallback(uiaTextRead)
}

func UIATextRelease(fn func(unsafe.Pointer) uintptr) uintptr {
	uiaTextReleaseFn = fn
	return syscall.NewCallback(uiaTextRelease)
}

func UIATextSelect(fn func(unsafe.Pointer) uintptr) uintptr {
	uiaTextSelectFn = fn
	return syscall.NewCallback(uiaTextSelect)
}

func UIATextSelection(fn func(unsafe.Pointer, *uintptr) uintptr) uintptr {
	uiaTextSelectionFn = fn
	return syscall.NewCallback(uiaTextSelection)
}

func UIATextSetEndpoint(fn func(unsafe.Pointer, uintptr, unsafe.Pointer, uintptr) uintptr) uintptr {
	uiaTextSetEndpointFn = fn
	return syscall.NewCallback(uiaTextSetEndpoint)
}

func UIATextVisible(fn func(unsafe.Pointer, *uintptr) uintptr) uintptr {
	uiaTextVisibleFn = fn
	return syscall.NewCallback(uiaTextVisible)
}

func UIATextRangeFromChild(fn func(unsafe.Pointer, uintptr, unsafe.Pointer) uintptr) uintptr {
	uiaTextRangeFromChildFn = fn
	return syscall.NewCallback(uiaTextRangeFromChild)
}

func UIATextSupportedTextSelection(fn func(unsafe.Pointer, *int32) uintptr) uintptr {
	uiaTextSupportedTextSelectionFn = fn
	return syscall.NewCallback(uiaTextSupportedTextSelection)
}

func Unsupported(fn func(unsafe.Pointer) uintptr) uintptr {
	unsupportedFn = fn
	return syscall.NewCallback(unsupported)
}

func UIABoundingRectangle(fn func(unsafe.Pointer, unsafe.Pointer) uintptr) uintptr {
	uiaBoundingRectangleFn = fn
	return syscall.NewCallback(uiaBoundingRectangle)
}

func UIACanSelectMultiple(fn func(unsafe.Pointer, *int32) uintptr) uintptr {
	uiaCanSelectMultipleFn = fn
	return syscall.NewCallback(uiaCanSelectMultiple)
}

func UIACollapse(fn func(unsafe.Pointer) uintptr) uintptr {
	uiaCollapseFn = fn
	return syscall.NewCallback(uiaCollapse)
}

func UIAEmbeddedRoots(fn func(unsafe.Pointer, *uintptr) uintptr) uintptr {
	uiaEmbeddedRootsFn = fn
	return syscall.NewCallback(uiaEmbeddedRoots)
}

func UIAExpand(fn func(unsafe.Pointer) uintptr) uintptr {
	uiaExpandFn = fn
	return syscall.NewCallback(uiaExpand)
}

func UIAExpandState(fn func(unsafe.Pointer, *int32) uintptr) uintptr {
	uiaExpandStateFn = fn
	return syscall.NewCallback(uiaExpandState)
}

func UIAFieldValue(fn func(unsafe.Pointer, *uintptr) uintptr) uintptr {
	uiaFieldValueFn = fn
	return syscall.NewCallback(uiaFieldValue)
}

func UIAFragmentRoot(fn func(unsafe.Pointer, *unsafe.Pointer) uintptr) uintptr {
	uiaFragmentRootFn = fn
	return syscall.NewCallback(uiaFragmentRoot)
}

func UIAGetFocus(fn func(unsafe.Pointer, *unsafe.Pointer) uintptr) uintptr {
	uiaGetFocusFn = fn
	return syscall.NewCallback(uiaGetFocus)
}

func UIAGetPatternProvider(fn func(unsafe.Pointer, uintptr, *unsafe.Pointer) uintptr) uintptr {
	uiaGetPatternProviderFn = fn
	return syscall.NewCallback(uiaGetPatternProvider)
}

func UIAGetPropertyValue(fn func(unsafe.Pointer, uintptr, unsafe.Pointer) uintptr) uintptr {
	uiaGetPropertyValueFn = fn
	return syscall.NewCallback(uiaGetPropertyValue)
}

func UIAGetSelection(fn func(unsafe.Pointer, *uintptr) uintptr) uintptr {
	uiaGetSelectionFn = fn
	return syscall.NewCallback(uiaGetSelection)
}

func UIAHostProvider(fn func(unsafe.Pointer, *uintptr) uintptr) uintptr {
	uiaHostProviderFn = fn
	return syscall.NewCallback(uiaHostProvider)
}

func UIAInvoke(fn func(unsafe.Pointer) uintptr) uintptr {
	uiaInvokeFn = fn
	return syscall.NewCallback(uiaInvoke)
}

func UIAIsSelected(fn func(unsafe.Pointer, *int32) uintptr) uintptr {
	uiaIsSelectedFn = fn
	return syscall.NewCallback(uiaIsSelected)
}

func UIANavigate(fn func(unsafe.Pointer, uintptr, *unsafe.Pointer) uintptr) uintptr {
	uiaNavigateFn = fn
	return syscall.NewCallback(uiaNavigate)
}

func UIANotImplemented(fn func(unsafe.Pointer) uintptr) uintptr {
	uiaNotImplementedFn = fn
	return syscall.NewCallback(uiaNotImplemented)
}

func UIAProviderOptions(fn func(unsafe.Pointer, *int32) uintptr) uintptr {
	uiaProviderOptionsFn = fn
	return syscall.NewCallback(uiaProviderOptions)
}

func UIARangeMax(fn func(unsafe.Pointer, *float64) uintptr) uintptr {
	uiaRangeMaxFn = fn
	return syscall.NewCallback(uiaRangeMax)
}

func UIARangeMin(fn func(unsafe.Pointer, *float64) uintptr) uintptr {
	uiaRangeMinFn = fn
	return syscall.NewCallback(uiaRangeMin)
}

func UIARangeStep(fn func(unsafe.Pointer, *float64) uintptr) uintptr {
	uiaRangeStepFn = fn
	return syscall.NewCallback(uiaRangeStep)
}

func UIARangeValue(fn func(unsafe.Pointer, *float64) uintptr) uintptr {
	uiaRangeValueFn = fn
	return syscall.NewCallback(uiaRangeValue)
}

func UIAReadOnly(fn func(unsafe.Pointer, *int32) uintptr) uintptr {
	uiaReadOnlyFn = fn
	return syscall.NewCallback(uiaReadOnly)
}

func UIARuntimeID(fn func(unsafe.Pointer, *uintptr) uintptr) uintptr {
	uiaRuntimeIDFn = fn
	return syscall.NewCallback(uiaRuntimeID)
}

func UIASelect(fn func(unsafe.Pointer) uintptr) uintptr {
	uiaSelectFn = fn
	return syscall.NewCallback(uiaSelect)
}

func UIASelectionContainer(fn func(unsafe.Pointer, *unsafe.Pointer) uintptr) uintptr {
	uiaSelectionContainerFn = fn
	return syscall.NewCallback(uiaSelectionContainer)
}

func UIASelectionRequired(fn func(unsafe.Pointer, *int32) uintptr) uintptr {
	uiaSelectionRequiredFn = fn
	return syscall.NewCallback(uiaSelectionRequired)
}

func UIASetFieldValue(fn func(unsafe.Pointer, *uint16) uintptr) uintptr {
	uiaSetFieldValueFn = fn
	return syscall.NewCallback(uiaSetFieldValue)
}

func UIASetFocus(fn func(unsafe.Pointer) uintptr) uintptr {
	uiaSetFocusFn = fn
	return syscall.NewCallback(uiaSetFocus)
}

func UIAToggleState(fn func(unsafe.Pointer, *int32) uintptr) uintptr {
	uiaToggleStateFn = fn
	return syscall.NewCallback(uiaToggleState)
}

func FormatEnumAddRef(fn func(unsafe.Pointer) uintptr) uintptr {
	formatEnumAddRefFn = fn
	return syscall.NewCallback(formatEnumAddRef)
}

func FormatEnumClone(fn func(unsafe.Pointer, *unsafe.Pointer) uintptr) uintptr {
	formatEnumCloneFn = fn
	return syscall.NewCallback(formatEnumClone)
}

func FormatEnumNext(fn func(unsafe.Pointer, uintptr, unsafe.Pointer, *uint32) uintptr) uintptr {
	formatEnumNextFn = fn
	return syscall.NewCallback(formatEnumNext)
}

func FormatEnumQueryInterface(fn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr) uintptr {
	formatEnumQueryInterfaceFn = fn
	return syscall.NewCallback(formatEnumQueryInterface)
}

func FormatEnumRelease(fn func(unsafe.Pointer) uintptr) uintptr {
	formatEnumReleaseFn = fn
	return syscall.NewCallback(formatEnumRelease)
}

func FormatEnumReset(fn func(unsafe.Pointer) uintptr) uintptr {
	formatEnumResetFn = fn
	return syscall.NewCallback(formatEnumReset)
}

func FormatEnumSkip(fn func(unsafe.Pointer, uintptr) uintptr) uintptr {
	formatEnumSkipFn = fn
	return syscall.NewCallback(formatEnumSkip)
}

func ValueDataAddRef(fn func(unsafe.Pointer) uintptr) uintptr {
	valueDataAddRefFn = fn
	return syscall.NewCallback(valueDataAddRef)
}

func ValueDataDAdvise(fn func(unsafe.Pointer, unsafe.Pointer, uintptr, uintptr, *uint32) uintptr) uintptr {
	valueDataDAdviseFn = fn
	return syscall.NewCallback(valueDataDAdvise)
}

func ValueDataDUnadvise(fn func(unsafe.Pointer, uintptr) uintptr) uintptr {
	valueDataDUnadviseFn = fn
	return syscall.NewCallback(valueDataDUnadvise)
}

func ValueDataEnumDAdvise(fn func(unsafe.Pointer, *unsafe.Pointer) uintptr) uintptr {
	valueDataEnumDAdviseFn = fn
	return syscall.NewCallback(valueDataEnumDAdvise)
}

func ValueDataEnumFormatEtc(fn func(unsafe.Pointer, uintptr, *unsafe.Pointer) uintptr) uintptr {
	valueDataEnumFormatEtcFn = fn
	return syscall.NewCallback(valueDataEnumFormatEtc)
}

func ValueDataGetCanonicalFormatEtc(fn func(unsafe.Pointer, unsafe.Pointer, unsafe.Pointer) uintptr) uintptr {
	valueDataGetCanonicalFormatEtcFn = fn
	return syscall.NewCallback(valueDataGetCanonicalFormatEtc)
}

func ValueDataGetData(fn func(unsafe.Pointer, unsafe.Pointer, unsafe.Pointer) uintptr) uintptr {
	valueDataGetDataFn = fn
	return syscall.NewCallback(valueDataGetData)
}

func ValueDataGetDataHere(fn func(unsafe.Pointer, unsafe.Pointer, unsafe.Pointer) uintptr) uintptr {
	valueDataGetDataHereFn = fn
	return syscall.NewCallback(valueDataGetDataHere)
}

func ValueDataQueryGetData(fn func(unsafe.Pointer, unsafe.Pointer) uintptr) uintptr {
	valueDataQueryGetDataFn = fn
	return syscall.NewCallback(valueDataQueryGetData)
}

func ValueDataQueryInterface(fn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr) uintptr {
	valueDataQueryInterfaceFn = fn
	return syscall.NewCallback(valueDataQueryInterface)
}

func ValueDataRelease(fn func(unsafe.Pointer) uintptr) uintptr {
	valueDataReleaseFn = fn
	return syscall.NewCallback(valueDataRelease)
}

func ValueDataSetData(fn func(unsafe.Pointer, unsafe.Pointer, unsafe.Pointer, uintptr) uintptr) uintptr {
	valueDataSetDataFn = fn
	return syscall.NewCallback(valueDataSetData)
}

func ValueDropSourceAddRef(fn func(unsafe.Pointer) uintptr) uintptr {
	valueDropSourceAddRefFn = fn
	return syscall.NewCallback(valueDropSourceAddRef)
}

func ValueDropSourceGiveFeedback(fn func(unsafe.Pointer, uintptr) uintptr) uintptr {
	valueDropSourceGiveFeedbackFn = fn
	return syscall.NewCallback(valueDropSourceGiveFeedback)
}

func ValueDropSourceQueryContinueDrag(fn func(unsafe.Pointer, uintptr, uintptr) uintptr) uintptr {
	valueDropSourceQueryContinueDragFn = fn
	return syscall.NewCallback(valueDropSourceQueryContinueDrag)
}

func ValueDropSourceQueryInterface(fn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr) uintptr {
	valueDropSourceQueryInterfaceFn = fn
	return syscall.NewCallback(valueDropSourceQueryInterface)
}

func ValueDropSourceRelease(fn func(unsafe.Pointer) uintptr) uintptr {
	valueDropSourceReleaseFn = fn
	return syscall.NewCallback(valueDropSourceRelease)
}

func HandlerAddRef(fn func(unsafe.Pointer) uintptr) uintptr {
	handlerAddRefFn = fn
	return syscall.NewCallback(handlerAddRef)
}

func HandlerInvoke(fn func(unsafe.Pointer, uintptr, unsafe.Pointer) uintptr) uintptr {
	handlerInvokeFn = fn
	return syscall.NewCallback(handlerInvoke)
}

func HandlerNotify(fn func(unsafe.Pointer, uintptr, uintptr, uintptr) uintptr) uintptr {
	handlerNotifyFn = fn
	return syscall.NewCallback(handlerNotify)
}

func HandlerQueryInterface(fn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr) uintptr {
	handlerQueryInterfaceFn = fn
	return syscall.NewCallback(handlerQueryInterface)
}

func HandlerRelease(fn func(unsafe.Pointer) uintptr) uintptr {
	handlerReleaseFn = fn
	return syscall.NewCallback(handlerRelease)
}

func NotImpl(fn func(uintptr, uintptr) uintptr) uintptr {
	notImplFn = fn
	return syscall.NewCallback(notImpl)
}

func NullString(fn func(unsafe.Pointer, *uintptr) uintptr) uintptr {
	nullStringFn = fn
	return syscall.NewCallback(nullString)
}

func WebEnvironmentOptions4QueryInterface(fn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr) uintptr {
	webEnvironmentOptions4QueryInterfaceFn = fn
	return syscall.NewCallback(webEnvironmentOptions4QueryInterface)
}

func WebEnvironmentOptions4AddRef(fn func(unsafe.Pointer) uintptr) uintptr {
	webEnvironmentOptions4AddRefFn = fn
	return syscall.NewCallback(webEnvironmentOptions4AddRef)
}

func WebEnvironmentOptions4Release(fn func(unsafe.Pointer) uintptr) uintptr {
	webEnvironmentOptions4ReleaseFn = fn
	return syscall.NewCallback(webEnvironmentOptions4Release)
}

func WebEnvironmentOptions4GetCustomSchemeRegistrations(fn func(unsafe.Pointer, *uint32, *uintptr) uintptr) uintptr {
	webEnvironmentOptions4GetCustomSchemeRegistrationsFn = fn
	return syscall.NewCallback(webEnvironmentOptions4GetCustomSchemeRegistrations)
}

func WebEnvironmentOptions4SetCustomSchemeRegistrations(fn func(unsafe.Pointer, uintptr, uintptr) uintptr) uintptr {
	webEnvironmentOptions4SetCustomSchemeRegistrationsFn = fn
	return syscall.NewCallback(webEnvironmentOptions4SetCustomSchemeRegistrations)
}

func WebEnvironmentOptionsAdditionalBrowserArguments(fn func(unsafe.Pointer, *uintptr) uintptr) uintptr {
	webEnvironmentOptionsAdditionalBrowserArgumentsFn = fn
	return syscall.NewCallback(webEnvironmentOptionsAdditionalBrowserArguments)
}

func WebEnvironmentOptionsTargetCompatibleBrowserVersion(fn func(unsafe.Pointer, *uintptr) uintptr) uintptr {
	webEnvironmentOptionsTargetCompatibleBrowserVersionFn = fn
	return syscall.NewCallback(webEnvironmentOptionsTargetCompatibleBrowserVersion)
}

func WebEnvironmentOptionsAllowSingleSignOn(fn func(unsafe.Pointer, *int32) uintptr) uintptr {
	webEnvironmentOptionsAllowSingleSignOnFn = fn
	return syscall.NewCallback(webEnvironmentOptionsAllowSingleSignOn)
}

func WebOptionsAddRef(fn func(unsafe.Pointer) uintptr) uintptr {
	webOptionsAddRefFn = fn
	return syscall.NewCallback(webOptionsAddRef)
}

func WebOptionsQueryInterface(fn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr) uintptr {
	webOptionsQueryInterfaceFn = fn
	return syscall.NewCallback(webOptionsQueryInterface)
}

func WebOptionsRelease(fn func(unsafe.Pointer) uintptr) uintptr {
	webOptionsReleaseFn = fn
	return syscall.NewCallback(webOptionsRelease)
}

func WebSchemeRegistrationQueryInterface(fn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr) uintptr {
	webSchemeRegistrationQueryInterfaceFn = fn
	return syscall.NewCallback(webSchemeRegistrationQueryInterface)
}

func WebSchemeRegistrationAddRef(fn func(unsafe.Pointer) uintptr) uintptr {
	webSchemeRegistrationAddRefFn = fn
	return syscall.NewCallback(webSchemeRegistrationAddRef)
}

func WebSchemeRegistrationRelease(fn func(unsafe.Pointer, *uintptr) uintptr) uintptr {
	webSchemeRegistrationReleaseFn = fn
	return syscall.NewCallback(webSchemeRegistrationRelease)
}

func WebSchemeRegistrationSchemeName(fn func(unsafe.Pointer, *int32) uintptr) uintptr {
	webSchemeRegistrationSchemeNameFn = fn
	return syscall.NewCallback(webSchemeRegistrationSchemeName)
}

func WebSchemeRegistrationTreatAsSecure(fn func(unsafe.Pointer, *uint32, *uintptr) uintptr) uintptr {
	webSchemeRegistrationTreatAsSecureFn = fn
	return syscall.NewCallback(webSchemeRegistrationTreatAsSecure)
}

func WebSchemeRegistrationGetAllowedOrigins(fn func(unsafe.Pointer, uintptr, uintptr) uintptr) uintptr {
	webSchemeRegistrationGetAllowedOriginsFn = fn
	return syscall.NewCallback(webSchemeRegistrationGetAllowedOrigins)
}

func WebSchemeRegistrationSetAllowedOrigins(fn func(unsafe.Pointer, *int32) uintptr) uintptr {
	webSchemeRegistrationSetAllowedOriginsFn = fn
	return syscall.NewCallback(webSchemeRegistrationSetAllowedOrigins)
}

func WebSchemeRelease(fn func(unsafe.Pointer) uintptr) uintptr {
	webSchemeReleaseFn = fn
	return syscall.NewCallback(webSchemeRelease)
}

func WndProc(fn func(uintptr, uint32, uintptr, uintptr) uintptr) uintptr {
	wndProcFn = fn
	return syscall.NewCallback(wndProc)
}

func VoiceNotifyQueryInterface(fn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr) uintptr {
	voiceNotifyQueryInterfaceFn = fn
	return syscall.NewCallback(voiceNotifyQueryInterface)
}

func VoiceNotifyAddRef(fn func(unsafe.Pointer) uintptr) uintptr {
	voiceNotifyAddRefFn = fn
	return syscall.NewCallback(voiceNotifyAddRef)
}

func VoiceNotifyRelease(fn func(unsafe.Pointer) uintptr) uintptr {
	voiceNotifyReleaseFn = fn
	return syscall.NewCallback(voiceNotifyRelease)
}

func VoiceNotifyDeviceStateChanged(fn func(unsafe.Pointer, *uint16, uint32) uintptr) uintptr {
	voiceNotifyDeviceStateChangedFn = fn
	return syscall.NewCallback(voiceNotifyDeviceStateChanged)
}

func VoiceNotifyDeviceAdded(fn func(unsafe.Pointer, *uint16) uintptr) uintptr {
	voiceNotifyDeviceAddedFn = fn
	return syscall.NewCallback(voiceNotifyDeviceAdded)
}

func VoiceNotifyDeviceRemoved(fn func(unsafe.Pointer, *uint16) uintptr) uintptr {
	voiceNotifyDeviceRemovedFn = fn
	return syscall.NewCallback(voiceNotifyDeviceRemoved)
}

func VoiceNotifyDefaultDeviceChanged(fn func(unsafe.Pointer, uint32, uint32, *uint16) uintptr) uintptr {
	voiceNotifyDefaultDeviceChangedFn = fn
	return syscall.NewCallback(voiceNotifyDefaultDeviceChanged)
}

func MicrophoneNotifyQueryInterface(fn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr) uintptr {
	microphoneNotifyQueryInterfaceFn = fn
	return syscall.NewCallback(microphoneNotifyQueryInterface)
}

func MicrophoneNotifyAddRef(fn func(unsafe.Pointer) uintptr) uintptr {
	microphoneNotifyAddRefFn = fn
	return syscall.NewCallback(microphoneNotifyAddRef)
}

func MicrophoneNotifyRelease(fn func(unsafe.Pointer) uintptr) uintptr {
	microphoneNotifyReleaseFn = fn
	return syscall.NewCallback(microphoneNotifyRelease)
}

func MicrophoneNotifyDeviceStateChanged(fn func(unsafe.Pointer, *uint16, uint32) uintptr) uintptr {
	microphoneNotifyDeviceStateChangedFn = fn
	return syscall.NewCallback(microphoneNotifyDeviceStateChanged)
}

func MicrophoneNotifyDeviceAdded(fn func(unsafe.Pointer, *uint16) uintptr) uintptr {
	microphoneNotifyDeviceAddedFn = fn
	return syscall.NewCallback(microphoneNotifyDeviceAdded)
}

func MicrophoneNotifyDeviceRemoved(fn func(unsafe.Pointer, *uint16) uintptr) uintptr {
	microphoneNotifyDeviceRemovedFn = fn
	return syscall.NewCallback(microphoneNotifyDeviceRemoved)
}

func MicrophoneNotifyDefaultDeviceChanged(fn func(unsafe.Pointer, uint32, uint32, *uint16) uintptr) uintptr {
	microphoneNotifyDefaultDeviceChangedFn = fn
	return syscall.NewCallback(microphoneNotifyDefaultDeviceChanged)
}

func ScreenCaptureEventQueryInterface(fn func(unsafe.Pointer, unsafe.Pointer, *unsafe.Pointer) uintptr) uintptr {
	screenCaptureEventQueryInterfaceFn = fn
	return syscall.NewCallback(screenCaptureEventQueryInterface)
}

func ScreenCaptureEventAddRef(fn func(unsafe.Pointer) uintptr) uintptr {
	screenCaptureEventAddRefFn = fn
	return syscall.NewCallback(screenCaptureEventAddRef)
}

func ScreenCaptureEventRelease(fn func(unsafe.Pointer) uintptr) uintptr {
	screenCaptureEventReleaseFn = fn
	return syscall.NewCallback(screenCaptureEventRelease)
}

func ScreenCaptureEventInvoke(fn func(unsafe.Pointer, uintptr, uintptr) uintptr) uintptr {
	screenCaptureEventInvokeFn = fn
	return syscall.NewCallback(screenCaptureEventInvoke)
}

func ScreenCaptureMonitorFound(fn func(uintptr, uintptr, uintptr, uintptr) uintptr) uintptr {
	screenCaptureMonitorFoundFn = fn
	return syscall.NewCallback(screenCaptureMonitorFound)
}

func ScreenCaptureWindowFound(fn func(uintptr, uintptr) uintptr) uintptr {
	screenCaptureWindowFoundFn = fn
	return syscall.NewCallback(screenCaptureWindowFound)
}

func GamepadWndProc(fn func(uintptr, uint32, uintptr, uintptr) uintptr) uintptr {
	gamepadWndProcFn = fn
	return syscall.NewCallback(gamepadWndProc)
}

func NativeExtLog(fn func(uintptr, uintptr, uintptr, uintptr) uintptr) uintptr {
	nativeExtLogFn = fn
	return syscall.NewCallback(nativeExtLog)
}

func NativeExtPostEngine(fn func(uintptr, uintptr, uintptr, uintptr) uintptr) uintptr {
	nativeExtPostEngineFn = fn
	return syscall.NewCallback(nativeExtPostEngine)
}

func NativeExtCancelTask(fn func(uintptr, uintptr) uintptr) uintptr {
	nativeExtCancelTaskFn = fn
	return syscall.NewCallback(nativeExtCancelTask)
}

func NativeExtInvokeHost(fn func(uintptr, uintptr) uintptr) uintptr {
	nativeExtInvokeHostFn = fn
	return syscall.NewCallback(nativeExtInvokeHost)
}

func NativeExtCreateResource(fn func(uintptr, uintptr, uintptr, uintptr, uintptr) uintptr) uintptr {
	nativeExtCreateResourceFn = fn
	return syscall.NewCallback(nativeExtCreateResource)
}

func NativeExtReleaseHandle(fn func(uintptr, uintptr) uintptr) uintptr {
	nativeExtReleaseHandleFn = fn
	return syscall.NewCallback(nativeExtReleaseHandle)
}
