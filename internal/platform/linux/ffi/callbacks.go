//go:build linux && !android

package ffi

import "unsafe"

// A callback's target is a named function of this package, as c0 calls it
// directly; it forwards to a function variable the backend sets once,
// through the exported function of the callback's name, before that
// function hands the callback's address to C. The backend keeps the
// implementation, a closure included, and C never holds a Go pointer.

// The callbacks of access_document.go.

var accessTextAttributesFn func(uintptr, uint32, *uintptr, *uintptr, *uintptr, *uintptr) int32

//c0:callback conv=c target=accessTextAttributes
type accessTextAttributesCB func(text uintptr, offset uint32, n *uintptr, ranges *uintptr, names *uintptr, values *uintptr) int32

func accessTextAttributes(text uintptr, offset uint32, n *uintptr, ranges *uintptr, names *uintptr, values *uintptr) int32 {
	return accessTextAttributesFn(text, offset, n, ranges, names, values)
}

// AccessTextAttributes makes fn what its callback calls and returns the callback's address.
func AccessTextAttributes(fn func(uintptr, uint32, *uintptr, *uintptr, *uintptr, *uintptr) int32) uintptr {
	accessTextAttributesFn = fn
	return accessTextAttributesCBAddr()
}

var accessTextCaretFn func(uintptr) uint32

//c0:callback conv=c target=accessTextCaret
type accessTextCaretCB func(text uintptr) uint32

func accessTextCaret(text uintptr) uint32 { return accessTextCaretFn(text) }

// AccessTextCaret makes fn what its callback calls and returns the callback's address.
func AccessTextCaret(fn func(uintptr) uint32) uintptr {
	accessTextCaretFn = fn
	return accessTextCaretCBAddr()
}

var accessTextContentsFn func(uintptr, uint32, uint32) uintptr

//c0:callback conv=c target=accessTextContents
type accessTextContentsCB func(text uintptr, start uint32, end uint32) uintptr

func accessTextContents(text uintptr, start uint32, end uint32) uintptr {
	return accessTextContentsFn(text, start, end)
}

// AccessTextContents makes fn what its callback calls and returns the callback's address.
func AccessTextContents(fn func(uintptr, uint32, uint32) uintptr) uintptr {
	accessTextContentsFn = fn
	return accessTextContentsCBAddr()
}

var accessTextContentsAtFn func(uintptr, uint32, int32, *uint32, *uint32) uintptr

//c0:callback conv=c target=accessTextContentsAt
type accessTextContentsAtCB func(text uintptr, offset uint32, granularity int32, start *uint32, end *uint32) uintptr

func accessTextContentsAt(text uintptr, offset uint32, granularity int32, start *uint32, end *uint32) uintptr {
	return accessTextContentsAtFn(text, offset, granularity, start, end)
}

// AccessTextContentsAt makes fn what its callback calls and returns the callback's address.
func AccessTextContentsAt(fn func(uintptr, uint32, int32, *uint32, *uint32) uintptr) uintptr {
	accessTextContentsAtFn = fn
	return accessTextContentsAtCBAddr()
}

var accessTextDefaultAttributesFn func(uintptr, *uintptr, *uintptr)

//c0:callback conv=c target=accessTextDefaultAttributes
type accessTextDefaultAttributesCB func(entry uintptr, names *uintptr, values *uintptr)

func accessTextDefaultAttributes(entry uintptr, names *uintptr, values *uintptr) {
	accessTextDefaultAttributesFn(entry, names, values)
}

// AccessTextDefaultAttributes makes fn what its callback calls and returns the callback's address.
func AccessTextDefaultAttributes(fn func(uintptr, *uintptr, *uintptr)) uintptr {
	accessTextDefaultAttributesFn = fn
	return accessTextDefaultAttributesCBAddr()
}

var accessTextExtentsFn func(uintptr, uint32, uint32, unsafe.Pointer) int32

//c0:callback conv=c target=accessTextExtents
type accessTextExtentsCB func(text uintptr, start uint32, end uint32, out unsafe.Pointer) int32

func accessTextExtents(text uintptr, start uint32, end uint32, out unsafe.Pointer) int32 {
	return accessTextExtentsFn(text, start, end, out)
}

// AccessTextExtents makes fn what its callback calls and returns the callback's address.
func AccessTextExtents(fn func(uintptr, uint32, uint32, unsafe.Pointer) int32) uintptr {
	accessTextExtentsFn = fn
	return accessTextExtentsCBAddr()
}

var accessTextOffsetFn func(uintptr, unsafe.Pointer, *uint32) int32

//c0:callback conv=c target=accessTextOffset
type accessTextOffsetCB func(text uintptr, point unsafe.Pointer, offset *uint32) int32

func accessTextOffset(text uintptr, point unsafe.Pointer, offset *uint32) int32 {
	return accessTextOffsetFn(text, point, offset)
}

// AccessTextOffset makes fn what its callback calls and returns the callback's address.
func AccessTextOffset(fn func(uintptr, unsafe.Pointer, *uint32) int32) uintptr {
	accessTextOffsetFn = fn
	return accessTextOffsetCBAddr()
}

var accessTextSelectionFn func(uintptr, *uintptr, *uintptr) int32

//c0:callback conv=c target=accessTextSelection
type accessTextSelectionCB func(text uintptr, n *uintptr, ranges *uintptr) int32

func accessTextSelection(text uintptr, n *uintptr, ranges *uintptr) int32 {
	return accessTextSelectionFn(text, n, ranges)
}

// AccessTextSelection makes fn what its callback calls and returns the callback's address.
func AccessTextSelection(fn func(uintptr, *uintptr, *uintptr) int32) uintptr {
	accessTextSelectionFn = fn
	return accessTextSelectionCBAddr()
}

var accessTextSetCaretFn func(uintptr, uint32) int32

//c0:callback conv=c target=accessTextSetCaret
type accessTextSetCaretCB func(text uintptr, offset uint32) int32

func accessTextSetCaret(text uintptr, offset uint32) int32 { return accessTextSetCaretFn(text, offset) }

// AccessTextSetCaret makes fn what its callback calls and returns the callback's address.
func AccessTextSetCaret(fn func(uintptr, uint32) int32) uintptr {
	accessTextSetCaretFn = fn
	return accessTextSetCaretCBAddr()
}

var accessTextSetSelectionFn func(uintptr, uintptr, unsafe.Pointer) int32

//c0:callback conv=c target=accessTextSetSelection
type accessTextSetSelectionCB func(text uintptr, i uintptr, r unsafe.Pointer) int32

func accessTextSetSelection(text uintptr, i uintptr, r unsafe.Pointer) int32 {
	return accessTextSetSelectionFn(text, i, r)
}

// AccessTextSetSelection makes fn what its callback calls and returns the callback's address.
func AccessTextSetSelection(fn func(uintptr, uintptr, unsafe.Pointer) int32) uintptr {
	accessTextSetSelectionFn = fn
	return accessTextSetSelectionCBAddr()
}

var entryTextDeletedFn func(uintptr, int32, int32, uintptr)

//c0:callback conv=c target=entryTextDeleted
type entryTextDeletedCB func(text uintptr, start int32, end int32, entry uintptr)

func entryTextDeleted(text uintptr, start int32, end int32, entry uintptr) {
	entryTextDeletedFn(text, start, end, entry)
}

// EntryTextDeleted makes fn what its callback calls and returns the callback's address.
func EntryTextDeleted(fn func(uintptr, int32, int32, uintptr)) uintptr {
	entryTextDeletedFn = fn
	return entryTextDeletedCBAddr()
}

var entryTextInitFn func(uintptr, uintptr)

//c0:callback conv=c target=entryTextInit
type entryTextInitCB func(iface uintptr, data uintptr)

func entryTextInit(iface uintptr, data uintptr) { entryTextInitFn(iface, data) }

// EntryTextInit makes fn what its callback calls and returns the callback's address.
func EntryTextInit(fn func(uintptr, uintptr)) uintptr {
	entryTextInitFn = fn
	return entryTextInitCBAddr()
}

var entryTextInsertedFn func(uintptr, uintptr, int32, *int32, uintptr)

//c0:callback conv=c target=entryTextInserted
type entryTextInsertedCB func(text uintptr, inserted uintptr, length int32, position *int32, entry uintptr)

func entryTextInserted(text uintptr, inserted uintptr, length int32, position *int32, entry uintptr) {
	entryTextInsertedFn(text, inserted, length, position, entry)
}

// EntryTextInserted makes fn what its callback calls and returns the callback's address.
func EntryTextInserted(fn func(uintptr, uintptr, int32, *int32, uintptr)) uintptr {
	entryTextInsertedFn = fn
	return entryTextInsertedCBAddr()
}

var entryTextNotifyFn func(uintptr, uintptr, uintptr)

//c0:callback conv=c target=entryTextNotify
type entryTextNotifyCB func(text uintptr, pspec uintptr, entry uintptr)

func entryTextNotify(text uintptr, pspec uintptr, entry uintptr) {
	entryTextNotifyFn(text, pspec, entry)
}

// EntryTextNotify makes fn what its callback calls and returns the callback's address.
func EntryTextNotify(fn func(uintptr, uintptr, uintptr)) uintptr {
	entryTextNotifyFn = fn
	return entryTextNotifyCBAddr()
}

// The callbacks of audio.go.

var audioRouteBusMessageFn func(uintptr, uintptr, uintptr) int32

//c0:callback conv=c target=audioRouteBusMessage
type audioRouteBusMessageCB func(bus uintptr, msg uintptr, handle uintptr) int32

func audioRouteBusMessage(bus uintptr, msg uintptr, handle uintptr) int32 {
	return audioRouteBusMessageFn(bus, msg, handle)
}

// AudioRouteBusMessage makes fn what its callback calls and returns the callback's address.
func AudioRouteBusMessage(fn func(uintptr, uintptr, uintptr) int32) uintptr {
	audioRouteBusMessageFn = fn
	return audioRouteBusMessageCBAddr()
}

var audioTickFn func(uintptr) int32

//c0:callback conv=c target=audioTick
type audioTickCB func(handle uintptr) int32

func audioTick(handle uintptr) int32 { return audioTickFn(handle) }

// AudioTick makes fn what its callback calls and returns the callback's address.
func AudioTick(fn func(uintptr) int32) uintptr {
	audioTickFn = fn
	return audioTickCBAddr()
}

// The callbacks of audiodevices.go.

var pulseNotifyFn func(uintptr, uintptr)

//c0:callback conv=c target=pulseNotify
type pulseNotifyCB func(context uintptr, ml uintptr)

func pulseNotify(context uintptr, ml uintptr) { pulseNotifyFn(context, ml) }

// PulseNotify makes fn what its callback calls and returns the callback's address.
func PulseNotify(fn func(uintptr, uintptr)) uintptr {
	pulseNotifyFn = fn
	return pulseNotifyCBAddr()
}

var pulseServerInfoFn func(uintptr, unsafe.Pointer, uintptr)

//c0:callback conv=c target=pulseServerInfo
type pulseServerInfoCB func(context uintptr, info unsafe.Pointer, id uintptr)

func pulseServerInfo(context uintptr, info unsafe.Pointer, id uintptr) {
	pulseServerInfoFn(context, info, id)
}

// PulseServerInfo makes fn what its callback calls and returns the callback's address.
func PulseServerInfo(fn func(uintptr, unsafe.Pointer, uintptr)) uintptr {
	pulseServerInfoFn = fn
	return pulseServerInfoCBAddr()
}

var pulseSinkInfoFn func(uintptr, unsafe.Pointer, int32, uintptr)

//c0:callback conv=c target=pulseSinkInfo
type pulseSinkInfoCB func(context uintptr, info unsafe.Pointer, eol int32, id uintptr)

func pulseSinkInfo(context uintptr, info unsafe.Pointer, eol int32, id uintptr) {
	pulseSinkInfoFn(context, info, eol, id)
}

// PulseSinkInfo makes fn what its callback calls and returns the callback's address.
func PulseSinkInfo(fn func(uintptr, unsafe.Pointer, int32, uintptr)) uintptr {
	pulseSinkInfoFn = fn
	return pulseSinkInfoCBAddr()
}

var pulseWriteFn func(uintptr, uintptr, uintptr)

//c0:callback conv=c target=pulseWrite
type pulseWriteCB func(stream uintptr, nbytes uintptr, ml uintptr)

func pulseWrite(stream uintptr, nbytes uintptr, ml uintptr) { pulseWriteFn(stream, nbytes, ml) }

// PulseWrite makes fn what its callback calls and returns the callback's address.
func PulseWrite(fn func(uintptr, uintptr, uintptr)) uintptr {
	pulseWriteFn = fn
	return pulseWriteCBAddr()
}

// The callbacks of backdrop.go.

var backdropBeforePaintCallbackFn func(uintptr, uintptr)

//c0:callback conv=c target=backdropBeforePaintCallback
type backdropBeforePaintCallbackCB func(clock uintptr, data uintptr)

func backdropBeforePaintCallback(clock uintptr, data uintptr) {
	backdropBeforePaintCallbackFn(clock, data)
}

// BackdropBeforePaintCallback makes fn what its callback calls and returns the callback's address.
func BackdropBeforePaintCallback(fn func(uintptr, uintptr)) uintptr {
	backdropBeforePaintCallbackFn = fn
	return backdropBeforePaintCallbackCBAddr()
}

// The callbacks of callback.go.

var accentChangedCallbackFn func(uintptr, uintptr, uintptr)

//c0:callback conv=c target=accentChangedCallback
type accentChangedCallbackCB func(settings uintptr, key uintptr, data uintptr)

func accentChangedCallback(settings uintptr, key uintptr, data uintptr) {
	accentChangedCallbackFn(settings, key, data)
}

// AccentChangedCallback makes fn what its callback calls and returns the callback's address.
func AccentChangedCallback(fn func(uintptr, uintptr, uintptr)) uintptr {
	accentChangedCallbackFn = fn
	return accentChangedCallbackCBAddr()
}

var activityCallbackFn func(uintptr, uintptr, uintptr)

//c0:callback conv=c target=activityCallback
type activityCallbackCB func(object uintptr, pspec uintptr, data uintptr)

func activityCallback(object uintptr, pspec uintptr, data uintptr) {
	activityCallbackFn(object, pspec, data)
}

// ActivityCallback makes fn what its callback calls and returns the callback's address.
func ActivityCallback(fn func(uintptr, uintptr, uintptr)) uintptr {
	activityCallbackFn = fn
	return activityCallbackCBAddr()
}

var alertChosenCallbackFn func(uintptr, uintptr, uintptr)

//c0:callback conv=c target=alertChosenCallback
type alertChosenCallbackCB func(dialog uintptr, result uintptr, data uintptr)

func alertChosenCallback(dialog uintptr, result uintptr, data uintptr) {
	alertChosenCallbackFn(dialog, result, data)
}

// AlertChosenCallback makes fn what its callback calls and returns the callback's address.
func AlertChosenCallback(fn func(uintptr, uintptr, uintptr)) uintptr {
	alertChosenCallbackFn = fn
	return alertChosenCallbackCBAddr()
}

var applyCallbackFn func(uintptr) int32

//c0:callback conv=c target=applyCallback
type applyCallbackCB func(data uintptr) int32

func applyCallback(data uintptr) int32 { return applyCallbackFn(data) }

// ApplyCallback makes fn what its callback calls and returns the callback's address.
func ApplyCallback(fn func(uintptr) int32) uintptr {
	applyCallbackFn = fn
	return applyCallbackCBAddr()
}

var caretBlinkCallbackFn func(uintptr) int32

//c0:callback conv=c target=caretBlinkCallback
type caretBlinkCallbackCB func(data uintptr) int32

func caretBlinkCallback(data uintptr) int32 { return caretBlinkCallbackFn(data) }

// CaretBlinkCallback makes fn what its callback calls and returns the callback's address.
func CaretBlinkCallback(fn func(uintptr) int32) uintptr {
	caretBlinkCallbackFn = fn
	return caretBlinkCallbackCBAddr()
}

var clickPressedCallbackFn func(uintptr, int32, float64, float64, uintptr)

//c0:callback conv=c target=clickPressedCallback
type clickPressedCallbackCB func(gesture uintptr, n int32, x float64, y float64, data uintptr)

func clickPressedCallback(gesture uintptr, n int32, x float64, y float64, data uintptr) {
	clickPressedCallbackFn(gesture, n, x, y, data)
}

// ClickPressedCallback makes fn what its callback calls and returns the callback's address.
func ClickPressedCallback(fn func(uintptr, int32, float64, float64, uintptr)) uintptr {
	clickPressedCallbackFn = fn
	return clickPressedCallbackCBAddr()
}

var clickReleasedCallbackFn func(uintptr, int32, float64, float64, uintptr)

//c0:callback conv=c target=clickReleasedCallback
type clickReleasedCallbackCB func(gesture uintptr, n int32, x float64, y float64, data uintptr)

func clickReleasedCallback(gesture uintptr, n int32, x float64, y float64, data uintptr) {
	clickReleasedCallbackFn(gesture, n, x, y, data)
}

// ClickReleasedCallback makes fn what its callback calls and returns the callback's address.
func ClickReleasedCallback(fn func(uintptr, int32, float64, float64, uintptr)) uintptr {
	clickReleasedCallbackFn = fn
	return clickReleasedCallbackCBAddr()
}

var closeRequestCallbackFn func(uintptr, uintptr) int32

//c0:callback conv=c target=closeRequestCallback
type closeRequestCallbackCB func(win uintptr, data uintptr) int32

func closeRequestCallback(win uintptr, data uintptr) int32 { return closeRequestCallbackFn(win, data) }

// CloseRequestCallback makes fn what its callback calls and returns the callback's address.
func CloseRequestCallback(fn func(uintptr, uintptr) int32) uintptr {
	closeRequestCallbackFn = fn
	return closeRequestCallbackCBAddr()
}

var controlFocusCallbackFn func(uintptr, uintptr, uintptr)

//c0:callback conv=c target=controlFocusCallback
type controlFocusCallbackCB func(widget uintptr, pspec uintptr, data uintptr)

func controlFocusCallback(widget uintptr, pspec uintptr, data uintptr) {
	controlFocusCallbackFn(widget, pspec, data)
}

// ControlFocusCallback makes fn what its callback calls and returns the callback's address.
func ControlFocusCallback(fn func(uintptr, uintptr, uintptr)) uintptr {
	controlFocusCallbackFn = fn
	return controlFocusCallbackCBAddr()
}

var currentDisplayChangedCallbackFn func(uintptr, uintptr, uintptr)

//c0:callback conv=c target=currentDisplayChangedCallback
type currentDisplayChangedCallbackCB func(object uintptr, pspec uintptr, data uintptr)

func currentDisplayChangedCallback(object uintptr, pspec uintptr, data uintptr) {
	currentDisplayChangedCallbackFn(object, pspec, data)
}

// CurrentDisplayChangedCallback makes fn what its callback calls and returns the callback's address.
func CurrentDisplayChangedCallback(fn func(uintptr, uintptr, uintptr)) uintptr {
	currentDisplayChangedCallbackFn = fn
	return currentDisplayChangedCallbackCBAddr()
}

var displaysChangedCallbackFn func(uintptr, uintptr, uintptr, uintptr)

//c0:callback conv=c target=displaysChangedCallback
type displaysChangedCallbackCB func(list uintptr, position uintptr, removed uintptr, added uintptr)

func displaysChangedCallback(list uintptr, position uintptr, removed uintptr, added uintptr) {
	displaysChangedCallbackFn(list, position, removed, added)
}

// DisplaysChangedCallback makes fn what its callback calls and returns the callback's address.
func DisplaysChangedCallback(fn func(uintptr, uintptr, uintptr, uintptr)) uintptr {
	displaysChangedCallbackFn = fn
	return displaysChangedCallbackCBAddr()
}

var dragBeginCallbackFn func(uintptr, float64, float64, uintptr)

//c0:callback conv=c target=dragBeginCallback
type dragBeginCallbackCB func(gesture uintptr, offsetX float64, offsetY float64, data uintptr)

func dragBeginCallback(gesture uintptr, offsetX float64, offsetY float64, data uintptr) {
	dragBeginCallbackFn(gesture, offsetX, offsetY, data)
}

// DragBeginCallback makes fn what its callback calls and returns the callback's address.
func DragBeginCallback(fn func(uintptr, float64, float64, uintptr)) uintptr {
	dragBeginCallbackFn = fn
	return dragBeginCallbackCBAddr()
}

var dragEndCallbackFn func(uintptr, float64, float64, uintptr)

//c0:callback conv=c target=dragEndCallback
type dragEndCallbackCB func(gesture uintptr, offsetX float64, offsetY float64, data uintptr)

func dragEndCallback(gesture uintptr, offsetX float64, offsetY float64, data uintptr) {
	dragEndCallbackFn(gesture, offsetX, offsetY, data)
}

// DragEndCallback makes fn what its callback calls and returns the callback's address.
func DragEndCallback(fn func(uintptr, float64, float64, uintptr)) uintptr {
	dragEndCallbackFn = fn
	return dragEndCallbackCBAddr()
}

var dragUpdateCallbackFn func(uintptr, float64, float64, uintptr)

//c0:callback conv=c target=dragUpdateCallback
type dragUpdateCallbackCB func(gesture uintptr, offsetX float64, offsetY float64, data uintptr)

func dragUpdateCallback(gesture uintptr, offsetX float64, offsetY float64, data uintptr) {
	dragUpdateCallbackFn(gesture, offsetX, offsetY, data)
}

// DragUpdateCallback makes fn what its callback calls and returns the callback's address.
func DragUpdateCallback(fn func(uintptr, float64, float64, uintptr)) uintptr {
	dragUpdateCallbackFn = fn
	return dragUpdateCallbackCBAddr()
}

var dropCallbackFn func(uintptr, uintptr, float64, float64, uintptr) int32

//c0:callback conv=c target=dropCallback
type dropCallbackCB func(target uintptr, value uintptr, x float64, y float64, data uintptr) int32

func dropCallback(target uintptr, value uintptr, x float64, y float64, data uintptr) int32 {
	return dropCallbackFn(target, value, x, y, data)
}

// DropCallback makes fn what its callback calls and returns the callback's address.
func DropCallback(fn func(uintptr, uintptr, float64, float64, uintptr) int32) uintptr {
	dropCallbackFn = fn
	return dropCallbackCBAddr()
}

var dropLeaveCallbackFn func(uintptr, uintptr)

//c0:callback conv=c target=dropLeaveCallback
type dropLeaveCallbackCB func(target uintptr, data uintptr)

func dropLeaveCallback(target uintptr, data uintptr) { dropLeaveCallbackFn(target, data) }

// DropLeaveCallback makes fn what its callback calls and returns the callback's address.
func DropLeaveCallback(fn func(uintptr, uintptr)) uintptr {
	dropLeaveCallbackFn = fn
	return dropLeaveCallbackCBAddr()
}

var dropMotionCallbackFn func(uintptr, float64, float64, uintptr) uint32

//c0:callback conv=c target=dropMotionCallback
type dropMotionCallbackCB func(target uintptr, x float64, y float64, data uintptr) uint32

func dropMotionCallback(target uintptr, x float64, y float64, data uintptr) uint32 {
	return dropMotionCallbackFn(target, x, y, data)
}

// DropMotionCallback makes fn what its callback calls and returns the callback's address.
func DropMotionCallback(fn func(uintptr, float64, float64, uintptr) uint32) uintptr {
	dropMotionCallbackFn = fn
	return dropMotionCallbackCBAddr()
}

var entryActivateCallbackFn func(uintptr, uintptr)

//c0:callback conv=c target=entryActivateCallback
type entryActivateCallbackCB func(entry uintptr, data uintptr)

func entryActivateCallback(entry uintptr, data uintptr) { entryActivateCallbackFn(entry, data) }

// EntryActivateCallback makes fn what its callback calls and returns the callback's address.
func EntryActivateCallback(fn func(uintptr, uintptr)) uintptr {
	entryActivateCallbackFn = fn
	return entryActivateCallbackCBAddr()
}

var entryChangedCallbackFn func(uintptr, uintptr)

//c0:callback conv=c target=entryChangedCallback
type entryChangedCallbackCB func(entry uintptr, data uintptr)

func entryChangedCallback(entry uintptr, data uintptr) { entryChangedCallbackFn(entry, data) }

