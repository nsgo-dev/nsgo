//go:build darwin || (linux && !android && (amd64 || arm64)) || (windows && (amd64 || arm64))

package ffi

// A callback's target is a named function of this package, as c0 calls it
// directly; it forwards to a function variable package vt sets once,
// through the exported function of the callback's name, before that
// function hands the callback's address to the library. Every callback
// returns a uintptr, which the library ignores where it returns nothing.

var writePTYFn func(uintptr, uintptr, uintptr, uintptr) uintptr

//c0:callback conv=c target=writePTY
type writePTYCB func(t, id, data, n uintptr) uintptr

func writePTY(t, id, data, n uintptr) uintptr { return writePTYFn(t, id, data, n) }

// WritePTY makes fn what the callback of what the terminal writes back to the program calls, and returns the
// callback's address.
func WritePTY(fn func(uintptr, uintptr, uintptr, uintptr) uintptr) uintptr {
	writePTYFn = fn
	return writePTYCBAddr()
}

var bellFn func(uintptr, uintptr) uintptr

//c0:callback conv=c target=bell
type bellCB func(t, id uintptr) uintptr

func bell(t, id uintptr) uintptr { return bellFn(t, id) }

// Bell makes fn what the callback of the bell calls, and returns the
// callback's address.
func Bell(fn func(uintptr, uintptr) uintptr) uintptr {
	bellFn = fn
	return bellCBAddr()
}

var titleChangedFn func(uintptr, uintptr) uintptr

//c0:callback conv=c target=titleChanged
type titleChangedCB func(t, id uintptr) uintptr

func titleChanged(t, id uintptr) uintptr { return titleChangedFn(t, id) }

// TitleChanged makes fn what the callback of a change of the title calls, and returns the
// callback's address.
func TitleChanged(fn func(uintptr, uintptr) uintptr) uintptr {
	titleChangedFn = fn
	return titleChangedCBAddr()
}

var pwdChangedFn func(uintptr, uintptr) uintptr

//c0:callback conv=c target=pwdChanged
type pwdChangedCB func(t, id uintptr) uintptr

func pwdChanged(t, id uintptr) uintptr { return pwdChangedFn(t, id) }

// PwdChanged makes fn what the callback of a change of the working directory calls, and returns the
// callback's address.
func PwdChanged(fn func(uintptr, uintptr) uintptr) uintptr {
	pwdChangedFn = fn
	return pwdChangedCBAddr()
}

var renderHoldFn func(uintptr, uintptr, uintptr) uintptr

//c0:callback conv=c target=renderHold
type renderHoldCB func(t, id, held uintptr) uintptr

func renderHold(t, id, held uintptr) uintptr { return renderHoldFn(t, id, held) }

// RenderHold makes fn what the callback of a synchronized update starting or ending calls, and returns the
// callback's address.
func RenderHold(fn func(uintptr, uintptr, uintptr) uintptr) uintptr {
	renderHoldFn = fn
	return renderHoldCBAddr()
}

var clipboardWriteFn func(uintptr, uintptr, uintptr) uintptr

//c0:callback conv=c target=clipboardWrite
type clipboardWriteCB func(t, id, req uintptr) uintptr

func clipboardWrite(t, id, req uintptr) uintptr { return clipboardWriteFn(t, id, req) }

// ClipboardWrite makes fn what the callback of a clipboard write calls, and returns the
// callback's address.
func ClipboardWrite(fn func(uintptr, uintptr, uintptr) uintptr) uintptr {
	clipboardWriteFn = fn
	return clipboardWriteCBAddr()
}

var clipboardReadFn func(uintptr, uintptr, uintptr) uintptr

//c0:callback conv=c target=clipboardRead
type clipboardReadCB func(t, id, req uintptr) uintptr

func clipboardRead(t, id, req uintptr) uintptr { return clipboardReadFn(t, id, req) }

// ClipboardRead makes fn what the callback of a clipboard read calls, and returns the
// callback's address.
func ClipboardRead(fn func(uintptr, uintptr, uintptr) uintptr) uintptr {
	clipboardReadFn = fn
	return clipboardReadCBAddr()
}

var sizeFn func(uintptr, uintptr, uintptr) uintptr

//c0:callback conv=c target=size
type sizeCB func(t, id, out uintptr) uintptr

func size(t, id, out uintptr) uintptr { return sizeFn(t, id, out) }