// EntryChangedCallback makes fn what its callback calls and returns the callback's address.
func EntryChangedCallback(fn func(uintptr, uintptr)) uintptr {
	entryChangedCallbackFn = fn
	return entryChangedCallbackCBAddr()
}

var entryFocusEnterCallbackFn func(uintptr, uintptr)

//c0:callback conv=c target=entryFocusEnterCallback
type entryFocusEnterCallbackCB func(controller uintptr, data uintptr)

func entryFocusEnterCallback(controller uintptr, data uintptr) {
	entryFocusEnterCallbackFn(controller, data)
}

// EntryFocusEnterCallback makes fn what its callback calls and returns the callback's address.
func EntryFocusEnterCallback(fn func(uintptr, uintptr)) uintptr {
	entryFocusEnterCallbackFn = fn
	return entryFocusEnterCallbackCBAddr()
}

var entryFocusLeaveCallbackFn func(uintptr, uintptr)

//c0:callback conv=c target=entryFocusLeaveCallback
type entryFocusLeaveCallbackCB func(controller uintptr, data uintptr)

func entryFocusLeaveCallback(controller uintptr, data uintptr) {
	entryFocusLeaveCallbackFn(controller, data)
}

// EntryFocusLeaveCallback makes fn what its callback calls and returns the callback's address.
func EntryFocusLeaveCallback(fn func(uintptr, uintptr)) uintptr {
	entryFocusLeaveCallbackFn = fn
	return entryFocusLeaveCallbackCBAddr()
}

var frontmostEventFn func(uintptr, uintptr, uintptr) int32

//c0:callback conv=c target=frontmostEvent
type frontmostEventCB func(display uintptr, xevent uintptr, data uintptr) int32

func frontmostEvent(display uintptr, xevent uintptr, data uintptr) int32 {
	return frontmostEventFn(display, xevent, data)
}

// FrontmostEvent makes fn what its callback calls and returns the callback's address.
func FrontmostEvent(fn func(uintptr, uintptr, uintptr) int32) uintptr {
	frontmostEventFn = fn
	return frontmostEventCBAddr()
}

var gestureEndCallbackFn func(uintptr, uintptr, uintptr)

//c0:callback conv=c target=gestureEndCallback
type gestureEndCallbackCB func(gesture uintptr, sequence uintptr, data uintptr)

func gestureEndCallback(gesture uintptr, sequence uintptr, data uintptr) {
	gestureEndCallbackFn(gesture, sequence, data)
}

// GestureEndCallback makes fn what its callback calls and returns the callback's address.
func GestureEndCallback(fn func(uintptr, uintptr, uintptr)) uintptr {
	gestureEndCallbackFn = fn
	return gestureEndCallbackCBAddr()
}

var globalHotKeyActivatedFn func(uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr)

//c0:callback conv=c target=globalHotKeyActivated
type globalHotKeyActivatedCB func(conn uintptr, sender uintptr, path uintptr, iface uintptr, signal uintptr, params uintptr, data uintptr)

func globalHotKeyActivated(conn uintptr, sender uintptr, path uintptr, iface uintptr, signal uintptr, params uintptr, data uintptr) {
	globalHotKeyActivatedFn(conn, sender, path, iface, signal, params, data)
}

// GlobalHotKeyActivated makes fn what its callback calls and returns the callback's address.
func GlobalHotKeyActivated(fn func(uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr)) uintptr {
	globalHotKeyActivatedFn = fn
	return globalHotKeyActivatedCBAddr()
}

var globalHotKeyResponseFn func(uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr)

//c0:callback conv=c target=globalHotKeyResponse
type globalHotKeyResponseCB func(conn uintptr, sender uintptr, path uintptr, iface uintptr, signal uintptr, params uintptr, data uintptr)

func globalHotKeyResponse(conn uintptr, sender uintptr, path uintptr, iface uintptr, signal uintptr, params uintptr, data uintptr) {
	globalHotKeyResponseFn(conn, sender, path, iface, signal, params, data)
}

// GlobalHotKeyResponse makes fn what its callback calls and returns the callback's address.
func GlobalHotKeyResponse(fn func(uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr)) uintptr {
	globalHotKeyResponseFn = fn
	return globalHotKeyResponseCBAddr()
}

var keyPressedCallbackFn func(uintptr, uint32, uint32, uint32, uintptr) int32

//c0:callback conv=c target=keyPressedCallback
type keyPressedCallbackCB func(controller uintptr, keyval uint32, keycode uint32, state uint32, data uintptr) int32

func keyPressedCallback(controller uintptr, keyval uint32, keycode uint32, state uint32, data uintptr) int32 {
	return keyPressedCallbackFn(controller, keyval, keycode, state, data)
}

// KeyPressedCallback makes fn what its callback calls and returns the callback's address.
func KeyPressedCallback(fn func(uintptr, uint32, uint32, uint32, uintptr) int32) uintptr {
	keyPressedCallbackFn = fn
	return keyPressedCallbackCBAddr()
}

var keyReleasedCallbackFn func(uintptr, uint32, uint32, uint32, uintptr)

//c0:callback conv=c target=keyReleasedCallback
type keyReleasedCallbackCB func(controller uintptr, keyval uint32, keycode uint32, state uint32, data uintptr)

func keyReleasedCallback(controller uintptr, keyval uint32, keycode uint32, state uint32, data uintptr) {
	keyReleasedCallbackFn(controller, keyval, keycode, state, data)
}

// KeyReleasedCallback makes fn what its callback calls and returns the callback's address.
func KeyReleasedCallback(fn func(uintptr, uint32, uint32, uint32, uintptr)) uintptr {
	keyReleasedCallbackFn = fn
	return keyReleasedCallbackCBAddr()
}

var leaveCallbackFn func(uintptr, uintptr)

//c0:callback conv=c target=leaveCallback
type leaveCallbackCB func(controller uintptr, data uintptr)

func leaveCallback(controller uintptr, data uintptr) { leaveCallbackFn(controller, data) }

// LeaveCallback makes fn what its callback calls and returns the callback's address.
func LeaveCallback(fn func(uintptr, uintptr)) uintptr {
	leaveCallbackFn = fn
	return leaveCallbackCBAddr()
}

var levelMappedCallbackFn func(uintptr, uintptr)

//c0:callback conv=c target=levelMappedCallback
type levelMappedCallbackCB func(widget uintptr, data uintptr)

func levelMappedCallback(widget uintptr, data uintptr) { levelMappedCallbackFn(widget, data) }

// LevelMappedCallback makes fn what its callback calls and returns the callback's address.
func LevelMappedCallback(fn func(uintptr, uintptr)) uintptr {
	levelMappedCallbackFn = fn
	return levelMappedCallbackCBAddr()
}

var mappedCallbackFn func(uintptr, uintptr)

//c0:callback conv=c target=mappedCallback
type mappedCallbackCB func(widget uintptr, data uintptr)

func mappedCallback(widget uintptr, data uintptr) { mappedCallbackFn(widget, data) }

// MappedCallback makes fn what its callback calls and returns the callback's address.
func MappedCallback(fn func(uintptr, uintptr)) uintptr {
	mappedCallbackFn = fn
	return mappedCallbackCBAddr()
}

var menuActivateCallbackFn func(uintptr, uintptr, uintptr)

//c0:callback conv=c target=menuActivateCallback
type menuActivateCallbackCB func(action uintptr, parameter uintptr, data uintptr)

func menuActivateCallback(action uintptr, parameter uintptr, data uintptr) {
	menuActivateCallbackFn(action, parameter, data)
}

// MenuActivateCallback makes fn what its callback calls and returns the callback's address.
func MenuActivateCallback(fn func(uintptr, uintptr, uintptr)) uintptr {
	menuActivateCallbackFn = fn
	return menuActivateCallbackCBAddr()
}

var menuIconVisibleCallbackFn func(uintptr, uintptr, uintptr)

//c0:callback conv=c target=menuIconVisibleCallback
type menuIconVisibleCallbackCB func(image uintptr, spec uintptr, data uintptr)

func menuIconVisibleCallback(image uintptr, spec uintptr, data uintptr) {
	menuIconVisibleCallbackFn(image, spec, data)
}

// MenuIconVisibleCallback makes fn what its callback calls and returns the callback's address.
func MenuIconVisibleCallback(fn func(uintptr, uintptr, uintptr)) uintptr {
	menuIconVisibleCallbackFn = fn
	return menuIconVisibleCallbackCBAddr()
}

var modifiersCallbackFn func(uintptr, uint32, uintptr) int32

//c0:callback conv=c target=modifiersCallback
type modifiersCallbackCB func(controller uintptr, state uint32, data uintptr) int32

func modifiersCallback(controller uintptr, state uint32, data uintptr) int32 {
	return modifiersCallbackFn(controller, state, data)
}

// ModifiersCallback makes fn what its callback calls and returns the callback's address.
func ModifiersCallback(fn func(uintptr, uint32, uintptr) int32) uintptr {
	modifiersCallbackFn = fn
	return modifiersCallbackCBAddr()
}

var motionCallbackFn func(uintptr, float64, float64, uintptr)

//c0:callback conv=c target=motionCallback
type motionCallbackCB func(controller uintptr, x float64, y float64, data uintptr)

func motionCallback(controller uintptr, x float64, y float64, data uintptr) {
	motionCallbackFn(controller, x, y, data)
}

// MotionCallback makes fn what its callback calls and returns the callback's address.
func MotionCallback(fn func(uintptr, float64, float64, uintptr)) uintptr {
	motionCallbackFn = fn
	return motionCallbackCBAddr()
}

var pangoWorkCallbackFn func(uintptr) int32

//c0:callback conv=c target=pangoWorkCallback
type pangoWorkCallbackCB func(data uintptr) int32

func pangoWorkCallback(data uintptr) int32 { return pangoWorkCallbackFn(data) }

// PangoWorkCallback makes fn what its callback calls and returns the callback's address.
func PangoWorkCallback(fn func(uintptr) int32) uintptr {
	pangoWorkCallbackFn = fn
	return pangoWorkCallbackCBAddr()
}

var pinchTimeoutCallbackFn func(uintptr) int32

//c0:callback conv=c target=pinchTimeoutCallback
type pinchTimeoutCallbackCB func(data uintptr) int32

func pinchTimeoutCallback(data uintptr) int32 { return pinchTimeoutCallbackFn(data) }

// PinchTimeoutCallback makes fn what its callback calls and returns the callback's address.
func PinchTimeoutCallback(fn func(uintptr) int32) uintptr {
	pinchTimeoutCallbackFn = fn
	return pinchTimeoutCallbackCBAddr()
}

var portalAccentChangedCallbackFn func(uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr)

//c0:callback conv=c target=portalAccentChangedCallback
type portalAccentChangedCallbackCB func(conn uintptr, sender uintptr, path uintptr, iface uintptr, signal uintptr, params uintptr, data uintptr)

func portalAccentChangedCallback(conn uintptr, sender uintptr, path uintptr, iface uintptr, signal uintptr, params uintptr, data uintptr) {
	portalAccentChangedCallbackFn(conn, sender, path, iface, signal, params, data)
}

// PortalAccentChangedCallback makes fn what its callback calls and returns the callback's address.
func PortalAccentChangedCallback(fn func(uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr)) uintptr {
	portalAccentChangedCallbackFn = fn
	return portalAccentChangedCallbackCBAddr()
}

var presentPaintedCallbackFn func(uintptr, uintptr)

//c0:callback conv=c target=presentPaintedCallback
type presentPaintedCallbackCB func(clock uintptr, data uintptr)

func presentPaintedCallback(clock uintptr, data uintptr) { presentPaintedCallbackFn(clock, data) }

// PresentPaintedCallback makes fn what its callback calls and returns the callback's address.
func PresentPaintedCallback(fn func(uintptr, uintptr)) uintptr {
	presentPaintedCallbackFn = fn
	return presentPaintedCallbackCBAddr()
}

var rangeIfaceInitCallbackFn func(uintptr, uintptr)

//c0:callback conv=c target=rangeIfaceInitCallback
type rangeIfaceInitCallbackCB func(iface uintptr, data uintptr)

func rangeIfaceInitCallback(iface uintptr, data uintptr) { rangeIfaceInitCallbackFn(iface, data) }

// RangeIfaceInitCallback makes fn what its callback calls and returns the callback's address.
func RangeIfaceInitCallback(fn func(uintptr, uintptr)) uintptr {
	rangeIfaceInitCallbackFn = fn
	return rangeIfaceInitCallbackCBAddr()
}

var rangeSetCurrentValueCallbackFn func(uintptr, float64) int32

//c0:callback conv=c target=rangeSetCurrentValueCallback
type rangeSetCurrentValueCallbackCB func(widget uintptr, value float64) int32

func rangeSetCurrentValueCallback(widget uintptr, value float64) int32 {
	return rangeSetCurrentValueCallbackFn(widget, value)
}

// RangeSetCurrentValueCallback makes fn what its callback calls and returns the callback's address.
func RangeSetCurrentValueCallback(fn func(uintptr, float64) int32) uintptr {
	rangeSetCurrentValueCallbackFn = fn
	return rangeSetCurrentValueCallbackCBAddr()
}

var revealLayoutCallbackFn func(uintptr, uintptr)

//c0:callback conv=c target=revealLayoutCallback
type revealLayoutCallbackCB func(clock uintptr, data uintptr)

func revealLayoutCallback(clock uintptr, data uintptr) { revealLayoutCallbackFn(clock, data) }

// RevealLayoutCallback makes fn what its callback calls and returns the callback's address.
func RevealLayoutCallback(fn func(uintptr, uintptr)) uintptr {
	revealLayoutCallbackFn = fn
	return revealLayoutCallbackCBAddr()
}

var rotateChangedCallbackFn func(uintptr, float64, float64, uintptr)

//c0:callback conv=c target=rotateChangedCallback
type rotateChangedCallbackCB func(gesture uintptr, angle float64, delta float64, data uintptr)

func rotateChangedCallback(gesture uintptr, angle float64, delta float64, data uintptr) {
	rotateChangedCallbackFn(gesture, angle, delta, data)
}

// RotateChangedCallback makes fn what its callback calls and returns the callback's address.
func RotateChangedCallback(fn func(uintptr, float64, float64, uintptr)) uintptr {
	rotateChangedCallbackFn = fn
	return rotateChangedCallbackCBAddr()
}

var runCallbackFn func(uintptr) int32

//c0:callback conv=c target=runCallback
type runCallbackCB func(data uintptr) int32

func runCallback(data uintptr) int32 { return runCallbackFn(data) }

// RunCallback makes fn what its callback calls and returns the callback's address.
func RunCallback(fn func(uintptr) int32) uintptr {
	runCallbackFn = fn
	return runCallbackCBAddr()
}

var scrollBeginCallbackFn func(uintptr, uintptr)

//c0:callback conv=c target=scrollBeginCallback
type scrollBeginCallbackCB func(controller uintptr, data uintptr)

func scrollBeginCallback(controller uintptr, data uintptr) { scrollBeginCallbackFn(controller, data) }

// ScrollBeginCallback makes fn what its callback calls and returns the callback's address.
func ScrollBeginCallback(fn func(uintptr, uintptr)) uintptr {
	scrollBeginCallbackFn = fn
	return scrollBeginCallbackCBAddr()
}

var scrollCallbackFn func(uintptr, float64, float64, uintptr) int32

//c0:callback conv=c target=scrollCallback
type scrollCallbackCB func(controller uintptr, dx float64, dy float64, data uintptr) int32

func scrollCallback(controller uintptr, dx float64, dy float64, data uintptr) int32 {
	return scrollCallbackFn(controller, dx, dy, data)
}

// ScrollCallback makes fn what its callback calls and returns the callback's address.
func ScrollCallback(fn func(uintptr, float64, float64, uintptr) int32) uintptr {
	scrollCallbackFn = fn
	return scrollCallbackCBAddr()
}

var scrollDecelerateCallbackFn func(uintptr, float64, float64, uintptr)

//c0:callback conv=c target=scrollDecelerateCallback
type scrollDecelerateCallbackCB func(controller uintptr, vx float64, vy float64, data uintptr)

func scrollDecelerateCallback(controller uintptr, vx float64, vy float64, data uintptr) {
	scrollDecelerateCallbackFn(controller, vx, vy, data)
}

// ScrollDecelerateCallback makes fn what its callback calls and returns the callback's address.
func ScrollDecelerateCallback(fn func(uintptr, float64, float64, uintptr)) uintptr {
	scrollDecelerateCallbackFn = fn
	return scrollDecelerateCallbackCBAddr()
}

var scrollEndCallbackFn func(uintptr, uintptr)

//c0:callback conv=c target=scrollEndCallback
type scrollEndCallbackCB func(controller uintptr, data uintptr)

func scrollEndCallback(controller uintptr, data uintptr) { scrollEndCallbackFn(controller, data) }

// ScrollEndCallback makes fn what its callback calls and returns the callback's address.
func ScrollEndCallback(fn func(uintptr, uintptr)) uintptr {
	scrollEndCallbackFn = fn
	return scrollEndCallbackCBAddr()
}

var secretPromptCompletedFn func(uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr)

//c0:callback conv=c target=secretPromptCompleted
type secretPromptCompletedCB func(conn uintptr, sender uintptr, path uintptr, iface uintptr, signal uintptr, params uintptr, data uintptr)

func secretPromptCompleted(conn uintptr, sender uintptr, path uintptr, iface uintptr, signal uintptr, params uintptr, data uintptr) {
	secretPromptCompletedFn(conn, sender, path, iface, signal, params, data)
}

// SecretPromptCompleted makes fn what its callback calls and returns the callback's address.
func SecretPromptCompleted(fn func(uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr)) uintptr {
	secretPromptCompletedFn = fn
	return secretPromptCompletedCBAddr()
}

var settingsChangedCallbackFn func(uintptr, uintptr, uintptr)

//c0:callback conv=c target=settingsChangedCallback
type settingsChangedCallbackCB func(settings uintptr, pspec uintptr, data uintptr)

func settingsChangedCallback(settings uintptr, pspec uintptr, data uintptr) {
	settingsChangedCallbackFn(settings, pspec, data)
}

// SettingsChangedCallback makes fn what its callback calls and returns the callback's address.
func SettingsChangedCallback(fn func(uintptr, uintptr, uintptr)) uintptr {
	settingsChangedCallbackFn = fn
	return settingsChangedCallbackCBAddr()
}

var shieldCallbackFn func(uintptr, uintptr, uintptr) int32

//c0:callback conv=c target=shieldCallback
type shieldCallbackCB func(controller uintptr, event uintptr, data uintptr) int32

func shieldCallback(controller uintptr, event uintptr, data uintptr) int32 {
	return shieldCallbackFn(controller, event, data)
}

// ShieldCallback makes fn what its callback calls and returns the callback's address.
func ShieldCallback(fn func(uintptr, uintptr, uintptr) int32) uintptr {
	shieldCallbackFn = fn
	return shieldCallbackCBAddr()
}

var syncPopupsCallbackFn func(uintptr) int32

//c0:callback conv=c target=syncPopupsCallback
type syncPopupsCallbackCB func(data uintptr) int32

func syncPopupsCallback(data uintptr) int32 { return syncPopupsCallbackFn(data) }

// SyncPopupsCallback makes fn what its callback calls and returns the callback's address.
func SyncPopupsCallback(fn func(uintptr) int32) uintptr {
	syncPopupsCallbackFn = fn
	return syncPopupsCallbackCBAddr()
}

var tickCallbackFn func(uintptr, uintptr, uintptr) int32

//c0:callback conv=c target=tickCallback
type tickCallbackCB func(widget uintptr, clock uintptr, data uintptr) int32

func tickCallback(widget uintptr, clock uintptr, data uintptr) int32 {
	return tickCallbackFn(widget, clock, data)
}

// TickCallback makes fn what its callback calls and returns the callback's address.
func TickCallback(fn func(uintptr, uintptr, uintptr) int32) uintptr {
	tickCallbackFn = fn
	return tickCallbackCBAddr()
}

var tickWatchCallbackFn func(uintptr) int32

//c0:callback conv=c target=tickWatchCallback
type tickWatchCallbackCB func(data uintptr) int32

func tickWatchCallback(data uintptr) int32 { return tickWatchCallbackFn(data) }

// TickWatchCallback makes fn what its callback calls and returns the callback's address.
func TickWatchCallback(fn func(uintptr) int32) uintptr {
	tickWatchCallbackFn = fn
	return tickWatchCallbackCBAddr()
}

var touchCallbackFn func(uintptr, uintptr, uintptr) int32

//c0:callback conv=c target=touchCallback
type touchCallbackCB func(controller uintptr, event uintptr, data uintptr) int32

func touchCallback(controller uintptr, event uintptr, data uintptr) int32 {
	return touchCallbackFn(controller, event, data)
}

// TouchCallback makes fn what its callback calls and returns the callback's address.
func TouchCallback(fn func(uintptr, uintptr, uintptr) int32) uintptr {
	touchCallbackFn = fn
	return touchCallbackCBAddr()
}

var viewClassInitCallbackFn func(uintptr, uintptr)

//c0:callback conv=c target=viewClassInitCallback
type viewClassInitCallbackCB func(class uintptr, data uintptr)

func viewClassInitCallback(class uintptr, data uintptr) { viewClassInitCallbackFn(class, data) }

// ViewClassInitCallback makes fn what its callback calls and returns the callback's address.
func ViewClassInitCallback(fn func(uintptr, uintptr)) uintptr {
	viewClassInitCallbackFn = fn
	return viewClassInitCallbackCBAddr()
}

var viewDisposeCallbackFn func(uintptr)

//c0:callback conv=c target=viewDisposeCallback
type viewDisposeCallbackCB func(object uintptr)

func viewDisposeCallback(object uintptr) { viewDisposeCallbackFn(object) }

// ViewDisposeCallback makes fn what its callback calls and returns the callback's address.
func ViewDisposeCallback(fn func(uintptr)) uintptr {
	viewDisposeCallbackFn = fn
	return viewDisposeCallbackCBAddr()
}

var viewFocusCallbackFn func(uintptr, int32) int32

//c0:callback conv=c target=viewFocusCallback
type viewFocusCallbackCB func(widget uintptr, direction int32) int32

func viewFocusCallback(widget uintptr, direction int32) int32 {
	return viewFocusCallbackFn(widget, direction)
}

// ViewFocusCallback makes fn what its callback calls and returns the callback's address.
func ViewFocusCallback(fn func(uintptr, int32) int32) uintptr {
	viewFocusCallbackFn = fn
	return viewFocusCallbackCBAddr()
}

var viewPassClassInitCallbackFn func(uintptr, uintptr)

//c0:callback conv=c target=viewPassClassInitCallback
type viewPassClassInitCallbackCB func(class uintptr, data uintptr)

func viewPassClassInitCallback(class uintptr, data uintptr) { viewPassClassInitCallbackFn(class, data) }

// ViewPassClassInitCallback makes fn what its callback calls and returns the callback's address.
func ViewPassClassInitCallback(fn func(uintptr, uintptr)) uintptr {
	viewPassClassInitCallbackFn = fn
	return viewPassClassInitCallbackCBAddr()
}

var viewPassContainsCallbackFn func(uintptr, float64, float64) int32

//c0:callback conv=c target=viewPassContainsCallback
type viewPassContainsCallbackCB func(widget uintptr, x float64, y float64) int32

func viewPassContainsCallback(widget uintptr, x float64, y float64) int32 {
	return viewPassContainsCallbackFn(widget, x, y)
}

// ViewPassContainsCallback makes fn what its callback calls and returns the callback's address.
func ViewPassContainsCallback(fn func(uintptr, float64, float64) int32) uintptr {
	viewPassContainsCallbackFn = fn
	return viewPassContainsCallbackCBAddr()
}

var viewSizeAllocateCallbackFn func(uintptr, int32, int32, int32)

//c0:callback conv=c target=viewSizeAllocateCallback
type viewSizeAllocateCallbackCB func(widget uintptr, width int32, height int32, baseline int32)

func viewSizeAllocateCallback(widget uintptr, width int32, height int32, baseline int32) {
	viewSizeAllocateCallbackFn(widget, width, height, baseline)
}

// ViewSizeAllocateCallback makes fn what its callback calls and returns the callback's address.
func ViewSizeAllocateCallback(fn func(uintptr, int32, int32, int32)) uintptr {
	viewSizeAllocateCallbackFn = fn
	return viewSizeAllocateCallbackCBAddr()
}

var viewSnapshotCallbackFn func(uintptr, uintptr)

//c0:callback conv=c target=viewSnapshotCallback
type viewSnapshotCallbackCB func(widget uintptr, snapshot uintptr)

func viewSnapshotCallback(widget uintptr, snapshot uintptr) { viewSnapshotCallbackFn(widget, snapshot) }

// ViewSnapshotCallback makes fn what its callback calls and returns the callback's address.
func ViewSnapshotCallback(fn func(uintptr, uintptr)) uintptr {
	viewSnapshotCallbackFn = fn
	return viewSnapshotCallbackCBAddr()
}

var waylandExportedCallbackFn func(uintptr, uintptr, uintptr)

//c0:callback conv=c target=waylandExportedCallback
type waylandExportedCallbackCB func(toplevel uintptr, handle uintptr, data uintptr)

func waylandExportedCallback(toplevel uintptr, handle uintptr, data uintptr) {
	waylandExportedCallbackFn(toplevel, handle, data)
}

// WaylandExportedCallback makes fn what its callback calls and returns the callback's address.
func WaylandExportedCallback(fn func(uintptr, uintptr, uintptr)) uintptr {
	waylandExportedCallbackFn = fn
	return waylandExportedCallbackCBAddr()
}

var waylandHostPollCallbackFn func(uintptr) int32

//c0:callback conv=c target=waylandHostPollCallback
type waylandHostPollCallbackCB func(data uintptr) int32

func waylandHostPollCallback(data uintptr) int32 { return waylandHostPollCallbackFn(data) }

// WaylandHostPollCallback makes fn what its callback calls and returns the callback's address.
func WaylandHostPollCallback(fn func(uintptr) int32) uintptr {
	waylandHostPollCallbackFn = fn
	return waylandHostPollCallbackCBAddr()
}

var windowMappedCallbackFn func(uintptr, uintptr)

//c0:callback conv=c target=windowMappedCallback
type windowMappedCallbackCB func(widget uintptr, data uintptr)

func windowMappedCallback(widget uintptr, data uintptr) { windowMappedCallbackFn(widget, data) }

// WindowMappedCallback makes fn what its callback calls and returns the callback's address.
func WindowMappedCallback(fn func(uintptr, uintptr)) uintptr {
	windowMappedCallbackFn = fn
	return windowMappedCallbackCBAddr()
}

var windowStateCallbackFn func(uintptr, uintptr, uintptr)

//c0:callback conv=c target=windowStateCallback
type windowStateCallbackCB func(window uintptr, pspec uintptr, data uintptr)

func windowStateCallback(window uintptr, pspec uintptr, data uintptr) {
	windowStateCallbackFn(window, pspec, data)
}

// WindowStateCallback makes fn what its callback calls and returns the callback's address.
func WindowStateCallback(fn func(uintptr, uintptr, uintptr)) uintptr {
	windowStateCallbackFn = fn
	return windowStateCallbackCBAddr()
}

var x11HotKeyEventFn func(uintptr, uintptr, uintptr) int32

//c0:callback conv=c target=x11HotKeyEvent
type x11HotKeyEventCB func(display uintptr, xevent uintptr, data uintptr) int32

func x11HotKeyEvent(display uintptr, xevent uintptr, data uintptr) int32 {
	return x11HotKeyEventFn(display, xevent, data)
}

// X11HotKeyEvent makes fn what its callback calls and returns the callback's address.
func X11HotKeyEvent(fn func(uintptr, uintptr, uintptr) int32) uintptr {
	x11HotKeyEventFn = fn
	return x11HotKeyEventCBAddr()
}

var yieldCallbackFn func(uintptr) int32

//c0:callback conv=c target=yieldCallback
type yieldCallbackCB func(data uintptr) int32

func yieldCallback(data uintptr) int32 { return yieldCallbackFn(data) }

// YieldCallback makes fn what its callback calls and returns the callback's address.
func YieldCallback(fn func(uintptr) int32) uintptr {
	yieldCallbackFn = fn
	return yieldCallbackCBAddr()
}

var zoomChangedCallbackFn func(uintptr, float64, uintptr)

//c0:callback conv=c target=zoomChangedCallback
type zoomChangedCallbackCB func(gesture uintptr, scale float64, data uintptr)

func zoomChangedCallback(gesture uintptr, scale float64, data uintptr) {
	zoomChangedCallbackFn(gesture, scale, data)
}

// ZoomChangedCallback makes fn what its callback calls and returns the callback's address.
func ZoomChangedCallback(fn func(uintptr, float64, uintptr)) uintptr {
	zoomChangedCallbackFn = fn
	return zoomChangedCallbackCBAddr()
}

// The callbacks of caption_icons.go.

var captionIconThemeChangedFn func(uintptr, uintptr)

//c0:callback conv=c target=captionIconThemeChanged
type captionIconThemeChangedCB func(settings uintptr, handle uintptr)

func captionIconThemeChanged(settings uintptr, handle uintptr) {
	captionIconThemeChangedFn(settings, handle)
}

// CaptionIconThemeChanged makes fn what its callback calls and returns the callback's address.
func CaptionIconThemeChanged(fn func(uintptr, uintptr)) uintptr {
	captionIconThemeChangedFn = fn
	return captionIconThemeChangedCBAddr()
}

// The callbacks of constraints.go.

var decorationLayoutChangedFn func(uintptr, uintptr, uintptr)

//c0:callback conv=c target=decorationLayoutChanged
type decorationLayoutChangedCB func(object uintptr, pspec uintptr, data uintptr)

func decorationLayoutChanged(object uintptr, pspec uintptr, data uintptr) {
	decorationLayoutChangedFn(object, pspec, data)
}

// DecorationLayoutChanged makes fn what its callback calls and returns the callback's address.
func DecorationLayoutChanged(fn func(uintptr, uintptr, uintptr)) uintptr {
	decorationLayoutChangedFn = fn
	return decorationLayoutChangedCBAddr()
}

var limitsMappedFn func(uintptr, uintptr)

//c0:callback conv=c target=limitsMapped
type limitsMappedCB func(widget uintptr, data uintptr)

func limitsMapped(widget uintptr, data uintptr) { limitsMappedFn(widget, data) }

// LimitsMapped makes fn what its callback calls and returns the callback's address.
func LimitsMapped(fn func(uintptr, uintptr)) uintptr {
	limitsMappedFn = fn
	return limitsMappedCBAddr()
}

var limitsXEventFn func(uintptr, uintptr, uintptr) int32

//c0:callback conv=c target=limitsXEvent
type limitsXEventCB func(display uintptr, xevent uintptr, data uintptr) int32

func limitsXEvent(display uintptr, xevent uintptr, data uintptr) int32 {
	return limitsXEventFn(display, xevent, data)
}

// LimitsXEvent makes fn what its callback calls and returns the callback's address.
func LimitsXEvent(fn func(uintptr, uintptr, uintptr) int32) uintptr {
	limitsXEventFn = fn
	return limitsXEventCBAddr()
}

// The callbacks of discovery.go.

var avahiCallFinishedFn func(uintptr, uintptr, uintptr)

//c0:callback conv=c target=avahiCallFinished
type avahiCallFinishedCB func(bus uintptr, result uintptr, token uintptr)

func avahiCallFinished(bus uintptr, result uintptr, token uintptr) {
	avahiCallFinishedFn(bus, result, token)
}

// AvahiCallFinished makes fn what its callback calls and returns the callback's address.
func AvahiCallFinished(fn func(uintptr, uintptr, uintptr)) uintptr {
	avahiCallFinishedFn = fn
	return avahiCallFinishedCBAddr()
}

var avahiNameAppearedFn func(uintptr, uintptr, uintptr, uintptr)

//c0:callback conv=c target=avahiNameAppeared
type avahiNameAppearedCB func(bus uintptr, name uintptr, owner uintptr, token uintptr)

func avahiNameAppeared(bus uintptr, name uintptr, owner uintptr, token uintptr) {
	avahiNameAppearedFn(bus, name, owner, token)
}

// AvahiNameAppeared makes fn what its callback calls and returns the callback's address.
func AvahiNameAppeared(fn func(uintptr, uintptr, uintptr, uintptr)) uintptr {
	avahiNameAppearedFn = fn
	return avahiNameAppearedCBAddr()
}

var avahiNameVanishedFn func(uintptr, uintptr, uintptr)

//c0:callback conv=c target=avahiNameVanished
type avahiNameVanishedCB func(connection uintptr, name uintptr, token uintptr)

func avahiNameVanished(connection uintptr, name uintptr, token uintptr) {
	avahiNameVanishedFn(connection, name, token)
}

// AvahiNameVanished makes fn what its callback calls and returns the callback's address.
func AvahiNameVanished(fn func(uintptr, uintptr, uintptr)) uintptr {
	avahiNameVanishedFn = fn
	return avahiNameVanishedCBAddr()
}

var avahiObjectSignalFn func(uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr)

//c0:callback conv=c target=avahiObjectSignal
type avahiObjectSignalCB func(connection uintptr, senderName uintptr, objectPath uintptr, interfaceName uintptr, signal uintptr, params uintptr, token uintptr)

func avahiObjectSignal(connection uintptr, senderName uintptr, objectPath uintptr, interfaceName uintptr, signal uintptr, params uintptr, token uintptr) {
	avahiObjectSignalFn(connection, senderName, objectPath, interfaceName, signal, params, token)
}

// AvahiObjectSignal makes fn what its callback calls and returns the callback's address.
func AvahiObjectSignal(fn func(uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr)) uintptr {
	avahiObjectSignalFn = fn
	return avahiObjectSignalCBAddr()
}

// The callbacks of editing.go.

var areaKeyCallbackFn func(uintptr, uint32, uint32, uint32, uintptr) int32

//c0:callback conv=c target=areaKeyCallback
type areaKeyCallbackCB func(controller uintptr, keyval uint32, keycode uint32, state uint32, data uintptr) int32

func areaKeyCallback(controller uintptr, keyval uint32, keycode uint32, state uint32, data uintptr) int32 {
	return areaKeyCallbackFn(controller, keyval, keycode, state, data)
}

// AreaKeyCallback makes fn what its callback calls and returns the callback's address.
func AreaKeyCallback(fn func(uintptr, uint32, uint32, uint32, uintptr) int32) uintptr {
	areaKeyCallbackFn = fn
	return areaKeyCallbackCBAddr()
}

var bufferChangedCallbackFn func(uintptr, uintptr)

//c0:callback conv=c target=bufferChangedCallback
type bufferChangedCallbackCB func(buffer uintptr, data uintptr)

func bufferChangedCallback(buffer uintptr, data uintptr) { bufferChangedCallbackFn(buffer, data) }

// BufferChangedCallback makes fn what its callback calls and returns the callback's address.
func BufferChangedCallback(fn func(uintptr, uintptr)) uintptr {
	bufferChangedCallbackFn = fn
	return bufferChangedCallbackCBAddr()
}

var bufferDeleteCallbackFn func(uintptr, uintptr, uintptr, uintptr)

//c0:callback conv=c target=bufferDeleteCallback
type bufferDeleteCallbackCB func(buffer uintptr, start uintptr, end uintptr, data uintptr)

func bufferDeleteCallback(buffer uintptr, start uintptr, end uintptr, data uintptr) {
	bufferDeleteCallbackFn(buffer, start, end, data)
}

// BufferDeleteCallback makes fn what its callback calls and returns the callback's address.
func BufferDeleteCallback(fn func(uintptr, uintptr, uintptr, uintptr)) uintptr {
	bufferDeleteCallbackFn = fn
	return bufferDeleteCallbackCBAddr()
}

var bufferInsertCallbackFn func(uintptr, uintptr, uintptr, int32, uintptr)

//c0:callback conv=c target=bufferInsertCallback
type bufferInsertCallbackCB func(buffer uintptr, iter uintptr, text uintptr, length int32, data uintptr)

func bufferInsertCallback(buffer uintptr, iter uintptr, text uintptr, length int32, data uintptr) {
	bufferInsertCallbackFn(buffer, iter, text, length, data)
}

// BufferInsertCallback makes fn what its callback calls and returns the callback's address.
func BufferInsertCallback(fn func(uintptr, uintptr, uintptr, int32, uintptr)) uintptr {
	bufferInsertCallbackFn = fn
	return bufferInsertCallbackCBAddr()
}

var bufferMarkCallbackFn func(uintptr, uintptr, uintptr, uintptr)

//c0:callback conv=c target=bufferMarkCallback
type bufferMarkCallbackCB func(buffer uintptr, iter uintptr, mark uintptr, data uintptr)

func bufferMarkCallback(buffer uintptr, iter uintptr, mark uintptr, data uintptr) {
	bufferMarkCallbackFn(buffer, iter, mark, data)
}

// BufferMarkCallback makes fn what its callback calls and returns the callback's address.
func BufferMarkCallback(fn func(uintptr, uintptr, uintptr, uintptr)) uintptr {
	bufferMarkCallbackFn = fn
	return bufferMarkCallbackCBAddr()
}

var entryDeleteCallbackFn func(uintptr, int32, int32, uintptr)

//c0:callback conv=c target=entryDeleteCallback
type entryDeleteCallbackCB func(entry uintptr, start int32, end int32, data uintptr)

func entryDeleteCallback(entry uintptr, start int32, end int32, data uintptr) {
	entryDeleteCallbackFn(entry, start, end, data)
}

// EntryDeleteCallback makes fn what its callback calls and returns the callback's address.
func EntryDeleteCallback(fn func(uintptr, int32, int32, uintptr)) uintptr {
	entryDeleteCallbackFn = fn
	return entryDeleteCallbackCBAddr()
}

var entryInsertCallbackFn func(uintptr, uintptr, int32, uintptr, uintptr)

//c0:callback conv=c target=entryInsertCallback
type entryInsertCallbackCB func(entry uintptr, text uintptr, length int32, position uintptr, data uintptr)

func entryInsertCallback(entry uintptr, text uintptr, length int32, position uintptr, data uintptr) {
	entryInsertCallbackFn(entry, text, length, position, data)
}

// EntryInsertCallback makes fn what its callback calls and returns the callback's address.
func EntryInsertCallback(fn func(uintptr, uintptr, int32, uintptr, uintptr)) uintptr {
	entryInsertCallbackFn = fn
	return entryInsertCallbackCBAddr()
}

var entrySelectionCallbackFn func(uintptr, uintptr, uintptr)

//c0:callback conv=c target=entrySelectionCallback
type entrySelectionCallbackCB func(entry uintptr, pspec uintptr, data uintptr)

func entrySelectionCallback(entry uintptr, pspec uintptr, data uintptr) {
	entrySelectionCallbackFn(entry, pspec, data)
}

// EntrySelectionCallback makes fn what its callback calls and returns the callback's address.
func EntrySelectionCallback(fn func(uintptr, uintptr, uintptr)) uintptr {
	entrySelectionCallbackFn = fn
	return entrySelectionCallbackCBAddr()
}

var inputScrollCallbackFn func(uintptr, uintptr)

//c0:callback conv=c target=inputScrollCallback
type inputScrollCallbackCB func(adj uintptr, data uintptr)

func inputScrollCallback(adj uintptr, data uintptr) { inputScrollCallbackFn(adj, data) }

// InputScrollCallback makes fn what its callback calls and returns the callback's address.
func InputScrollCallback(fn func(uintptr, uintptr)) uintptr {
	inputScrollCallbackFn = fn
	return inputScrollCallbackCBAddr()
}

var preeditCallbackFn func(uintptr, uintptr, uintptr)

//c0:callback conv=c target=preeditCallback
type preeditCallbackCB func(widget uintptr, preedit uintptr, data uintptr)

func preeditCallback(widget uintptr, preedit uintptr, data uintptr) {
	preeditCallbackFn(widget, preedit, data)
}

// PreeditCallback makes fn what its callback calls and returns the callback's address.
func PreeditCallback(fn func(uintptr, uintptr, uintptr)) uintptr {
	preeditCallbackFn = fn
	return preeditCallbackCBAddr()
}

// The callbacks of editorfont.go.

var editorFontFn func(uintptr, uintptr, uintptr) uintptr

//c0:callback conv=c target=editorFont
type editorFontCB func(family uintptr, font uintptr, ctx uintptr) uintptr

func editorFont(family uintptr, font uintptr, ctx uintptr) uintptr {
	return editorFontFn(family, font, ctx)
}

// EditorFont makes fn what its callback calls and returns the callback's address.
func EditorFont(fn func(uintptr, uintptr, uintptr) uintptr) uintptr {
	editorFontFn = fn
	return editorFontCBAddr()
}

// The callbacks of embedding_native_test.go.

var embeddingWeakNotifyFn func(uintptr, uintptr)

//c0:callback conv=c target=embeddingWeakNotify
type embeddingWeakNotifyCB func(data uintptr, object uintptr)

func embeddingWeakNotify(data uintptr, object uintptr) { embeddingWeakNotifyFn(data, object) }

// EmbeddingWeakNotify makes fn what its callback calls and returns the callback's address.
func EmbeddingWeakNotify(fn func(uintptr, uintptr)) uintptr {
	embeddingWeakNotifyFn = fn
	return embeddingWeakNotifyCBAddr()
}

var embeddingWeakNotifyChildFn func(uintptr, uintptr)

//c0:callback conv=c target=embeddingWeakNotifyChild
type embeddingWeakNotifyChildCB func(data uintptr, object uintptr)

func embeddingWeakNotifyChild(data uintptr, object uintptr) { embeddingWeakNotifyChildFn(data, object) }

// EmbeddingWeakNotifyChild makes fn what its callback calls and returns the callback's address.
func EmbeddingWeakNotifyChild(fn func(uintptr, uintptr)) uintptr {
	embeddingWeakNotifyChildFn = fn
	return embeddingWeakNotifyChildCBAddr()
}

// The callbacks of features.go.

var gpuFlushCallbackFn func(uintptr) int32

//c0:callback conv=c target=gpuFlushCallback
type gpuFlushCallbackCB func(data uintptr) int32

func gpuFlushCallback(data uintptr) int32 { return gpuFlushCallbackFn(data) }

// GpuFlushCallback makes fn what its callback calls and returns the callback's address.
func GpuFlushCallback(fn func(uintptr) int32) uintptr {
	gpuFlushCallbackFn = fn
	return gpuFlushCallbackCBAddr()
}

var gpuRealizeCallbackFn func(uintptr, uintptr)

//c0:callback conv=c target=gpuRealizeCallback
type gpuRealizeCallbackCB func(area uintptr, data uintptr)

func gpuRealizeCallback(area uintptr, data uintptr) { gpuRealizeCallbackFn(area, data) }

// GpuRealizeCallback makes fn what its callback calls and returns the callback's address.
func GpuRealizeCallback(fn func(uintptr, uintptr)) uintptr {
	gpuRealizeCallbackFn = fn
	return gpuRealizeCallbackCBAddr()
}

var gpuRenderCallbackFn func(uintptr, uintptr, uintptr) uintptr

//c0:callback conv=c target=gpuRenderCallback
type gpuRenderCallbackCB func(area uintptr, context uintptr, data uintptr) uintptr

func gpuRenderCallback(area uintptr, context uintptr, data uintptr) uintptr {
	return gpuRenderCallbackFn(area, context, data)
}

// GpuRenderCallback makes fn what its callback calls and returns the callback's address.
func GpuRenderCallback(fn func(uintptr, uintptr, uintptr) uintptr) uintptr {
	gpuRenderCallbackFn = fn
	return gpuRenderCallbackCBAddr()
}

var gpuResizeCallbackFn func(uintptr, int32, int32, uintptr)

//c0:callback conv=c target=gpuResizeCallback
type gpuResizeCallbackCB func(area uintptr, width int32, height int32, data uintptr)

func gpuResizeCallback(area uintptr, width int32, height int32, data uintptr) {
	gpuResizeCallbackFn(area, width, height, data)
}

// GpuResizeCallback makes fn what its callback calls and returns the callback's address.
func GpuResizeCallback(fn func(uintptr, int32, int32, uintptr)) uintptr {
	gpuResizeCallbackFn = fn
	return gpuResizeCallbackCBAddr()
}

var gpuUnrealizeCallbackFn func(uintptr, uintptr)

//c0:callback conv=c target=gpuUnrealizeCallback
type gpuUnrealizeCallbackCB func(area uintptr, data uintptr)

func gpuUnrealizeCallback(area uintptr, data uintptr) { gpuUnrealizeCallbackFn(area, data) }

// GpuUnrealizeCallback makes fn what its callback calls and returns the callback's address.
func GpuUnrealizeCallback(fn func(uintptr, uintptr)) uintptr {
	gpuUnrealizeCallbackFn = fn
	return gpuUnrealizeCallbackCBAddr()
}

var shaderRenderCallbackFn func(uintptr, uintptr, uintptr) uintptr

//c0:callback conv=c target=shaderRenderCallback
type shaderRenderCallbackCB func(area uintptr, context uintptr, data uintptr) uintptr

func shaderRenderCallback(area uintptr, context uintptr, data uintptr) uintptr {
	return shaderRenderCallbackFn(area, context, data)
}

// ShaderRenderCallback makes fn what its callback calls and returns the callback's address.
func ShaderRenderCallback(fn func(uintptr, uintptr, uintptr) uintptr) uintptr {
	shaderRenderCallbackFn = fn
	return shaderRenderCallbackCBAddr()
}

var shaderUnrealizeCallbackFn func(uintptr, uintptr)

//c0:callback conv=c target=shaderUnrealizeCallback
type shaderUnrealizeCallbackCB func(area uintptr, data uintptr)

func shaderUnrealizeCallback(area uintptr, data uintptr) { shaderUnrealizeCallbackFn(area, data) }

// ShaderUnrealizeCallback makes fn what its callback calls and returns the callback's address.
func ShaderUnrealizeCallback(fn func(uintptr, uintptr)) uintptr {
	shaderUnrealizeCallbackFn = fn
	return shaderUnrealizeCallbackCBAddr()
}

var videoContentsCallbackFn func(uintptr, uintptr)

//c0:callback conv=c target=videoContentsCallback
type videoContentsCallbackCB func(stream uintptr, data uintptr)

func videoContentsCallback(stream uintptr, data uintptr) { videoContentsCallbackFn(stream, data) }

// VideoContentsCallback makes fn what its callback calls and returns the callback's address.
func VideoContentsCallback(fn func(uintptr, uintptr)) uintptr {
	videoContentsCallbackFn = fn
	return videoContentsCallbackCBAddr()
}

var videoEndedCallbackFn func(uintptr, uintptr, uintptr)

//c0:callback conv=c target=videoEndedCallback
type videoEndedCallbackCB func(stream uintptr, pspec uintptr, data uintptr)

func videoEndedCallback(stream uintptr, pspec uintptr, data uintptr) {
	videoEndedCallbackFn(stream, pspec, data)
}

// VideoEndedCallback makes fn what its callback calls and returns the callback's address.
func VideoEndedCallback(fn func(uintptr, uintptr, uintptr)) uintptr {
	videoEndedCallbackFn = fn
	return videoEndedCallbackCBAddr()
}

var videoErrorCallbackFn func(uintptr, uintptr, uintptr)

//c0:callback conv=c target=videoErrorCallback
type videoErrorCallbackCB func(stream uintptr, pspec uintptr, data uintptr)

func videoErrorCallback(stream uintptr, pspec uintptr, data uintptr) {
	videoErrorCallbackFn(stream, pspec, data)
}

// VideoErrorCallback makes fn what its callback calls and returns the callback's address.
func VideoErrorCallback(fn func(uintptr, uintptr, uintptr)) uintptr {
	videoErrorCallbackFn = fn
	return videoErrorCallbackCBAddr()
}

var videoLoadTimeoutCallbackFn func(uintptr) int32

//c0:callback conv=c target=videoLoadTimeoutCallback
type videoLoadTimeoutCallbackCB func(data uintptr) int32

func videoLoadTimeoutCallback(data uintptr) int32 { return videoLoadTimeoutCallbackFn(data) }

// VideoLoadTimeoutCallback makes fn what its callback calls and returns the callback's address.
func VideoLoadTimeoutCallback(fn func(uintptr) int32) uintptr {
	videoLoadTimeoutCallbackFn = fn
	return videoLoadTimeoutCallbackCBAddr()
}