// Size makes fn what the callback of a query of the size calls, and returns the
// callback's address.
func Size(fn func(uintptr, uintptr, uintptr) uintptr) uintptr {
	sizeFn = fn
	return sizeCBAddr()
}

var colorSchemeFn func(uintptr, uintptr, uintptr) uintptr

//c0:callback conv=c target=colorScheme
type colorSchemeCB func(t, id, out uintptr) uintptr

func colorScheme(t, id, out uintptr) uintptr { return colorSchemeFn(t, id, out) }

// ColorScheme makes fn what the callback of a query of the color scheme calls, and returns the
// callback's address.
func ColorScheme(fn func(uintptr, uintptr, uintptr) uintptr) uintptr {
	colorSchemeFn = fn
	return colorSchemeCBAddr()
}

var deviceAttributesFn func(uintptr, uintptr, uintptr) uintptr

//c0:callback conv=c target=deviceAttributes
type deviceAttributesCB func(t, id, out uintptr) uintptr

func deviceAttributes(t, id, out uintptr) uintptr { return deviceAttributesFn(t, id, out) }

// DeviceAttributes makes fn what the callback of a query of the device attributes calls, and returns the
// callback's address.
func DeviceAttributes(fn func(uintptr, uintptr, uintptr) uintptr) uintptr {
	deviceAttributesFn = fn
	return deviceAttributesCBAddr()
}

var desktopNotificationFn func(uintptr, uintptr, uintptr) uintptr

//c0:callback conv=c target=desktopNotification
type desktopNotificationCB func(t, id, req uintptr) uintptr

func desktopNotification(t, id, req uintptr) uintptr { return desktopNotificationFn(t, id, req) }

// DesktopNotification makes fn what the callback of a desktop notification calls, and returns the
// callback's address.
func DesktopNotification(fn func(uintptr, uintptr, uintptr) uintptr) uintptr {
	desktopNotificationFn = fn
	return desktopNotificationCBAddr()
}

var progressReportFn func(uintptr, uintptr, uintptr) uintptr

//c0:callback conv=c target=progressReport
type progressReportCB func(t, id, req uintptr) uintptr

func progressReport(t, id, req uintptr) uintptr { return progressReportFn(t, id, req) }

// ProgressReport makes fn what the callback of a progress report calls, and returns the
// callback's address.
func ProgressReport(fn func(uintptr, uintptr, uintptr) uintptr) uintptr {
	progressReportFn = fn
	return progressReportCBAddr()
}

var semanticPromptFn func(uintptr, uintptr, uintptr) uintptr

//c0:callback conv=c target=semanticPrompt
type semanticPromptCB func(t, id, req uintptr) uintptr

func semanticPrompt(t, id, req uintptr) uintptr { return semanticPromptFn(t, id, req) }

// SemanticPrompt makes fn what the callback of a semantic prompt mark calls, and returns the
// callback's address.
func SemanticPrompt(fn func(uintptr, uintptr, uintptr) uintptr) uintptr {
	semanticPromptFn = fn
	return semanticPromptCBAddr()
}

var noReadFn func(uintptr, uintptr, uintptr, uintptr, uintptr) uintptr

//c0:callback conv=c target=noRead
type noReadCB func(userdata, mimePtr, mimeLen, writerWrite, writerUserdata uintptr) uintptr

func noRead(userdata, mimePtr, mimeLen, writerWrite, writerUserdata uintptr) uintptr {
	return noReadFn(userdata, mimePtr, mimeLen, writerWrite, writerUserdata)
}

// NoRead makes fn what the callback of the GhosttyMimeReader of a paste event, which gives no data calls, and returns the
// callback's address.
func NoRead(fn func(uintptr, uintptr, uintptr, uintptr, uintptr) uintptr) uintptr {
	noReadFn = fn
	return noReadCBAddr()
}

var decodePNGFn func(uintptr, uintptr, uintptr, uintptr, uintptr) uintptr

//c0:callback conv=c target=decodePNG
type decodePNGCB func(ud, alloc, data, n, out uintptr) uintptr

func decodePNG(ud, alloc, data, n, out uintptr) uintptr { return decodePNGFn(ud, alloc, data, n, out) }

// DecodePNG makes fn what the callback of the PNG decoder calls, and returns the
// callback's address.
func DecodePNG(fn func(uintptr, uintptr, uintptr, uintptr, uintptr) uintptr) uintptr {
	decodePNGFn = fn
	return decodePNGCBAddr()
}