var videoPlayingCallbackFn func(uintptr, uintptr, uintptr)

//c0:callback conv=c target=videoPlayingCallback
type videoPlayingCallbackCB func(stream uintptr, pspec uintptr, data uintptr)

func videoPlayingCallback(stream uintptr, pspec uintptr, data uintptr) {
	videoPlayingCallbackFn(stream, pspec, data)
}

// VideoPlayingCallback makes fn what its callback calls and returns the callback's address.
func VideoPlayingCallback(fn func(uintptr, uintptr, uintptr)) uintptr {
	videoPlayingCallbackFn = fn
	return videoPlayingCallbackCBAddr()
}

var videoPreparedCallbackFn func(uintptr, uintptr, uintptr)

//c0:callback conv=c target=videoPreparedCallback
type videoPreparedCallbackCB func(stream uintptr, pspec uintptr, data uintptr)

func videoPreparedCallback(stream uintptr, pspec uintptr, data uintptr) {
	videoPreparedCallbackFn(stream, pspec, data)
}

// VideoPreparedCallback makes fn what its callback calls and returns the callback's address.
func VideoPreparedCallback(fn func(uintptr, uintptr, uintptr)) uintptr {
	videoPreparedCallbackFn = fn
	return videoPreparedCallbackCBAddr()
}

var videoProgressCallbackFn func(uintptr) int32

//c0:callback conv=c target=videoProgressCallback
type videoProgressCallbackCB func(data uintptr) int32

func videoProgressCallback(data uintptr) int32 { return videoProgressCallbackFn(data) }

// VideoProgressCallback makes fn what its callback calls and returns the callback's address.
func VideoProgressCallback(fn func(uintptr) int32) uintptr {
	videoProgressCallbackFn = fn
	return videoProgressCallbackCBAddr()
}

var videoSizeCallbackFn func(uintptr, uintptr)

//c0:callback conv=c target=videoSizeCallback
type videoSizeCallbackCB func(stream uintptr, data uintptr)

func videoSizeCallback(stream uintptr, data uintptr) { videoSizeCallbackFn(stream, data) }

// VideoSizeCallback makes fn what its callback calls and returns the callback's address.
func VideoSizeCallback(fn func(uintptr, uintptr)) uintptr {
	videoSizeCallbackFn = fn
	return videoSizeCallbackCBAddr()
}

var webButtonCallbackFn func(uintptr, int32, float64, float64, uintptr)

//c0:callback conv=c target=webButtonCallback
type webButtonCallbackCB func(gesture uintptr, presses int32, x float64, y float64, data uintptr)

func webButtonCallback(gesture uintptr, presses int32, x float64, y float64, data uintptr) {
	webButtonCallbackFn(gesture, presses, x, y, data)
}

// WebButtonCallback makes fn what its callback calls and returns the callback's address.
func WebButtonCallback(fn func(uintptr, int32, float64, float64, uintptr)) uintptr {
	webButtonCallbackFn = fn
	return webButtonCallbackCBAddr()
}

var webCreateCallbackFn func(uintptr, uintptr, uintptr) uintptr

//c0:callback conv=c target=webCreateCallback
type webCreateCallbackCB func(page uintptr, action uintptr, data uintptr) uintptr

func webCreateCallback(page uintptr, action uintptr, data uintptr) uintptr {
	return webCreateCallbackFn(page, action, data)
}

// WebCreateCallback makes fn what its callback calls and returns the callback's address.
func WebCreateCallback(fn func(uintptr, uintptr, uintptr) uintptr) uintptr {
	webCreateCallbackFn = fn
	return webCreateCallbackCBAddr()
}

var webDownloadDestinationCallbackFn func(uintptr, uintptr, uintptr) int32

//c0:callback conv=c target=webDownloadDestinationCallback
type webDownloadDestinationCallbackCB func(download uintptr, suggested uintptr, data uintptr) int32

func webDownloadDestinationCallback(download uintptr, suggested uintptr, data uintptr) int32 {
	return webDownloadDestinationCallbackFn(download, suggested, data)
}

// WebDownloadDestinationCallback makes fn what its callback calls and returns the callback's address.
func WebDownloadDestinationCallback(fn func(uintptr, uintptr, uintptr) int32) uintptr {
	webDownloadDestinationCallbackFn = fn
	return webDownloadDestinationCallbackCBAddr()
}

var webDownloadFailedCallbackFn func(uintptr, uintptr, uintptr)

//c0:callback conv=c target=webDownloadFailedCallback
type webDownloadFailedCallbackCB func(download uintptr, gerr uintptr, data uintptr)

func webDownloadFailedCallback(download uintptr, gerr uintptr, data uintptr) {
	webDownloadFailedCallbackFn(download, gerr, data)
}

// WebDownloadFailedCallback makes fn what its callback calls and returns the callback's address.
func WebDownloadFailedCallback(fn func(uintptr, uintptr, uintptr)) uintptr {
	webDownloadFailedCallbackFn = fn
	return webDownloadFailedCallbackCBAddr()
}

var webDownloadFinishedCallbackFn func(uintptr, uintptr)

//c0:callback conv=c target=webDownloadFinishedCallback
type webDownloadFinishedCallbackCB func(download uintptr, data uintptr)

func webDownloadFinishedCallback(download uintptr, data uintptr) {
	webDownloadFinishedCallbackFn(download, data)
}

// WebDownloadFinishedCallback makes fn what its callback calls and returns the callback's address.
func WebDownloadFinishedCallback(fn func(uintptr, uintptr)) uintptr {
	webDownloadFinishedCallbackFn = fn
	return webDownloadFinishedCallbackCBAddr()
}

var webDownloadReceivedCallbackFn func(uint64, uint64, uintptr)

//c0:callback conv=c target=webDownloadReceivedCallback
type webDownloadReceivedCallbackCB func(download uint64, dataLength uint64, data uintptr)

func webDownloadReceivedCallback(download uint64, dataLength uint64, data uintptr) {
	webDownloadReceivedCallbackFn(download, dataLength, data)
}

// WebDownloadReceivedCallback makes fn what its callback calls and returns the callback's address.
func WebDownloadReceivedCallback(fn func(uint64, uint64, uintptr)) uintptr {
	webDownloadReceivedCallbackFn = fn
	return webDownloadReceivedCallbackCBAddr()
}

var webDownloadStartedCallbackFn func(uintptr, uintptr, uintptr)

//c0:callback conv=c target=webDownloadStartedCallback
type webDownloadStartedCallbackCB func(session uintptr, download uintptr, data uintptr)

func webDownloadStartedCallback(session uintptr, download uintptr, data uintptr) {
	webDownloadStartedCallbackFn(session, download, data)
}

// WebDownloadStartedCallback makes fn what its callback calls and returns the callback's address.
func WebDownloadStartedCallback(fn func(uintptr, uintptr, uintptr)) uintptr {
	webDownloadStartedCallbackFn = fn
	return webDownloadStartedCallbackCBAddr()
}

var webFocusInCallbackFn func(uintptr, uintptr)

//c0:callback conv=c target=webFocusInCallback
type webFocusInCallbackCB func(controller uintptr, data uintptr)

func webFocusInCallback(controller uintptr, data uintptr) { webFocusInCallbackFn(controller, data) }

// WebFocusInCallback makes fn what its callback calls and returns the callback's address.
func WebFocusInCallback(fn func(uintptr, uintptr)) uintptr {
	webFocusInCallbackFn = fn
	return webFocusInCallbackCBAddr()
}

var webFocusOutCallbackFn func(uintptr, uintptr)

//c0:callback conv=c target=webFocusOutCallback
type webFocusOutCallbackCB func(controller uintptr, data uintptr)

func webFocusOutCallback(controller uintptr, data uintptr) { webFocusOutCallbackFn(controller, data) }

// WebFocusOutCallback makes fn what its callback calls and returns the callback's address.
func WebFocusOutCallback(fn func(uintptr, uintptr)) uintptr {
	webFocusOutCallbackFn = fn
	return webFocusOutCallbackCBAddr()
}

var webHistoryChangedCallbackFn func(uintptr, uintptr, uintptr, uintptr)

//c0:callback conv=c target=webHistoryChangedCallback
type webHistoryChangedCallbackCB func(list uintptr, itemAdded uintptr, itemsRemoved uintptr, data uintptr)

func webHistoryChangedCallback(list uintptr, itemAdded uintptr, itemsRemoved uintptr, data uintptr) {
	webHistoryChangedCallbackFn(list, itemAdded, itemsRemoved, data)
}

// WebHistoryChangedCallback makes fn what its callback calls and returns the callback's address.
func WebHistoryChangedCallback(fn func(uintptr, uintptr, uintptr, uintptr)) uintptr {
	webHistoryChangedCallbackFn = fn
	return webHistoryChangedCallbackCBAddr()
}

var webKeyCallbackFn func(uintptr, uint32, uint32, uint32, uintptr) int32

//c0:callback conv=c target=webKeyCallback
type webKeyCallbackCB func(controller uintptr, keyval uint32, keycode uint32, state uint32, data uintptr) int32

func webKeyCallback(controller uintptr, keyval uint32, keycode uint32, state uint32, data uintptr) int32 {
	return webKeyCallbackFn(controller, keyval, keycode, state, data)
}

// WebKeyCallback makes fn what its callback calls and returns the callback's address.
func WebKeyCallback(fn func(uintptr, uint32, uint32, uint32, uintptr) int32) uintptr {
	webKeyCallbackFn = fn
	return webKeyCallbackCBAddr()
}

var webLoadChangedCallbackFn func(uintptr, uint32, uintptr)

//c0:callback conv=c target=webLoadChangedCallback
type webLoadChangedCallbackCB func(page uintptr, event uint32, data uintptr)

func webLoadChangedCallback(page uintptr, event uint32, data uintptr) {
	webLoadChangedCallbackFn(page, event, data)
}

// WebLoadChangedCallback makes fn what its callback calls and returns the callback's address.
func WebLoadChangedCallback(fn func(uintptr, uint32, uintptr)) uintptr {
	webLoadChangedCallbackFn = fn
	return webLoadChangedCallbackCBAddr()
}

var webLoadFailedCallbackFn func(uintptr, uint32, uintptr, uintptr, uintptr) int32

//c0:callback conv=c target=webLoadFailedCallback
type webLoadFailedCallbackCB func(page uintptr, event uint32, uri uintptr, gerr uintptr, data uintptr) int32

func webLoadFailedCallback(page uintptr, event uint32, uri uintptr, gerr uintptr, data uintptr) int32 {
	return webLoadFailedCallbackFn(page, event, uri, gerr, data)
}

// WebLoadFailedCallback makes fn what its callback calls and returns the callback's address.
func WebLoadFailedCallback(fn func(uintptr, uint32, uintptr, uintptr, uintptr) int32) uintptr {
	webLoadFailedCallbackFn = fn
	return webLoadFailedCallbackCBAddr()
}

var webMapCallbackFn func(uintptr, uintptr)

//c0:callback conv=c target=webMapCallback
type webMapCallbackCB func(page uintptr, data uintptr)

func webMapCallback(page uintptr, data uintptr) { webMapCallbackFn(page, data) }

// WebMapCallback makes fn what its callback calls and returns the callback's address.
func WebMapCallback(fn func(uintptr, uintptr)) uintptr {
	webMapCallbackFn = fn
	return webMapCallbackCBAddr()
}

var webMessageCallbackFn func(uintptr, uintptr, uintptr)

//c0:callback conv=c target=webMessageCallback
type webMessageCallbackCB func(content uintptr, value uintptr, data uintptr)

func webMessageCallback(content uintptr, value uintptr, data uintptr) {
	webMessageCallbackFn(content, value, data)
}

// WebMessageCallback makes fn what its callback calls and returns the callback's address.
func WebMessageCallback(fn func(uintptr, uintptr, uintptr)) uintptr {
	webMessageCallbackFn = fn
	return webMessageCallbackCBAddr()
}

var webMotionCallbackFn func(uintptr, float64, float64, uintptr)

//c0:callback conv=c target=webMotionCallback
type webMotionCallbackCB func(controller uintptr, x float64, y float64, data uintptr)

func webMotionCallback(controller uintptr, x float64, y float64, data uintptr) {
	webMotionCallbackFn(controller, x, y, data)
}

// WebMotionCallback makes fn what its callback calls and returns the callback's address.
func WebMotionCallback(fn func(uintptr, float64, float64, uintptr)) uintptr {
	webMotionCallbackFn = fn
	return webMotionCallbackCBAddr()
}

var webNavigationChangedCallbackFn func(uintptr, uintptr, uintptr)

//c0:callback conv=c target=webNavigationChangedCallback
type webNavigationChangedCallbackCB func(instance uintptr, pspec uintptr, data uintptr)

func webNavigationChangedCallback(instance uintptr, pspec uintptr, data uintptr) {
	webNavigationChangedCallbackFn(instance, pspec, data)
}

// WebNavigationChangedCallback makes fn what its callback calls and returns the callback's address.
func WebNavigationChangedCallback(fn func(uintptr, uintptr, uintptr)) uintptr {
	webNavigationChangedCallbackFn = fn
	return webNavigationChangedCallbackCBAddr()
}

var webPermissionCallbackFn func(uintptr, uintptr, uintptr) int32

//c0:callback conv=c target=webPermissionCallback
type webPermissionCallbackCB func(page uintptr, request uintptr, data uintptr) int32

func webPermissionCallback(page uintptr, request uintptr, data uintptr) int32 {
	return webPermissionCallbackFn(page, request, data)
}

// WebPermissionCallback makes fn what its callback calls and returns the callback's address.
func WebPermissionCallback(fn func(uintptr, uintptr, uintptr) int32) uintptr {
	webPermissionCallbackFn = fn
	return webPermissionCallbackCBAddr()
}

var webPolicyCallbackFn func(uintptr, uintptr, uint32, uintptr) int32

//c0:callback conv=c target=webPolicyCallback
type webPolicyCallbackCB func(page uintptr, decision uintptr, kind uint32, data uintptr) int32

func webPolicyCallback(page uintptr, decision uintptr, kind uint32, data uintptr) int32 {
	return webPolicyCallbackFn(page, decision, kind, data)
}

// WebPolicyCallback makes fn what its callback calls and returns the callback's address.
func WebPolicyCallback(fn func(uintptr, uintptr, uint32, uintptr) int32) uintptr {
	webPolicyCallbackFn = fn
	return webPolicyCallbackCBAddr()
}

var webProcessTerminatedCallbackFn func(uintptr, uint32, uintptr)

//c0:callback conv=c target=webProcessTerminatedCallback
type webProcessTerminatedCallbackCB func(page uintptr, reason uint32, data uintptr)

func webProcessTerminatedCallback(page uintptr, reason uint32, data uintptr) {
	webProcessTerminatedCallbackFn(page, reason, data)
}

// WebProcessTerminatedCallback makes fn what its callback calls and returns the callback's address.
func WebProcessTerminatedCallback(fn func(uintptr, uint32, uintptr)) uintptr {
	webProcessTerminatedCallbackFn = fn
	return webProcessTerminatedCallbackCBAddr()
}

var webResourceStartedCallbackFn func(uintptr, uintptr, uintptr, uintptr)

//c0:callback conv=c target=webResourceStartedCallback
type webResourceStartedCallbackCB func(page uintptr, resource uintptr, request uintptr, data uintptr)

func webResourceStartedCallback(page uintptr, resource uintptr, request uintptr, data uintptr) {
	webResourceStartedCallbackFn(page, resource, request, data)
}

// WebResourceStartedCallback makes fn what its callback calls and returns the callback's address.
func WebResourceStartedCallback(fn func(uintptr, uintptr, uintptr, uintptr)) uintptr {
	webResourceStartedCallbackFn = fn
	return webResourceStartedCallbackCBAddr()
}

var webSchemeCallbackFn func(uintptr, uintptr)

//c0:callback conv=c target=webSchemeCallback
type webSchemeCallbackCB func(request uintptr, data uintptr)

func webSchemeCallback(request uintptr, data uintptr) { webSchemeCallbackFn(request, data) }

// WebSchemeCallback makes fn what its callback calls and returns the callback's address.
func WebSchemeCallback(fn func(uintptr, uintptr)) uintptr {
	webSchemeCallbackFn = fn
	return webSchemeCallbackCBAddr()
}

var webScrollBeginCallbackFn func(uintptr, uintptr)

//c0:callback conv=c target=webScrollBeginCallback
type webScrollBeginCallbackCB func(controller uintptr, data uintptr)

func webScrollBeginCallback(controller uintptr, data uintptr) {
	webScrollBeginCallbackFn(controller, data)
}

// WebScrollBeginCallback makes fn what its callback calls and returns the callback's address.
func WebScrollBeginCallback(fn func(uintptr, uintptr)) uintptr {
	webScrollBeginCallbackFn = fn
	return webScrollBeginCallbackCBAddr()
}

var webScrollCallbackFn func(uintptr, float64, float64, uintptr) int32

//c0:callback conv=c target=webScrollCallback
type webScrollCallbackCB func(controller uintptr, dx float64, dy float64, data uintptr) int32

func webScrollCallback(controller uintptr, dx float64, dy float64, data uintptr) int32 {
	return webScrollCallbackFn(controller, dx, dy, data)
}

// WebScrollCallback makes fn what its callback calls and returns the callback's address.
func WebScrollCallback(fn func(uintptr, float64, float64, uintptr) int32) uintptr {
	webScrollCallbackFn = fn
	return webScrollCallbackCBAddr()
}

var webScrollDecelerateCallbackFn func(uintptr, float64, float64, uintptr)

//c0:callback conv=c target=webScrollDecelerateCallback
type webScrollDecelerateCallbackCB func(controller uintptr, vx float64, vy float64, data uintptr)

func webScrollDecelerateCallback(controller uintptr, vx float64, vy float64, data uintptr) {
	webScrollDecelerateCallbackFn(controller, vx, vy, data)
}

// WebScrollDecelerateCallback makes fn what its callback calls and returns the callback's address.
func WebScrollDecelerateCallback(fn func(uintptr, float64, float64, uintptr)) uintptr {
	webScrollDecelerateCallbackFn = fn
	return webScrollDecelerateCallbackCBAddr()
}

var webScrollEndCallbackFn func(uintptr, uintptr)

//c0:callback conv=c target=webScrollEndCallback
type webScrollEndCallbackCB func(controller uintptr, data uintptr)

func webScrollEndCallback(controller uintptr, data uintptr) { webScrollEndCallbackFn(controller, data) }

// WebScrollEndCallback makes fn what its callback calls and returns the callback's address.
func WebScrollEndCallback(fn func(uintptr, uintptr)) uintptr {
	webScrollEndCallbackFn = fn
	return webScrollEndCallbackCBAddr()
}

// The callbacks of filechooser.go.

var fileChoiceResponseFn func(uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr)

//c0:callback conv=c target=fileChoiceResponse
type fileChoiceResponseCB func(conn uintptr, sender uintptr, path uintptr, iface uintptr, signal uintptr, params uintptr, data uintptr)

func fileChoiceResponse(conn uintptr, sender uintptr, path uintptr, iface uintptr, signal uintptr, params uintptr, data uintptr) {
	fileChoiceResponseFn(conn, sender, path, iface, signal, params, data)
}

// FileChoiceResponse makes fn what its callback calls and returns the callback's address.
func FileChoiceResponse(fn func(uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr)) uintptr {
	fileChoiceResponseFn = fn
	return fileChoiceResponseCBAddr()
}

// The callbacks of filedrag.go.

var fileDragCancelCallbackFn func(uintptr, uintptr, int32, uintptr) int32

//c0:callback conv=c target=fileDragCancelCallback
type fileDragCancelCallbackCB func(source uintptr, drag uintptr, reason int32, data uintptr) int32

func fileDragCancelCallback(source uintptr, drag uintptr, reason int32, data uintptr) int32 {
	return fileDragCancelCallbackFn(source, drag, reason, data)
}

// FileDragCancelCallback makes fn what its callback calls and returns the callback's address.
func FileDragCancelCallback(fn func(uintptr, uintptr, int32, uintptr) int32) uintptr {
	fileDragCancelCallbackFn = fn
	return fileDragCancelCallbackCBAddr()
}

var fileDragEndCallbackFn func(uintptr, uintptr, int32, uintptr)

//c0:callback conv=c target=fileDragEndCallback
type fileDragEndCallbackCB func(source uintptr, drag uintptr, deleteData int32, data uintptr)

func fileDragEndCallback(source uintptr, drag uintptr, deleteData int32, data uintptr) {
	fileDragEndCallbackFn(source, drag, deleteData, data)
}

// FileDragEndCallback makes fn what its callback calls and returns the callback's address.
func FileDragEndCallback(fn func(uintptr, uintptr, int32, uintptr)) uintptr {
	fileDragEndCallbackFn = fn
	return fileDragEndCallbackCBAddr()
}

var fileDragPrepareCallbackFn func(uintptr, float64, float64, uintptr) uintptr

//c0:callback conv=c target=fileDragPrepareCallback
type fileDragPrepareCallbackCB func(source uintptr, x float64, y float64, data uintptr) uintptr

func fileDragPrepareCallback(source uintptr, x float64, y float64, data uintptr) uintptr {
	return fileDragPrepareCallbackFn(source, x, y, data)
}

// FileDragPrepareCallback makes fn what its callback calls and returns the callback's address.
func FileDragPrepareCallback(fn func(uintptr, float64, float64, uintptr) uintptr) uintptr {
	fileDragPrepareCallbackFn = fn
	return fileDragPrepareCallbackCBAddr()
}

// The callbacks of frame.go.

var frameChangedCallbackFn func(uintptr, uintptr, uintptr) int32

//c0:callback conv=c target=frameChangedCallback
type frameChangedCallbackCB func(display uintptr, event uintptr, data uintptr) int32

func frameChangedCallback(display uintptr, event uintptr, data uintptr) int32 {
	return frameChangedCallbackFn(display, event, data)
}

// FrameChangedCallback makes fn what its callback calls and returns the callback's address.
func FrameChangedCallback(fn func(uintptr, uintptr, uintptr) int32) uintptr {
	frameChangedCallbackFn = fn
	return frameChangedCallbackCBAddr()
}

var frameMappedCallbackFn func(uintptr, uintptr)

//c0:callback conv=c target=frameMappedCallback
type frameMappedCallbackCB func(widget uintptr, data uintptr)

func frameMappedCallback(widget uintptr, data uintptr) { frameMappedCallbackFn(widget, data) }

// FrameMappedCallback makes fn what its callback calls and returns the callback's address.
func FrameMappedCallback(fn func(uintptr, uintptr)) uintptr {
	frameMappedCallbackFn = fn
	return frameMappedCallbackCBAddr()
}

// The callbacks of frontmost_wayland.go.

var wlFrontmostAppIDFn func(uintptr, uintptr, *byte)

//c0:callback conv=c target=wlFrontmostAppID
type wlFrontmostAppIDCB func(data uintptr, handle uintptr, id *byte)

func wlFrontmostAppID(data uintptr, handle uintptr, id *byte) { wlFrontmostAppIDFn(data, handle, id) }

// WlFrontmostAppID makes fn what its callback calls and returns the callback's address.
func WlFrontmostAppID(fn func(uintptr, uintptr, *byte)) uintptr {
	wlFrontmostAppIDFn = fn
	return wlFrontmostAppIDCBAddr()
}

var wlFrontmostClosedFn func(uintptr, uintptr)

//c0:callback conv=c target=wlFrontmostClosed
type wlFrontmostClosedCB func(data uintptr, handle uintptr)

func wlFrontmostClosed(data uintptr, handle uintptr) { wlFrontmostClosedFn(data, handle) }

// WlFrontmostClosed makes fn what its callback calls and returns the callback's address.
func WlFrontmostClosed(fn func(uintptr, uintptr)) uintptr {
	wlFrontmostClosedFn = fn
	return wlFrontmostClosedCBAddr()
}

var wlFrontmostDoneFn func(uintptr, uintptr)

//c0:callback conv=c target=wlFrontmostDone
type wlFrontmostDoneCB func(data uintptr, handle uintptr)

func wlFrontmostDone(data uintptr, handle uintptr) { wlFrontmostDoneFn(data, handle) }

// WlFrontmostDone makes fn what its callback calls and returns the callback's address.
func WlFrontmostDone(fn func(uintptr, uintptr)) uintptr {
	wlFrontmostDoneFn = fn
	return wlFrontmostDoneCBAddr()
}

var wlFrontmostFinishedFn func(uintptr, uintptr)

//c0:callback conv=c target=wlFrontmostFinished
type wlFrontmostFinishedCB func(data uintptr, manager uintptr)

func wlFrontmostFinished(data uintptr, manager uintptr) { wlFrontmostFinishedFn(data, manager) }

// WlFrontmostFinished makes fn what its callback calls and returns the callback's address.
func WlFrontmostFinished(fn func(uintptr, uintptr)) uintptr {
	wlFrontmostFinishedFn = fn
	return wlFrontmostFinishedCBAddr()
}

var wlFrontmostGlobalFn func(uintptr, uintptr, uint32, *byte, uint32)

//c0:callback conv=c target=wlFrontmostGlobal
type wlFrontmostGlobalCB func(data uintptr, registry uintptr, name uint32, iface *byte, version uint32)

func wlFrontmostGlobal(data uintptr, registry uintptr, name uint32, iface *byte, version uint32) {
	wlFrontmostGlobalFn(data, registry, name, iface, version)
}

// WlFrontmostGlobal makes fn what its callback calls and returns the callback's address.
func WlFrontmostGlobal(fn func(uintptr, uintptr, uint32, *byte, uint32)) uintptr {
	wlFrontmostGlobalFn = fn
	return wlFrontmostGlobalCBAddr()
}

var wlFrontmostGlobalRemovedFn func(uintptr, uintptr, uint32)

//c0:callback conv=c target=wlFrontmostGlobalRemoved
type wlFrontmostGlobalRemovedCB func(data uintptr, registry uintptr, name uint32)

func wlFrontmostGlobalRemoved(data uintptr, registry uintptr, name uint32) {
	wlFrontmostGlobalRemovedFn(data, registry, name)
}

// WlFrontmostGlobalRemoved makes fn what its callback calls and returns the callback's address.
func WlFrontmostGlobalRemoved(fn func(uintptr, uintptr, uint32)) uintptr {
	wlFrontmostGlobalRemovedFn = fn
	return wlFrontmostGlobalRemovedCBAddr()
}

var wlFrontmostOutputFn func(uintptr, uintptr, uintptr)

//c0:callback conv=c target=wlFrontmostOutput
type wlFrontmostOutputCB func(data uintptr, handle uintptr, output uintptr)

func wlFrontmostOutput(data uintptr, handle uintptr, output uintptr) {
	wlFrontmostOutputFn(data, handle, output)
}

// WlFrontmostOutput makes fn what its callback calls and returns the callback's address.
func WlFrontmostOutput(fn func(uintptr, uintptr, uintptr)) uintptr {
	wlFrontmostOutputFn = fn
	return wlFrontmostOutputCBAddr()
}

var wlFrontmostStateFn func(uintptr, uintptr, unsafe.Pointer)

//c0:callback conv=c target=wlFrontmostState
type wlFrontmostStateCB func(data uintptr, handle uintptr, states unsafe.Pointer)

func wlFrontmostState(data uintptr, handle uintptr, states unsafe.Pointer) {
	wlFrontmostStateFn(data, handle, states)
}

// WlFrontmostState makes fn what its callback calls and returns the callback's address.
func WlFrontmostState(fn func(uintptr, uintptr, unsafe.Pointer)) uintptr {
	wlFrontmostStateFn = fn
	return wlFrontmostStateCBAddr()
}

var wlFrontmostTitleFn func(uintptr, uintptr, *byte)

//c0:callback conv=c target=wlFrontmostTitle
type wlFrontmostTitleCB func(data uintptr, handle uintptr, title *byte)

func wlFrontmostTitle(data uintptr, handle uintptr, title *byte) {
	wlFrontmostTitleFn(data, handle, title)
}

// WlFrontmostTitle makes fn what its callback calls and returns the callback's address.
func WlFrontmostTitle(fn func(uintptr, uintptr, *byte)) uintptr {
	wlFrontmostTitleFn = fn
	return wlFrontmostTitleCBAddr()
}

var wlFrontmostToplevelFn func(uintptr, uintptr, uintptr)

//c0:callback conv=c target=wlFrontmostToplevel
type wlFrontmostToplevelCB func(data uintptr, manager uintptr, handle uintptr)

func wlFrontmostToplevel(data uintptr, manager uintptr, handle uintptr) {
	wlFrontmostToplevelFn(data, manager, handle)
}

// WlFrontmostToplevel makes fn what its callback calls and returns the callback's address.
func WlFrontmostToplevel(fn func(uintptr, uintptr, uintptr)) uintptr {
	wlFrontmostToplevelFn = fn
	return wlFrontmostToplevelCBAddr()
}

// The callbacks of glycin.go.

var glycinMimesReadyFn func(uintptr, uintptr, uintptr)

//c0:callback conv=c target=glycinMimesReady
type glycinMimesReadyCB func(sourceObject uintptr, res uintptr, data uintptr)

func glycinMimesReady(sourceObject uintptr, res uintptr, data uintptr) {
	glycinMimesReadyFn(sourceObject, res, data)
}

// GlycinMimesReady makes fn what its callback calls and returns the callback's address.
func GlycinMimesReady(fn func(uintptr, uintptr, uintptr)) uintptr {
	glycinMimesReadyFn = fn
	return glycinMimesReadyCBAddr()
}

// The callbacks of hdr_wayland.go.

var wlCMDescFailedFn func(uintptr, uintptr, uint32, *byte)

//c0:callback conv=c target=wlCMDescFailed
type wlCMDescFailedCB func(data uintptr, desc uintptr, cause uint32, msg *byte)

func wlCMDescFailed(data uintptr, desc uintptr, cause uint32, msg *byte) {
	wlCMDescFailedFn(data, desc, cause, msg)
}

// WlCMDescFailed makes fn what its callback calls and returns the callback's address.
func WlCMDescFailed(fn func(uintptr, uintptr, uint32, *byte)) uintptr {
	wlCMDescFailedFn = fn
	return wlCMDescFailedCBAddr()
}

var wlCMDescReadyFn func(uintptr, uintptr, uint32)

//c0:callback conv=c target=wlCMDescReady
type wlCMDescReadyCB func(data uintptr, desc uintptr, identity uint32)

func wlCMDescReady(data uintptr, desc uintptr, identity uint32) {
	wlCMDescReadyFn(data, desc, identity)
}

// WlCMDescReady makes fn what its callback calls and returns the callback's address.
func WlCMDescReady(fn func(uintptr, uintptr, uint32)) uintptr {
	wlCMDescReadyFn = fn
	return wlCMDescReadyCBAddr()
}

var wlCMFeatureFn func(uintptr, uintptr, uint32)

//c0:callback conv=c target=wlCMFeature
type wlCMFeatureCB func(data uintptr, manager uintptr, f uint32)

func wlCMFeature(data uintptr, manager uintptr, f uint32) { wlCMFeatureFn(data, manager, f) }

// WlCMFeature makes fn what its callback calls and returns the callback's address.
func WlCMFeature(fn func(uintptr, uintptr, uint32)) uintptr {
	wlCMFeatureFn = fn
	return wlCMFeatureCBAddr()
}

var wlCMGlobalFn func(uintptr, uintptr, uint32, *byte, uint32)

//c0:callback conv=c target=wlCMGlobal
type wlCMGlobalCB func(data uintptr, registry uintptr, name uint32, iface *byte, version uint32)

func wlCMGlobal(data uintptr, registry uintptr, name uint32, iface *byte, version uint32) {
	wlCMGlobalFn(data, registry, name, iface, version)
}

// WlCMGlobal makes fn what its callback calls and returns the callback's address.
func WlCMGlobal(fn func(uintptr, uintptr, uint32, *byte, uint32)) uintptr {
	wlCMGlobalFn = fn
	return wlCMGlobalCBAddr()
}

var wlCMGlobalRemovedFn func(uintptr, uintptr, uint32)

//c0:callback conv=c target=wlCMGlobalRemoved
type wlCMGlobalRemovedCB func(data uintptr, registry uintptr, name uint32)

func wlCMGlobalRemoved(data uintptr, registry uintptr, name uint32) {
	wlCMGlobalRemovedFn(data, registry, name)
}

// WlCMGlobalRemoved makes fn what its callback calls and returns the callback's address.
func WlCMGlobalRemoved(fn func(uintptr, uintptr, uint32)) uintptr {
	wlCMGlobalRemovedFn = fn
	return wlCMGlobalRemovedCBAddr()
}

var wlCMIgnoredUFn func(uintptr, uintptr, uint32)

//c0:callback conv=c target=wlCMIgnoredU
type wlCMIgnoredUCB func(data uintptr, manager uintptr, value uint32)

func wlCMIgnoredU(data uintptr, manager uintptr, value uint32) { wlCMIgnoredUFn(data, manager, value) }

// WlCMIgnoredU makes fn what its callback calls and returns the callback's address.
func WlCMIgnoredU(fn func(uintptr, uintptr, uint32)) uintptr {
	wlCMIgnoredUFn = fn
	return wlCMIgnoredUCBAddr()
}

var wlCMInfoDoneFn func(uintptr, uintptr)

//c0:callback conv=c target=wlCMInfoDone
type wlCMInfoDoneCB func(data uintptr, info uintptr)

func wlCMInfoDone(data uintptr, info uintptr) { wlCMInfoDoneFn(data, info) }

// WlCMInfoDone makes fn what its callback calls and returns the callback's address.
func WlCMInfoDone(fn func(uintptr, uintptr)) uintptr {
	wlCMInfoDoneFn = fn
	return wlCMInfoDoneCBAddr()
}

var wlCMInfoIgnored8IFn func(uintptr, uintptr, int32, int32, int32, int32, int32, int32, int32, int32)

//c0:callback conv=c target=wlCMInfoIgnored8I
type wlCMInfoIgnored8ICB func(data uintptr, info uintptr, rX int32, rY int32, gX int32, gY int32, bX int32, bY int32, wX int32, wY int32)

func wlCMInfoIgnored8I(data uintptr, info uintptr, rX int32, rY int32, gX int32, gY int32, bX int32, bY int32, wX int32, wY int32) {
	wlCMInfoIgnored8IFn(data, info, rX, rY, gX, gY, bX, bY, wX, wY)
}

// WlCMInfoIgnored8I makes fn what its callback calls and returns the callback's address.
func WlCMInfoIgnored8I(fn func(uintptr, uintptr, int32, int32, int32, int32, int32, int32, int32, int32)) uintptr {
	wlCMInfoIgnored8IFn = fn
	return wlCMInfoIgnored8ICBAddr()
}

var wlCMInfoIgnoredHUFn func(uintptr, uintptr, int32, uint32)

//c0:callback conv=c target=wlCMInfoIgnoredHU
type wlCMInfoIgnoredHUCB func(data uintptr, info uintptr, hi int32, lo uint32)

func wlCMInfoIgnoredHU(data uintptr, info uintptr, hi int32, lo uint32) {
	wlCMInfoIgnoredHUFn(data, info, hi, lo)
}

// WlCMInfoIgnoredHU makes fn what its callback calls and returns the callback's address.
func WlCMInfoIgnoredHU(fn func(uintptr, uintptr, int32, uint32)) uintptr {
	wlCMInfoIgnoredHUFn = fn
	return wlCMInfoIgnoredHUCBAddr()
}

var wlCMInfoIgnoredUFn func(uintptr, uintptr, uint32)

//c0:callback conv=c target=wlCMInfoIgnoredU
type wlCMInfoIgnoredUCB func(data uintptr, info uintptr, value uint32)

func wlCMInfoIgnoredU(data uintptr, info uintptr, value uint32) {
	wlCMInfoIgnoredUFn(data, info, value)
}

// WlCMInfoIgnoredU makes fn what its callback calls and returns the callback's address.
func WlCMInfoIgnoredU(fn func(uintptr, uintptr, uint32)) uintptr {
	wlCMInfoIgnoredUFn = fn
	return wlCMInfoIgnoredUCBAddr()
}

var wlCMInfoLuminancesFn func(uintptr, uintptr, uint32, uint32, uint32)

//c0:callback conv=c target=wlCMInfoLuminances
type wlCMInfoLuminancesCB func(data uintptr, info uintptr, minLum uint32, maxLum uint32, refLum uint32)

func wlCMInfoLuminances(data uintptr, info uintptr, minLum uint32, maxLum uint32, refLum uint32) {
	wlCMInfoLuminancesFn(data, info, minLum, maxLum, refLum)
}

// WlCMInfoLuminances makes fn what its callback calls and returns the callback's address.
func WlCMInfoLuminances(fn func(uintptr, uintptr, uint32, uint32, uint32)) uintptr {
	wlCMInfoLuminancesFn = fn
	return wlCMInfoLuminancesCBAddr()
}

var wlCMInfoPrimariesNamedFn func(uintptr, uintptr, uint32)

//c0:callback conv=c target=wlCMInfoPrimariesNamed
type wlCMInfoPrimariesNamedCB func(data uintptr, info uintptr, p uint32)

func wlCMInfoPrimariesNamed(data uintptr, info uintptr, p uint32) {
	wlCMInfoPrimariesNamedFn(data, info, p)
}

// WlCMInfoPrimariesNamed makes fn what its callback calls and returns the callback's address.
func WlCMInfoPrimariesNamed(fn func(uintptr, uintptr, uint32)) uintptr {
	wlCMInfoPrimariesNamedFn = fn
	return wlCMInfoPrimariesNamedCBAddr()
}

var wlCMInfoTFNamedFn func(uintptr, uintptr, uint32)

//c0:callback conv=c target=wlCMInfoTFNamed
type wlCMInfoTFNamedCB func(data uintptr, info uintptr, tf uint32)

func wlCMInfoTFNamed(data uintptr, info uintptr, tf uint32) { wlCMInfoTFNamedFn(data, info, tf) }

// WlCMInfoTFNamed makes fn what its callback calls and returns the callback's address.
func WlCMInfoTFNamed(fn func(uintptr, uintptr, uint32)) uintptr {
	wlCMInfoTFNamedFn = fn
	return wlCMInfoTFNamedCBAddr()
}

var wlCMInfoTargetLuminanceFn func(uintptr, uintptr, uint32, uint32)

//c0:callback conv=c target=wlCMInfoTargetLuminance
type wlCMInfoTargetLuminanceCB func(data uintptr, info uintptr, minLum uint32, maxLum uint32)

func wlCMInfoTargetLuminance(data uintptr, info uintptr, minLum uint32, maxLum uint32) {
	wlCMInfoTargetLuminanceFn(data, info, minLum, maxLum)
}

// WlCMInfoTargetLuminance makes fn what its callback calls and returns the callback's address.
func WlCMInfoTargetLuminance(fn func(uintptr, uintptr, uint32, uint32)) uintptr {
	wlCMInfoTargetLuminanceFn = fn
	return wlCMInfoTargetLuminanceCBAddr()
}

var wlCMManagerDoneFn func(uintptr, uintptr)

//c0:callback conv=c target=wlCMManagerDone
type wlCMManagerDoneCB func(data uintptr, manager uintptr)

func wlCMManagerDone(data uintptr, manager uintptr) { wlCMManagerDoneFn(data, manager) }

// WlCMManagerDone makes fn what its callback calls and returns the callback's address.
func WlCMManagerDone(fn func(uintptr, uintptr)) uintptr {
	wlCMManagerDoneFn = fn
	return wlCMManagerDoneCBAddr()
}

var wlCMOutputChangedFn func(uintptr, uintptr)

//c0:callback conv=c target=wlCMOutputChanged
type wlCMOutputChangedCB func(data uintptr, output uintptr)

func wlCMOutputChanged(data uintptr, output uintptr) { wlCMOutputChangedFn(data, output) }

// WlCMOutputChanged makes fn what its callback calls and returns the callback's address.
func WlCMOutputChanged(fn func(uintptr, uintptr)) uintptr {
	wlCMOutputChangedFn = fn
	return wlCMOutputChangedCBAddr()
}

var wlCMPrimariesNamedFn func(uintptr, uintptr, uint32)

//c0:callback conv=c target=wlCMPrimariesNamed
type wlCMPrimariesNamedCB func(data uintptr, manager uintptr, p uint32)

func wlCMPrimariesNamed(data uintptr, manager uintptr, p uint32) {
	wlCMPrimariesNamedFn(data, manager, p)
}

// WlCMPrimariesNamed makes fn what its callback calls and returns the callback's address.
func WlCMPrimariesNamed(fn func(uintptr, uintptr, uint32)) uintptr {
	wlCMPrimariesNamedFn = fn
	return wlCMPrimariesNamedCBAddr()
}

var wlCMTFNamedFn func(uintptr, uintptr, uint32)

//c0:callback conv=c target=wlCMTFNamed
type wlCMTFNamedCB func(data uintptr, manager uintptr, tf uint32)

func wlCMTFNamed(data uintptr, manager uintptr, tf uint32) { wlCMTFNamedFn(data, manager, tf) }

// WlCMTFNamed makes fn what its callback calls and returns the callback's address.
func WlCMTFNamed(fn func(uintptr, uintptr, uint32)) uintptr {
	wlCMTFNamedFn = fn
	return wlCMTFNamedCBAddr()
}

// The callbacks of input.go.

var keysLeaveCallbackFn func(uintptr, uintptr)

//c0:callback conv=c target=keysLeaveCallback
type keysLeaveCallbackCB func(controller uintptr, data uintptr)

func keysLeaveCallback(controller uintptr, data uintptr) { keysLeaveCallbackFn(controller, data) }

// KeysLeaveCallback makes fn what its callback calls and returns the callback's address.
func KeysLeaveCallback(fn func(uintptr, uintptr)) uintptr {
	keysLeaveCallbackFn = fn
	return keysLeaveCallbackCBAddr()
}

// The callbacks of input_answer.go.

var inputBeforePaintCallbackFn func(uintptr, uintptr)

//c0:callback conv=c target=inputBeforePaintCallback
type inputBeforePaintCallbackCB func(clock uintptr, data uintptr)

func inputBeforePaintCallback(clock uintptr, data uintptr) { inputBeforePaintCallbackFn(clock, data) }

// InputBeforePaintCallback makes fn what its callback calls and returns the callback's address.
func InputBeforePaintCallback(fn func(uintptr, uintptr)) uintptr {
	inputBeforePaintCallbackFn = fn
	return inputBeforePaintCallbackCBAddr()
}

// The callbacks of keyboard.go.

var ibusIdleCallbackFn func(uintptr) int32

//c0:callback conv=c target=ibusIdleCallback
type ibusIdleCallbackCB func(data uintptr) int32

func ibusIdleCallback(data uintptr) int32 { return ibusIdleCallbackFn(data) }

// IbusIdleCallback makes fn what its callback calls and returns the callback's address.
func IbusIdleCallback(fn func(uintptr) int32) uintptr {
	ibusIdleCallbackFn = fn
	return ibusIdleCallbackCBAddr()
}

var ibusMethodCallFn func(uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr)

//c0:callback conv=c target=ibusMethodCall
type ibusMethodCallCB func(connection uintptr, sender uintptr, pathPtr uintptr, ifacePtr uintptr, methodPtr uintptr, params uintptr, invocation uintptr, data uintptr)

func ibusMethodCall(connection uintptr, sender uintptr, pathPtr uintptr, ifacePtr uintptr, methodPtr uintptr, params uintptr, invocation uintptr, data uintptr) {
	ibusMethodCallFn(connection, sender, pathPtr, ifacePtr, methodPtr, params, invocation, data)
}

// IbusMethodCall makes fn what its callback calls and returns the callback's address.
func IbusMethodCall(fn func(uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr)) uintptr {
	ibusMethodCallFn = fn
	return ibusMethodCallCBAddr()
}

// The callbacks of launchermenu.go.

var launcherChangedFn func(uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr)

//c0:callback conv=c target=launcherChanged
type launcherChangedCB func(conn uintptr, sender uintptr, path uintptr, iface uintptr, signal uintptr, params uintptr, data uintptr)

func launcherChanged(conn uintptr, sender uintptr, path uintptr, iface uintptr, signal uintptr, params uintptr, data uintptr) {
	launcherChangedFn(conn, sender, path, iface, signal, params, data)
}

// LauncherChanged makes fn what its callback calls and returns the callback's address.
func LauncherChanged(fn func(uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr)) uintptr {
	launcherChangedFn = fn
	return launcherChangedCBAddr()
}

var launcherMenuMethodFn func(uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr)

//c0:callback conv=c target=launcherMenuMethod
type launcherMenuMethodCB func(conn uintptr, sender uintptr, path uintptr, iface uintptr, method uintptr, params uintptr, invocation uintptr, data uintptr)

func launcherMenuMethod(conn uintptr, sender uintptr, path uintptr, iface uintptr, method uintptr, params uintptr, invocation uintptr, data uintptr) {
	launcherMenuMethodFn(conn, sender, path, iface, method, params, invocation, data)
}

// LauncherMenuMethod makes fn what its callback calls and returns the callback's address.
func LauncherMenuMethod(fn func(uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr)) uintptr {
	launcherMenuMethodFn = fn
	return launcherMenuMethodCBAddr()
}

var launcherMenuPropertyFn func(uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr) uintptr

//c0:callback conv=c target=launcherMenuProperty
type launcherMenuPropertyCB func(conn uintptr, sender uintptr, path uintptr, iface uintptr, property uintptr, err uintptr, data uintptr) uintptr

func launcherMenuProperty(conn uintptr, sender uintptr, path uintptr, iface uintptr, property uintptr, err uintptr, data uintptr) uintptr {
	return launcherMenuPropertyFn(conn, sender, path, iface, property, err, data)
}

// LauncherMenuProperty makes fn what its callback calls and returns the callback's address.
func LauncherMenuProperty(fn func(uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr) uintptr) uintptr {
	launcherMenuPropertyFn = fn
	return launcherMenuPropertyCBAddr()
}

// The callbacks of launchermenu_test.go.

var launcherMenuSignalFn func(uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr)

//c0:callback conv=c target=launcherMenuSignal
type launcherMenuSignalCB func(conn uintptr, sender uintptr, path uintptr, iface uintptr, signal uintptr, params uintptr, data uintptr)

func launcherMenuSignal(conn uintptr, sender uintptr, path uintptr, iface uintptr, signal uintptr, params uintptr, data uintptr) {
	launcherMenuSignalFn(conn, sender, path, iface, signal, params, data)
}

// LauncherMenuSignal makes fn what its callback calls and returns the callback's address.
func LauncherMenuSignal(fn func(uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr)) uintptr {
	launcherMenuSignalFn = fn
	return launcherMenuSignalCBAddr()
}

// The callbacks of loginportal.go.

var loginPortalOwnerChangedFn func(uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr)

//c0:callback conv=c target=loginPortalOwnerChanged
type loginPortalOwnerChangedCB func(conn uintptr, sender uintptr, path uintptr, iface uintptr, signal uintptr, params uintptr, data uintptr)

func loginPortalOwnerChanged(conn uintptr, sender uintptr, path uintptr, iface uintptr, signal uintptr, params uintptr, data uintptr) {
	loginPortalOwnerChangedFn(conn, sender, path, iface, signal, params, data)
}

// LoginPortalOwnerChanged makes fn what its callback calls and returns the callback's address.
func LoginPortalOwnerChanged(fn func(uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr)) uintptr {
	loginPortalOwnerChangedFn = fn
	return loginPortalOwnerChangedCBAddr()
}

var loginPortalResponseFn func(uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr)

//c0:callback conv=c target=loginPortalResponse
type loginPortalResponseCB func(conn uintptr, sender uintptr, path uintptr, iface uintptr, signal uintptr, params uintptr, data uintptr)

func loginPortalResponse(conn uintptr, sender uintptr, path uintptr, iface uintptr, signal uintptr, params uintptr, data uintptr) {
	loginPortalResponseFn(conn, sender, path, iface, signal, params, data)
}

// LoginPortalResponse makes fn what its callback calls and returns the callback's address.
func LoginPortalResponse(fn func(uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr)) uintptr {
	loginPortalResponseFn = fn
	return loginPortalResponseCBAddr()
}

// The callbacks of loginportal_test.go.

var loginPortalAcquiredFn func(uintptr, uintptr, uintptr)

//c0:callback conv=c target=loginPortalAcquired
type loginPortalAcquiredCB func(conn uintptr, name uintptr, data uintptr)

func loginPortalAcquired(conn uintptr, name uintptr, data uintptr) {
	loginPortalAcquiredFn(conn, name, data)
}

// LoginPortalAcquired makes fn what its callback calls and returns the callback's address.
func LoginPortalAcquired(fn func(uintptr, uintptr, uintptr)) uintptr {
	loginPortalAcquiredFn = fn
	return loginPortalAcquiredCBAddr()
}

var loginPortalMethodFn func(uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr)

//c0:callback conv=c target=loginPortalMethod
type loginPortalMethodCB func(conn uintptr, sender uintptr, path uintptr, iface uintptr, name uintptr, params uintptr, invocation uintptr, data uintptr)

func loginPortalMethod(conn uintptr, sender uintptr, path uintptr, iface uintptr, name uintptr, params uintptr, invocation uintptr, data uintptr) {
	loginPortalMethodFn(conn, sender, path, iface, name, params, invocation, data)
}

// LoginPortalMethod makes fn what its callback calls and returns the callback's address.
func LoginPortalMethod(fn func(uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr)) uintptr {
	loginPortalMethodFn = fn
	return loginPortalMethodCBAddr()
}

// The callbacks of network.go.

var linuxNetworkChangedFn func(uintptr, uintptr, uintptr)

//c0:callback conv=c target=linuxNetworkChanged
type linuxNetworkChangedCB func(monitor uintptr, networkAvailable uintptr, id uintptr)

func linuxNetworkChanged(monitor uintptr, networkAvailable uintptr, id uintptr) {
	linuxNetworkChangedFn(monitor, networkAvailable, id)
}

// LinuxNetworkChanged makes fn what its callback calls and returns the callback's address.
func LinuxNetworkChanged(fn func(uintptr, uintptr, uintptr)) uintptr {
	linuxNetworkChangedFn = fn
	return linuxNetworkChangedCBAddr()
}

// The callbacks of overlaypopup.go.

var painterClassInitFn func(uintptr, uintptr)

//c0:callback conv=c target=painterClassInit
type painterClassInitCB func(class uintptr, data uintptr)

func painterClassInit(class uintptr, data uintptr) { painterClassInitFn(class, data) }

// PainterClassInit makes fn what its callback calls and returns the callback's address.
func PainterClassInit(fn func(uintptr, uintptr)) uintptr {
	painterClassInitFn = fn
	return painterClassInitCBAddr()
}

var painterMeasureCallbackFn func(uintptr, int32, int32, unsafe.Pointer, unsafe.Pointer, unsafe.Pointer, unsafe.Pointer)

//c0:callback conv=c target=painterMeasureCallback
type painterMeasureCallbackCB func(widget uintptr, orientation int32, forSize int32, minimum unsafe.Pointer, natural unsafe.Pointer, minBaseline unsafe.Pointer, natBaseline unsafe.Pointer)

func painterMeasureCallback(widget uintptr, orientation int32, forSize int32, minimum unsafe.Pointer, natural unsafe.Pointer, minBaseline unsafe.Pointer, natBaseline unsafe.Pointer) {
	painterMeasureCallbackFn(widget, orientation, forSize, minimum, natural, minBaseline, natBaseline)
}

// PainterMeasureCallback makes fn what its callback calls and returns the callback's address.
func PainterMeasureCallback(fn func(uintptr, int32, int32, unsafe.Pointer, unsafe.Pointer, unsafe.Pointer, unsafe.Pointer)) uintptr {
	painterMeasureCallbackFn = fn
	return painterMeasureCallbackCBAddr()
}

var painterSnapshotCallbackFn func(uintptr, uintptr)

//c0:callback conv=c target=painterSnapshotCallback
type painterSnapshotCallbackCB func(widget uintptr, snapshot uintptr)

func painterSnapshotCallback(widget uintptr, snapshot uintptr) {
	painterSnapshotCallbackFn(widget, snapshot)
}

// PainterSnapshotCallback makes fn what its callback calls and returns the callback's address.
func PainterSnapshotCallback(fn func(uintptr, uintptr)) uintptr {
	painterSnapshotCallbackFn = fn
	return painterSnapshotCallbackCBAddr()
}

var popupLayoutCallbackFn func(uintptr, int32, int32, uintptr)

//c0:callback conv=c target=popupLayoutCallback
type popupLayoutCallbackCB func(surface uintptr, width int32, height int32, data uintptr)

func popupLayoutCallback(surface uintptr, width int32, height int32, data uintptr) {
	popupLayoutCallbackFn(surface, width, height, data)
}

// PopupLayoutCallback makes fn what its callback calls and returns the callback's address.
func PopupLayoutCallback(fn func(uintptr, int32, int32, uintptr)) uintptr {
	popupLayoutCallbackFn = fn
	return popupLayoutCallbackCBAddr()
}

var popupRealizeCallbackFn func(uintptr, uintptr)

//c0:callback conv=c target=popupRealizeCallback
type popupRealizeCallbackCB func(widget uintptr, data uintptr)

func popupRealizeCallback(widget uintptr, data uintptr) { popupRealizeCallbackFn(widget, data) }

// PopupRealizeCallback makes fn what its callback calls and returns the callback's address.
func PopupRealizeCallback(fn func(uintptr, uintptr)) uintptr {
	popupRealizeCallbackFn = fn
	return popupRealizeCallbackCBAddr()
}

// The callbacks of paste.go.

var pasteClipboardCallbackFn func(uintptr, uintptr)

//c0:callback conv=c target=pasteClipboardCallback
type pasteClipboardCallbackCB func(widget uintptr, data uintptr)

func pasteClipboardCallback(widget uintptr, data uintptr) { pasteClipboardCallbackFn(widget, data) }

// PasteClipboardCallback makes fn what its callback calls and returns the callback's address.
func PasteClipboardCallback(fn func(uintptr, uintptr)) uintptr {
	pasteClipboardCallbackFn = fn
	return pasteClipboardCallbackCBAddr()
}

// The callbacks of perf.go.

var perfBeforePaintCallbackFn func(uintptr, uintptr)

//c0:callback conv=c target=perfBeforePaintCallback
type perfBeforePaintCallbackCB func(clock uintptr, data uintptr)

func perfBeforePaintCallback(clock uintptr, data uintptr) { perfBeforePaintCallbackFn(clock, data) }

// PerfBeforePaintCallback makes fn what its callback calls and returns the callback's address.
func PerfBeforePaintCallback(fn func(uintptr, uintptr)) uintptr {
	perfBeforePaintCallbackFn = fn
	return perfBeforePaintCallbackCBAddr()
}

var perfLayoutCallbackFn func(uintptr, uintptr)

//c0:callback conv=c target=perfLayoutCallback
type perfLayoutCallbackCB func(clock uintptr, data uintptr)

func perfLayoutCallback(clock uintptr, data uintptr) { perfLayoutCallbackFn(clock, data) }

// PerfLayoutCallback makes fn what its callback calls and returns the callback's address.
func PerfLayoutCallback(fn func(uintptr, uintptr)) uintptr {
	perfLayoutCallbackFn = fn
	return perfLayoutCallbackCBAddr()
}

var perfPaintedCallbackFn func(uintptr, uintptr)

//c0:callback conv=c target=perfPaintedCallback
type perfPaintedCallbackCB func(clock uintptr, data uintptr)

func perfPaintedCallback(clock uintptr, data uintptr) { perfPaintedCallbackFn(clock, data) }

// PerfPaintedCallback makes fn what its callback calls and returns the callback's address.
func PerfPaintedCallback(fn func(uintptr, uintptr)) uintptr {
	perfPaintedCallbackFn = fn
	return perfPaintedCallbackCBAddr()
}

var perfTickCallbackFn func(uintptr, uintptr, uintptr) int32

//c0:callback conv=c target=perfTickCallback
type perfTickCallbackCB func(widget uintptr, clock uintptr, data uintptr) int32

func perfTickCallback(widget uintptr, clock uintptr, data uintptr) int32 {
	return perfTickCallbackFn(widget, clock, data)
}

// PerfTickCallback makes fn what its callback calls and returns the callback's address.
func PerfTickCallback(fn func(uintptr, uintptr, uintptr) int32) uintptr {
	perfTickCallbackFn = fn
	return perfTickCallbackCBAddr()
}

// The callbacks of permissions.go.

var permissionPortalResponseFn func(uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr)

//c0:callback conv=c target=permissionPortalResponse
type permissionPortalResponseCB func(conn uintptr, sender uintptr, path uintptr, iface uintptr, signal uintptr, params uintptr, data uintptr)

func permissionPortalResponse(conn uintptr, sender uintptr, path uintptr, iface uintptr, signal uintptr, params uintptr, data uintptr) {
	permissionPortalResponseFn(conn, sender, path, iface, signal, params, data)
}

// PermissionPortalResponse makes fn what its callback calls and returns the callback's address.
func PermissionPortalResponse(fn func(uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr)) uintptr {
	permissionPortalResponseFn = fn
	return permissionPortalResponseCBAddr()
}

// The callbacks of pointerlock_wayland.go.

var wlPointerGlobalFn func(uintptr, uintptr, uint32, *byte, uint32)

//c0:callback conv=c target=wlPointerGlobal
type wlPointerGlobalCB func(data uintptr, registry uintptr, name uint32, iface *byte, version uint32)

func wlPointerGlobal(data uintptr, registry uintptr, name uint32, iface *byte, version uint32) {
	wlPointerGlobalFn(data, registry, name, iface, version)
}

// WlPointerGlobal makes fn what its callback calls and returns the callback's address.
func WlPointerGlobal(fn func(uintptr, uintptr, uint32, *byte, uint32)) uintptr {
	wlPointerGlobalFn = fn
	return wlPointerGlobalCBAddr()
}

var wlPointerGlobalRemovedFn func(uintptr, uintptr, uint32)

//c0:callback conv=c target=wlPointerGlobalRemoved
type wlPointerGlobalRemovedCB func(data uintptr, registry uintptr, name uint32)

func wlPointerGlobalRemoved(data uintptr, registry uintptr, name uint32) {
	wlPointerGlobalRemovedFn(data, registry, name)
}

// WlPointerGlobalRemoved makes fn what its callback calls and returns the callback's address.
func WlPointerGlobalRemoved(fn func(uintptr, uintptr, uint32)) uintptr {
	wlPointerGlobalRemovedFn = fn
	return wlPointerGlobalRemovedCBAddr()
}

var wlPointerLockedFn func(uintptr, uintptr)

//c0:callback conv=c target=wlPointerLocked
type wlPointerLockedCB func(data uintptr, proxy uintptr)

func wlPointerLocked(data uintptr, proxy uintptr) { wlPointerLockedFn(data, proxy) }

// WlPointerLocked makes fn what its callback calls and returns the callback's address.
func WlPointerLocked(fn func(uintptr, uintptr)) uintptr {
	wlPointerLockedFn = fn
	return wlPointerLockedCBAddr()
}

var wlPointerMotionFn func(uintptr, uintptr, uint32, uint32, int32, int32, int32, int32)

//c0:callback conv=c target=wlPointerMotion
type wlPointerMotionCB func(data uintptr, proxy uintptr, utimeHi uint32, utimeLo uint32, dxAccel int32, dyAccel int32, dxUnaccel int32, dyUnaccel int32)

func wlPointerMotion(data uintptr, proxy uintptr, utimeHi uint32, utimeLo uint32, dxAccel int32, dyAccel int32, dxUnaccel int32, dyUnaccel int32) {
	wlPointerMotionFn(data, proxy, utimeHi, utimeLo, dxAccel, dyAccel, dxUnaccel, dyUnaccel)
}

// WlPointerMotion makes fn what its callback calls and returns the callback's address.
func WlPointerMotion(fn func(uintptr, uintptr, uint32, uint32, int32, int32, int32, int32)) uintptr {
	wlPointerMotionFn = fn
	return wlPointerMotionCBAddr()
}

var wlPointerPollFn func(uintptr) int32

//c0:callback conv=c target=wlPointerPoll
type wlPointerPollCB func(data uintptr) int32

func wlPointerPoll(data uintptr) int32 { return wlPointerPollFn(data) }

// WlPointerPoll makes fn what its callback calls and returns the callback's address.
func WlPointerPoll(fn func(uintptr) int32) uintptr {
	wlPointerPollFn = fn
	return wlPointerPollCBAddr()
}

var wlPointerUnlockedFn func(uintptr, uintptr)

//c0:callback conv=c target=wlPointerUnlocked
type wlPointerUnlockedCB func(data uintptr, proxy uintptr)

func wlPointerUnlocked(data uintptr, proxy uintptr) { wlPointerUnlockedFn(data, proxy) }

// WlPointerUnlocked makes fn what its callback calls and returns the callback's address.
func WlPointerUnlocked(fn func(uintptr, uintptr)) uintptr {
	wlPointerUnlockedFn = fn
	return wlPointerUnlockedCBAddr()
}

// The callbacks of pointerlock_x11.go.

var xPointerEventFn func(uintptr, uintptr, uintptr) int32

//c0:callback conv=c target=xPointerEvent
type xPointerEventCB func(display uintptr, event uintptr, data uintptr) int32

func xPointerEvent(display uintptr, event uintptr, data uintptr) int32 {
	return xPointerEventFn(display, event, data)
}

// XPointerEvent makes fn what its callback calls and returns the callback's address.
func XPointerEvent(fn func(uintptr, uintptr, uintptr) int32) uintptr {
	xPointerEventFn = fn
	return xPointerEventCBAddr()
}

// The callbacks of pointerwatch.go.

var x11PointerWatchEventFn func(uintptr, uintptr, uintptr) int32

//c0:callback conv=c target=x11PointerWatchEvent
type x11PointerWatchEventCB func(display uintptr, event uintptr, data uintptr) int32

func x11PointerWatchEvent(display uintptr, event uintptr, data uintptr) int32 {
	return x11PointerWatchEventFn(display, event, data)
}

// X11PointerWatchEvent makes fn what its callback calls and returns the callback's address.
func X11PointerWatchEvent(fn func(uintptr, uintptr, uintptr) int32) uintptr {
	x11PointerWatchEventFn = fn
	return x11PointerWatchEventCBAddr()
}

// The callbacks of power.go.

var powerProfileChangedFn func(uintptr, uintptr, uintptr, uintptr)

//c0:callback conv=c target=powerProfileChanged
type powerProfileChangedCB func(proxy uintptr, changed uintptr, invalidated uintptr, index uintptr)

func powerProfileChanged(proxy uintptr, changed uintptr, invalidated uintptr, index uintptr) {
	powerProfileChangedFn(proxy, changed, invalidated, index)
}

// PowerProfileChanged makes fn what its callback calls and returns the callback's address.
func PowerProfileChanged(fn func(uintptr, uintptr, uintptr, uintptr)) uintptr {
	powerProfileChangedFn = fn
	return powerProfileChangedCBAddr()
}

var powerProfileOwnerFn func(uintptr, uintptr, uintptr)

//c0:callback conv=c target=powerProfileOwner
type powerProfileOwnerCB func(proxy uintptr, pspec uintptr, index uintptr)

func powerProfileOwner(proxy uintptr, pspec uintptr, index uintptr) {
	powerProfileOwnerFn(proxy, pspec, index)
}

// PowerProfileOwner makes fn what its callback calls and returns the callback's address.
func PowerProfileOwner(fn func(uintptr, uintptr, uintptr)) uintptr {
	powerProfileOwnerFn = fn
	return powerProfileOwnerCBAddr()
}

var powerProfilesReadyFn func(uintptr, uintptr, uintptr)

//c0:callback conv=c target=powerProfilesReady
type powerProfilesReadyCB func(source uintptr, result uintptr, index uintptr)

func powerProfilesReady(source uintptr, result uintptr, index uintptr) {
	powerProfilesReadyFn(source, result, index)
}

// PowerProfilesReady makes fn what its callback calls and returns the callback's address.
func PowerProfilesReady(fn func(uintptr, uintptr, uintptr)) uintptr {
	powerProfilesReadyFn = fn
	return powerProfilesReadyCBAddr()
}

var uPowerChangedFn func(uintptr, uintptr, uintptr, uintptr)

//c0:callback conv=c target=uPowerChanged
type uPowerChangedCB func(proxy uintptr, changed uintptr, invalidated uintptr, index uintptr)

func uPowerChanged(proxy uintptr, changed uintptr, invalidated uintptr, index uintptr) {
	uPowerChangedFn(proxy, changed, invalidated, index)
}

// UPowerChanged makes fn what its callback calls and returns the callback's address.
func UPowerChanged(fn func(uintptr, uintptr, uintptr, uintptr)) uintptr {
	uPowerChangedFn = fn
	return uPowerChangedCBAddr()
}

var uPowerOwnerFn func(uintptr, uintptr, uintptr)

//c0:callback conv=c target=uPowerOwner
type uPowerOwnerCB func(proxy uintptr, pspec uintptr, index uintptr)

func uPowerOwner(proxy uintptr, pspec uintptr, index uintptr) { uPowerOwnerFn(proxy, pspec, index) }

// UPowerOwner makes fn what its callback calls and returns the callback's address.
func UPowerOwner(fn func(uintptr, uintptr, uintptr)) uintptr {
	uPowerOwnerFn = fn
	return uPowerOwnerCBAddr()
}

var uPowerReadyFn func(uintptr, uintptr, uintptr)

//c0:callback conv=c target=uPowerReady
type uPowerReadyCB func(source uintptr, result uintptr, index uintptr)

func uPowerReady(source uintptr, result uintptr, index uintptr) { uPowerReadyFn(source, result, index) }

// UPowerReady makes fn what its callback calls and returns the callback's address.
func UPowerReady(fn func(uintptr, uintptr, uintptr)) uintptr {
	uPowerReadyFn = fn
	return uPowerReadyCBAddr()
}

// The callbacks of quit_native_test.go.

var quitSessionAcquiredFn func(uintptr, uintptr, uintptr)

//c0:callback conv=c target=quitSessionAcquired
type quitSessionAcquiredCB func(conn uintptr, name uintptr, data uintptr)

func quitSessionAcquired(conn uintptr, name uintptr, data uintptr) {
	quitSessionAcquiredFn(conn, name, data)
}

// QuitSessionAcquired makes fn what its callback calls and returns the callback's address.
func QuitSessionAcquired(fn func(uintptr, uintptr, uintptr)) uintptr {
	quitSessionAcquiredFn = fn
	return quitSessionAcquiredCBAddr()
}

var quitSessionMethodFn func(uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr)

//c0:callback conv=c target=quitSessionMethod
type quitSessionMethodCB func(conn uintptr, sender uintptr, path uintptr, iface uintptr, method uintptr, params uintptr, invocation uintptr, data uintptr)

func quitSessionMethod(conn uintptr, sender uintptr, path uintptr, iface uintptr, method uintptr, params uintptr, invocation uintptr, data uintptr) {
	quitSessionMethodFn(conn, sender, path, iface, method, params, invocation, data)
}

// QuitSessionMethod makes fn what its callback calls and returns the callback's address.
func QuitSessionMethod(fn func(uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr)) uintptr {
	quitSessionMethodFn = fn
	return quitSessionMethodCBAddr()
}

// The callbacks of savepreflight.go.

var saveDialogResponseFn func(uintptr, int32, uintptr)

//c0:callback conv=c target=saveDialogResponse
type saveDialogResponseCB func(dialog uintptr, response int32, handle uintptr)

func saveDialogResponse(dialog uintptr, response int32, handle uintptr) {
	saveDialogResponseFn(dialog, response, handle)
}

// SaveDialogResponse makes fn what its callback calls and returns the callback's address.
func SaveDialogResponse(fn func(uintptr, int32, uintptr)) uintptr {
	saveDialogResponseFn = fn
	return saveDialogResponseCBAddr()
}

// The callbacks of scan.go.

var scanCancelClickedFn func(uintptr, uintptr)

//c0:callback conv=c target=scanCancelClicked
type scanCancelClickedCB func(button uintptr, data uintptr)

func scanCancelClicked(button uintptr, data uintptr) { scanCancelClickedFn(button, data) }

// ScanCancelClicked makes fn what its callback calls and returns the callback's address.
func ScanCancelClicked(fn func(uintptr, uintptr)) uintptr {
	scanCancelClickedFn = fn
	return scanCancelClickedCBAddr()
}

var scanCloseRequestFn func(uintptr, uintptr) int32

//c0:callback conv=c target=scanCloseRequest
type scanCloseRequestCB func(window uintptr, data uintptr) int32

func scanCloseRequest(window uintptr, data uintptr) int32 { return scanCloseRequestFn(window, data) }

// ScanCloseRequest makes fn what its callback calls and returns the callback's address.
func ScanCloseRequest(fn func(uintptr, uintptr) int32) uintptr {
	scanCloseRequestFn = fn
	return scanCloseRequestCBAddr()
}

var scanKeyPressedFn func(uintptr, uintptr, uintptr, uintptr, uintptr) int32

//c0:callback conv=c target=scanKeyPressed
type scanKeyPressedCB func(controller uintptr, keyval uintptr, keycode uintptr, state uintptr, data uintptr) int32

func scanKeyPressed(controller uintptr, keyval uintptr, keycode uintptr, state uintptr, data uintptr) int32 {
	return scanKeyPressedFn(controller, keyval, keycode, state, data)
}

// ScanKeyPressed makes fn what its callback calls and returns the callback's address.
func ScanKeyPressed(fn func(uintptr, uintptr, uintptr, uintptr, uintptr) int32) uintptr {
	scanKeyPressedFn = fn
	return scanKeyPressedCBAddr()
}

var scanPortalResponseFn func(uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr)

//c0:callback conv=c target=scanPortalResponse
type scanPortalResponseCB func(conn uintptr, sender uintptr, path uintptr, iface uintptr, signal uintptr, params uintptr, data uintptr)

func scanPortalResponse(conn uintptr, sender uintptr, path uintptr, iface uintptr, signal uintptr, params uintptr, data uintptr) {
	scanPortalResponseFn(conn, sender, path, iface, signal, params, data)
}

// ScanPortalResponse makes fn what its callback calls and returns the callback's address.
func ScanPortalResponse(fn func(uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr)) uintptr {
	scanPortalResponseFn = fn
	return scanPortalResponseCBAddr()
}

var scanShutterClickedFn func(uintptr, uintptr)

//c0:callback conv=c target=scanShutterClicked
type scanShutterClickedCB func(button uintptr, data uintptr)

func scanShutterClicked(button uintptr, data uintptr) { scanShutterClickedFn(button, data) }

// ScanShutterClicked makes fn what its callback calls and returns the callback's address.
func ScanShutterClicked(fn func(uintptr, uintptr)) uintptr {
	scanShutterClickedFn = fn
	return scanShutterClickedCBAddr()
}

// The callbacks of services_enabled.go.

var colorPickResponseFn func(uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr)

//c0:callback conv=c target=colorPickResponse
type colorPickResponseCB func(conn uintptr, sender uintptr, path uintptr, iface uintptr, signal uintptr, params uintptr, data uintptr)

func colorPickResponse(conn uintptr, sender uintptr, path uintptr, iface uintptr, signal uintptr, params uintptr, data uintptr) {
	colorPickResponseFn(conn, sender, path, iface, signal, params, data)
}

// ColorPickResponse makes fn what its callback calls and returns the callback's address.
func ColorPickResponse(fn func(uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr)) uintptr {
	colorPickResponseFn = fn
	return colorPickResponseCBAddr()
}

var notificationActionCallbackFn func(uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr)

//c0:callback conv=c target=notificationActionCallback
type notificationActionCallbackCB func(conn uintptr, sender uintptr, path uintptr, iface uintptr, signal uintptr, params uintptr, data uintptr)

func notificationActionCallback(conn uintptr, sender uintptr, path uintptr, iface uintptr, signal uintptr, params uintptr, data uintptr) {
	notificationActionCallbackFn(conn, sender, path, iface, signal, params, data)
}

// NotificationActionCallback makes fn what its callback calls and returns the callback's address.
func NotificationActionCallback(fn func(uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr)) uintptr {
	notificationActionCallbackFn = fn
	return notificationActionCallbackCBAddr()
}

var notificationClosedCallbackFn func(uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr)

//c0:callback conv=c target=notificationClosedCallback
type notificationClosedCallbackCB func(conn uintptr, sender uintptr, path uintptr, iface uintptr, signal uintptr, params uintptr, data uintptr)

func notificationClosedCallback(conn uintptr, sender uintptr, path uintptr, iface uintptr, signal uintptr, params uintptr, data uintptr) {
	notificationClosedCallbackFn(conn, sender, path, iface, signal, params, data)
}

// NotificationClosedCallback makes fn what its callback calls and returns the callback's address.
func NotificationClosedCallback(fn func(uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr)) uintptr {
	notificationClosedCallbackFn = fn
	return notificationClosedCallbackCBAddr()
}

var notificationRepliedCallbackFn func(uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr)

//c0:callback conv=c target=notificationRepliedCallback
type notificationRepliedCallbackCB func(conn uintptr, sender uintptr, path uintptr, iface uintptr, signal uintptr, params uintptr, data uintptr)

func notificationRepliedCallback(conn uintptr, sender uintptr, path uintptr, iface uintptr, signal uintptr, params uintptr, data uintptr) {
	notificationRepliedCallbackFn(conn, sender, path, iface, signal, params, data)
}

// NotificationRepliedCallback makes fn what its callback calls and returns the callback's address.
func NotificationRepliedCallback(fn func(uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr)) uintptr {
	notificationRepliedCallbackFn = fn
	return notificationRepliedCallbackCBAddr()
}

var previewOwnerCallbackFn func(uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr)

//c0:callback conv=c target=previewOwnerCallback
type previewOwnerCallbackCB func(conn uintptr, sender uintptr, path uintptr, iface uintptr, signal uintptr, params uintptr, data uintptr)

func previewOwnerCallback(conn uintptr, sender uintptr, path uintptr, iface uintptr, signal uintptr, params uintptr, data uintptr) {
	previewOwnerCallbackFn(conn, sender, path, iface, signal, params, data)
}

// PreviewOwnerCallback makes fn what its callback calls and returns the callback's address.
func PreviewOwnerCallback(fn func(uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr)) uintptr {
	previewOwnerCallbackFn = fn
	return previewOwnerCallbackCBAddr()
}

var previewPropertiesCallbackFn func(uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr)

//c0:callback conv=c target=previewPropertiesCallback
type previewPropertiesCallbackCB func(conn uintptr, sender uintptr, path uintptr, iface uintptr, signal uintptr, params uintptr, data uintptr)

func previewPropertiesCallback(conn uintptr, sender uintptr, path uintptr, iface uintptr, signal uintptr, params uintptr, data uintptr) {
	previewPropertiesCallbackFn(conn, sender, path, iface, signal, params, data)
}

// PreviewPropertiesCallback makes fn what its callback calls and returns the callback's address.
func PreviewPropertiesCallback(fn func(uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr)) uintptr {
	previewPropertiesCallbackFn = fn
	return previewPropertiesCallbackCBAddr()
}

var previewSelectionCallbackFn func(uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr)

//c0:callback conv=c target=previewSelectionCallback
type previewSelectionCallbackCB func(conn uintptr, sender uintptr, path uintptr, iface uintptr, signal uintptr, params uintptr, data uintptr)

func previewSelectionCallback(conn uintptr, sender uintptr, path uintptr, iface uintptr, signal uintptr, params uintptr, data uintptr) {
	previewSelectionCallbackFn(conn, sender, path, iface, signal, params, data)
}

// PreviewSelectionCallback makes fn what its callback calls and returns the callback's address.
func PreviewSelectionCallback(fn func(uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr)) uintptr {
	previewSelectionCallbackFn = fn
	return previewSelectionCallbackCBAddr()
}

// The callbacks of session.go.

var sessionStateChangedFn func(uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr)

//c0:callback conv=c target=sessionStateChanged
type sessionStateChangedCB func(conn uintptr, sender uintptr, path uintptr, iface uintptr, signal uintptr, params uintptr, data uintptr)

func sessionStateChanged(conn uintptr, sender uintptr, path uintptr, iface uintptr, signal uintptr, params uintptr, data uintptr) {
	sessionStateChangedFn(conn, sender, path, iface, signal, params, data)
}

// SessionStateChanged makes fn what its callback calls and returns the callback's address.
func SessionStateChanged(fn func(uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr)) uintptr {
	sessionStateChangedFn = fn
	return sessionStateChangedCBAddr()
}

// The callbacks of share.go.

var sharePortalResponseFn func(uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr)

//c0:callback conv=c target=sharePortalResponse
type sharePortalResponseCB func(conn uintptr, sender uintptr, path uintptr, iface uintptr, signal uintptr, params uintptr, data uintptr)

func sharePortalResponse(conn uintptr, sender uintptr, path uintptr, iface uintptr, signal uintptr, params uintptr, data uintptr) {
	sharePortalResponseFn(conn, sender, path, iface, signal, params, data)
}

// SharePortalResponse makes fn what its callback calls and returns the callback's address.
func SharePortalResponse(fn func(uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr)) uintptr {
	sharePortalResponseFn = fn
	return sharePortalResponseCBAddr()
}

// The callbacks of system.go.

var asyncCallbackFn func(uintptr, uintptr, uintptr)

//c0:callback conv=c target=asyncCallback
type asyncCallbackCB func(source uintptr, result uintptr, data uintptr)

func asyncCallback(source uintptr, result uintptr, data uintptr) {
	asyncCallbackFn(source, result, data)
}

// AsyncCallback makes fn what its callback calls and returns the callback's address.
func AsyncCallback(fn func(uintptr, uintptr, uintptr)) uintptr {
	asyncCallbackFn = fn
	return asyncCallbackCBAddr()
}

var popoverClosedCallbackFn func(uintptr, uintptr)

//c0:callback conv=c target=popoverClosedCallback
type popoverClosedCallbackCB func(popover uintptr, data uintptr)

func popoverClosedCallback(popover uintptr, data uintptr) { popoverClosedCallbackFn(popover, data) }

// PopoverClosedCallback makes fn what its callback calls and returns the callback's address.
func PopoverClosedCallback(fn func(uintptr, uintptr)) uintptr {
	popoverClosedCallbackFn = fn
	return popoverClosedCallbackCBAddr()
}

// The callbacks of testwebinput.go.

var testWebInputWireToEventFn func(uintptr, unsafe.Pointer, uintptr) int32

//c0:callback conv=c target=testWebInputWireToEvent
type testWebInputWireToEventCB func(d uintptr, cookie unsafe.Pointer, wire uintptr) int32

func testWebInputWireToEvent(d uintptr, cookie unsafe.Pointer, wire uintptr) int32 {
	return testWebInputWireToEventFn(d, cookie, wire)
}

// TestWebInputWireToEvent makes fn what its callback calls and returns the callback's address.
func TestWebInputWireToEvent(fn func(uintptr, unsafe.Pointer, uintptr) int32) uintptr {
	testWebInputWireToEventFn = fn
	return testWebInputWireToEventCBAddr()
}

// The callbacks of timezone.go.

var timeDateChangedFn func(uintptr, uintptr, uintptr, uintptr)

//c0:callback conv=c target=timeDateChanged
type timeDateChangedCB func(proxy uintptr, changed uintptr, invalidated uintptr, data uintptr)

func timeDateChanged(proxy uintptr, changed uintptr, invalidated uintptr, data uintptr) {
	timeDateChangedFn(proxy, changed, invalidated, data)
}

// TimeDateChanged makes fn what its callback calls and returns the callback's address.
func TimeDateChanged(fn func(uintptr, uintptr, uintptr, uintptr)) uintptr {
	timeDateChangedFn = fn
	return timeDateChangedCBAddr()
}

var timeDateReadyFn func(uintptr, uintptr, uintptr)

//c0:callback conv=c target=timeDateReady
type timeDateReadyCB func(source uintptr, result uintptr, gen uintptr)

func timeDateReady(source uintptr, result uintptr, gen uintptr) { timeDateReadyFn(source, result, gen) }

// TimeDateReady makes fn what its callback calls and returns the callback's address.
func TimeDateReady(fn func(uintptr, uintptr, uintptr)) uintptr {
	timeDateReadyFn = fn
	return timeDateReadyCBAddr()
}

// The callbacks of tray.go.

var trayGetPropertyFn func(uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr) uintptr

//c0:callback conv=c target=trayGetProperty
type trayGetPropertyCB func(conn uintptr, sender uintptr, path uintptr, iface uintptr, property uintptr, err uintptr, data uintptr) uintptr

func trayGetProperty(conn uintptr, sender uintptr, path uintptr, iface uintptr, property uintptr, err uintptr, data uintptr) uintptr {
	return trayGetPropertyFn(conn, sender, path, iface, property, err, data)
}

// TrayGetProperty makes fn what its callback calls and returns the callback's address.
func TrayGetProperty(fn func(uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr) uintptr) uintptr {
	trayGetPropertyFn = fn
	return trayGetPropertyCBAddr()
}

var trayMenuWaitCallbackFn func(uintptr) int32

//c0:callback conv=c target=trayMenuWaitCallback
type trayMenuWaitCallbackCB func(data uintptr) int32

func trayMenuWaitCallback(data uintptr) int32 { return trayMenuWaitCallbackFn(data) }

// TrayMenuWaitCallback makes fn what its callback calls and returns the callback's address.
func TrayMenuWaitCallback(fn func(uintptr) int32) uintptr {
	trayMenuWaitCallbackFn = fn
	return trayMenuWaitCallbackCBAddr()
}

var trayMethodCallFn func(uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr)

//c0:callback conv=c target=trayMethodCall
type trayMethodCallCB func(conn uintptr, sender uintptr, path uintptr, iface uintptr, method uintptr, params uintptr, invocation uintptr, data uintptr)

func trayMethodCall(conn uintptr, sender uintptr, path uintptr, iface uintptr, method uintptr, params uintptr, invocation uintptr, data uintptr) {
	trayMethodCallFn(conn, sender, path, iface, method, params, invocation, data)
}

// TrayMethodCall makes fn what its callback calls and returns the callback's address.
func TrayMethodCall(fn func(uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr)) uintptr {
	trayMethodCallFn = fn
	return trayMethodCallCBAddr()
}

var trayNameAcquiredFn func(uintptr, uintptr, uintptr)

//c0:callback conv=c target=trayNameAcquired
type trayNameAcquiredCB func(bus uintptr, name uintptr, data uintptr)

func trayNameAcquired(bus uintptr, name uintptr, data uintptr) { trayNameAcquiredFn(bus, name, data) }

// TrayNameAcquired makes fn what its callback calls and returns the callback's address.
func TrayNameAcquired(fn func(uintptr, uintptr, uintptr)) uintptr {
	trayNameAcquiredFn = fn
	return trayNameAcquiredCBAddr()
}

var traySetPropertyFn func(uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr) uintptr

//c0:callback conv=c target=traySetProperty
type traySetPropertyCB func(conn uintptr, sender uintptr, path uintptr, iface uintptr, property uintptr, value uintptr, err uintptr, data uintptr) uintptr

func traySetProperty(conn uintptr, sender uintptr, path uintptr, iface uintptr, property uintptr, value uintptr, err uintptr, data uintptr) uintptr {
	return traySetPropertyFn(conn, sender, path, iface, property, value, err, data)
}

// TraySetProperty makes fn what its callback calls and returns the callback's address.
func TraySetProperty(fn func(uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr) uintptr) uintptr {
	traySetPropertyFn = fn
	return traySetPropertyCBAddr()
}

// The callbacks of tray_test.go.

var trayWatcherSignalFn func(uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr)

//c0:callback conv=c target=trayWatcherSignal
type trayWatcherSignalCB func(conn uintptr, sender uintptr, path uintptr, iface uintptr, signal uintptr, params uintptr, data uintptr)

func trayWatcherSignal(conn uintptr, sender uintptr, path uintptr, iface uintptr, signal uintptr, params uintptr, data uintptr) {
	trayWatcherSignalFn(conn, sender, path, iface, signal, params, data)
}

// TrayWatcherSignal makes fn what its callback calls and returns the callback's address.
func TrayWatcherSignal(fn func(uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr)) uintptr {
	trayWatcherSignalFn = fn
	return trayWatcherSignalCBAddr()
}

var trayWatcherSignalAgainFn func(uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr)

//c0:callback conv=c target=trayWatcherSignalAgain
type trayWatcherSignalAgainCB func(conn uintptr, sender uintptr, path uintptr, iface uintptr, signal uintptr, params uintptr, data uintptr)

func trayWatcherSignalAgain(conn uintptr, sender uintptr, path uintptr, iface uintptr, signal uintptr, params uintptr, data uintptr) {
	trayWatcherSignalAgainFn(conn, sender, path, iface, signal, params, data)
}

// TrayWatcherSignalAgain makes fn what its callback calls and returns the callback's address.
func TrayWatcherSignalAgain(fn func(uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr)) uintptr {
	trayWatcherSignalAgainFn = fn
	return trayWatcherSignalAgainCBAddr()
}

// The callbacks of valuedrag.go.

var dragSessionCancelCallbackFn func(uintptr, int32, uintptr)

//c0:callback conv=c target=dragSessionCancelCallback
type dragSessionCancelCallbackCB func(drag uintptr, reason int32, data uintptr)

func dragSessionCancelCallback(drag uintptr, reason int32, data uintptr) {
	dragSessionCancelCallbackFn(drag, reason, data)
}

// DragSessionCancelCallback makes fn what its callback calls and returns the callback's address.
func DragSessionCancelCallback(fn func(uintptr, int32, uintptr)) uintptr {
	dragSessionCancelCallbackFn = fn
	return dragSessionCancelCallbackCBAddr()
}

var dragSessionDropPerformedCallbackFn func(uintptr, uintptr)

//c0:callback conv=c target=dragSessionDropPerformedCallback
type dragSessionDropPerformedCallbackCB func(drag uintptr, data uintptr)

func dragSessionDropPerformedCallback(drag uintptr, data uintptr) {
	dragSessionDropPerformedCallbackFn(drag, data)
}

// DragSessionDropPerformedCallback makes fn what its callback calls and returns the callback's address.
func DragSessionDropPerformedCallback(fn func(uintptr, uintptr)) uintptr {
	dragSessionDropPerformedCallbackFn = fn
	return dragSessionDropPerformedCallbackCBAddr()
}

var dragSessionFinishedCallbackFn func(uintptr, uintptr)

//c0:callback conv=c target=dragSessionFinishedCallback
type dragSessionFinishedCallbackCB func(drag uintptr, data uintptr)

func dragSessionFinishedCallback(drag uintptr, data uintptr) {
	dragSessionFinishedCallbackFn(drag, data)
}

// DragSessionFinishedCallback makes fn what its callback calls and returns the callback's address.
func DragSessionFinishedCallback(fn func(uintptr, uintptr)) uintptr {
	dragSessionFinishedCallbackFn = fn
	return dragSessionFinishedCallbackCBAddr()
}

// The callbacks of valuedrop.go.

var valueDropAcceptCallbackFn func(uintptr, uintptr, uintptr) int32

//c0:callback conv=c target=valueDropAcceptCallback
type valueDropAcceptCallbackCB func(target uintptr, drop uintptr, data uintptr) int32

func valueDropAcceptCallback(target uintptr, drop uintptr, data uintptr) int32 {
	return valueDropAcceptCallbackFn(target, drop, data)
}

// ValueDropAcceptCallback makes fn what its callback calls and returns the callback's address.
func ValueDropAcceptCallback(fn func(uintptr, uintptr, uintptr) int32) uintptr {
	valueDropAcceptCallbackFn = fn
	return valueDropAcceptCallbackCBAddr()
}

var valueDropCallbackFn func(uintptr, uintptr, float64, float64, uintptr) int32

//c0:callback conv=c target=valueDropCallback
type valueDropCallbackCB func(target uintptr, drop uintptr, x float64, y float64, data uintptr) int32

func valueDropCallback(target uintptr, drop uintptr, x float64, y float64, data uintptr) int32 {
	return valueDropCallbackFn(target, drop, x, y, data)
}

// ValueDropCallback makes fn what its callback calls and returns the callback's address.
func ValueDropCallback(fn func(uintptr, uintptr, float64, float64, uintptr) int32) uintptr {
	valueDropCallbackFn = fn
	return valueDropCallbackCBAddr()
}

var valueDropLeaveCallbackFn func(uintptr, uintptr, uintptr)

//c0:callback conv=c target=valueDropLeaveCallback
type valueDropLeaveCallbackCB func(target uintptr, drop uintptr, data uintptr)

func valueDropLeaveCallback(target uintptr, drop uintptr, data uintptr) {
	valueDropLeaveCallbackFn(target, drop, data)
}

// ValueDropLeaveCallback makes fn what its callback calls and returns the callback's address.
func ValueDropLeaveCallback(fn func(uintptr, uintptr, uintptr)) uintptr {
	valueDropLeaveCallbackFn = fn
	return valueDropLeaveCallbackCBAddr()
}

var valueDropMotionCallbackFn func(uintptr, uintptr, float64, float64, uintptr) uint32

//c0:callback conv=c target=valueDropMotionCallback
type valueDropMotionCallbackCB func(target uintptr, drop uintptr, x float64, y float64, data uintptr) uint32

func valueDropMotionCallback(target uintptr, drop uintptr, x float64, y float64, data uintptr) uint32 {
	return valueDropMotionCallbackFn(target, drop, x, y, data)
}

// ValueDropMotionCallback makes fn what its callback calls and returns the callback's address.
func ValueDropMotionCallback(fn func(uintptr, uintptr, float64, float64, uintptr) uint32) uintptr {
	valueDropMotionCallbackFn = fn
	return valueDropMotionCallbackCBAddr()
}

// The callbacks of vfuncperf.go.

var vfuncNoopFn func(uintptr, int32, int32, int32)

//c0:callback conv=c target=vfuncNoop
type vfuncNoopCB func(widget uintptr, width int32, height int32, baseline int32)

func vfuncNoop(widget uintptr, width int32, height int32, baseline int32) {
	vfuncNoopFn(widget, width, height, baseline)
}

// VfuncNoop makes fn what its callback calls and returns the callback's address.
func VfuncNoop(fn func(uintptr, int32, int32, int32)) uintptr {
	vfuncNoopFn = fn
	return vfuncNoopCBAddr()
}

// The callbacks of videogstreamer.go.

var videoClassInitFn func(uintptr, uintptr)

//c0:callback conv=c target=videoClassInit
type videoClassInitCB func(class uintptr, classData uintptr)

func videoClassInit(class uintptr, classData uintptr) { videoClassInitFn(class, classData) }

// VideoClassInit makes fn what its callback calls and returns the callback's address.
func VideoClassInit(fn func(uintptr, uintptr)) uintptr {
	videoClassInitFn = fn
	return videoClassInitCBAddr()
}

var videoContentsChangedFn func(uintptr, uintptr)

//c0:callback conv=c target=videoContentsChanged
type videoContentsChangedCB func(adapter uintptr, stream uintptr)

func videoContentsChanged(adapter uintptr, stream uintptr) { videoContentsChangedFn(adapter, stream) }

// VideoContentsChanged makes fn what its callback calls and returns the callback's address.
func VideoContentsChanged(fn func(uintptr, uintptr)) uintptr {
	videoContentsChangedFn = fn
	return videoContentsChangedCBAddr()
}

var videoDrawSampleFn func(uintptr) int32

//c0:callback conv=c target=videoDrawSample
type videoDrawSampleCB func(key uintptr) int32

func videoDrawSample(key uintptr) int32 { return videoDrawSampleFn(key) }

// VideoDrawSample makes fn what its callback calls and returns the callback's address.
func VideoDrawSample(fn func(uintptr) int32) uintptr {
	videoDrawSampleFn = fn
	return videoDrawSampleCBAddr()
}

var videoHeightFn func(uintptr) int32

//c0:callback conv=c target=videoHeight
type videoHeightCB func(stream uintptr) int32

func videoHeight(stream uintptr) int32 { return videoHeightFn(stream) }

// VideoHeight makes fn what its callback calls and returns the callback's address.
func VideoHeight(fn func(uintptr) int32) uintptr {
	videoHeightFn = fn
	return videoHeightCBAddr()
}

var videoMediaInfoFn func(uintptr, uintptr, uintptr)

//c0:callback conv=c target=videoMediaInfo
type videoMediaInfoCB func(adapter uintptr, info uintptr, stream uintptr)

func videoMediaInfo(adapter uintptr, info uintptr, stream uintptr) {
	videoMediaInfoFn(adapter, info, stream)
}

// VideoMediaInfo makes fn what its callback calls and returns the callback's address.
func VideoMediaInfo(fn func(uintptr, uintptr, uintptr)) uintptr {
	videoMediaInfoFn = fn
	return videoMediaInfoCBAddr()
}

var videoPaintableInitFn func(uintptr, uintptr)

//c0:callback conv=c target=videoPaintableInit
type videoPaintableInitCB func(iface uintptr, ifaceData uintptr)

func videoPaintableInit(iface uintptr, ifaceData uintptr) { videoPaintableInitFn(iface, ifaceData) }

// VideoPaintableInit makes fn what its callback calls and returns the callback's address.
func VideoPaintableInit(fn func(uintptr, uintptr)) uintptr {
	videoPaintableInitFn = fn
	return videoPaintableInitCBAddr()
}

var videoSampleReadyFn func(uintptr, uintptr) int32

//c0:callback conv=c target=videoSampleReady
type videoSampleReadyCB func(sink uintptr, key uintptr) int32

func videoSampleReady(sink uintptr, key uintptr) int32 { return videoSampleReadyFn(sink, key) }

// VideoSampleReady makes fn what its callback calls and returns the callback's address.
func VideoSampleReady(fn func(uintptr, uintptr) int32) uintptr {
	videoSampleReadyFn = fn
	return videoSampleReadyCBAddr()
}

var videoSeekDoneFn func(uintptr, uint64, uintptr)

//c0:callback conv=c target=videoSeekDone
type videoSeekDoneCB func(adapter uintptr, nanos uint64, stream uintptr)

func videoSeekDone(adapter uintptr, nanos uint64, stream uintptr) {
	videoSeekDoneFn(adapter, nanos, stream)
}

// VideoSeekDone makes fn what its callback calls and returns the callback's address.
func VideoSeekDone(fn func(uintptr, uint64, uintptr)) uintptr {
	videoSeekDoneFn = fn
	return videoSeekDoneCBAddr()
}

var videoSizeChangedFn func(uintptr, uintptr)

//c0:callback conv=c target=videoSizeChanged
type videoSizeChangedCB func(adapter uintptr, stream uintptr)

func videoSizeChanged(adapter uintptr, stream uintptr) { videoSizeChangedFn(adapter, stream) }

// VideoSizeChanged makes fn what its callback calls and returns the callback's address.
func VideoSizeChanged(fn func(uintptr, uintptr)) uintptr {
	videoSizeChangedFn = fn
	return videoSizeChangedCBAddr()
}

var videoSnapshotFn func(uintptr, uintptr, float64, float64)

//c0:callback conv=c target=videoSnapshot
type videoSnapshotCB func(stream uintptr, snap uintptr, width float64, height float64)

func videoSnapshot(stream uintptr, snap uintptr, width float64, height float64) {
	videoSnapshotFn(stream, snap, width, height)
}

// VideoSnapshot makes fn what its callback calls and returns the callback's address.
func VideoSnapshot(fn func(uintptr, uintptr, float64, float64)) uintptr {
	videoSnapshotFn = fn
	return videoSnapshotCBAddr()
}

var videoSourceAddedFn func(uintptr, uintptr, uintptr, uintptr)

//c0:callback conv=c target=videoSourceAdded
type videoSourceAddedCB func(pipeline uintptr, bin uintptr, element uintptr, data uintptr)

func videoSourceAdded(pipeline uintptr, bin uintptr, element uintptr, data uintptr) {
	videoSourceAddedFn(pipeline, bin, element, data)
}

// VideoSourceAdded makes fn what its callback calls and returns the callback's address.
func VideoSourceAdded(fn func(uintptr, uintptr, uintptr, uintptr)) uintptr {
	videoSourceAddedFn = fn
	return videoSourceAddedCBAddr()
}

var videoStateChangedFn func(uintptr, int32, uintptr)

//c0:callback conv=c target=videoStateChanged
type videoStateChangedCB func(adapter uintptr, state int32, stream uintptr)

func videoStateChanged(adapter uintptr, state int32, stream uintptr) {
	videoStateChangedFn(adapter, state, stream)
}

// VideoStateChanged makes fn what its callback calls and returns the callback's address.
func VideoStateChanged(fn func(uintptr, int32, uintptr)) uintptr {
	videoStateChangedFn = fn
	return videoStateChangedCBAddr()
}

var videoStreamAudioFn func(uintptr, int32, float64)

//c0:callback conv=c target=videoStreamAudio
type videoStreamAudioCB func(stream uintptr, muted int32, volume float64)

func videoStreamAudio(stream uintptr, muted int32, volume float64) {
	videoStreamAudioFn(stream, muted, volume)
}

// VideoStreamAudio makes fn what its callback calls and returns the callback's address.
func VideoStreamAudio(fn func(uintptr, int32, float64)) uintptr {
	videoStreamAudioFn = fn
	return videoStreamAudioCBAddr()
}

var videoStreamBufferFn func(uintptr, int32, uintptr)

//c0:callback conv=c target=videoStreamBuffer
type videoStreamBufferCB func(adapter uintptr, percent int32, stream uintptr)

func videoStreamBuffer(adapter uintptr, percent int32, stream uintptr) {
	videoStreamBufferFn(adapter, percent, stream)
}

// VideoStreamBuffer makes fn what its callback calls and returns the callback's address.
func VideoStreamBuffer(fn func(uintptr, int32, uintptr)) uintptr {
	videoStreamBufferFn = fn
	return videoStreamBufferCBAddr()
}

var videoStreamEndFn func(uintptr, uintptr)

//c0:callback conv=c target=videoStreamEnd
type videoStreamEndCB func(adapter uintptr, stream uintptr)

func videoStreamEnd(adapter uintptr, stream uintptr) { videoStreamEndFn(adapter, stream) }

// VideoStreamEnd makes fn what its callback calls and returns the callback's address.
func VideoStreamEnd(fn func(uintptr, uintptr)) uintptr {
	videoStreamEndFn = fn
	return videoStreamEndCBAddr()
}

var videoStreamErrorFn func(uintptr, uintptr, uintptr, uintptr)

//c0:callback conv=c target=videoStreamError
type videoStreamErrorCB func(adapter uintptr, err uintptr, details uintptr, stream uintptr)

func videoStreamError(adapter uintptr, err uintptr, details uintptr, stream uintptr) {
	videoStreamErrorFn(adapter, err, details, stream)
}

// VideoStreamError makes fn what its callback calls and returns the callback's address.
func VideoStreamError(fn func(uintptr, uintptr, uintptr, uintptr)) uintptr {
	videoStreamErrorFn = fn
	return videoStreamErrorCBAddr()
}

var videoStreamPauseFn func(uintptr)

//c0:callback conv=c target=videoStreamPause
type videoStreamPauseCB func(stream uintptr)

func videoStreamPause(stream uintptr) { videoStreamPauseFn(stream) }

// VideoStreamPause makes fn what its callback calls and returns the callback's address.
func VideoStreamPause(fn func(uintptr)) uintptr {
	videoStreamPauseFn = fn
	return videoStreamPauseCBAddr()
}

var videoStreamPlayFn func(uintptr) int32

//c0:callback conv=c target=videoStreamPlay
type videoStreamPlayCB func(stream uintptr) int32

func videoStreamPlay(stream uintptr) int32 { return videoStreamPlayFn(stream) }

// VideoStreamPlay makes fn what its callback calls and returns the callback's address.
func VideoStreamPlay(fn func(uintptr) int32) uintptr {
	videoStreamPlayFn = fn
	return videoStreamPlayCBAddr()
}

var videoStreamSeekFn func(uintptr, int64)

//c0:callback conv=c target=videoStreamSeek
type videoStreamSeekCB func(stream uintptr, micros int64)

func videoStreamSeek(stream uintptr, micros int64) { videoStreamSeekFn(stream, micros) }

// VideoStreamSeek makes fn what its callback calls and returns the callback's address.
func VideoStreamSeek(fn func(uintptr, int64)) uintptr {
	videoStreamSeekFn = fn
	return videoStreamSeekCBAddr()
}

var videoTimeChangedFn func(uintptr, uint64, uintptr)

//c0:callback conv=c target=videoTimeChanged
type videoTimeChangedCB func(adapter uintptr, nanos uint64, stream uintptr)

func videoTimeChanged(adapter uintptr, nanos uint64, stream uintptr) {
	videoTimeChangedFn(adapter, nanos, stream)
}

// VideoTimeChanged makes fn what its callback calls and returns the callback's address.
func VideoTimeChanged(fn func(uintptr, uint64, uintptr)) uintptr {
	videoTimeChangedFn = fn
	return videoTimeChangedCBAddr()
}

var videoWidthFn func(uintptr) int32

//c0:callback conv=c target=videoWidth
type videoWidthCB func(stream uintptr) int32

func videoWidth(stream uintptr) int32 { return videoWidthFn(stream) }

// VideoWidth makes fn what its callback calls and returns the callback's address.
func VideoWidth(fn func(uintptr) int32) uintptr {
	videoWidthFn = fn
	return videoWidthCBAddr()
}

// The callbacks of videohttp.go.

var videoFilterHTTPEventFn func(uintptr, uintptr, uintptr) int32

//c0:callback conv=c target=videoFilterHTTPEvent
type videoFilterHTTPEventCB func(pad uintptr, info uintptr, data uintptr) int32

func videoFilterHTTPEvent(pad uintptr, info uintptr, data uintptr) int32 {
	return videoFilterHTTPEventFn(pad, info, data)
}

// VideoFilterHTTPEvent makes fn what its callback calls and returns the callback's address.
func VideoFilterHTTPEvent(fn func(uintptr, uintptr, uintptr) int32) uintptr {
	videoFilterHTTPEventFn = fn
	return videoFilterHTTPEventCBAddr()
}

var videoSourceSetupFn func(uintptr, uintptr, uintptr)

//c0:callback conv=c target=videoSourceSetup
type videoSourceSetupCB func(pipeline uintptr, source uintptr, key uintptr)

func videoSourceSetup(pipeline uintptr, source uintptr, key uintptr) {
	videoSourceSetupFn(pipeline, source, key)
}

// VideoSourceSetup makes fn what its callback calls and returns the callback's address.
func VideoSourceSetup(fn func(uintptr, uintptr, uintptr)) uintptr {
	videoSourceSetupFn = fn
	return videoSourceSetupCBAddr()
}

// The callbacks of videoplay_native_test.go.

var videoBlockSourceFn func(uintptr, uintptr, uintptr)

//c0:callback conv=c target=videoBlockSource
type videoBlockSourceCB func(pad uintptr, info uintptr, data uintptr)

func videoBlockSource(pad uintptr, info uintptr, data uintptr) { videoBlockSourceFn(pad, info, data) }

// VideoBlockSource makes fn what its callback calls and returns the callback's address.
func VideoBlockSource(fn func(uintptr, uintptr, uintptr)) uintptr {
	videoBlockSourceFn = fn
	return videoBlockSourceCBAddr()
}

var videoHoldStateFn func(uintptr, uintptr, uintptr)

//c0:callback conv=c target=videoHoldState
type videoHoldStateCB func(bin uintptr, oldState uintptr, newState uintptr)

func videoHoldState(bin uintptr, oldState uintptr, newState uintptr) {
	videoHoldStateFn(bin, oldState, newState)
}

// VideoHoldState makes fn what its callback calls and returns the callback's address.
func VideoHoldState(fn func(uintptr, uintptr, uintptr)) uintptr {
	videoHoldStateFn = fn
	return videoHoldStateCBAddr()
}

var videoWeakNotifyFn func(uintptr, uintptr)

//c0:callback conv=c target=videoWeakNotify
type videoWeakNotifyCB func(data uintptr, object uintptr)

func videoWeakNotify(data uintptr, object uintptr) { videoWeakNotifyFn(data, object) }

// VideoWeakNotify makes fn what its callback calls and returns the callback's address.
func VideoWeakNotify(fn func(uintptr, uintptr)) uintptr {
	videoWeakNotifyFn = fn
	return videoWeakNotifyCBAddr()
}

// The callbacks of wake.go.

var systemWakeProxyReadyFn func(uintptr, uintptr, uintptr)

//c0:callback conv=c target=systemWakeProxyReady
type systemWakeProxyReadyCB func(source uintptr, result uintptr, gen uintptr)

func systemWakeProxyReady(source uintptr, result uintptr, gen uintptr) {
	systemWakeProxyReadyFn(source, result, gen)
}

// SystemWakeProxyReady makes fn what its callback calls and returns the callback's address.
func SystemWakeProxyReady(fn func(uintptr, uintptr, uintptr)) uintptr {
	systemWakeProxyReadyFn = fn
	return systemWakeProxyReadyCBAddr()
}

var systemWakeProxySignalFn func(uintptr, uintptr, uintptr, uintptr, uintptr)

//c0:callback conv=c target=systemWakeProxySignal
type systemWakeProxySignalCB func(proxy uintptr, sender uintptr, signalName uintptr, parameters uintptr, data uintptr)

func systemWakeProxySignal(proxy uintptr, sender uintptr, signalName uintptr, parameters uintptr, data uintptr) {
	systemWakeProxySignalFn(proxy, sender, signalName, parameters, data)
}

// SystemWakeProxySignal makes fn what its callback calls and returns the callback's address.
func SystemWakeProxySignal(fn func(uintptr, uintptr, uintptr, uintptr, uintptr)) uintptr {
	systemWakeProxySignalFn = fn
	return systemWakeProxySignalCBAddr()
}

// The callbacks of wayland.go.

var wlProbeGlobalFn func(uintptr, uintptr, uint32, *byte, uint32)

//c0:callback conv=c target=wlProbeGlobal
type wlProbeGlobalCB func(data uintptr, registry uintptr, name uint32, iface *byte, version uint32)

func wlProbeGlobal(data uintptr, registry uintptr, name uint32, iface *byte, version uint32) {
	wlProbeGlobalFn(data, registry, name, iface, version)
}

// WlProbeGlobal makes fn what its callback calls and returns the callback's address.
func WlProbeGlobal(fn func(uintptr, uintptr, uint32, *byte, uint32)) uintptr {
	wlProbeGlobalFn = fn
	return wlProbeGlobalCBAddr()
}

var wlProbeGlobalRemovedFn func(uintptr, uintptr, uint32)

//c0:callback conv=c target=wlProbeGlobalRemoved
type wlProbeGlobalRemovedCB func(data uintptr, registry uintptr, name uint32)

func wlProbeGlobalRemoved(data uintptr, registry uintptr, name uint32) {
	wlProbeGlobalRemovedFn(data, registry, name)
}

// WlProbeGlobalRemoved makes fn what its callback calls and returns the callback's address.
func WlProbeGlobalRemoved(fn func(uintptr, uintptr, uint32)) uintptr {
	wlProbeGlobalRemovedFn = fn
	return wlProbeGlobalRemovedCBAddr()
}

// The callbacks of windowpointer_native_test.go.

var pointerTestGlobalFn func(uintptr, uintptr, uint32, *byte, uint32)

//c0:callback conv=c target=pointerTestGlobal
type pointerTestGlobalCB func(data uintptr, r uintptr, name uint32, iface *byte, version uint32)

func pointerTestGlobal(data uintptr, r uintptr, name uint32, iface *byte, version uint32) {
	pointerTestGlobalFn(data, r, name, iface, version)
}

// PointerTestGlobal makes fn what its callback calls and returns the callback's address.
func PointerTestGlobal(fn func(uintptr, uintptr, uint32, *byte, uint32)) uintptr {
	pointerTestGlobalFn = fn
	return pointerTestGlobalCBAddr()
}

var pointerTestGlobalRemovedFn func(uintptr, uintptr, uint32)

//c0:callback conv=c target=pointerTestGlobalRemoved
type pointerTestGlobalRemovedCB func(data uintptr, registry uintptr, name uint32)

func pointerTestGlobalRemoved(data uintptr, registry uintptr, name uint32) {
	pointerTestGlobalRemovedFn(data, registry, name)
}

// PointerTestGlobalRemoved makes fn what its callback calls and returns the callback's address.
func PointerTestGlobalRemoved(fn func(uintptr, uintptr, uint32)) uintptr {
	pointerTestGlobalRemovedFn = fn
	return pointerTestGlobalRemovedCBAddr()
}

var nativeExtLogFn func(uintptr, uintptr, uintptr, uintptr) uintptr

//c0:callback conv=c target=nativeExtLog
type nativeExtLogCB func(host, level, msg, n uintptr) uintptr

func nativeExtLog(host, level, msg, n uintptr) uintptr { return nativeExtLogFn(host, level, msg, n) }

// NativeExtLog makes fn what its callback calls, the native extension host's
// entry package nativeext gives the extensions it loads, and returns the
// callback's address.
func NativeExtLog(fn func(uintptr, uintptr, uintptr, uintptr) uintptr) uintptr {
	nativeExtLogFn = fn
	return nativeExtLogCBAddr()
}

var nativeExtPostEngineFn func(uintptr, uintptr, uintptr, uintptr) uintptr

//c0:callback conv=c target=nativeExtPostEngine
type nativeExtPostEngineCB func(host, task, data, outID uintptr) uintptr

func nativeExtPostEngine(host, task, data, outID uintptr) uintptr {
	return nativeExtPostEngineFn(host, task, data, outID)
}

// NativeExtPostEngine makes fn what its callback calls, the native extension host's
// entry package nativeext gives the extensions it loads, and returns the
// callback's address.
func NativeExtPostEngine(fn func(uintptr, uintptr, uintptr, uintptr) uintptr) uintptr {
	nativeExtPostEngineFn = fn
	return nativeExtPostEngineCBAddr()
}

var nativeExtCancelTaskFn func(uintptr, uintptr) uintptr

//c0:callback conv=c target=nativeExtCancelTask
type nativeExtCancelTaskCB func(host, id uintptr) uintptr

func nativeExtCancelTask(host, id uintptr) uintptr { return nativeExtCancelTaskFn(host, id) }

// NativeExtCancelTask makes fn what its callback calls, the native extension host's
// entry package nativeext gives the extensions it loads, and returns the
// callback's address.
func NativeExtCancelTask(fn func(uintptr, uintptr) uintptr) uintptr {
	nativeExtCancelTaskFn = fn
	return nativeExtCancelTaskCBAddr()
}

var nativeExtInvokeHostFn func(uintptr, uintptr) uintptr

//c0:callback conv=c target=nativeExtInvokeHost
type nativeExtInvokeHostCB func(host, request uintptr) uintptr

func nativeExtInvokeHost(host, request uintptr) uintptr { return nativeExtInvokeHostFn(host, request) }

// NativeExtInvokeHost makes fn what its callback calls, the native extension host's
// entry package nativeext gives the extensions it loads, and returns the
// callback's address.
func NativeExtInvokeHost(fn func(uintptr, uintptr) uintptr) uintptr {
	nativeExtInvokeHostFn = fn
	return nativeExtInvokeHostCBAddr()
}

var nativeExtCreateResourceFn func(uintptr, uintptr, uintptr, uintptr, uintptr) uintptr

//c0:callback conv=c target=nativeExtCreateResource
type nativeExtCreateResourceCB func(host, kind, release, data, outHandle uintptr) uintptr

func nativeExtCreateResource(host, kind, release, data, outHandle uintptr) uintptr {
	return nativeExtCreateResourceFn(host, kind, release, data, outHandle)
}

// NativeExtCreateResource makes fn what its callback calls, the native extension host's
// entry package nativeext gives the extensions it loads, and returns the
// callback's address.
func NativeExtCreateResource(fn func(uintptr, uintptr, uintptr, uintptr, uintptr) uintptr) uintptr {
	nativeExtCreateResourceFn = fn
	return nativeExtCreateResourceCBAddr()
}

var nativeExtReleaseHandleFn func(uintptr, uintptr) uintptr

//c0:callback conv=c target=nativeExtReleaseHandle
type nativeExtReleaseHandleCB func(host, handle uintptr) uintptr

func nativeExtReleaseHandle(host, handle uintptr) uintptr {
	return nativeExtReleaseHandleFn(host, handle)
}

// NativeExtReleaseHandle makes fn what its callback calls, the native extension host's
// entry package nativeext gives the extensions it loads, and returns the
// callback's address.
func NativeExtReleaseHandle(fn func(uintptr, uintptr) uintptr) uintptr {
	nativeExtReleaseHandleFn = fn
	return nativeExtReleaseHandleCBAddr()
}

var voicePulseNotifyFn func(uintptr, uintptr)

//c0:callback conv=c target=voicePulseNotify
type voicePulseNotifyCB func(c uintptr, mainloop uintptr)

func voicePulseNotify(c uintptr, mainloop uintptr) { voicePulseNotifyFn(c, mainloop) }

// VoicePulseNotify makes fn what its callback calls, the PulseAudio state callback with which package voice wakes its main loop, and returns the
// callback's address.
func VoicePulseNotify(fn func(uintptr, uintptr)) uintptr {
	voicePulseNotifyFn = fn
	return voicePulseNotifyCBAddr()
}

var voicePulseIOFn func(uintptr, uintptr, uintptr)

//c0:callback conv=c target=voicePulseIO
type voicePulseIOCB func(s uintptr, n uintptr, mainloop uintptr)

func voicePulseIO(s uintptr, n uintptr, mainloop uintptr) { voicePulseIOFn(s, n, mainloop) }

// VoicePulseIO makes fn what its callback calls, the PulseAudio stream callback with which package voice wakes its main loop, and returns the
// callback's address.
func VoicePulseIO(fn func(uintptr, uintptr, uintptr)) uintptr {
	voicePulseIOFn = fn
	return voicePulseIOCBAddr()
}

var voicePulseDeviceFn func(uintptr, unsafe.Pointer, int32, uintptr)

//c0:callback conv=c target=voicePulseDevice
type voicePulseDeviceCB func(c uintptr, info unsafe.Pointer, eol int32, id uintptr)

func voicePulseDevice(c uintptr, info unsafe.Pointer, eol int32, id uintptr) {
	voicePulseDeviceFn(c, info, eol, id)
}

// VoicePulseDevice makes fn what its callback calls, the PulseAudio device list callback with which package voice checks the devices it is given, and returns the
// callback's address.
func VoicePulseDevice(fn func(uintptr, unsafe.Pointer, int32, uintptr)) uintptr {
	voicePulseDeviceFn = fn
	return voicePulseDeviceCBAddr()
}

var voicePulseSubscribeFn func(uintptr, uint32, uint32, uintptr)

//c0:callback conv=c target=voicePulseSubscribe
type voicePulseSubscribeCB func(c uintptr, event uint32, index uint32, id uintptr)

func voicePulseSubscribe(c uintptr, event uint32, index uint32, id uintptr) {
	voicePulseSubscribeFn(c, event, index, id)
}

// VoicePulseSubscribe makes fn what its callback calls, the PulseAudio subscription callback with which package voice follows route changes, and returns the
// callback's address.
func VoicePulseSubscribe(fn func(uintptr, uint32, uint32, uintptr)) uintptr {
	voicePulseSubscribeFn = fn
	return voicePulseSubscribeCBAddr()
}

var microphonePulseNotifyFn func(uintptr, uintptr)

//c0:callback conv=c target=microphonePulseNotify
type microphonePulseNotifyCB func(c uintptr, mainloop uintptr)

func microphonePulseNotify(c uintptr, mainloop uintptr) { microphonePulseNotifyFn(c, mainloop) }

// MicrophonePulseNotify makes fn what its callback calls, the PulseAudio state callback with which package microphone wakes its main loop, and returns the
// callback's address.
func MicrophonePulseNotify(fn func(uintptr, uintptr)) uintptr {
	microphonePulseNotifyFn = fn
	return microphonePulseNotifyCBAddr()
}

var microphonePulseReadFn func(uintptr, uintptr, uintptr)

//c0:callback conv=c target=microphonePulseRead
type microphonePulseReadCB func(s uintptr, n uintptr, mainloop uintptr)

func microphonePulseRead(s uintptr, n uintptr, mainloop uintptr) {
	microphonePulseReadFn(s, n, mainloop)
}

// MicrophonePulseRead makes fn what its callback calls, the PulseAudio read callback with which package microphone wakes its main loop, and returns the
// callback's address.
func MicrophonePulseRead(fn func(uintptr, uintptr, uintptr)) uintptr {
	microphonePulseReadFn = fn
	return microphonePulseReadCBAddr()
}

var microphonePulseServerInfoFn func(uintptr, unsafe.Pointer, uintptr)

//c0:callback conv=c target=microphonePulseServerInfo
type microphonePulseServerInfoCB func(c uintptr, info unsafe.Pointer, id uintptr)

func microphonePulseServerInfo(c uintptr, info unsafe.Pointer, id uintptr) {
	microphonePulseServerInfoFn(c, info, id)
}

// MicrophonePulseServerInfo makes fn what its callback calls, the PulseAudio server information callback with which package microphone finds the default source, and returns the
// callback's address.
func MicrophonePulseServerInfo(fn func(uintptr, unsafe.Pointer, uintptr)) uintptr {
	microphonePulseServerInfoFn = fn
	return microphonePulseServerInfoCBAddr()
}

var microphonePulseSourceFn func(uintptr, unsafe.Pointer, int32, uintptr)

//c0:callback conv=c target=microphonePulseSource
type microphonePulseSourceCB func(c uintptr, info unsafe.Pointer, eol int32, id uintptr)

func microphonePulseSource(c uintptr, info unsafe.Pointer, eol int32, id uintptr) {
	microphonePulseSourceFn(c, info, eol, id)
}

// MicrophonePulseSource makes fn what its callback calls, the PulseAudio source list callback with which package microphone lists its devices, and returns the
// callback's address.
func MicrophonePulseSource(fn func(uintptr, unsafe.Pointer, int32, uintptr)) uintptr {
	microphonePulseSourceFn = fn
	return microphonePulseSourceCBAddr()
}

var microphonePulseSubscribeFn func(uintptr, uint32, uint32, uintptr)

//c0:callback conv=c target=microphonePulseSubscribe
type microphonePulseSubscribeCB func(c uintptr, event uint32, index uint32, id uintptr)

func microphonePulseSubscribe(c uintptr, event uint32, index uint32, id uintptr) {
	microphonePulseSubscribeFn(c, event, index, id)
}

// MicrophonePulseSubscribe makes fn what its callback calls, the PulseAudio subscription callback with which package microphone follows its devices, and returns the
// callback's address.
func MicrophonePulseSubscribe(fn func(uintptr, uint32, uint32, uintptr)) uintptr {
	microphonePulseSubscribeFn = fn
	return microphonePulseSubscribeCBAddr()
}

var cameraPortalResponseFn func(uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr)

//c0:callback conv=c target=cameraPortalResponse
type cameraPortalResponseCB func(conn uintptr, sender uintptr, path uintptr, iface uintptr, signal uintptr, params uintptr, data uintptr)

func cameraPortalResponse(conn uintptr, sender uintptr, path uintptr, iface uintptr, signal uintptr, params uintptr, data uintptr) {
	cameraPortalResponseFn(conn, sender, path, iface, signal, params, data)
}

// CameraPortalResponse makes fn what its callback calls, the portal Response signal callback with which package camera learns the user's answer, and returns the
// callback's address.
func CameraPortalResponse(fn func(uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr)) uintptr {
	cameraPortalResponseFn = fn
	return cameraPortalResponseCBAddr()
}

var screenCapturePortalSignalFn func(uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr)

//c0:callback conv=c target=screenCapturePortalSignal
type screenCapturePortalSignalCB func(conn uintptr, sender uintptr, path uintptr, iface uintptr, signal uintptr, params uintptr, data uintptr)

func screenCapturePortalSignal(conn uintptr, sender uintptr, path uintptr, iface uintptr, signal uintptr, params uintptr, data uintptr) {
	screenCapturePortalSignalFn(conn, sender, path, iface, signal, params, data)
}

// ScreenCapturePortalSignal makes fn what its callback calls, the portal signal callback with which package screencapture follows its ScreenCast session, and returns the
// callback's address.
func ScreenCapturePortalSignal(fn func(uintptr, uintptr, uintptr, uintptr, uintptr, uintptr, uintptr)) uintptr {
	screenCapturePortalSignalFn = fn
	return screenCapturePortalSignalCBAddr()
}
